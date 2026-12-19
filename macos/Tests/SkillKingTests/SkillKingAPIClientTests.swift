import Foundation
import XCTest
@testable import SkillKingCore

private final class HandlerRegistry: @unchecked Sendable {
    private let lock = NSLock()
    private var handlers: [String: MockURLProtocol.Handler] = [:]

    func register(host: String, handler: @escaping MockURLProtocol.Handler) {
        lock.lock()
        handlers[host] = handler
        lock.unlock()
    }

    func unregister(host: String) {
        lock.lock()
        handlers.removeValue(forKey: host)
        lock.unlock()
    }

    func handler(for host: String) -> MockURLProtocol.Handler? {
        lock.lock()
        defer { lock.unlock() }
        return handlers[host]
    }
}

private final class MockURLProtocol: URLProtocol, @unchecked Sendable {
    typealias Handler = @Sendable (URLRequest) throws -> (HTTPURLResponse, Data)

    private static let registry = HandlerRegistry()

    static func register(host: String, handler: @escaping Handler) {
        registry.register(host: host, handler: handler)
    }

    static func unregister(host: String) {
        registry.unregister(host: host)
    }

    private static func handler(for host: String) -> Handler? {
        registry.handler(for: host)
    }

    override class func canInit(with request: URLRequest) -> Bool {
        guard let host = request.url?.host else { return false }
        return handler(for: host) != nil
    }

    override class func canonicalRequest(for request: URLRequest) -> URLRequest {
        request
    }

    override func startLoading() {
        guard let host = request.url?.host, let handler = Self.handler(for: host) else {
            client?.urlProtocol(self, didFailWithError: URLError(.cannotFindHost))
            return
        }
        do {
            let (response, data) = try handler(request)
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocol(self, didLoad: data)
            client?.urlProtocolDidFinishLoading(self)
        } catch {
            client?.urlProtocol(self, didFailWithError: error)
        }
    }

    override func stopLoading() {}
}

private final class RequestRecorder: @unchecked Sendable {
    struct Captured {
        let method: String?
        let path: String
        let query: String?
        let queryItems: [URLQueryItem]?
        let headers: [String: String]
        let body: Data?
    }

    private let lock = NSLock()
    private var items: [Captured] = []

    func record(_ request: URLRequest) {
        let body = Self.readBody(from: request)
        let components = request.url.flatMap { URLComponents(url: $0, resolvingAgainstBaseURL: true) }
        let entry = Captured(
            method: request.httpMethod,
            path: components?.percentEncodedPath ?? request.url?.path ?? "",
            query: components?.percentEncodedQuery,
            queryItems: components?.queryItems,
            headers: request.allHTTPHeaderFields ?? [:],
            body: body
        )
        lock.lock()
        items.append(entry)
        lock.unlock()
    }

    var all: [Captured] {
        lock.lock()
        defer { lock.unlock() }
        return items
    }

    private static func readBody(from request: URLRequest) -> Data? {
        if let body = request.httpBody {
            return body
        }
        guard let stream = request.httpBodyStream else { return nil }
        stream.open()
        defer { stream.close() }
        var data = Data()
        let bufferSize = 4096
        let buffer = UnsafeMutablePointer<UInt8>.allocate(capacity: bufferSize)
        defer { buffer.deallocate() }
        while stream.hasBytesAvailable {
            let count = stream.read(buffer, maxLength: bufferSize)
            if count > 0 {
                data.append(buffer, count: count)
            } else {
                break
            }
        }
        return data
    }
}

final class SkillKingAPIClientTests: XCTestCase {
    private var testHost: String!
    private var baseURL: URL!
    private var session: URLSession!

    override func setUpWithError() throws {
        try super.setUpWithError()
        testHost = "test-\(UUID().uuidString.lowercased()).local"
        baseURL = URL(string: "http://\(testHost!):18080")!
        let config = URLSessionConfiguration.ephemeral
        config.protocolClasses = [MockURLProtocol.self]
        session = URLSession(configuration: config)
    }

    override func tearDownWithError() throws {
        if let testHost {
            MockURLProtocol.unregister(host: testHost)
        }
        session?.invalidateAndCancel()
        session = nil
        baseURL = nil
        testHost = nil
        try super.tearDownWithError()
    }

    private func makeClient(token: String = "secret-bearer-token") -> SkillKingAPIClient {
        SkillKingAPIClient(baseURL: baseURL, bearerToken: token, session: session)
    }

    private static func jsonResponse(for request: URLRequest, status: Int = 200, json: String) -> (HTTPURLResponse, Data) {
        let response = HTTPURLResponse(
            url: request.url ?? URL(string: "http://localhost")!,
            statusCode: status,
            httpVersion: "HTTP/1.1",
            headerFields: ["Content-Type": "application/json"]
        )!
        return (response, Data(json.utf8))
    }

    // MARK: - Auth Header & Request Metadata

    func testBearerTokenAndHeadersInjectedOnGetAndPost() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            if request.url?.path == "/api/health" {
                return Self.jsonResponse(for: request, json: #"{"ok":true,"version":"1.0.0","service":"skill-king","apiRevision":3}"#)
            }
            return Self.jsonResponse(for: request, json: #"{"sourceGroups":[]}"#)
        }

        let client = makeClient(token: "tok-abc-123")
        _ = try await client.getHealth()
        _ = try await client.scanSkills()

        let captured = recorder.all
        XCTAssertEqual(captured.count, 2)

        XCTAssertEqual(captured[0].method, "GET")
        XCTAssertEqual(captured[0].path, "/api/health")
        XCTAssertEqual(captured[0].headers["Authorization"], "Bearer tok-abc-123")
        XCTAssertEqual(captured[0].headers["Accept"], "application/json")
        XCTAssertNil(captured[0].headers["Content-Type"])

        XCTAssertEqual(captured[1].method, "POST")
        XCTAssertEqual(captured[1].path, "/api/skills/scan")
        XCTAssertEqual(captured[1].headers["Authorization"], "Bearer tok-abc-123")
        XCTAssertEqual(captured[1].headers["Content-Type"], "application/json")
    }

    // MARK: - Core Model Decoding

    func testDecodeHealthAndOverview() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch request.url?.path {
            case "/api/health":
                return Self.jsonResponse(
                    for: request,
                    json: #"{"ok":true,"version":"0.4.0","service":"skill-king","apiRevision":3}"#
                )
            case "/api/overview":
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "summary": {
                        "skills": {"total": 12, "inUse": 9, "needsReview": 3},
                        "slashCommands": {"total": 4, "inUse": 4, "needsReview": 0},
                        "mcpServers": {"total": 5, "inUse": 4, "needsReview": 1},
                        "harnessRoots": 6
                      },
                      "queues": [
                        {
                          "kind": "review_skills",
                          "label": "待接管 Skills",
                          "count": 3,
                          "route": "/skills?view=review",
                          "description": "发现 3 个未接管 Skill"
                        }
                      ],
                      "harnesses": [
                        {"id": "codex", "label": "Codex", "enabled": true, "detected": true},
                        {"id": "cursor", "label": "Cursor", "enabled": false, "detected": false}
                      ]
                    }
                    """
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: #"{"error":"not found"}"#)
            }
        }

        let client = makeClient()
        let health = try await client.getHealth()
        XCTAssertTrue(health.ok)
        XCTAssertEqual(health.version, "0.4.0")
        XCTAssertEqual(health.service, "skill-king")
        XCTAssertEqual(health.apiRevision, 3)

        let overview = try await client.getOverview()
        XCTAssertEqual(overview.summary.skills.total, 12)
        XCTAssertEqual(overview.summary.skills.needsReview, 3)
        XCTAssertEqual(overview.summary.harnessRoots, 6)
        XCTAssertEqual(overview.queues.first?.id, "review_skills")
        XCTAssertEqual(overview.harnesses.count, 2)
        XCTAssertTrue(overview.harnesses[0].detected)
        XCTAssertNil(overview.summary.plugins)
        XCTAssertNil(overview.serviceStatus)
        XCTAssertEqual(recorder.all.map(\.path), ["/api/health", "/api/overview"])
    }

    func testDecodeEnrichedOverviewWithOptionalFields() async throws {
        MockURLProtocol.register(host: testHost) { request in
            Self.jsonResponse(
                for: request,
                json: """
                {
                  "summary": {
                    "skills": {"total": 12, "inUse": 9, "needsReview": 3},
                    "slashCommands": {"total": 4, "inUse": 3, "needsReview": 1},
                    "mcpServers": {"total": 5, "inUse": 4, "needsReview": 1},
                    "harnessRoots": 3,
                    "plugins": {"total": 3, "inUse": 2, "needsReview": 1},
                    "rules": {"total": 6, "inUse": 5, "needsReview": 2},
                    "hooks": {"total": 4, "inUse": 3, "needsReview": 1}
                  },
                  "queues": [
                    {"kind": "skill", "label": "Skills", "count": 3, "route": "/assets?kind=skills&state=review", "description": "Pending"},
                    {"kind": "mcp", "label": "MCP", "count": 1, "route": "/assets?kind=mcp", "description": "Issues"},
                    {"kind": "hook", "label": "Hooks", "count": 1, "route": "/hooks", "description": "Zombie"}
                  ],
                  "harnesses": [
                    {"id": "codex", "label": "Codex", "enabled": true, "detected": true}
                  ],
                  "serviceStatus": {
                    "running": true,
                    "version": "0.5.0",
                    "address": "http://127.0.0.1:16888",
                    "port": 16888,
                    "recentScanAt": "2026-07-17T14:32:00Z",
                    "inventoryHealthy": false,
                    "degradedModules": ["rules"]
                  }
                }
                """
            )
        }

        let client = makeClient()
        let overview = try await client.getOverview()
        XCTAssertEqual(overview.summary.plugins?.total, 3)
        XCTAssertEqual(overview.summary.rules?.needsReview, 2)
        XCTAssertEqual(overview.summary.hooks?.needsReview, 1)
        XCTAssertEqual(overview.serviceStatus?.running, true)
        XCTAssertEqual(overview.serviceStatus?.version, "0.5.0")
        XCTAssertEqual(overview.serviceStatus?.address, "http://127.0.0.1:16888")
        XCTAssertEqual(overview.serviceStatus?.port, 16888)
        XCTAssertEqual(overview.serviceStatus?.inventoryHealthy, false)
        XCTAssertEqual(overview.serviceStatus?.degradedModules, ["rules"])
    }

    func testDecodeSkillsEncodingAndPlanWorkflow() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            let path = request.url?.path ?? ""
            if path == "/api/skills" {
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "sourceGroups": [
                        {
                          "source": {
                            "id": "src-repo",
                            "name": "Internal Repo",
                            "kind": "git",
                            "repositoryUrl": "https://github.com/org/skills"
                          },
                          "skills": [
                            {
                              "id": "org/my-skill",
                              "name": "My Skill",
                              "description": "Helper skill",
                              "managementState": "managed",
                              "version": "1.2.0",
                              "contentHash": "sha256:abc",
                              "customGroup": "Core",
                              "bindings": [
                                {"harness": "codex", "scope": "user", "bindingState": "direct_enabled", "availabilityState": "ready", "targetPath": "/tmp/codex"}
                              ]
                            }
                          ]
                        }
                      ]
                    }
                    """
                )
            }
            if request.httpMethod == "POST", path.hasSuffix("/plans/bind") {
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "id": "plan-1",
                      "skillId": "org/my-skill",
                      "kind": "bind",
                      "status": "ready",
                      "fileChanges": [{"kind": "create", "path": "/tmp/codex/my-skill"}],
                      "canApply": true
                    }
                    """
                )
            }
            if request.httpMethod == "POST", path == "/api/plans/plan-1/apply" {
                return Self.jsonResponse(for: request, json: #"{"operationId":"op-99","status":"succeeded"}"#)
            }
            return Self.jsonResponse(for: request, status: 404, json: "{}")
        }

        let client = makeClient()
        let list = try await client.listSkills(view: "review")
        XCTAssertEqual(list.sourceGroups?.count, 1)
        XCTAssertEqual(list.sourceGroups?.first?.label, "Internal Repo")
        XCTAssertEqual(list.sourceGroups?.first?.skills.first?.bindings?.first?.isEnabled, true)

        let plan = try await client.createBindPlan(skillId: "org/my-skill", harness: "codex", expectedHash: "sha256:abc")
        XCTAssertEqual(plan.id, "plan-1")
        XCTAssertTrue(plan.canApply)

        let applied = try await client.applyPlan(planId: "plan-1", skipBackup: true)
        XCTAssertEqual(applied.operationId, "op-99")

        let calls = recorder.all
        XCTAssertEqual(calls[0].query, "view=review")
        XCTAssertEqual(calls[1].path, "/api/skills/org%2Fmy-skill/plans/bind")
        let bindJSON = try JSONSerialization.jsonObject(with: try XCTUnwrap(calls[1].body)) as? [String: Any]
        XCTAssertEqual(bindJSON?["harness"] as? String, "codex")
        XCTAssertEqual(bindJSON?["scope"] as? String, "user")
        XCTAssertEqual(bindJSON?["expectedContentHash"] as? String, "sha256:abc")

        let applyJSON = try JSONSerialization.jsonObject(with: try XCTUnwrap(calls[2].body)) as? [String: Any]
        XCTAssertEqual(applyJSON?["skipBackup"] as? Bool, true)
    }

    func testDecodePluginsAndComputedActions() async throws {
        MockURLProtocol.register(host: testHost) { request in
            Self.jsonResponse(
                for: request,
                json: """
                {
                  "sourceGroups": [
                    {
                      "id": "market-1",
                      "label": "Official Marketplace",
                      "plugins": [
                        {
                          "id": "plug-a",
                          "name": "Plugin A",
                          "installationState": "installed",
                          "enabledState": "enabled",
                          "updateState": "update_available",
                          "capabilities": {
                            "discover": true,
                            "remove": true,
                            "updateMode": "reinstall",
                            "enableDisable": true
                          },
                          "components": [
                            {"id": "c1", "name": "comp", "kind": "skill", "relativePath": "skills/comp"}
                          ]
                        },
                        {
                          "id": "plug-b",
                          "name": "Plugin B",
                          "actions": ["view", "enable"]
                        }
                      ]
                    }
                  ]
                }
                """
            )
        }

        let client = makeClient()
        let snapshot = try await client.listPlugins()
        XCTAssertEqual(snapshot.allPlugins.count, 2)
        XCTAssertEqual(snapshot.allPlugins[0].computedActions, ["view", "disable", "update", "uninstall"])
        XCTAssertEqual(snapshot.allPlugins[0].components?.first?.type, "skill")
        XCTAssertEqual(snapshot.allPlugins[1].computedActions, ["view", "enable"])
    }

    func testDecodeMCPCommandsHooksRulesAndTools() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("GET", "/api/mcp/servers"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "servers": [
                        {
                          "id": "fs-mcp",
                          "name": "Filesystem",
                          "transport": "stdio",
                          "command": "npx",
                          "args": ["-y", "mcp-fs"],
                          "bindings": {"codex": true, "cursor": false},
                          "health": "broken_path",
                          "healthNote": "command missing",
                          "issues": [
                            {"harness": "codex", "configPath": "/tmp/codex.toml", "reason": "missing binary"}
                          ]
                        }
                      ],
                      "summary": {"total": 1, "healthy": 0, "issues": 1}
                    }
                    """
                )
            case ("GET", "/api/commands"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "items": [
                        {
                          "name": "review",
                          "slash": "/review",
                          "description": "Code review",
                          "body": "Review changes carefully.",
                          "targets": {"codex": true},
                          "paths": {"codex": "/tmp/review.md"},
                          "inSync": true
                        }
                      ],
                      "summary": {"total": 1, "synced": 1, "drifted": 0}
                    }
                    """
                )
            case ("GET", "/api/hooks"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "items": [
                        {
                          "id": "hk-1",
                          "harness": "claude",
                          "harnessLabel": "Claude Code",
                          "group": "audit",
                          "source": "用户配置",
                          "configPath": "/tmp/settings.json",
                          "events": ["PreToolUse"],
                          "command": "echo ok",
                          "status": "zombie",
                          "reason": "script missing",
                          "removable": true
                        }
                      ],
                      "summary": {"total": 1, "healthy": 0, "zombie": 1, "disabled": 0}
                    }
                    """
                )
            case ("GET", "/api/rules"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "rules": [
                        {
                          "id": "rule-1",
                          "scope": "base",
                          "order": 1,
                          "title": "Code Style",
                          "summary": "Keep functions small",
                          "body": "Prefer small pure functions.",
                          "targets": {"codex": true}
                        }
                      ],
                      "targets": [
                        {
                          "id": "codex",
                          "label": "Codex",
                          "path": "/tmp/AGENTS.md",
                          "exists": true,
                          "status": "synced",
                          "needsSync": false,
                          "note": "",
                          "activeRuleCount": 1,
                          "discoveredBlocks": []
                        }
                      ]
                    }
                    """
                )
            case ("GET", "/api/tools"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "tools": [
                        {
                          "definition": {"id": "codex", "name": "Codex CLI", "managementMode": "cli"},
                          "installState": "installed",
                          "healthState": "healthy",
                          "updateState": "up_to_date",
                          "currentVersion": "0.30.0",
                          "latestVersion": "0.30.0",
                          "assetCounts": {"skills": 5, "mcpServers": 2, "slashCommands": 1, "plugins": 1}
                        }
                      ]
                    }
                    """
                )
            case ("POST", "/api/tools/codex/actions/upgrade"):
                return Self.jsonResponse(
                    for: request,
                    json: #"{"operationId":"tool-op-7","status":"queued"}"#
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()

        let mcp = try await client.listMCPServers()
        XCTAssertEqual(mcp.summary.issues, 1)
        XCTAssertEqual(mcp.servers.first?.issues.first?.harness, "codex")

        let commands = try await client.listCommands()
        XCTAssertEqual(commands.items.first?.id, "review")
        XCTAssertEqual(commands.summary.synced, 1)

        let hooks = try await client.listHooks()
        XCTAssertEqual(hooks.items.first?.status, "zombie")
        XCTAssertEqual(hooks.summary.zombie, 1)

        let rules = try await client.getRulesSnapshot()
        XCTAssertEqual(rules.rules.first?.title, "Code Style")
        XCTAssertEqual(rules.targets.first?.activeRuleCount, 1)

        let tools = try await client.listTools()
        XCTAssertEqual(tools.tools?.first?.id, "codex")
        XCTAssertEqual(tools.tools?.first?.assetCounts?.skills, 5)

        let accepted = try await client.startToolAction(id: "codex", action: "upgrade", forceOfficialRegistry: true)
        XCTAssertEqual(accepted.operationId, "tool-op-7")

        let actionCall = try XCTUnwrap(recorder.all.last)
        XCTAssertEqual(actionCall.method, "POST")
        XCTAssertEqual(actionCall.path, "/api/tools/codex/actions/upgrade")
        XCTAssertFalse((actionCall.headers["Idempotency-Key"] ?? "").isEmpty)
        let actionBody = try JSONSerialization.jsonObject(with: try XCTUnwrap(actionCall.body)) as? [String: Any]
        XCTAssertEqual(actionBody?["forceOfficialRegistry"] as? Bool, true)
    }

    func testMutationPathsAndQueryParamsForMCPHooksCommandsRules() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("DELETE", "/api/mcp/servers/srv-1"):
                return Self.jsonResponse(for: request, json: #"{"servers":[],"summary":{"total":0,"healthy":0,"issues":0}}"#)
            case ("DELETE", "/api/commands/review"):
                return Self.jsonResponse(for: request, json: #"{"items":[],"summary":{"total":0,"synced":0,"drifted":0}}"#)
            case ("POST", "/api/hooks/clean"):
                return Self.jsonResponse(
                    for: request,
                    json: #"{"cleanedIds":["hk-1"],"backupDir":"/tmp/bak","snapshot":{"items":[],"summary":{"total":0,"healthy":0,"zombie":0,"disabled":0}}}"#
                )
            case ("DELETE", "/api/rules/rule-1"):
                return Self.jsonResponse(for: request, json: #"{"ok":true}"#)
            case ("POST", "/api/rules/sync"):
                return Self.jsonResponse(for: request, json: #"{"syncedTargets":["codex"],"backupDir":"/tmp/rules-bak"}"#)
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()
        _ = try await client.deleteMCPServer(id: "srv-1")
        _ = try await client.deleteCommand(name: "review", skipBackup: true)
        let cleaned = try await client.cleanHooks(ids: ["hk-1"], backup: true)
        try await client.deleteRule(id: "rule-1")
        let synced = try await client.syncRules(targetIds: ["codex"])

        XCTAssertEqual(cleaned.cleanedIds, ["hk-1"])
        XCTAssertEqual(synced.syncedTargets, ["codex"])

        let calls = recorder.all
        XCTAssertEqual(calls[0].method, "DELETE")
        XCTAssertNil(calls[0].query, "MCP delete must never send backup=false / skipBackup=true")
        XCTAssertEqual(calls[1].method, "DELETE")
        XCTAssertEqual(calls[1].query, "backup=false")
        XCTAssertEqual(calls[2].method, "POST")
        XCTAssertEqual(calls[3].method, "DELETE")
        XCTAssertEqual(calls[4].method, "POST")
    }

    func testDecodeClientsToolSettingsMarketplaceOperationsAndLogs() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("GET", "/api/clients"):
                return Self.jsonResponse(for: request, json: #"{"clients":[{"id":"codex","name":"Codex","installed":true}]}"#)
            case ("GET", "/api/tools/settings"):
                return Self.jsonResponse(
                    for: request,
                    json: #"{"npmRegistryMode":"mirror","customNpmRegistry":"https://registry.npmmirror.com","fallbackToOfficial":true,"effectiveNpmRegistry":"https://registry.npmmirror.com","officialNpmRegistry":"https://registry.npmjs.org"}"#
                )
            case ("GET", "/api/marketplace/skills/popular"):
                return Self.jsonResponse(for: request, json: #"{"items":[{"id":"m1","name":"Top Skill","stars":42,"installs":100}]}"#)
            case ("GET", "/api/marketplace/skills/search"):
                return Self.jsonResponse(for: request, json: #"{"items":[{"id":"m2","name":"Matched Skill"}]}"#)
            case ("GET", "/api/operations"):
                return Self.jsonResponse(for: request, json: #"{"operations":[{"id":"op-1","kind":"bind","status":"succeeded"}]}"#)
            case ("GET", "/api/logs/application"):
                return Self.jsonResponse(for: request, json: #"{"entries":[{"timestamp":"2026-12-17T12:00:00Z","level":"info","module":"http","message":"GET /api/health 200"}]}"#)
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()
        let clients = try await client.listClients()
        XCTAssertEqual(clients.clients?.first?.installed, true)

        let settings = try await client.getToolSettings()
        XCTAssertEqual(settings.npmRegistryMode, "mirror")
        XCTAssertEqual(settings.effectiveNpmRegistry, "https://registry.npmmirror.com")

        let popular = try await client.listMarketplaceSkills(query: "", limit: 10)
        XCTAssertEqual(popular.items?.first?.id, "m1")

        let search = try await client.listMarketplaceSkills(query: "swift", limit: 15)
        XCTAssertEqual(search.items?.first?.id, "m2")

        let ops = try await client.listOperations(limit: 25)
        XCTAssertEqual(ops.operations?.first?.id, "op-1")

        let logs = try await client.listApplicationLogs(limit: 50)
        XCTAssertEqual(logs.entries?.first?.module, "http")

        let calls = recorder.all
        XCTAssertEqual(calls[2].query, "limit=10&offset=0")
        XCTAssertEqual(calls[3].query, "q=swift&limit=15&offset=0")
        XCTAssertEqual(calls[4].query, "limit=25")
        XCTAssertEqual(calls[5].query, "limit=50")
    }

    func testQueryParametersSafelyEncodeSpecialAndUnicodeCharacters() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch request.url?.path {
            case "/api/marketplace/skills/search":
                return Self.jsonResponse(for: request, json: #"{"items":[{"id":"m-special","name":"C++ Helper"}]}"#)
            case "/api/skills":
                return Self.jsonResponse(for: request, json: #"{"sourceGroups":[]}"#)
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()
        let specialQuery = "c++ & swift=1 技能 #2 100%"
        let searchResult = try await client.listMarketplaceSkills(query: specialQuery, limit: 15)
        XCTAssertEqual(searchResult.items?.first?.id, "m-special")

        let specialView = "review&admin=1+中文 空格"
        _ = try await client.listSkills(view: specialView)

        let calls = recorder.all
        XCTAssertEqual(calls.count, 2)

        // Marketplace search query must encode &, =, +, spaces, #, %, and Chinese characters without splitting params.
        let marketRawQuery = try XCTUnwrap(calls[0].query)
        XCTAssertFalse(marketRawQuery.contains("+"), "Literal '+' must be percent-encoded as %2B for Go url.ParseQuery compatibility")
        XCTAssertTrue(marketRawQuery.contains("%2B%2B"))
        XCTAssertTrue(marketRawQuery.contains("%26"))
        XCTAssertTrue(marketRawQuery.contains("%3D"))
        XCTAssertTrue(marketRawQuery.contains("%20"))
        XCTAssertTrue(marketRawQuery.contains("%23"))
        XCTAssertTrue(marketRawQuery.contains("%25"))
        XCTAssertTrue(marketRawQuery.contains("%E6%8A%80%E8%83%BD"))

        let marketItems = try XCTUnwrap(calls[0].queryItems)
        XCTAssertEqual(marketItems.count, 3)
        XCTAssertEqual(marketItems[0], URLQueryItem(name: "q", value: specialQuery))
        XCTAssertEqual(marketItems[1], URLQueryItem(name: "limit", value: "15"))
        XCTAssertEqual(marketItems[2], URLQueryItem(name: "offset", value: "0"))

        // Skills view query must also use URLQueryItem encoding without parameter injection.
        let skillsRawQuery = try XCTUnwrap(calls[1].query)
        XCTAssertFalse(skillsRawQuery.contains("+"))
        XCTAssertTrue(skillsRawQuery.contains("%26"))
        XCTAssertTrue(skillsRawQuery.contains("%3D"))
        XCTAssertTrue(skillsRawQuery.contains("%2B"))
        let skillsItems = try XCTUnwrap(calls[1].queryItems)
        XCTAssertEqual(skillsItems, [URLQueryItem(name: "view", value: specialView)])
    }

    // MARK: - Error Mapping (401 / 400 / 500 / Network / Decoding)

    func testHTTP401_400_500MappedToAPIErrorHTTPStatus() async {
        MockURLProtocol.register(host: testHost) { request in
            switch request.url?.path {
            case "/api/health":
                return Self.jsonResponse(for: request, status: 401, json: #"{"error":"unauthorized"}"#)
            case "/api/overview":
                return Self.jsonResponse(for: request, status: 400, json: #"{"error":"bad request"}"#)
            default:
                return Self.jsonResponse(for: request, status: 500, json: #"{"error":"internal failure"}"#)
            }
        }

        let client = makeClient()

        do {
            _ = try await client.getHealth()
            XCTFail("Expected 401 APIError")
        } catch let error as APIError {
            XCTAssertEqual(error, .httpStatus(401, #"{"error":"unauthorized"}"#))
            XCTAssertEqual(error.errorDescription, #"HTTP 401: {"error":"unauthorized"}"#)
        } catch {
            XCTFail("Unexpected error: \(error)")
        }

        do {
            _ = try await client.getOverview()
            XCTFail("Expected 400 APIError")
        } catch let error as APIError {
            XCTAssertEqual(error, .httpStatus(400, #"{"error":"bad request"}"#))
        } catch {
            XCTFail("Unexpected error: \(error)")
        }

        do {
            _ = try await client.listHooks()
            XCTFail("Expected 500 APIError")
        } catch let error as APIError {
            XCTAssertEqual(error, .httpStatus(500, #"{"error":"internal failure"}"#))
        } catch {
            XCTFail("Unexpected error: \(error)")
        }
    }

    func testNetworkFailurePropagatesURLError() async {
        MockURLProtocol.register(host: testHost) { _ in
            throw URLError(.cannotConnectToHost)
        }

        let client = makeClient()
        do {
            _ = try await client.getHealth()
            XCTFail("Expected URLError")
        } catch let error as URLError {
            XCTAssertEqual(error.code, .cannotConnectToHost)
        } catch {
            XCTFail("Expected URLError, got \(error)")
        }
    }

    func testMalformedJSONPropagatesDecodingError() async {
        MockURLProtocol.register(host: testHost) { request in
            Self.jsonResponse(for: request, status: 200, json: #"{"ok":"not-a-bool"}"#)
        }

        let client = makeClient()
        do {
            _ = try await client.getHealth()
            XCTFail("Expected DecodingError")
        } catch is DecodingError {
            // Expected
        } catch {
            XCTFail("Expected DecodingError, got \(error)")
        }
    }

    func testDecodeRollbackOperationAndCreateRollbackPlan() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("GET", "/api/operations"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "operations": [
                        {
                          "id": "op-rb-1",
                          "planId": "plan-rb-1",
                          "skillId": "skill-alpha",
                          "kind": "rollback",
                          "status": "succeeded",
                          "rolledBack": false,
                          "backupPath": "/data/backups/op-rb-1",
                          "canRollback": true,
                          "startedAt": "2026-12-17T12:00:00Z",
                          "completedAt": "2026-12-17T12:00:02Z",
                          "events": [
                            {
                              "id": "evt-1",
                              "operationId": "op-rb-1",
                              "kind": "rollback",
                              "message": "restored backup from operation op-orig-1",
                              "succeeded": true,
                              "occurredAt": "2026-12-17T12:00:01Z",
                              "path": "/data/shared/skills/alpha"
                            }
                          ]
                        }
                      ]
                    }
                    """
                )
            case ("POST", "/api/operations/op-orig-1/plans/rollback"):
                return Self.jsonResponse(
                    for: request,
                    status: 201,
                    json: """
                    {
                      "id": "plan-rb-2",
                      "skillId": "skill-alpha",
                      "rollbackOperationId": "op-orig-1",
                      "kind": "rollback",
                      "status": "draft",
                      "sourcePath": "/data/backups/op-orig-1",
                      "targetPath": "/data/shared/skills/alpha",
                      "risks": ["Restoring backup will revert affected paths."],
                      "conflicts": [
                        {
                          "code": "external_modification",
                          "message": "Target path was modified externally",
                          "path": "/data/shared/skills/alpha"
                        }
                      ],
                      "actions": [
                        {
                          "kind": "restore_backup",
                          "description": "Restore alpha from backup",
                          "sourcePath": "/data/backups/op-orig-1/snapshots/000000",
                          "targetPath": "/data/shared/skills/alpha"
                        }
                      ],
                      "canApply": false
                    }
                    """
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()
        let ops = try await client.listOperations(limit: 20)
        let first = try XCTUnwrap(ops.operations?.first)
        XCTAssertEqual(first.kind, "rollback")
        XCTAssertEqual(first.rolledBack, false)
        XCTAssertEqual(first.canRollback, true)
        XCTAssertEqual(first.backupPath, "/data/backups/op-rb-1")
        XCTAssertEqual(first.events?.count, 1)

        let plan = try await client.createRollbackPlan(operationId: "op-orig-1")
        XCTAssertEqual(plan.id, "plan-rb-2")
        XCTAssertEqual(plan.rollbackOperationId, "op-orig-1")
        XCTAssertEqual(plan.kind, "rollback")
        XCTAssertFalse(plan.canApply)
        XCTAssertEqual(plan.conflicts?.first?.code, "external_modification")
        XCTAssertEqual(plan.actions?.first?.description, "Restore alpha from backup")

        let calls = recorder.all
        XCTAssertEqual(calls.count, 2)
        XCTAssertEqual(calls[1].method, "POST")
        XCTAssertEqual(calls[1].path, "/api/operations/op-orig-1/plans/rollback")
    }

    // MARK: - Settings & Doctor Endpoints

    func testSettingsGetAndUpdateEncodingAndDecoding() async throws {
        let recorder = RequestRecorder()
        let responseJSON = """
        {
          "general": {
            "locale": "en",
            "theme": "dark",
            "autoCheckUpdates": true,
            "openBrowserOnStart": false,
            "scanOnStartup": true,
            "onboardingDoctorCompleted": true
          },
          "harnesses": [
            {
              "id": "codex",
              "label": "Codex",
              "enabled": true,
              "customPath": "/tmp/codex-skills",
              "defaultPath": "/Users/test/.agents/skills"
            }
          ],
          "backup": {
            "autoBackup": true,
            "confirmBeforeApply": true,
            "retentionDays": 45,
            "maxBackups": 80
          },
          "storage": {
            "dataDir": "/Users/test/sk",
            "sharedSkillsDir": "/Users/test/sk/shared/skills",
            "pluginPackagesDir": "/Users/test/sk/plugins/packages",
            "pluginInstallationsDir": "/Users/test/sk/plugins/installations",
            "manifestDir": "/Users/test/sk/manifests",
            "backupDir": "/Users/test/sk/backups",
            "databaseFile": "/Users/test/sk/skill-king.db",
            "marketplaceCacheDir": "/Users/test/sk/cache/marketplace",
            "logFile": "/Users/test/sk/runtime/server.log",
            "settingsFile": "/Users/test/sk/settings.json"
          },
          "tools": {
            "npmRegistryMode": "official",
            "customNpmRegistry": "",
            "fallbackToOfficial": true,
            "effectiveNpmRegistry": "https://registry.npmjs.org/",
            "officialNpmRegistry": "https://registry.npmjs.org/"
          }
        }
        """

        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            return Self.jsonResponse(for: request, json: responseJSON)
        }

        let client = makeClient()
        let loaded = try await client.getSettings()
        XCTAssertEqual(loaded.general.locale, "en")
        XCTAssertEqual(loaded.general.theme, "dark")
        XCTAssertEqual(loaded.harnesses.first?.customPath, "/tmp/codex-skills")
        XCTAssertEqual(loaded.backup.retentionDays, 45)
        XCTAssertEqual(loaded.storage.sharedSkillsDir, "/Users/test/sk/shared/skills")

        let updated = try await client.updateSettings(
            AppSettingsUpdateBody(
                general: GeneralSettingsPatchBody(locale: "en", theme: "dark"),
                backup: BackupPolicyPatchBody(retentionDays: 45, maxBackups: 80)
            )
        )
        XCTAssertEqual(updated.backup.maxBackups, 80)

        let captured = recorder.all
        XCTAssertEqual(captured.count, 2)
        XCTAssertEqual(captured[0].method, "GET")
        XCTAssertEqual(captured[0].path, "/api/settings")
        XCTAssertEqual(captured[1].method, "PUT")
        XCTAssertEqual(captured[1].path, "/api/settings")
        let putBody = try XCTUnwrap(captured[1].body)
        let putString = String(decoding: putBody, as: UTF8.self)
        XCTAssertTrue(putString.contains("\"retentionDays\":45"))
    }

    func testDoctorGetAndRunDecoding() async throws {
        let recorder = RequestRecorder()
        let doctorJSON = """
        {
          "checkedAt": "2026-12-17T12:00:00Z",
          "version": "0.2.0",
          "platform": { "os": "darwin", "arch": "arm64" },
          "service": { "name": "skill-king", "status": "running", "version": "0.2.0", "apiRevision": 3, "pid": 42 },
          "summary": { "overallStatus": "error", "total": 2, "healthy": 1, "warnings": 0, "errors": 1, "notInstalled": 0, "disabled": 0 },
          "harnesses": [
            {
              "id": "claude_code",
              "label": "Claude Code",
              "enabled": true,
              "installed": true,
              "status": "error",
              "assetPath": "/Users/test/.claude/skills",
              "configPath": "/Users/test/.claude",
              "usingCustomPath": false,
              "exists": true,
              "readable": true,
              "writable": false,
              "message": "Asset directory is read-only",
              "remediation": "chmod u+rwX \\"/Users/test/.claude/skills\\""
            }
          ],
          "storage": [
            {
              "id": "canonical_store",
              "label": "Canonical Store",
              "kind": "directory",
              "path": "/Users/test/sk/shared/skills",
              "status": "healthy",
              "exists": true,
              "readable": true,
              "writable": true,
              "message": "Canonical Store is initialized and writable"
            }
          ],
          "sanitizedReport": "Skill King Doctor Report"
        }
        """

        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            return Self.jsonResponse(for: request, json: doctorJSON)
        }

        let client = makeClient()
        let report = try await client.getDoctor()
        XCTAssertEqual(report.summary.overallStatus, "error")
        XCTAssertEqual(report.summary.errors, 1)
        XCTAssertEqual(report.harnesses.first?.writable, false)
        XCTAssertTrue(report.harnesses.first?.remediation?.contains("chmod") ?? false)

        let fresh = try await client.runDoctor()
        XCTAssertEqual(fresh.platform.os, "darwin")
        XCTAssertEqual(fresh.storage.first?.id, "canonical_store")

        let captured = recorder.all
        XCTAssertEqual(captured.count, 2)
        XCTAssertEqual(captured[0].method, "GET")
        XCTAssertEqual(captured[0].path, "/api/doctor")
        XCTAssertEqual(captured[1].method, "POST")
        XCTAssertEqual(captured[1].path, "/api/doctor/run")
    }

    // MARK: - Stage 1 MCP 6-Harness Unified Management & Plan/Apply

    func testDecodeStage1MCPListScanDetailAndAllPlanEndpoints() async throws {
        let recorder = RequestRecorder()
        let mcpListJSON = """
        {
          "servers": [
            {
              "id": "rea",
              "name": "rea",
              "transport": "stdio",
              "command": "npx",
              "args": ["-y", "reverse-engineer-anything-mcp"],
              "sourceType": "npx_cache",
              "sourceLabel": "npx 工具",
              "sourceDetail": "Installed via npx",
              "managementState": "observed",
              "ownershipClass": "portable",
              "originHarness": "antigravity",
              "configPaths": {
                "antigravity": "/sandbox/.gemini/config/mcp_config.json"
              },
              "bindings": {
                "codex": false,
                "antigravity": true,
                "claude": false,
                "cursor": false,
                "opencode": false,
                "gemini": false
              },
              "harnessStates": {
                "codex": "disabled",
                "antigravity": "unmanaged",
                "claude": "disabled",
                "cursor": "disabled",
                "opencode": "disabled",
                "gemini": "disabled"
              },
              "variants": {
                "antigravity": {
                  "harness": "antigravity",
                  "configPath": "/sandbox/.gemini/config/mcp_config.json",
                  "transport": "stdio",
                  "command": "npx",
                  "args": ["-y", "reverse-engineer-anything-mcp"],
                  "bindingState": "unmanaged",
                  "fingerprint": "sha256:aaa111"
                }
              },
              "health": "healthy",
              "healthNote": "ok",
              "issues": []
            },
            {
              "id": "Dimo-superagent-mcp",
              "name": "Dimo-superagent-mcp",
              "transport": "stdio",
              "command": "/Applications/Dimo.app/Contents/MacOS/dimo-mcp",
              "args": ["--parent-pid", "12345", "--server-token", "••••••••"],
              "sourceType": "external_app",
              "sourceLabel": "Dimo.app",
              "managementState": "external_readonly",
              "ownershipClass": "external_ephemeral",
              "readonlyReason": "包含动态父进程参数（--parent-pid），禁止跨端同步",
              "redactionSummary": {"envCount": 1, "argCount": 1, "headerCount": 0, "urlRedacted": false},
              "maskedEnv": {"DIMO_SECRET": "••••••••"},
              "bindings": {
                "codex": false,
                "antigravity": true,
                "claude": false,
                "cursor": false,
                "opencode": false,
                "gemini": false
              },
              "harnessStates": {
                "codex": "disabled",
                "antigravity": "readonly_external",
                "claude": "disabled",
                "cursor": "disabled",
                "opencode": "disabled",
                "gemini": "disabled"
              },
              "health": "healthy",
              "healthNote": "external readonly",
              "issues": []
            }
          ],
          "summary": {
            "total": 2,
            "healthy": 2,
            "issues": 0,
            "managed": 0,
            "observed": 1,
            "drifted": 0,
            "readonly": 1
          }
        }
        """

        let planJSON: @Sendable (String, String, Bool) -> String = { id, kind, canApply in
            """
            {
              "id": "\(id)",
              "mcpServerId": "rea",
              "kind": "\(kind)",
              "status": "draft",
              "sourcePath": "/sandbox/sk/shared/mcp/mcp_registry.json",
              "targetPath": "/sandbox/.gemini/settings.json",
              "expectedContentHash": "sha256:abc",
              "risks": ["Backup will be created automatically before writing."],
              "conflicts": \(canApply ? "[]" : #"[{"code":"opencode_jsonc_migration_required","message":"OpenCode uses commented opencode.jsonc","path":"/sandbox/.config/opencode/opencode.jsonc"}]"#),
              "actions": [{"kind": "project_mcp_config", "description": "Project rea to gemini", "targetPath": "/sandbox/.gemini/settings.json"}],
              "mcp": {
                "serverId": "rea",
                "affectedHarnesses": \(kind == "mcp_adopt" ? "null" : #"["gemini"]"#),
                "fileDiffs": [
                  {
                    "harness": "gemini",
                    "path": "/sandbox/.gemini/settings.json",
                    "kind": "modified",
                    "unifiedDiff": "--- a/settings.json\\n+++ b/settings.json\\n@@ -1,2 +1,4 @@\\n+  \\"rea\\": { \\"command\\": \\"npx\\" }"
                  }
                ]
              },
              "canApply": \(canApply ? "true" : "false"),
              "createdAt": "2026-12-19T10:00:00Z",
              "expiresAt": "2099-12-19T10:15:00Z"
            }
            """
        }

        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("POST", "/api/mcp/servers/scan"):
                return Self.jsonResponse(for: request, json: mcpListJSON)
            case ("GET", "/api/mcp/servers/rea"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "id": "rea",
                      "name": "rea",
                      "transport": "stdio",
                      "command": "npx",
                      "args": ["-y", "reverse-engineer-anything-mcp"],
                      "managementState": "drifted",
                      "ownershipClass": "portable",
                      "driftedHarnesses": ["codex"],
                      "bindings": {"codex": true, "gemini": true},
                      "harnessStates": {"codex": "drifted", "gemini": "synced"},
                      "health": "drift",
                      "healthNote": "codex differs",
                      "issues": []
                    }
                    """
                )
            case ("POST", "/api/mcp/servers/rea/plans/adopt"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-adopt", "mcp_adopt", true))
            case ("POST", "/api/mcp/servers/rea/plans/bind"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-bind", "mcp_bind", true))
            case ("POST", "/api/mcp/servers/rea/plans/unbind"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-unbind", "mcp_unbind", true))
            case ("POST", "/api/mcp/servers/rea/plans/sync"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-sync", "mcp_sync", true))
            case ("POST", "/api/mcp/servers/rea/plans/fix"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-fix", "mcp_fix", true))
            case ("POST", "/api/mcp/servers/rea/plans/delete"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-delete", "mcp_delete", true))
            case ("POST", "/api/mcp/plans/upsert"):
                return Self.jsonResponse(for: request, status: 201, json: planJSON("p-upsert", "mcp_upsert", false))
            case ("POST", "/api/plans/p-bind/apply"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "operationId": "op-mcp-1",
                      "planId": "p-bind",
                      "applied": true,
                      "rolledBack": false,
                      "completedAt": "2026-12-19T10:01:00Z",
                      "mcpSnapshot": \(mcpListJSON)
                    }
                    """
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()

        let scanned = try await client.scanMCPServers()
        XCTAssertEqual(scanned.summary.total, 2)
        XCTAssertEqual(scanned.summary.observed, 1)
        XCTAssertEqual(scanned.summary.readonly, 1)
        XCTAssertEqual(scanned.servers.count, 2)
        XCTAssertEqual(scanned.servers[0].bindings["gemini"], false)
        XCTAssertEqual(scanned.servers[0].bindingState(for: "antigravity"), "unmanaged")
        XCTAssertTrue(scanned.servers[1].isExternalReadonly)
        XCTAssertEqual(scanned.servers[1].redactionSummary?.argCount, 1)
        XCTAssertEqual(scanned.servers[1].displayCommandLine, "/Applications/Dimo.app/Contents/MacOS/dimo-mcp --parent-pid 12345 --server-token ••••••••")

        let detail = try await client.getMCPServer(id: "rea")
        XCTAssertEqual(detail.effectiveManagementState, "drifted")
        XCTAssertTrue(detail.isDrifted)
        XCTAssertEqual(detail.effectiveDriftedHarnesses, ["codex"])

        let adoptPlan = try await client.createMCPAdoptPlan(
            id: "rea",
            body: MCPAdoptPlanRequestBody(sourceHarness: "antigravity", alignOtherHarnesses: true, bindTargets: ["gemini"])
        )
        XCTAssertEqual(adoptPlan.kind, "mcp_adopt")
        XCTAssertTrue(adoptPlan.isMCPPlan)
        XCTAssertEqual(adoptPlan.mcp?.affectedHarnesses, []) // null decoded safely as []
        XCTAssertEqual(adoptPlan.mcp?.fileDiffs.first?.harness, "gemini")

        let bindPlan = try await client.createMCPBindPlan(id: "rea", harnesses: ["gemini"])
        XCTAssertEqual(bindPlan.id, "p-bind")
        XCTAssertTrue(bindPlan.canApply)
        XCTAssertFalse(bindPlan.isExpired())

        let unbindPlan = try await client.createMCPUnbindPlan(id: "rea", harnesses: ["codex"])
        XCTAssertEqual(unbindPlan.kind, "mcp_unbind")

        let syncPlan = try await client.createMCPSyncPlan(
            id: "rea",
            body: MCPSyncPlanRequestBody(direction: "push_canonical", targetHarnesses: ["codex"])
        )
        XCTAssertEqual(syncPlan.kind, "mcp_sync")

        let fixPlan = try await client.createMCPFixPlan(id: "rea", harness: "codex")
        XCTAssertEqual(fixPlan.kind, "mcp_fix")

        let deletePlan = try await client.createMCPDeletePlan(id: "rea", body: MCPDeletePlanRequestBody(scope: "all"))
        XCTAssertEqual(deletePlan.kind, "mcp_delete")

        let upsertPlan = try await client.createMCPUpsertPlan(
            UpsertMCPRequestBody(
                name: "rea",
                transport: "stdio",
                command: "npx",
                args: ["-y", "rea"],
                url: "",
                env: [:],
                targets: ["opencode": true, "gemini": true]
            )
        )
        XCTAssertFalse(upsertPlan.canApply)
        XCTAssertEqual(upsertPlan.conflicts?.first?.code, "opencode_jsonc_migration_required")

        let applyResp = try await client.applyPlan(planId: "p-bind")
        XCTAssertEqual(applyResp.operationId, "op-mcp-1")
        XCTAssertEqual(applyResp.applied, true)
        XCTAssertEqual(applyResp.rolledBack, false)
        XCTAssertEqual(applyResp.mcpSnapshot?.servers.count, 2)

        let calls = recorder.all
        XCTAssertEqual(calls.last?.method, "POST")
        XCTAssertEqual(calls.last?.path, "/api/plans/p-bind/apply")
        XCTAssertNil(calls.last?.body, "MCP apply must never send skipBackup=true payload")
    }

    func testAPIErrorParsesStructuredMCPErrorCodeAndMessage() async {
        MockURLProtocol.register(host: testHost) { request in
            Self.jsonResponse(
                for: request,
                status: 409,
                json: #"{"error":{"code":"mcp_external_readonly","message":"MCP server is readonly","detail":"--parent-pid detected"}}"#
            )
        }

        let client = makeClient()
        do {
            _ = try await client.createMCPBindPlan(id: "Dimo-superagent-mcp", harnesses: ["gemini"])
            XCTFail("Expected 409 APIError")
        } catch let err as APIError {
            XCTAssertEqual(err.statusCode, 409)
            XCTAssertEqual(err.apiErrorCode, "mcp_external_readonly")
            XCTAssertTrue(err.readableMessage.contains("MCP server is readonly"))
            XCTAssertTrue(err.readableMessage.contains("--parent-pid detected"))
        } catch {
            XCTFail("Unexpected error: \(error)")
        }
    }

    // MARK: - Stage 3-B Phase 2 MCP Protocol Probe & 0600 Secret Vault

    func testDecodeMCPProbeSuccessFailureAndNullToolsArray() async throws {
        let recorder = RequestRecorder()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("POST", "/api/mcp/servers/github/probe"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "serverId": "github",
                      "harness": "codex",
                      "ok": true,
                      "reachable": true,
                      "status": "ok",
                      "latencyMs": 120,
                      "protocolVersion": "2025-03-26",
                      "serverName": "github-mcp-server",
                      "serverVersion": "1.4.2",
                      "toolCount": 229,
                      "tools": [
                        {"name": "create_issue", "description": "Create a GitHub issue"},
                        {"name": "list_pull_requests", "description": "List repository PRs"}
                      ],
                      "toolsTruncated": true,
                      "probedAt": "2026-12-19T11:00:00Z"
                    }
                    """
                )
            case ("POST", "/api/mcp/servers/slow-mcp/probe"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "serverId": "slow-mcp",
                      "ok": false,
                      "reachable": false,
                      "status": "timeout",
                      "latencyMs": 5000,
                      "toolCount": 0,
                      "tools": null,
                      "errorMessage": "probe timed out after 5s",
                      "stderrSnippet": "token=•••••••• connection refused",
                      "probedAt": "2026-12-19T11:01:00Z"
                    }
                    """
                )
            case ("GET", "/api/mcp/servers/github"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "id": "github",
                      "name": "github",
                      "transport": "stdio",
                      "command": "npx",
                      "args": ["-y", "@modelcontextprotocol/server-github"],
                      "managementState": "managed",
                      "ownershipClass": "portable",
                      "secretRefs": ["GITHUB_TOKEN"],
                      "bindings": {"codex": true, "gemini": true},
                      "harnessStates": {"codex": "synced", "gemini": "synced"},
                      "health": "healthy",
                      "healthNote": "ok",
                      "issues": [],
                      "lastProbe": {
                        "serverId": "github",
                        "ok": true,
                        "reachable": true,
                        "status": "ok",
                        "latencyMs": 120,
                        "toolCount": 229,
                        "tools": null,
                        "probedAt": "2026-12-19T11:00:00Z"
                      }
                    }
                    """
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()

        let okProbe = try await client.probeMCPServer(id: "github", harness: "codex", timeoutMs: 8000)
        XCTAssertTrue(okProbe.ok)
        XCTAssertTrue(okProbe.reachable)
        XCTAssertTrue(okProbe.isHealthy)
        XCTAssertEqual(okProbe.status, "ok")
        XCTAssertEqual(okProbe.latencyMs, 120)
        XCTAssertEqual(okProbe.protocolVersion, "2025-03-26")
        XCTAssertEqual(okProbe.serverName, "github-mcp-server")
        XCTAssertEqual(okProbe.serverVersion, "1.4.2")
        XCTAssertEqual(okProbe.toolCount, 229)
        XCTAssertTrue(okProbe.toolsTruncated)
        XCTAssertEqual(okProbe.tools.count, 2)
        XCTAssertEqual(okProbe.tools[0].name, "create_issue")
        XCTAssertEqual(okProbe.tools[0].description, "Create a GitHub issue")

        let failProbe = try await client.probeMCPServer(id: "slow-mcp")
        XCTAssertFalse(failProbe.ok)
        XCTAssertFalse(failProbe.isHealthy)
        XCTAssertEqual(failProbe.status, "timeout")
        XCTAssertEqual(failProbe.tools, [], "Go null tools slice must decode safely as empty array")
        XCTAssertEqual(failProbe.errorMessage, "probe timed out after 5s")
        XCTAssertEqual(failProbe.stderrSnippet, "token=•••••••• connection refused")

        let detail = try await client.getMCPServer(id: "github")
        XCTAssertEqual(detail.secretRefs, ["GITHUB_TOKEN"])
        XCTAssertEqual(detail.lastProbe?.toolCount, 229)
        XCTAssertEqual(detail.lastProbe?.tools, [])

        let calls = recorder.all
        XCTAssertEqual(calls[0].method, "POST")
        XCTAssertEqual(calls[0].path, "/api/mcp/servers/github/probe")
        let probeBody = try JSONSerialization.jsonObject(with: try XCTUnwrap(calls[0].body)) as? [String: Any]
        XCTAssertEqual(probeBody?["harness"] as? String, "codex")
        XCTAssertEqual(probeBody?["timeoutMs"] as? Int, 8000)
    }

    func testMCPSecretsListPutDeleteNullSlicesAnd409SecretInUse() async throws {
        final class CounterBox: @unchecked Sendable {
            private let lock = NSLock()
            private var value = 0
            func next() -> Int {
                lock.lock()
                defer { lock.unlock() }
                value += 1
                return value
            }
        }
        let recorder = RequestRecorder()
        let listCounter = CounterBox()
        MockURLProtocol.register(host: testHost) { request in
            recorder.record(request)
            switch (request.httpMethod, request.url?.path) {
            case ("GET", "/api/mcp/secrets"):
                let callIndex = listCounter.next()
                if callIndex == 1 {
                    return Self.jsonResponse(
                        for: request,
                        json: """
                        {
                          "vaultPath": "/sandbox/sk/secrets/mcp_secrets.json",
                          "permissionsOk": true,
                          "secrets": [
                            {
                              "name": "GITHUB_TOKEN",
                              "description": "GitHub PAT",
                              "referencedBy": ["github"],
                              "updatedAt": "2026-12-19T11:05:00Z"
                            },
                            {
                              "name": "UNUSED_KEY",
                              "referencedBy": null,
                              "updatedAt": "2026-12-19T11:06:00Z"
                            }
                          ]
                        }
                        """
                    )
                }
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "vaultPath": "/sandbox/sk/secrets/mcp_secrets.json",
                      "permissionsOk": true,
                      "secrets": null
                    }
                    """
                )
            case ("PUT", "/api/mcp/secrets/GITHUB_TOKEN"):
                return Self.jsonResponse(
                    for: request,
                    json: """
                    {
                      "name": "GITHUB_TOKEN",
                      "description": "Rotated PAT",
                      "referencedBy": ["github"],
                      "updatedAt": "2026-12-19T11:10:00Z"
                    }
                    """
                )
            case ("DELETE", "/api/mcp/secrets/UNUSED_KEY"):
                return Self.jsonResponse(for: request, json: #"{"deleted":true,"name":"UNUSED_KEY"}"#)
            case ("DELETE", "/api/mcp/secrets/GITHUB_TOKEN"):
                return Self.jsonResponse(
                    for: request,
                    status: 409,
                    json: #"{"error":{"code":"secret_in_use","message":"Secret is still referenced by managed MCP servers and cannot be deleted","detail":"referenced by: github"}}"#
                )
            default:
                return Self.jsonResponse(for: request, status: 404, json: "{}")
            }
        }

        let client = makeClient()

        let list1 = try await client.listMCPSecrets()
        XCTAssertEqual(list1.vaultPath, "/sandbox/sk/secrets/mcp_secrets.json")
        XCTAssertTrue(list1.permissionsOk)
        XCTAssertEqual(list1.secrets.count, 2)
        XCTAssertEqual(list1.secrets[0].name, "GITHUB_TOKEN")
        XCTAssertEqual(list1.secrets[0].referencedBy, ["github"])
        XCTAssertEqual(list1.secrets[1].referencedBy, [], "Go null referencedBy slice must decode safely as []")

        // Second GET returns secrets: null
        let list2 = try await client.listMCPSecrets()
        XCTAssertEqual(list2.secrets, [], "Go null secrets slice must decode safely as []")

        let saved = try await client.upsertMCPSecret(name: "GITHUB_TOKEN", value: "ghp_super_secret", description: "Rotated PAT")
        XCTAssertEqual(saved.name, "GITHUB_TOKEN")
        XCTAssertEqual(saved.description, "Rotated PAT")
        XCTAssertEqual(saved.referencedBy, ["github"])

        let deleted = try await client.deleteMCPSecret(name: "UNUSED_KEY")
        XCTAssertTrue(deleted.deleted)
        XCTAssertEqual(deleted.name, "UNUSED_KEY")

        do {
            _ = try await client.deleteMCPSecret(name: "GITHUB_TOKEN")
            XCTFail("Expected 409 secret_in_use APIError")
        } catch let err as APIError {
            XCTAssertEqual(err.statusCode, 409)
            XCTAssertEqual(err.apiErrorCode, "secret_in_use")
            XCTAssertTrue(err.readableMessage.contains("referenced by: github"))
        }

        let putCall = try XCTUnwrap(recorder.all.first(where: { $0.method == "PUT" }))
        XCTAssertEqual(putCall.path, "/api/mcp/secrets/GITHUB_TOKEN")
        let putBody = try JSONSerialization.jsonObject(with: try XCTUnwrap(putCall.body)) as? [String: Any]
        XCTAssertEqual(putBody?["value"] as? String, "ghp_super_secret")
        XCTAssertEqual(putBody?["description"] as? String, "Rotated PAT")
    }

    func testMCPAdoptedFieldDecodingAndAPIErrorLocalizedMessages() throws {
        let unadoptedJSON = """
        {
          "id": "rea",
          "name": "rea",
          "transport": "stdio",
          "command": "npx",
          "args": ["-y", "rea"],
          "adopted": false,
          "managementState": "drifted",
          "ownershipClass": "portable",
          "bindings": {"codex": true, "antigravity": true},
          "harnessStates": {"codex": "unmanaged", "antigravity": "unmanaged"},
          "health": "drift",
          "healthNote": "conflict",
          "issues": []
        }
        """
        let unadopted = try JSONDecoder().decode(MCPServerItemDTO.self, from: Data(unadoptedJSON.utf8))
        XCTAssertEqual(unadopted.adopted, false)
        XCTAssertFalse(unadopted.isAdopted)
        XCTAssertFalse(unadopted.isManaged)
        XCTAssertTrue(unadopted.isUnadoptedDrifted)
        XCTAssertFalse(unadopted.isManagedDrifted)

        let adoptedJSON = unadoptedJSON
            .replacingOccurrences(of: #""adopted": false"#, with: #""adopted": true"#)
            .replacingOccurrences(of: #""codex": "unmanaged""#, with: #""codex": "synced""#)
            .replacingOccurrences(of: #""antigravity": "unmanaged""#, with: #""antigravity": "drifted""#)
        let adopted = try JSONDecoder().decode(MCPServerItemDTO.self, from: Data(adoptedJSON.utf8))
        XCTAssertEqual(adopted.adopted, true)
        XCTAssertTrue(adopted.isAdopted)
        XCTAssertTrue(adopted.isManaged)
        XCTAssertFalse(adopted.isUnadoptedDrifted)
        XCTAssertTrue(adopted.isManagedDrifted)

        let codes = [
            "mcp_not_adopted",
            "mcp_external_readonly",
            "backup_required",
            "secret_in_use",
            "missing_secret",
            "opencode_jsonc_migration_required",
            "plan_expired",
            "plan_conflict",
        ]
        for code in codes {
            let err = APIError.httpStatus(
                409,
                #"{"error":{"code":"\#(code)","message":"MCP server must be adopted into canonical registry before binding"}}"#
            )
            let zh = err.localizedMessage(locale: .zh)
            let en = err.localizedMessage(locale: .en)
            XCTAssertTrue(L10n.containsCJK(zh), "Expected Chinese localized text for \(code), got: \(zh)")
            XCTAssertFalse(zh.contains("MCP server must be adopted"), "Raw backend English leaked for \(code): \(zh)")
            XCTAssertFalse(L10n.containsCJK(en), "Expected English localized text for \(code), got: \(en)")
        }
    }
}
