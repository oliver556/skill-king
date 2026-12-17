// REQ-026: macOS SwiftUI Sidecar 生命周期、登录 Shell PATH 继承与 Token 握手
import Darwin
import Foundation
import Security

public struct SidecarHandshake: Decodable, Sendable, Equatable {
    public let host: String
    public let port: Int
    public let pid: Int32
    public let version: String

    public init(host: String, port: Int, pid: Int32, version: String) {
        self.host = host
        self.port = port
        self.pid = pid
        self.version = version
    }

    public var baseURL: URL {
        URL(string: "http://\(host):\(port)")!
    }
}

public enum SidecarError: LocalizedError, Sendable {
    case binaryNotFound([String])
    case handshakeTimeout
    case invalidHandshake(String)
    case processExited(Int32, String)

    public var errorDescription: String? {
        switch self {
        case .binaryNotFound(let searched):
            return "未找到 skill-king-core 二进制。已查找：\(searched.joined(separator: ", "))"
        case .handshakeTimeout:
            return "等待 Go Core Sidecar 握手超时"
        case .invalidHandshake(let raw):
            return "无效的 Sidecar 握手输出：\(raw)"
        case .processExited(let code, let stderr):
            return "Go Core Sidecar 提前退出 (code \(code))：\(stderr)"
        }
    }
}

public protocol SidecarSupervising: Sendable {
    func start() async throws -> (handshake: SidecarHandshake, token: String)
    func restart() async throws -> (handshake: SidecarHandshake, token: String)
    func stop() async
}

public actor SidecarSupervisor: SidecarSupervising {
    private var process: Process?
    private var stdinPipe: Pipe?
    private var currentToken: String?
    private var currentHandshake: SidecarHandshake?

    private let binaryURLResolver: (@Sendable () throws -> URL)?
    private let environmentProvider: (@Sendable () -> [String: String])?
    private let tokenGenerator: (@Sendable () -> String)?
    private let handshakeTimeout: TimeInterval

    public init(
        binaryURLResolver: (@Sendable () throws -> URL)? = nil,
        environmentProvider: (@Sendable () -> [String: String])? = nil,
        tokenGenerator: (@Sendable () -> String)? = nil,
        handshakeTimeout: TimeInterval = 10
    ) {
        self.binaryURLResolver = binaryURLResolver
        self.environmentProvider = environmentProvider
        self.tokenGenerator = tokenGenerator
        self.handshakeTimeout = handshakeTimeout
    }

    public var isRunning: Bool {
        process?.isRunning == true
    }

    public var activeHandshake: SidecarHandshake? {
        currentHandshake
    }

    public var activeToken: String? {
        currentToken
    }

    public func start() async throws -> (handshake: SidecarHandshake, token: String) {
        if let handshake = currentHandshake, let token = currentToken, process?.isRunning == true {
            return (handshake, token)
        }
        stop()

        let binaryURL = try (binaryURLResolver?() ?? resolveCoreBinaryURL())
        let token = tokenGenerator?() ?? Self.generateToken()

        let proc = Process()
        proc.executableURL = binaryURL
        proc.environment = environmentProvider?() ?? resolvedSidecarEnvironment()
        proc.arguments = [
            "serve",
            "--host", "127.0.0.1",
            "--port", "0",
            "--headless",
            "--auth-token-stdin",
        ]

        let stdinPipe = Pipe()
        let stdoutPipe = Pipe()
        let stderrPipe = Pipe()
        proc.standardInput = stdinPipe
        proc.standardOutput = stdoutPipe
        proc.standardError = stderrPipe

        try proc.run()

        self.process = proc
        self.stdinPipe = stdinPipe
        self.currentToken = token

        do {
            // Write ephemeral token and KEEP stdinPipe open so Go Core exits on parent crash (EOF).
            if let tokenData = "\(token)\n".data(using: .utf8) {
                try stdinPipe.fileHandleForWriting.write(contentsOf: tokenData)
            }
            let handshake = try await readHandshake(from: stdoutPipe.fileHandleForReading, stderr: stderrPipe.fileHandleForReading, process: proc)
            self.currentHandshake = handshake
            return (handshake, token)
        } catch {
            stop()
            throw error
        }
    }

    public func restart() async throws -> (handshake: SidecarHandshake, token: String) {
        stop()
        return try await start()
    }

    public func stop() {
        if let pipe = stdinPipe {
            try? pipe.fileHandleForWriting.close()
        }
        if let proc = process, proc.isRunning {
            proc.terminate()
            let deadline = Date().addingTimeInterval(2.5)
            while proc.isRunning && Date() < deadline {
                Thread.sleep(forTimeInterval: 0.05)
            }
            if proc.isRunning {
                kill(proc.processIdentifier, SIGKILL)
                let killDeadline = Date().addingTimeInterval(0.5)
                while proc.isRunning && Date() < killDeadline {
                    Thread.sleep(forTimeInterval: 0.02)
                }
            }
        }
        process = nil
        stdinPipe = nil
        currentToken = nil
        currentHandshake = nil
    }

    private func resolvedSidecarEnvironment() -> [String: String] {
        var env = ProcessInfo.processInfo.environment
        var pathEntries: [String] = []

        // 1. Resolve the user's login+interactive shell environment (PATH, proxy, nvm, npm registry, etc.)
        let userShell = env["SHELL"].flatMap { $0.isEmpty ? nil : $0 } ?? "/bin/zsh"
        let shellEnv = captureShellEnvironment(shell: userShell)
        if let shellPath = shellEnv["PATH"], !shellPath.isEmpty {
            pathEntries.append(contentsOf: shellPath.split(separator: ":").map(String.init))
        }
        let forwardedKeys = [
            "http_proxy", "https_proxy", "all_proxy", "no_proxy",
            "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY",
            "NVM_DIR", "NPM_CONFIG_REGISTRY", "npm_config_registry", "HOMEBREW_PREFIX",
        ]
        for key in forwardedKeys {
            if (env[key] ?? "").isEmpty, let value = shellEnv[key], !value.isEmpty {
                env[key] = value
            }
        }

        // 2. Append well-known macOS developer tool paths as a reliable fallback
        let home = FileManager.default.homeDirectoryForCurrentUser.path
        let nvmDir = "\(home)/.nvm/versions/node"
        if let versions = try? FileManager.default.contentsOfDirectory(atPath: nvmDir) {
            let defaultAlias = (try? String(contentsOfFile: "\(home)/.nvm/alias/default", encoding: .utf8))?
                .trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
            let normalizedAlias = (!defaultAlias.isEmpty && !defaultAlias.hasPrefix("v") && defaultAlias.first?.isNumber == true)
                ? "v\(defaultAlias)"
                : defaultAlias
            let sortedVersions = versions
                .filter { $0.hasPrefix("v") }
                .sorted { lhs, rhs in
                    lhs.compare(rhs, options: .numeric) == .orderedDescending
                }
            if !normalizedAlias.isEmpty {
                for v in sortedVersions where v == normalizedAlias || v.hasPrefix(normalizedAlias + ".") {
                    pathEntries.append("\(nvmDir)/\(v)/bin")
                }
            }
            for v in sortedVersions {
                pathEntries.append("\(nvmDir)/\(v)/bin")
            }
        }
        pathEntries.append(contentsOf: [
            "\(home)/.local/bin",
            "\(home)/.volta/bin",
            "\(home)/.fnm/current/bin",
            "\(home)/.asdf/shims",
            "\(home)/.npm-global/bin",
            "/opt/homebrew/bin",
            "/opt/homebrew/sbin",
            "/usr/local/bin",
            "/usr/local/sbin",
        ])

        if let existing = env["PATH"], !existing.isEmpty {
            pathEntries.append(contentsOf: existing.split(separator: ":").map(String.init))
        }
        pathEntries.append(contentsOf: ["/usr/bin", "/bin", "/usr/sbin", "/sbin"])

        var seen = Set<String>()
        let merged = pathEntries.filter { !$0.isEmpty && seen.insert($0).inserted }
        env["PATH"] = merged.joined(separator: ":")
        return env
    }

    private func captureShellEnvironment(shell: String) -> [String: String] {
        let startMarker = "__SK_ENV_START__"
        let endMarker = "__SK_ENV_END__"
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: shell)
        proc.arguments = [
            "-l", "-i", "-c",
            "printf '\(startMarker)'; env -0; printf '\(endMarker)'",
        ]
        let outPipe = Pipe()
        proc.standardOutput = outPipe
        proc.standardError = FileHandle.nullDevice
        proc.standardInput = FileHandle.nullDevice

        do {
            try proc.run()
        } catch {
            return [:]
        }

        final class DataBox: @unchecked Sendable {
            var data = Data()
        }
        let box = DataBox()
        let readDone = DispatchSemaphore(value: 0)
        DispatchQueue.global(qos: .userInitiated).async {
            box.data = outPipe.fileHandleForReading.readDataToEndOfFile()
            readDone.signal()
        }

        let deadline = Date().addingTimeInterval(5.0)
        while proc.isRunning && Date() < deadline {
            Thread.sleep(forTimeInterval: 0.02)
        }
        if proc.isRunning {
            proc.terminate()
            _ = readDone.wait(timeout: .now() + 0.5)
            return [:]
        }
        _ = readDone.wait(timeout: .now() + 1.0)

        guard let output = String(data: box.data, encoding: .utf8),
              let startRange = output.range(of: startMarker),
              let endRange = output.range(of: endMarker, range: startRange.upperBound..<output.endIndex) else {
            return [:]
        }
        let payload = output[startRange.upperBound..<endRange.lowerBound]
        var result: [String: String] = [:]
        for entry in payload.split(separator: "\0", omittingEmptySubsequences: true) {
            guard let eq = entry.firstIndex(of: "=") else { continue }
            let key = String(entry[..<eq])
            let value = String(entry[entry.index(after: eq)...])
            if !key.isEmpty {
                result[key] = value
            }
        }
        return result
    }

    private func resolveCoreBinaryURL() throws -> URL {
        var candidates: [String] = []
        if let envPath = ProcessInfo.processInfo.environment["SKILL_KING_CORE_BIN"], !envPath.isEmpty {
            candidates.append(envPath)
        }
        if let bundleHelpers = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/skill-king-core").path as String? {
            candidates.append(bundleHelpers)
        }
        let cwd = FileManager.default.currentDirectoryPath
        candidates.append("\(cwd)/output/macos/skill-king-core")
        candidates.append("\(cwd)/../output/macos/skill-king-core")
        candidates.append("\(cwd)/skill-king-core")

        for path in candidates {
            if FileManager.default.isExecutableFile(atPath: path) {
                return URL(fileURLWithPath: path)
            }
        }
        throw SidecarError.binaryNotFound(candidates)
    }

    public static func generateToken() -> String {
        var bytes = [UInt8](repeating: 0, count: 32)
        _ = SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes)
        return bytes.map { String(format: "%02x", $0) }.joined()
    }

    public static func decodeHandshakeLine(_ lineData: Data) throws -> SidecarHandshake {
        do {
            return try JSONDecoder().decode(SidecarHandshake.self, from: lineData)
        } catch {
            let raw = String(data: lineData, encoding: .utf8) ?? "<binary>"
            throw SidecarError.invalidHandshake(raw)
        }
    }

    private static func readAvailableStderr(_ stderr: FileHandle, timeout: TimeInterval = 0.2) -> String {
        let fd = stderr.fileDescriptor
        guard fd >= 0 else { return "" }
        var data = Data()
        var chunk = [UInt8](repeating: 0, count: 4096)
        let deadline = Date().addingTimeInterval(timeout)
        while Date() < deadline {
            var pfd = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
            let remainingMs = max(1, min(25, Int(ceil(deadline.timeIntervalSinceNow * 1000))))
            let ready = Darwin.poll(&pfd, 1, Int32(remainingMs))
            if ready < 0 {
                if errno == EINTR { continue }
                break
            }
            if ready == 0 {
                break
            }
            if (pfd.revents & Int16(POLLIN | POLLHUP)) != 0 {
                let bytesRead = Darwin.read(fd, &chunk, chunk.count)
                if bytesRead > 0 {
                    data.append(contentsOf: chunk[0..<bytesRead])
                    continue
                }
                if bytesRead < 0 && errno == EINTR { continue }
                break
            }
            break
        }
        return String(data: data, encoding: .utf8) ?? ""
    }

    private func readHandshake(from stdout: FileHandle, stderr: FileHandle, process: Process) async throws -> SidecarHandshake {
        let timeout = max(0.01, self.handshakeTimeout)
        return try await withCheckedThrowingContinuation { continuation in
            DispatchQueue.global(qos: .userInitiated).async {
                let fd = stdout.fileDescriptor
                var buffer = Data()
                var chunk = [UInt8](repeating: 0, count: 4096)
                var lastNonEmptyLine: String?
                let deadline = Date().addingTimeInterval(timeout)

                func extractHandshake(from lineData: Data) -> SidecarHandshake? {
                    var trimmedData = lineData
                    if trimmedData.last == 0x0D {
                        trimmedData.removeLast()
                    }
                    if let text = String(data: trimmedData, encoding: .utf8) {
                        let cleaned = text.trimmingCharacters(in: .whitespacesAndNewlines)
                        if !cleaned.isEmpty {
                            lastNonEmptyLine = cleaned
                        }
                    } else if !trimmedData.isEmpty {
                        lastNonEmptyLine = "<binary>"
                    }
                    return try? Self.decodeHandshakeLine(trimmedData)
                }

                func finishOnEOF() {
                    if !buffer.isEmpty, let handshake = extractHandshake(from: buffer) {
                        continuation.resume(returning: handshake)
                        return
                    }
                    let exitDeadline = Date().addingTimeInterval(0.25)
                    while process.isRunning && Date() < exitDeadline {
                        Thread.sleep(forTimeInterval: 0.01)
                    }
                    if !process.isRunning {
                        let errText = Self.readAvailableStderr(stderr)
                            .trimmingCharacters(in: .whitespacesAndNewlines)
                        if process.terminationStatus != 0 || lastNonEmptyLine == nil {
                            continuation.resume(throwing: SidecarError.processExited(process.terminationStatus, errText))
                            return
                        }
                    }
                    continuation.resume(throwing: SidecarError.invalidHandshake(lastNonEmptyLine ?? ""))
                }

                while true {
                    let remaining = deadline.timeIntervalSinceNow
                    if remaining <= 0 {
                        continuation.resume(throwing: SidecarError.handshakeTimeout)
                        return
                    }

                    var pfd = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
                    let pollTimeoutMs = Int32(max(1, min(50, Int(ceil(remaining * 1000)))))
                    let ready = Darwin.poll(&pfd, 1, pollTimeoutMs)

                    if ready < 0 {
                        if errno == EINTR { continue }
                        finishOnEOF()
                        return
                    }

                    if ready == 0 {
                        if !process.isRunning {
                            var checkPfd = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
                            let checkReady = Darwin.poll(&checkPfd, 1, 0)
                            if checkReady <= 0 {
                                finishOnEOF()
                                return
                            }
                            pfd = checkPfd
                        } else {
                            continue
                        }
                    }

                    if (pfd.revents & Int16(POLLIN | POLLHUP)) != 0 {
                        let bytesRead = Darwin.read(fd, &chunk, chunk.count)
                        if bytesRead > 0 {
                            buffer.append(contentsOf: chunk[0..<bytesRead])
                            while let newlineIndex = buffer.firstIndex(of: 0x0A) {
                                let lineData = buffer.subdata(in: 0..<newlineIndex)
                                buffer.removeSubrange(0...newlineIndex)
                                if let handshake = extractHandshake(from: lineData) {
                                    continuation.resume(returning: handshake)
                                    return
                                }
                            }
                        } else if bytesRead == 0 {
                            finishOnEOF()
                            return
                        } else {
                            if errno == EINTR || errno == EAGAIN { continue }
                            finishOnEOF()
                            return
                        }
                    } else if (pfd.revents & Int16(POLLERR | POLLNVAL)) != 0 {
                        finishOnEOF()
                        return
                    }
                }
            }
        }
    }
}
