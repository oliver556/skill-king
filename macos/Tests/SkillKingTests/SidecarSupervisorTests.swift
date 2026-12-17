// TC-035: macOS SwiftUI Sidecar 启动握手、Bearer Token 鉴权与进程生命周期
import Darwin
import Foundation
import XCTest
@testable import SkillKingCore

final class SidecarSupervisorTests: XCTestCase {
    private var tempDir: URL!

    override func setUpWithError() throws {
        try super.setUpWithError()
        let dir = FileManager.default.temporaryDirectory
            .appendingPathComponent("skillking-sidecar-tests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        tempDir = dir
    }

    override func tearDownWithError() throws {
        if let tempDir {
            try? FileManager.default.removeItem(at: tempDir)
        }
        tempDir = nil
        try super.tearDownWithError()
    }

    private func makeScript(named name: String, body: String) throws -> URL {
        let url = tempDir.appendingPathComponent(name)
        let content = "#!/bin/sh\n\(body)\n"
        try content.write(to: url, atomically: true, encoding: .utf8)
        try FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: url.path)
        return url
    }

    private static func minimalEnv() -> [String: String] {
        ["PATH": "/usr/bin:/bin"]
    }

    // MARK: - Handshake JSON Parsing

    func testDecodeHandshakeLineValid() throws {
        let json = #"{"host":"127.0.0.1","port":54321,"pid":4242,"version":"0.2.0"}"#
        let handshake = try SidecarSupervisor.decodeHandshakeLine(Data(json.utf8))

        XCTAssertEqual(handshake.host, "127.0.0.1")
        XCTAssertEqual(handshake.port, 54321)
        XCTAssertEqual(handshake.pid, 4242)
        XCTAssertEqual(handshake.version, "0.2.0")
        XCTAssertEqual(handshake.baseURL.absoluteString, "http://127.0.0.1:54321")
    }

    func testDecodeHandshakeLineMissingRequiredFieldsThrowsInvalidHandshake() {
        let missingPort = #"{"host":"127.0.0.1","pid":4242,"version":"0.2.0"}"#
        XCTAssertThrowsError(try SidecarSupervisor.decodeHandshakeLine(Data(missingPort.utf8))) { error in
            guard case SidecarError.invalidHandshake(let raw) = error else {
                return XCTFail("Expected SidecarError.invalidHandshake, got \(error)")
            }
            XCTAssertEqual(raw, missingPort)
        }

        let missingVersion = #"{"host":"127.0.0.1","port":54321,"pid":4242}"#
        XCTAssertThrowsError(try SidecarSupervisor.decodeHandshakeLine(Data(missingVersion.utf8))) { error in
            guard case SidecarError.invalidHandshake(let raw) = error else {
                return XCTFail("Expected SidecarError.invalidHandshake, got \(error)")
            }
            XCTAssertEqual(raw, missingVersion)
        }
    }

    func testDecodeHandshakeLineNonJSONNoiseAndBinaryThrowsInvalidHandshake() {
        let noise = "WARN: sqlite wal recovery completed"
        XCTAssertThrowsError(try SidecarSupervisor.decodeHandshakeLine(Data(noise.utf8))) { error in
            guard case SidecarError.invalidHandshake(let raw) = error else {
                return XCTFail("Expected SidecarError.invalidHandshake, got \(error)")
            }
            XCTAssertEqual(raw, noise)
        }

        let invalidUTF8 = Data([0xFF, 0xFE, 0xFD])
        XCTAssertThrowsError(try SidecarSupervisor.decodeHandshakeLine(invalidUTF8)) { error in
            guard case SidecarError.invalidHandshake(let raw) = error else {
                return XCTFail("Expected SidecarError.invalidHandshake, got \(error)")
            }
            XCTAssertEqual(raw, "<binary>")
        }
    }

    // MARK: - Ephemeral Bearer Token Generation

    func testGenerateTokenProducesUnique64CharLowercaseHex() {
        let token1 = SidecarSupervisor.generateToken()
        let token2 = SidecarSupervisor.generateToken()

        XCTAssertEqual(token1.count, 64)
        XCTAssertEqual(token2.count, 64)
        XCTAssertNotEqual(token1, token2)
        let hexSet = CharacterSet(charactersIn: "0123456789abcdef")
        XCTAssertTrue(token1.unicodeScalars.allSatisfy { hexSet.contains($0) })
        XCTAssertTrue(token2.unicodeScalars.allSatisfy { hexSet.contains($0) })
    }

    // MARK: - Process Lifecycle, Token Delivery & State Transitions

    func testStartPassesEphemeralTokenViaStdinReusesRunningInstanceAndStopsCleanly() async throws {
        let tokenCapture = tempDir.appendingPathComponent("token.txt")
        let argsCapture = tempDir.appendingPathComponent("args.txt")
        let launchCount = tempDir.appendingPathComponent("launches.txt")

        let script = try makeScript(
            named: "mock-sidecar.sh",
            body: """
            echo x >> "\(launchCount.path)"
            printf '%s\n' "$@" > "\(argsCapture.path)"
            IFS= read -r token
            printf '%s' "$token" > "\(tokenCapture.path)"
            printf '{"host":"127.0.0.1","port":51234,"pid":%d,"version":"0.9.1-test"}\n' "$$"
            cat >/dev/null
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        let first = try await supervisor.start()
        XCTAssertEqual(first.handshake.host, "127.0.0.1")
        XCTAssertEqual(first.handshake.port, 51234)
        XCTAssertEqual(first.handshake.version, "0.9.1-test")
        XCTAssertEqual(first.token.count, 64)

        let runningAfterStart = await supervisor.isRunning
        let activeHandshake = await supervisor.activeHandshake
        let activeToken = await supervisor.activeToken
        XCTAssertTrue(runningAfterStart)
        XCTAssertEqual(activeHandshake, first.handshake)
        XCTAssertEqual(activeToken, first.token)

        // Verify token and CLI args delivered to sidecar process.
        let receivedToken = try String(contentsOf: tokenCapture, encoding: .utf8)
        XCTAssertEqual(receivedToken, first.token)
        let receivedArgs = try String(contentsOf: argsCapture, encoding: .utf8)
            .split(separator: "\n")
            .map(String.init)
        XCTAssertEqual(receivedArgs, ["serve", "--host", "127.0.0.1", "--port", "0", "--headless", "--auth-token-stdin"])

        // Second start() while running must reuse existing process without spawning a new one.
        let second = try await supervisor.start()
        XCTAssertEqual(second.handshake, first.handshake)
        XCTAssertEqual(second.token, first.token)
        let launches = try String(contentsOf: launchCount, encoding: .utf8)
            .split(separator: "\n")
        XCTAssertEqual(launches.count, 1)

        // Stop tears down process and clears state.
        await supervisor.stop()
        let runningAfterStop = await supervisor.isRunning
        let handshakeAfterStop = await supervisor.activeHandshake
        let tokenAfterStop = await supervisor.activeToken
        XCTAssertFalse(runningAfterStop)
        XCTAssertNil(handshakeAfterStop)
        XCTAssertNil(tokenAfterStop)
    }

    func testStartSkipsLeadingNonJSONNoiseLinesUntilValidHandshake() async throws {
        let script = try makeScript(
            named: "noise-sidecar.sh",
            body: """
            IFS= read -r _token
            printf '\n'
            printf '[boot] warming up cache\n'
            printf '{not-valid-json\n'
            printf '{"level":"info","msg":"starting http listener"}\n'
            printf '{"host":"127.0.0.1","port":51235,"pid":%d,"version":"0.9.1"}\n' "$$"
            cat >/dev/null
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        let started = try await supervisor.start()
        XCTAssertEqual(started.handshake.host, "127.0.0.1")
        XCTAssertEqual(started.handshake.port, 51235)
        XCTAssertEqual(started.handshake.version, "0.9.1")
        let running = await supervisor.isRunning
        XCTAssertTrue(running)
        await supervisor.stop()
    }

    func testStartThrowsInvalidHandshakeWhenStreamEndsWithoutValidJSON() async throws {
        let script = try makeScript(
            named: "only-noise-sidecar.sh",
            body: """
            IFS= read -r _token
            printf '[boot] warming up cache\n'
            printf 'not-a-handshake-json\n'
            exit 0
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        do {
            _ = try await supervisor.start()
            XCTFail("Expected SidecarError.invalidHandshake")
        } catch let error as SidecarError {
            guard case .invalidHandshake(let raw) = error else {
                return XCTFail("Expected invalidHandshake, got \(error)")
            }
            XCTAssertEqual(raw, "not-a-handshake-json")
        }

        let running = await supervisor.isRunning
        let activeHandshake = await supervisor.activeHandshake
        let activeToken = await supervisor.activeToken
        XCTAssertFalse(running)
        XCTAssertNil(activeHandshake)
        XCTAssertNil(activeToken)
    }

    func testStartTimesOutAndCleansUpChildProcessWhenNoHandshakeArrives() async throws {
        let pidCapture = tempDir.appendingPathComponent("hanging-pid.txt")
        let script = try makeScript(
            named: "hanging-sidecar.sh",
            body: """
            printf '%d' "$$" > "\(pidCapture.path)"
            IFS= read -r _token
            printf '[boot] still initializing...\n'
            cat >/dev/null
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 0.25
        )
        defer { Task { await supervisor.stop() } }

        let startTime = Date()
        do {
            _ = try await supervisor.start()
            XCTFail("Expected SidecarError.handshakeTimeout")
        } catch let error as SidecarError {
            guard case .handshakeTimeout = error else {
                return XCTFail("Expected handshakeTimeout, got \(error)")
            }
        }
        let elapsed = Date().timeIntervalSince(startTime)
        XCTAssertLessThan(elapsed, 3.0, "Handshake read should time out promptly without blocking")

        let running = await supervisor.isRunning
        let activeHandshake = await supervisor.activeHandshake
        let activeToken = await supervisor.activeToken
        XCTAssertFalse(running)
        XCTAssertNil(activeHandshake)
        XCTAssertNil(activeToken)

        if let pidText = try? String(contentsOf: pidCapture, encoding: .utf8).trimmingCharacters(in: .whitespacesAndNewlines),
           let childPID = Int32(pidText) {
            var exited = false
            for _ in 0..<20 {
                if Darwin.kill(childPID, 0) != 0 && errno == ESRCH {
                    exited = true
                    break
                }
                try await Task.sleep(for: .milliseconds(25))
            }
            XCTAssertTrue(exited, "Timed-out sidecar child process (\(childPID)) must be terminated")
        }
    }

    func testStartTimesOutWhenChildWritesZeroStdoutBytes() async throws {
        let script = try makeScript(
            named: "silent-hanging-sidecar.sh",
            body: """
            IFS= read -r _token
            cat >/dev/null
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 0.2
        )
        defer { Task { await supervisor.stop() } }

        let startTime = Date()
        do {
            _ = try await supervisor.start()
            XCTFail("Expected SidecarError.handshakeTimeout")
        } catch let error as SidecarError {
            guard case .handshakeTimeout = error else {
                return XCTFail("Expected handshakeTimeout, got \(error)")
            }
        }
        XCTAssertLessThan(Date().timeIntervalSince(startTime), 3.0)
        let running = await supervisor.isRunning
        XCTAssertFalse(running)
    }

    func testStartPropagatesProcessAbnormalExitWithStderr() async throws {
        let script = try makeScript(
            named: "crash-sidecar.sh",
            body: """
            IFS= read -r _token
            printf 'fatal: address already in use\n' >&2
            exit 42
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        do {
            _ = try await supervisor.start()
            XCTFail("Expected SidecarError.processExited")
        } catch let error as SidecarError {
            guard case .processExited(let code, let stderr) = error else {
                return XCTFail("Expected processExited, got \(error)")
            }
            XCTAssertEqual(code, 42)
            XCTAssertEqual(stderr, "fatal: address already in use")
        }
    }

    func testStartRecoversAfterSidecarCrashesPostHandshake() async throws {
        let script = try makeScript(
            named: "ephemeral-exit-sidecar.sh",
            body: """
            IFS= read -r _token
            printf '{"host":"127.0.0.1","port":51236,"pid":%d,"version":"0.9.2"}\n' "$$"
            sleep 0.1
            exit 1
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        let first = try await supervisor.start()

        // Wait briefly for the mock process to exit abnormally.
        for _ in 0..<40 {
            if await !supervisor.isRunning { break }
            try await Task.sleep(for: .milliseconds(25))
        }
        let runningAfterCrash = await supervisor.isRunning
        XCTAssertFalse(runningAfterCrash)

        // Subsequent start() must spawn a new sidecar with a fresh token and PID.
        let recovered = try await supervisor.start()
        XCTAssertNotEqual(recovered.handshake.pid, first.handshake.pid)
        XCTAssertNotEqual(recovered.token, first.token)
        await supervisor.stop()
    }

    func testRestartReplacesRunningProcessWithFreshToken() async throws {
        let script = try makeScript(
            named: "restartable-sidecar.sh",
            body: """
            IFS= read -r _token
            printf '{"host":"127.0.0.1","port":51237,"pid":%d,"version":"0.9.3"}\n' "$$"
            cat >/dev/null
            """
        )

        let supervisor = SidecarSupervisor(
            binaryURLResolver: { script },
            environmentProvider: { Self.minimalEnv() },
            handshakeTimeout: 5
        )
        defer { Task { await supervisor.stop() } }

        let first = try await supervisor.start()
        let restarted = try await supervisor.restart()

        XCTAssertNotEqual(restarted.handshake.pid, first.handshake.pid)
        XCTAssertNotEqual(restarted.token, first.token)
        let running = await supervisor.isRunning
        let activeToken = await supervisor.activeToken
        XCTAssertTrue(running)
        XCTAssertEqual(activeToken, restarted.token)

        await supervisor.stop()
    }

    func testStartPropagatesBinaryNotFoundError() async {
        let searched = ["/nonexistent/a", "/nonexistent/b"]
        let supervisor = SidecarSupervisor(
            binaryURLResolver: { throw SidecarError.binaryNotFound(searched) },
            environmentProvider: { Self.minimalEnv() }
        )

        do {
            _ = try await supervisor.start()
            XCTFail("Expected SidecarError.binaryNotFound")
        } catch let error as SidecarError {
            guard case .binaryNotFound(let paths) = error else {
                return XCTFail("Expected binaryNotFound, got \(error)")
            }
            XCTAssertEqual(paths, searched)
            XCTAssertTrue(error.localizedDescription.contains("/nonexistent/a"))
        } catch {
            XCTFail("Unexpected error: \(error)")
        }
    }
}
