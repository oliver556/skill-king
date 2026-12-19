import Foundation
import os
import XCTest
@testable import SkillKingCore

private actor MockSidecarSupervisor: SidecarSupervising {
    var startResult: Result<(handshake: SidecarHandshake, token: String), Error>
    var restartResult: Result<(handshake: SidecarHandshake, token: String), Error>
    private(set) var startCalls = 0
    private(set) var restartCalls = 0
    private(set) var stopCalls = 0

    init(
        startResult: Result<(handshake: SidecarHandshake, token: String), Error> = .success((
            SidecarHandshake(host: "127.0.0.1", port: 45100, pid: 1001, version: "1.0.0"),
            "token-start"
        )),
        restartResult: Result<(handshake: SidecarHandshake, token: String), Error> = .success((
            SidecarHandshake(host: "127.0.0.1", port: 45200, pid: 1002, version: "1.0.1"),
            "token-restart"
        ))
    ) {
        self.startResult = startResult
        self.restartResult = restartResult
    }

    func start() async throws -> (handshake: SidecarHandshake, token: String) {
        startCalls += 1
        return try startResult.get()
    }

    func restart() async throws -> (handshake: SidecarHandshake, token: String) {
        restartCalls += 1
        return try restartResult.get()
    }

    func stop() async {
        stopCalls += 1
    }
}

private final class MockAPIClient: SkillKingAPIClientProtocol, @unchecked Sendable {
    private let lock = NSLock()

    var healthResult: Result<HealthResponse, Error> = .success(
        HealthResponse(ok: true, version: "1.0.0", service: "skill-king", apiRevision: 3)
    )
    var overviewResult: Result<OverviewResponse, Error> = .success(
        OverviewResponse(
            summary: OverviewSummary(
                skills: OverviewCount(total: 2, inUse: 1, needsReview: 1),
                slashCommands: OverviewCount(total: 1, inUse: 1, needsReview: 0),
                mcpServers: OverviewCount(total: 1, inUse: 1, needsReview: 0),
                harnessRoots: 2
            ),
            queues: [],
            harnesses: [
                OverviewHarness(id: "codex", label: "Codex", enabled: true, detected: true),
                OverviewHarness(id: "cursor", label: "Cursor", enabled: false, detected: true),
            ]
        )
    )
    var clientsResult: Result<ClientListResponse, Error> = .success(
        ClientListResponse(clients: [
            ClientProductDTO(id: "codex", name: "Codex", installed: true),
            ClientProductDTO(id: "cursor", name: "Cursor", installed: false),
        ])
    )
    var skillsByView: [String: Result<SkillListResponse, Error>] = [:]
    var skillDetailByID: [String: Result<SkillItemDTO, Error>] = [:]
    var pluginsResult: Result<PluginSnapshotResponse, Error> = .success(PluginSnapshotResponse(sourceGroups: nil, plugins: []))
    var pluginOperationsResult: Result<PluginOperationListResponse, Error> = .success(PluginOperationListResponse(operations: []))
    var toolsResult: Result<ToolListResponse, Error> = .success(ToolListResponse(tools: []))
    var scanToolsResult: Result<ToolListResponse, Error> = .success(ToolListResponse(tools: []))
    var toolSettingsResult: Result<ToolSettingsDTO, Error> = .success(
        ToolSettingsDTO(
            npmRegistryMode: "official",
            customNpmRegistry: nil,
            fallbackToOfficial: true,
            effectiveNpmRegistry: "https://registry.npmjs.org",
            systemNpmRegistry: nil,
            officialNpmRegistry: "https://registry.npmjs.org"
        )
    )
    var operationsResult: Result<OperationListResponse, Error> = .success(OperationListResponse(operations: []))
    var toolOperationsResult: Result<ToolOperationListResponse, Error> = .success(ToolOperationListResponse(operations: []))
    var logsResult: Result<ApplicationLogListResponse, Error> = .success(ApplicationLogListResponse(entries: []))
    var rulesResult: Result<RulesSnapshotDTO, Error> = .success(RulesSnapshotDTO(rules: [], targets: []))
    var mcpResult: Result<MCPListResponseDTO, Error> = .success(
        MCPListResponseDTO(servers: [], summary: MCPSummaryDTO())
    )
    var mcpScanResult: Result<MCPListResponseDTO, Error>?
    var mcpDetailByID: [String: Result<MCPServerItemDTO, Error>] = [:]
    var mcpAdoptPlanHandler: ((String, MCPAdoptPlanRequestBody) throws -> SkillPlanDTO)?
    var mcpBindPlanHandler: ((String, [String]) throws -> SkillPlanDTO)?
    var mcpUnbindPlanHandler: ((String, [String]) throws -> SkillPlanDTO)?
    var mcpSyncPlanHandler: ((String, MCPSyncPlanRequestBody) throws -> SkillPlanDTO)?
    var mcpFixPlanHandler: ((String, String?) throws -> SkillPlanDTO)?
    var mcpDeletePlanHandler: ((String, MCPDeletePlanRequestBody) throws -> SkillPlanDTO)?
    var mcpUpsertPlanHandler: ((UpsertMCPRequestBody) throws -> SkillPlanDTO)?
    var mcpProbeHandler: ((String, String?, Int?) throws -> MCPProbeResultDTO)?
    var mcpSecretsResult: Result<MCPSecretsResponseDTO, Error> = .success(
        MCPSecretsResponseDTO(vaultPath: "/sandbox/sk/secrets/mcp_secrets.json", permissionsOk: true, secrets: [])
    )
    var mcpUpsertSecretHandler: ((String, String, String?) throws -> MCPSecretMetadataDTO)?
    var mcpDeleteSecretHandler: ((String) throws -> DeleteMCPSecretResponseDTO)?
    var hooksResult: Result<HooksListResponseDTO, Error> = .success(
        HooksListResponseDTO(items: [], summary: HooksSummaryDTO(total: 0, healthy: 0, zombie: 0, disabled: 0))
    )
    var commandsResult: Result<CommandsListResponseDTO, Error> = .success(
        CommandsListResponseDTO(items: [], summary: CommandsSummaryDTO(total: 0, synced: 0, drifted: 0))
    )
    var appSettingsResult: Result<AppSettingsResponseDTO, Error> = .success(
        AppSettingsResponseDTO(
            general: GeneralSettingsDTO(
                locale: "zh-CN",
                theme: "system",
                autoCheckUpdates: true,
                openBrowserOnStart: true,
                scanOnStartup: true,
                onboardingDoctorCompleted: false
            ),
            harnesses: [
                HarnessSettingDTO(id: "codex", label: "Codex", enabled: true, customPath: nil, defaultPath: "/tmp/.agents/skills")
            ],
            backup: BackupPolicyDTO(autoBackup: true, confirmBeforeApply: true, retentionDays: 30, maxBackups: 50),
            storage: StoragePathsDTO(
                dataDir: "/tmp/sk",
                sharedSkillsDir: "/tmp/sk/shared/skills",
                pluginPackagesDir: "/tmp/sk/plugins/packages",
                pluginInstallationsDir: "/tmp/sk/plugins/installations",
                manifestDir: "/tmp/sk/manifests",
                backupDir: "/tmp/sk/backups",
                databaseFile: "/tmp/sk/skill-king.db",
                marketplaceCacheDir: "/tmp/sk/cache/marketplace",
                logFile: "/tmp/sk/runtime/server.log",
                settingsFile: "/tmp/sk/settings.json"
            ),
            tools: nil,
            updatedAt: nil
        )
    )
    var updateAppSettingsResult: Result<AppSettingsResponseDTO, Error>?
    var doctorResult: Result<DoctorReportDTO, Error> = .success(
        DoctorReportDTO(
            checkedAt: "2026-12-17T12:00:00Z",
            version: "1.0.0",
            platform: DoctorPlatformInfoDTO(os: "darwin", arch: "arm64"),
            service: DoctorServiceInfoDTO(name: "skill-king", status: "running", version: "1.0.0", apiRevision: 3, pid: 100),
            summary: DoctorSummaryDTO(overallStatus: "healthy", total: 2, healthy: 2, warnings: 0, errors: 0, notInstalled: 0, disabled: 0),
            harnesses: [],
            storage: [],
            sanitizedReport: "Skill King Doctor Report"
        )
    )
    var marketplaceByQuery: [String: Result<MarketplaceSkillPageResponse, Error>] = [:]
    var adoptPlanHandler: ((String, String) throws -> SkillPlanDTO)?
    var deletePlanHandler: ((String, String) throws -> SkillPlanDTO)?
    var applyPlanHandler: ((String, Bool) throws -> PlanApplyResponse)?
    var getSkillHandler: (@Sendable (String) async throws -> SkillItemDTO)?

    private var _recordedCalls: [String] = []
    var recordedCalls: [String] {
        lock.lock()
        defer { lock.unlock() }
        return _recordedCalls
    }

    private func record(_ call: String) {
        lock.lock()
        _recordedCalls.append(call)
        lock.unlock()
    }

    func getHealth() async throws -> HealthResponse {
        record("getHealth")
        return try healthResult.get()
    }

    func getOverview() async throws -> OverviewResponse {
        record("getOverview")
        return try overviewResult.get()
    }

    func listClients() async throws -> ClientListResponse {
        record("listClients")
        return try clientsResult.get()
    }

    func scanClients() async throws -> ClientListResponse {
        record("scanClients")
        return try clientsResult.get()
    }

    func listSkills(view: String) async throws -> SkillListResponse {
        record("listSkills:\(view)")
        if let result = skillsByView[view] {
            return try result.get()
        }
        return SkillListResponse(sourceGroups: [])
    }

    func getSkill(id: String) async throws -> SkillItemDTO {
        record("getSkill:\(id)")
        if let handler = getSkillHandler {
            return try await handler(id)
        }
        if let result = skillDetailByID[id] {
            return try result.get()
        }
        throw APIError.httpStatus(404, "not found")
    }

    func updateSkillSource(skillId: String, mode: String, repositoryUrl: String?, sourcePath: String?, customGroup: String?) async throws -> SkillItemDTO {
        record("updateSkillSource:\(skillId):\(mode)")
        throw APIError.httpStatus(501, "unused")
    }

    func scanSkills() async throws -> SkillListResponse {
        record("scanSkills")
        return try await listSkills(view: "managed")
    }

    func createAdoptPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createAdoptPlan:\(skillId)")
        if let handler = adoptPlanHandler {
            return try handler(skillId, expectedHash)
        }
        return SkillPlanDTO(
            id: "plan-adopt-\(skillId)",
            skillId: skillId,
            pluginId: nil,
            kind: "adopt",
            status: "ready",
            sourcePath: nil,
            targetPath: nil,
            targetRevision: nil,
            updateStrategy: nil,
            fileChanges: nil,
            risks: nil,
            conflicts: nil,
            actions: nil,
            canApply: true
        )
    }

    func createCopyPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createCopyPlan:\(skillId)")
        throw APIError.httpStatus(501, "unused")
    }

    func createDeletePlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createDeletePlan:\(skillId)")
        if let handler = deletePlanHandler {
            return try handler(skillId, expectedHash)
        }
        return SkillPlanDTO(
            id: "plan-delete-\(skillId)",
            skillId: skillId,
            pluginId: nil,
            kind: "delete",
            status: "ready",
            sourcePath: nil,
            targetPath: nil,
            targetRevision: nil,
            updateStrategy: nil,
            fileChanges: nil,
            risks: nil,
            conflicts: nil,
            actions: nil,
            canApply: true
        )
    }

    func createBindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createBindPlan:\(skillId):\(harness)")
        return SkillPlanDTO(
            id: "plan-bind-\(skillId)-\(harness)",
            skillId: skillId,
            pluginId: nil,
            kind: "bind",
            status: "ready",
            sourcePath: nil,
            targetPath: nil,
            targetRevision: nil,
            updateStrategy: nil,
            fileChanges: nil,
            risks: nil,
            conflicts: nil,
            actions: nil,
            canApply: true
        )
    }

    func createUnbindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createUnbindPlan:\(skillId):\(harness)")
        throw APIError.httpStatus(501, "unused")
    }

    func createEditPlan(skillId: String, expectedHash: String, raw: String) async throws -> SkillPlanDTO {
        record("createEditPlan:\(skillId)")
        throw APIError.httpStatus(501, "unused")
    }

    func createUpdatePlan(skillId: String, expectedHash: String, strategy: String) async throws -> SkillPlanDTO {
        record("createUpdatePlan:\(skillId)")
        throw APIError.httpStatus(501, "unused")
    }

    func applyPlan(planId: String, skipBackup: Bool) async throws -> PlanApplyResponse {
        record("applyPlan:\(planId):skipBackup=\(skipBackup)")
        if let handler = applyPlanHandler {
            return try handler(planId, skipBackup)
        }
        return PlanApplyResponse(operationId: "op-\(planId)", status: "succeeded")
    }

    func listPlugins() async throws -> PluginSnapshotResponse {
        record("listPlugins")
        return try pluginsResult.get()
    }

    func scanPlugins() async throws -> PluginSnapshotResponse {
        record("scanPlugins")
        return try pluginsResult.get()
    }

    func getPlugin(id: String) async throws -> PluginRecordDTO {
        record("getPlugin:\(id)")
        throw APIError.httpStatus(404, "not found")
    }

    func createPluginPlan(id: String, action: String, expectedHash: String) async throws -> SkillPlanDTO {
        record("createPluginPlan:\(id):\(action)")
        throw APIError.httpStatus(501, "unused")
    }

    func listPluginOperations() async throws -> PluginOperationListResponse {
        record("listPluginOperations")
        return try pluginOperationsResult.get()
    }

    func listTools() async throws -> ToolListResponse {
        record("listTools")
        return try toolsResult.get()
    }

    func scanTools() async throws -> ToolListResponse {
        record("scanTools")
        return try scanToolsResult.get()
    }

    func getToolSettings() async throws -> ToolSettingsDTO {
        record("getToolSettings")
        return try toolSettingsResult.get()
    }

    func updateToolSettings(_ body: ToolSettingsUpdateBody) async throws -> ToolSettingsDTO {
        record("updateToolSettings:\(body.npmRegistryMode)")
        return try toolSettingsResult.get()
    }

    func startToolAction(id: String, action: String, forceOfficialRegistry: Bool) async throws -> ToolActionAcceptedDTO {
        record("startToolAction:\(id):\(action)")
        return ToolActionAcceptedDTO(operationId: "tool-op-1", status: "queued")
    }

    func getToolOperation(id: String) async throws -> ToolOperationDTO {
        record("getToolOperation:\(id)")
        throw APIError.httpStatus(404, "not found")
    }

    func listToolOperations() async throws -> ToolOperationListResponse {
        record("listToolOperations")
        return try toolOperationsResult.get()
    }

    func streamToolOperation(id: String) -> AsyncThrowingStream<ToolOperationStreamEventDTO, Error> {
        AsyncThrowingStream { $0.finish() }
    }

    func listMarketplaceSkills(query: String, limit: Int) async throws -> MarketplaceSkillPageResponse {
        record("listMarketplaceSkills:\(query)")
        if let result = marketplaceByQuery[query] {
            return try result.get()
        }
        return MarketplaceSkillPageResponse(items: [])
    }

    func getMarketplaceSkill(id: String) async throws -> MarketplaceSkillDetailResponse {
        record("getMarketplaceSkill:\(id)")
        throw APIError.httpStatus(404, "not found")
    }

    func createMarketplaceInstallIntent(itemId: String) async throws -> MarketplaceInstallIntentResponse {
        record("createMarketplaceInstallIntent:\(itemId)")
        return MarketplaceInstallIntentResponse(id: "intent-1")
    }

    func createMarketplaceInstallPlan(intentId: String) async throws -> SkillPlanDTO {
        record("createMarketplaceInstallPlan:\(intentId)")
        throw APIError.httpStatus(501, "unused")
    }

    func listOperations(limit: Int) async throws -> OperationListResponse {
        record("listOperations")
        return try operationsResult.get()
    }

    func listApplicationLogs(limit: Int) async throws -> ApplicationLogListResponse {
        record("listApplicationLogs")
        return try logsResult.get()
    }

    func getRulesSnapshot() async throws -> RulesSnapshotDTO {
        record("getRulesSnapshot")
        return try rulesResult.get()
    }

    func saveRule(_ rule: RuleItemDTO) async throws -> RuleItemDTO {
        record("saveRule:\(rule.id)")
        return rule
    }

    func deleteRule(id: String) async throws {
        record("deleteRule:\(id)")
    }

    func reorderRules(scope: String, ids: [String]) async throws -> RulesSnapshotDTO {
        record("reorderRules:\(scope)")
        return try rulesResult.get()
    }

    func setTargetRuleOrder(targetId: String, ids: [String]) async throws -> RulesSnapshotDTO {
        record("setTargetRuleOrder:\(targetId)")
        return try rulesResult.get()
    }

    func adoptRuleBlocks(targetId: String, decisions: [RuleAdoptDecisionBody], skipBackup: Bool) async throws -> RulesSnapshotDTO {
        record("adoptRuleBlocks:\(targetId)")
        return try rulesResult.get()
    }

    func previewRuleDiff(targetId: String) async throws -> TargetDiffPreviewDTO {
        record("previewRuleDiff:\(targetId)")
        throw APIError.httpStatus(404, "not found")
    }

    func syncRules(targetIds: [String]) async throws -> RuleSyncResultDTO {
        record("syncRules")
        return RuleSyncResultDTO(syncedTargets: targetIds, backupDir: "/tmp/bak")
    }

    func listMCPServers() async throws -> MCPListResponseDTO {
        record("listMCPServers")
        return try mcpResult.get()
    }

    func scanMCPServers() async throws -> MCPListResponseDTO {
        record("scanMCPServers")
        if let custom = mcpScanResult {
            return try custom.get()
        }
        return try mcpResult.get()
    }

    func getMCPServer(id: String) async throws -> MCPServerItemDTO {
        record("getMCPServer:\(id)")
        if let res = mcpDetailByID[id] {
            return try res.get()
        }
        throw APIError.httpStatus(404, "not found")
    }

    func createMCPAdoptPlan(id: String, body: MCPAdoptPlanRequestBody) async throws -> SkillPlanDTO {
        record("createMCPAdoptPlan:\(id):targets=\((body.bindTargets ?? []).joined(separator: ","))")
        if let handler = mcpAdoptPlanHandler {
            return try handler(id, body)
        }
        return SkillPlanDTO(
            id: "plan-mcp-adopt-\(id)",
            mcpServerId: id,
            kind: "mcp_adopt",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, affectedHarnesses: body.bindTargets ?? [], fileDiffs: []),
            canApply: true
        )
    }

    func createMCPUpsertPlan(_ body: UpsertMCPRequestBody) async throws -> SkillPlanDTO {
        record("createMCPUpsertPlan:\(body.name)")
        if let handler = mcpUpsertPlanHandler {
            return try handler(body)
        }
        return SkillPlanDTO(
            id: "plan-mcp-upsert-\(body.name)",
            mcpServerId: body.name,
            kind: "mcp_upsert",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: body.name, affectedHarnesses: [], fileDiffs: []),
            canApply: true
        )
    }

    func createMCPBindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO {
        record("createMCPBindPlan:\(id):\(harnesses.joined(separator: ","))")
        if let handler = mcpBindPlanHandler {
            return try handler(id, harnesses)
        }
        return SkillPlanDTO(
            id: "plan-mcp-bind-\(id)",
            mcpServerId: id,
            kind: "mcp_bind",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, affectedHarnesses: harnesses, fileDiffs: []),
            canApply: true
        )
    }

    func createMCPUnbindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO {
        record("createMCPUnbindPlan:\(id):\(harnesses.joined(separator: ","))")
        if let handler = mcpUnbindPlanHandler {
            return try handler(id, harnesses)
        }
        return SkillPlanDTO(
            id: "plan-mcp-unbind-\(id)",
            mcpServerId: id,
            kind: "mcp_unbind",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, affectedHarnesses: harnesses, fileDiffs: []),
            canApply: true
        )
    }

    func createMCPSyncPlan(id: String, body: MCPSyncPlanRequestBody) async throws -> SkillPlanDTO {
        record("createMCPSyncPlan:\(id):\(body.direction)")
        if let handler = mcpSyncPlanHandler {
            return try handler(id, body)
        }
        return SkillPlanDTO(
            id: "plan-mcp-sync-\(id)",
            mcpServerId: id,
            kind: "mcp_sync",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, direction: body.direction, affectedHarnesses: body.targetHarnesses ?? [], fileDiffs: []),
            canApply: true
        )
    }

    func createMCPFixPlan(id: String, harness: String?) async throws -> SkillPlanDTO {
        record("createMCPFixPlan:\(id):\(harness ?? "")")
        if let handler = mcpFixPlanHandler {
            return try handler(id, harness)
        }
        return SkillPlanDTO(
            id: "plan-mcp-fix-\(id)",
            mcpServerId: id,
            kind: "mcp_fix",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, affectedHarnesses: harness.map { [$0] } ?? [], fileDiffs: []),
            canApply: true
        )
    }

    func createMCPDeletePlan(id: String, body: MCPDeletePlanRequestBody) async throws -> SkillPlanDTO {
        record("createMCPDeletePlan:\(id):\(body.scope ?? "all")")
        if let handler = mcpDeletePlanHandler {
            return try handler(id, body)
        }
        return SkillPlanDTO(
            id: "plan-mcp-delete-\(id)",
            mcpServerId: id,
            kind: "mcp_delete",
            status: "draft",
            mcp: MCPPlanContextDTO(serverId: id, scope: body.scope, affectedHarnesses: body.harnesses ?? [], fileDiffs: []),
            canApply: true
        )
    }

    func probeMCPServer(id: String, harness: String?, timeoutMs: Int?) async throws -> MCPProbeResultDTO {
        record("probeMCPServer:\(id)")
        if let handler = mcpProbeHandler {
            return try handler(id, harness, timeoutMs)
        }
        return MCPProbeResultDTO(
            serverId: id,
            ok: true,
            reachable: true,
            status: "ok",
            latencyMs: 95,
            protocolVersion: "2025-03-26",
            toolCount: 1,
            tools: [MCPProbeToolSummaryDTO(name: "ping", description: "Ping tool")],
            probedAt: "2026-12-19T12:00:00Z"
        )
    }

    func listMCPSecrets() async throws -> MCPSecretsResponseDTO {
        record("listMCPSecrets")
        return try mcpSecretsResult.get()
    }

    func upsertMCPSecret(name: String, value: String, description: String?) async throws -> MCPSecretMetadataDTO {
        record("upsertMCPSecret:\(name)")
        if let handler = mcpUpsertSecretHandler {
            return try handler(name, value, description)
        }
        return MCPSecretMetadataDTO(
            name: name,
            description: description,
            referencedBy: [],
            updatedAt: "2026-12-19T12:00:00Z"
        )
    }

    func deleteMCPSecret(name: String) async throws -> DeleteMCPSecretResponseDTO {
        record("deleteMCPSecret:\(name)")
        if let handler = mcpDeleteSecretHandler {
            return try handler(name)
        }
        return DeleteMCPSecretResponseDTO(deleted: true, name: name)
    }

    func upsertMCPServer(_ body: UpsertMCPRequestBody) async throws -> MCPListResponseDTO {
        record("upsertMCPServer:\(body.name)")
        return try mcpResult.get()
    }

    func fixMCPServer(id: String, harness: String) async throws -> MCPListResponseDTO {
        record("fixMCPServer:\(id)")
        return try mcpResult.get()
    }

    func deleteMCPServer(id: String) async throws -> MCPListResponseDTO {
        record("deleteMCPServer:\(id)")
        return try mcpResult.get()
    }

    func listHooks() async throws -> HooksListResponseDTO {
        record("listHooks")
        return try hooksResult.get()
    }

    func cleanHooks(ids: [String], backup: Bool) async throws -> CleanHooksResponseDTO {
        record("cleanHooks")
        return CleanHooksResponseDTO(cleanedIds: ids, backupDir: nil, snapshot: try hooksResult.get())
    }

    func listCommands() async throws -> CommandsListResponseDTO {
        record("listCommands")
        return try commandsResult.get()
    }

    func saveCommand(_ body: SaveCommandRequestBody) async throws -> CommandsListResponseDTO {
        record("saveCommand:\(body.name)")
        return try commandsResult.get()
    }

    func deleteCommand(name: String, skipBackup: Bool) async throws -> CommandsListResponseDTO {
        record("deleteCommand:\(name)")
        return try commandsResult.get()
    }

    func getSettings() async throws -> AppSettingsResponseDTO {
        record("getSettings")
        return try appSettingsResult.get()
    }

    func updateSettings(_ body: AppSettingsUpdateBody) async throws -> AppSettingsResponseDTO {
        record("updateSettings")
        if let custom = updateAppSettingsResult {
            return try custom.get()
        }
        return try appSettingsResult.get()
    }

    func getDoctor() async throws -> DoctorReportDTO {
        record("getDoctor")
        return try doctorResult.get()
    }

    func runDoctor() async throws -> DoctorReportDTO {
        record("runDoctor")
        return try doctorResult.get()
    }
}

@MainActor
final class AppStoreTests: XCTestCase {
    private var defaultsSuiteName: String!
    private var defaults: UserDefaults!

    override func setUp() async throws {
        try await super.setUp()
        defaultsSuiteName = "skillking.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: defaultsSuiteName)!
        defaults.removePersistentDomain(forName: defaultsSuiteName)
    }

    override func tearDown() async throws {
        if let defaultsSuiteName {
            defaults?.removePersistentDomain(forName: defaultsSuiteName)
        }
        defaults = nil
        defaultsSuiteName = nil
        try await super.tearDown()
    }

    private func makeSkill(
        id: String,
        name: String,
        managementState: String = "managed",
        contentHash: String? = "sha256:111",
        customGroup: String? = nil,
        rawDocument: String? = nil
    ) -> SkillItemDTO {
        SkillItemDTO(
            id: id,
            name: name,
            description: "desc-\(id)",
            managementState: managementState,
            version: "1.0.0",
            contentHash: contentHash,
            originPluginId: nil,
            repositoryLabel: nil,
            repositoryUrl: nil,
            upstreamState: nil,
            customizationState: nil,
            customGroup: customGroup,
            provenance: nil,
            document: rawDocument.map { SkillDocumentDTO(path: "/tmp/\(id)/SKILL.md", raw: $0) },
            physicalLocations: nil,
            bindings: nil
        )
    }

    private func makeGroup(id: String, skills: [SkillItemDTO]) -> SkillSourceGroupDTO {
        SkillSourceGroupDTO(
            source: SkillSourceDTO(id: id, name: "Group \(id)", label: nil, kind: "local", repository: nil, repositoryUrl: nil),
            skills: skills
        )
    }

    private func makePlugin(id: String, name: String) -> PluginRecordDTO {
        PluginRecordDTO(
            id: id,
            name: name,
            description: nil,
            selector: nil,
            marketplaceName: nil,
            sourceKind: nil,
            sourcePath: nil,
            runtimePath: nil,
            installedVersion: "1.0.0",
            availableVersion: nil,
            contentHash: "hash-\(id)",
            installationState: "installed",
            enabledState: "enabled",
            updateState: "up_to_date",
            healthState: "healthy",
            actions: nil,
            capabilities: nil,
            components: nil,
            diagnostics: nil
        )
    }

    private func makeTool(id: String, name: String) -> ToolSnapshotDTO {
        ToolSnapshotDTO(
            definition: ToolDefinitionDTO(id: id, name: name, description: nil, managementMode: "cli", officialDocs: nil),
            installState: "installed",
            healthState: "healthy",
            updateState: "up_to_date",
            currentVersion: "1.0.0",
            latestVersion: "1.0.0",
            installChannel: nil,
            installScope: nil,
            executablePath: nil,
            resolvedExecutablePath: nil,
            alternatePaths: nil,
            detectedAt: nil,
            assetCounts: nil,
            diagnostics: nil
        )
    }

    // MARK: - Lifecycle & Bootstrap

    func testBootstrapConnectsPopulatesAllDomainsAndIsIdempotent() async {
        let supervisor = MockSidecarSupervisor()
        let mockClient = MockAPIClient()
        mockClient.skillsByView["managed"] = .success(
            SkillListResponse(sourceGroups: [makeGroup(id: "g1", skills: [makeSkill(id: "sk-1", name: "Alpha", customGroup: "Zeta")])])
        )
        mockClient.pluginsResult = .success(PluginSnapshotResponse(sourceGroups: nil, plugins: [makePlugin(id: "pl-1", name: "Plug 1")]))
        mockClient.toolsResult = .success(ToolListResponse(tools: [makeTool(id: "codex", name: "Codex")]))
        mockClient.scanToolsResult = .success(ToolListResponse(tools: [makeTool(id: "codex", name: "Codex")]))
        mockClient.logsResult = .success(
            ApplicationLogListResponse(entries: [ApplicationLogEntryDTO(timestamp: "2026-01-01T00:00:00Z", level: "info", module: "http", message: "ready")])
        )

        let store = AppStore(
            supervisor: supervisor,
            apiClientFactory: { _, _ in mockClient },
            userDefaults: defaults
        )

        XCTAssertEqual(store.engineStatus, .idle)
        XCTAssertTrue(store.isInitialLoading)

        await store.bootstrap()

        XCTAssertEqual(store.engineStatus, .connected(port: 45100, version: "1.0.0"))
        XCTAssertFalse(store.isInitialLoading)
        XCTAssertEqual(store.health?.version, "1.0.0")
        XCTAssertEqual(store.overview?.summary.skills.total, 2)
        XCTAssertEqual(store.skillGroups.count, 1)
        XCTAssertEqual(store.plugins.count, 1)
        XCTAssertEqual(store.tools.count, 1)
        XCTAssertEqual(store.applicationLogs.count, 1)
        XCTAssertEqual(store.selectedSkillID, "sk-1")
        XCTAssertEqual(store.selectedPluginID, "pl-1")
        XCTAssertEqual(store.selectedToolID, "codex")

        // Second bootstrap when already connected must be a no-op.
        await store.bootstrap()
        let startCount = await supervisor.startCalls
        XCTAssertEqual(startCount, 1)
    }

    func testBootstrapFailureSetsFailedEngineStatusAndLastError() async {
        let supervisor = MockSidecarSupervisor(
            startResult: .failure(SidecarError.processExited(2, "port bind error"))
        )
        let store = AppStore(
            supervisor: supervisor,
            apiClientFactory: { _, _ in MockAPIClient() },
            userDefaults: defaults
        )

        await store.bootstrap()

        guard case .failed(let message) = store.engineStatus else {
            return XCTFail("Expected .failed engine status, got \(store.engineStatus)")
        }
        XCTAssertTrue(message.contains("port bind error"))
        XCTAssertEqual(store.lastError, message)
    }

    func testRestartEngineUpdatesConnectedStateAndNotifies() async {
        let supervisor = MockSidecarSupervisor()
        let mockClient = MockAPIClient()
        let store = AppStore(
            supervisor: supervisor,
            apiClientFactory: { _, _ in mockClient },
            userDefaults: defaults
        )

        await store.restartEngine()

        let restartCount = await supervisor.restartCalls
        XCTAssertEqual(restartCount, 1)
        XCTAssertEqual(store.engineStatus, .connected(port: 45200, version: "1.0.1"))
        XCTAssertEqual(store.toastMessage, "Go Core Sidecar 已重启并连接")
    }

    // MARK: - Partial Failure Tolerance & Pause Semantics

    func testRefreshAllToleratesPartialEndpointFailures() async {
        let mockClient = MockAPIClient()
        mockClient.overviewResult = .failure(APIError.httpStatus(500, "overview down"))
        mockClient.pluginsResult = .failure(APIError.httpStatus(401, "unauthorized"))
        mockClient.mcpResult = .failure(URLError(.timedOut))
        mockClient.hooksResult = .failure(APIError.httpStatus(500, "hooks failed"))
        mockClient.skillsByView["managed"] = .success(
            SkillListResponse(sourceGroups: [makeGroup(id: "g1", skills: [makeSkill(id: "sk-ok", name: "Healthy Skill")])])
        )
        mockClient.commandsResult = .success(
            CommandsListResponseDTO(
                items: [
                    CommandItemDTO(name: "lint", slash: "/lint", description: "Lint", body: "Run lint", targets: [:], paths: [:], inSync: true, updatedAt: nil)
                ],
                summary: CommandsSummaryDTO(total: 1, synced: 1, drifted: 0)
            )
        )

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.refreshAll()

        XCTAssertFalse(store.isRefreshing)
        // Failing domains stay at safe defaults without crashing.
        XCTAssertNil(store.overview)
        XCTAssertTrue(store.plugins.isEmpty)
        XCTAssertTrue(store.mcpServers.isEmpty)
        XCTAssertTrue(store.hooks.isEmpty)
        // Succeeding domains still populate cleanly.
        XCTAssertEqual(store.health?.ok, true)
        XCTAssertEqual(store.skillGroups.first?.skills.first?.id, "sk-ok")
        XCTAssertEqual(store.commands.first?.name, "lint")
        XCTAssertEqual(store.selectedSkillID, "sk-ok")
    }

    func testRefreshAllSkipsLogsWhenLogPaused() async {
        let mockClient = MockAPIClient()
        mockClient.logsResult = .success(
            ApplicationLogListResponse(entries: [ApplicationLogEntryDTO(timestamp: "t2", level: "info", module: "core", message: "new")])
        )

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.applicationLogs = [ApplicationLogEntryDTO(timestamp: "t1", level: "info", module: "core", message: "existing")]
        store.logPaused = true

        await store.refreshAll()

        XCTAssertEqual(store.applicationLogs.map(\.message), ["existing"])
        XCTAssertFalse(mockClient.recordedCalls.contains("listApplicationLogs"))
    }

    // MARK: - Filtering, Selection & Navigation State Machine

    func testLoadSkillsSwitchesFilterClearsBulkSelectionAndResetsMissingSelection() async {
        let mockClient = MockAPIClient()
        mockClient.skillsByView["review"] = .success(
            SkillListResponse(sourceGroups: [makeGroup(id: "cand", skills: [makeSkill(id: "sk-cand", name: "Candidate", managementState: "candidate")])])
        )

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.selectedSkillID = "sk-old"
        store.bulkSelectedSkillIDs = ["sk-old"]

        await store.loadSkills(view: "review")

        XCTAssertEqual(store.skillFilter, "review")
        XCTAssertFalse(store.skillsLoading)
        XCTAssertTrue(store.bulkSelectedSkillIDs.isEmpty)
        XCTAssertEqual(store.selectedSkillID, "sk-cand")

        // Error path records lastError without crashing.
        mockClient.skillsByView["broken"] = .failure(APIError.httpStatus(500, "scan error"))
        await store.loadSkills(view: "broken")
        XCTAssertFalse(store.skillsLoading)
        XCTAssertTrue(store.lastError?.contains("500") == true)
    }

    func testSectionSwitchDismissesAllDetailSheetsAndTracksIsShowingDetailPage() {
        let store = AppStore(apiClient: MockAPIClient(), userDefaults: defaults)

        store.selectedSection = .skills
        store.skillDetailSheetPresented = true
        XCTAssertTrue(store.isShowingDetailPage)

        // Switching section must dismiss all detail sheets.
        store.selectedSection = .plugins
        XCTAssertFalse(store.skillDetailSheetPresented)
        XCTAssertFalse(store.isShowingDetailPage)

        store.pluginDetailSheetPresented = true
        XCTAssertTrue(store.isShowingDetailPage)

        store.selectedSection = .tools
        XCTAssertFalse(store.pluginDetailSheetPresented)
        store.toolManageSheetPresented = true
        XCTAssertTrue(store.isShowingDetailPage)

        store.selectedSection = .marketplace
        XCTAssertFalse(store.toolManageSheetPresented)
        store.marketplaceDetailSheetPresented = true
        XCTAssertTrue(store.isShowingDetailPage)

        store.selectedSection = .overview
        XCTAssertFalse(store.marketplaceDetailSheetPresented)
        XCTAssertFalse(store.isShowingDetailPage)
    }

    func testComputedSelectionCustomGroupsAndClientInstalledPrecedence() {
        let store = AppStore(apiClient: MockAPIClient(), userDefaults: defaults)
        let s1 = makeSkill(id: "s1", name: "One", customGroup: "zeta")
        let s2 = makeSkill(id: "s2", name: "Two", customGroup: "Alpha")
        let s3 = makeSkill(id: "s3", name: "Three", customGroup: "  beta  ")
        let s4 = makeSkill(id: "s4", name: "Four", customGroup: "Alpha")
        store.skillGroups = [makeGroup(id: "g1", skills: [s1, s2, s3, s4])]

        // Falls back to first skill when selectedSkillID is nil.
        XCTAssertEqual(store.selectedSkill?.id, "s1")

        // Returns matching item when selectedSkillID is set, preferring detailedSkill when IDs match.
        store.selectedSkillID = "s2"
        XCTAssertEqual(store.selectedSkill?.id, "s2")
        store.detailedSkill = makeSkill(id: "s2", name: "Two Detailed", rawDocument: "# Doc")
        XCTAssertEqual(store.selectedSkill?.document?.raw, "# Doc")

        // existingCustomGroups trims whitespace, deduplicates, and sorts case-insensitively.
        XCTAssertEqual(store.existingCustomGroups, ["Alpha", "beta", "zeta"])

        // isClientInstalled prefers clients list over overview harnesses fallback.
        store.overview = OverviewResponse(
            summary: OverviewSummary(
                skills: OverviewCount(total: 0, inUse: 0, needsReview: 0),
                slashCommands: OverviewCount(total: 0, inUse: 0, needsReview: 0),
                mcpServers: OverviewCount(total: 0, inUse: 0, needsReview: 0),
                harnessRoots: 0
            ),
            queues: [],
            harnesses: [
                OverviewHarness(id: "cursor", label: "Cursor", enabled: true, detected: true),
                OverviewHarness(id: "opencode", label: "OpenCode", enabled: true, detected: true),
            ]
        )
        store.clients = [
            ClientProductDTO(id: "cursor", name: "Cursor", installed: false),
        ]
        XCTAssertFalse(store.isClientInstalled("cursor"))
        XCTAssertTrue(store.isClientInstalled("opencode"))
        XCTAssertFalse(store.isClientInstalled("unknown"))
    }

    // MARK: - Bulk Actions & Plan Lifecycle

    func testToggleBulkSelectionAndBulkAdoptOnlyProcessesCandidatesWithHash() async {
        let mockClient = MockAPIClient()
        let candValid = makeSkill(id: "c1", name: "Cand 1", managementState: "candidate", contentHash: "h1")
        let candNoHash = makeSkill(id: "c2", name: "Cand 2", managementState: "candidate", contentHash: nil)
        let managed = makeSkill(id: "m1", name: "Managed 1", managementState: "managed", contentHash: "h3")

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.skillGroups = [makeGroup(id: "g", skills: [candValid, candNoHash, managed])]

        store.toggleBulkSelection("c1")
        store.toggleBulkSelection("c2")
        store.toggleBulkSelection("m1")
        XCTAssertEqual(store.bulkSelectedSkillIDs, ["c1", "c2", "m1"])

        store.toggleBulkSelection("m1")
        XCTAssertEqual(store.bulkSelectedSkillIDs, ["c1", "c2"])
        store.toggleBulkSelection("m1")

        await store.bulkAdoptSelected()

        XCTAssertFalse(store.isBulkOperating)
        XCTAssertNil(store.busyMessage)
        XCTAssertTrue(store.bulkSelectedSkillIDs.isEmpty)
        XCTAssertTrue(mockClient.recordedCalls.contains("createAdoptPlan:c1"))
        XCTAssertTrue(mockClient.recordedCalls.contains("applyPlan:plan-adopt-c1:skipBackup=true"))
        XCTAssertFalse(mockClient.recordedCalls.contains("createAdoptPlan:c2"))
        XCTAssertFalse(mockClient.recordedCalls.contains("createAdoptPlan:m1"))
        XCTAssertEqual(store.toastMessage, "批量接管完成：成功 1/2 个 Skill")
    }

    func testPlanRequestGuardAndApplyDeleteClearsDetailState() async {
        let mockClient = MockAPIClient()
        let store = AppStore(apiClient: mockClient, userDefaults: defaults)

        let noHashSkill = makeSkill(id: "sk-nohash", name: "NoHash", contentHash: nil)
        await store.requestSkillBinding(skill: noHashSkill, harness: "codex", enable: true)
        XCTAssertNil(store.pendingPlan)
        XCTAssertEqual(store.toastMessage, "缺少内容校验 Hash，请先刷新资产")

        let target = makeSkill(id: "sk-del", name: "DeleteMe", contentHash: "h-del")
        store.selectedSkillID = target.id
        store.detailedSkill = target
        store.skillDetailSheetPresented = true

        await store.requestSkillDelete(skill: target)
        XCTAssertEqual(store.pendingPlan?.id, "plan-delete-sk-del")

        await store.applyPendingPlan(skipBackup: true)

        XCTAssertNil(store.pendingPlan)
        XCTAssertFalse(store.isApplyingPlan)
        XCTAssertFalse(store.skillDetailSheetPresented)
        XCTAssertNil(store.detailedSkill)
        XCTAssertEqual(store.toastMessage, "已直接删除 Skill")
    }

    // MARK: - Settings, Locale Persistence & Marketplace Cache

    func testSettingsAndLocaleUseInjectedUserDefaults() {
        let store = AppStore(apiClient: MockAPIClient(), userDefaults: defaults)
        XCTAssertEqual(store.locale, .zh)

        store.locale = .en
        XCTAssertEqual(defaults.string(forKey: "skillking.locale"), "en")

        let reloaded = AppStore(apiClient: MockAPIClient(), userDefaults: defaults)
        XCTAssertEqual(reloaded.locale, .en)

        store.settingsSearch = "npm"
        store.openSettings(.toolSources)
        XCTAssertTrue(store.settingsModeActive)
        XCTAssertEqual(store.selectedSettingsSection, .toolSources)
        XCTAssertEqual(store.settingsSearch, "")

        store.settingsSearch = "port"
        store.closeSettings()
        XCTAssertFalse(store.settingsModeActive)
        XCTAssertEqual(store.settingsSearch, "")
    }

    func testMarketplaceSearchRestoresPopularCacheWhenCleared() async {
        let mockClient = MockAPIClient()
        let popularItem = MarketplaceSkillItemDTO(
            id: "pop-1", name: "Popular", description: nil, repository: nil, catalogUrl: nil,
            installationStatus: nil, localSkillId: nil, stars: 100, installs: 500
        )
        let searchItem = MarketplaceSkillItemDTO(
            id: "hit-1", name: "Swift Helper", description: nil, repository: nil, catalogUrl: nil,
            installationStatus: nil, localSkillId: nil, stars: 20, installs: 40
        )
        mockClient.marketplaceByQuery[""] = .success(MarketplaceSkillPageResponse(items: [popularItem]))
        mockClient.marketplaceByQuery["swift"] = .success(MarketplaceSkillPageResponse(items: [searchItem]))

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.loadMarketplace(queryOverride: "")
        XCTAssertEqual(store.marketplaceItems.map(\.id), ["pop-1"])

        store.marketplaceQuery = "swift"
        store.marketplaceSubmittedQuery = "swift"
        await store.loadMarketplace(queryOverride: "swift")
        XCTAssertEqual(store.marketplaceItems.map(\.id), ["hit-1"])

        let callsBeforeClear = mockClient.recordedCalls.count
        store.marketplaceQuery = ""
        store.scheduleMarketplaceSearch()

        // Must restore cached popular items synchronously without another API call.
        XCTAssertEqual(store.marketplaceSubmittedQuery, "")
        XCTAssertEqual(store.marketplaceItems.map(\.id), ["pop-1"])
        XCTAssertEqual(mockClient.recordedCalls.count, callsBeforeClear)
    }

    // MARK: - Regression Tests for Core Store Bugs

    func testRefreshAllAndRefreshLogsPopulateToolOperationsAndIsolatePartialFailure() async {
        let mockClient = MockAPIClient()
        let op1 = ToolOperationDTO(
            id: "tool-op-1",
            toolId: "codex",
            action: "upgrade",
            status: "succeeded",
            startedAt: "2026-12-17T10:00:00Z",
            completedAt: "2026-12-17T10:01:00Z",
            finishedAt: "2026-12-17T10:01:00Z",
            output: "ok",
            summary: "Upgraded codex",
            failure: nil
        )
        let op2 = ToolOperationDTO(
            id: "tool-op-2",
            toolId: "cursor",
            action: "install",
            status: "failed",
            startedAt: "2026-12-17T11:00:00Z",
            completedAt: nil,
            finishedAt: nil,
            output: nil,
            summary: "Failed",
            failure: ToolOperationFailureDTO(code: "ERR", message: "network", detail: nil)
        )
        mockClient.toolOperationsResult = .success(ToolOperationListResponse(operations: [op1]))
        mockClient.operationsResult = .success(OperationListResponse(operations: [
            OperationRecordDTO(id: "op-1", planId: "p1", skillId: "s1", kind: "bind", status: "succeeded", backupId: nil, startedAt: nil, summary: nil),
        ]))
        mockClient.logsResult = .success(ApplicationLogListResponse(entries: [
            ApplicationLogEntryDTO(timestamp: "t1", level: "info", module: "core", message: "started"),
        ]))

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.refreshAll()

        XCTAssertEqual(store.toolOperations.map(\.id), ["tool-op-1"])
        XCTAssertEqual(store.operations.map(\.id), ["op-1"])
        XCTAssertEqual(store.applicationLogs.map(\.message), ["started"])

        // refreshLogs must also update toolOperations.
        mockClient.toolOperationsResult = .success(ToolOperationListResponse(operations: [op1, op2]))
        await store.refreshLogs()
        XCTAssertEqual(store.toolOperations.map(\.id), ["tool-op-1", "tool-op-2"])

        // Failing listToolOperations must not break other domains during refreshAll or refreshLogs.
        mockClient.toolOperationsResult = .failure(APIError.httpStatus(500, "tool ops unavailable"))
        mockClient.operationsResult = .success(OperationListResponse(operations: [
            OperationRecordDTO(id: "op-2", planId: "p2", skillId: "s2", kind: "adopt", status: "succeeded", backupId: nil, startedAt: nil, summary: nil),
        ]))
        mockClient.logsResult = .success(ApplicationLogListResponse(entries: [
            ApplicationLogEntryDTO(timestamp: "t2", level: "info", module: "core", message: "updated"),
        ]))

        await store.refreshAll()
        XCTAssertFalse(store.isRefreshing)
        XCTAssertEqual(store.operations.map(\.id), ["op-2"])
        XCTAssertEqual(store.applicationLogs.map(\.message), ["updated"])
        // Previously loaded toolOperations remain intact instead of crashing or clearing unrelated state.
        XCTAssertEqual(store.toolOperations.map(\.id), ["tool-op-1", "tool-op-2"])
    }

    func testOpenSkillDetailCancelsPreviousTaskAndIgnoresLateOldResponse() async throws {
        actor Gate {
            private var startedContinuations: [String: CheckedContinuation<Void, Never>] = [:]
            private var releaseContinuations: [String: CheckedContinuation<SkillItemDTO, Error>] = [:]
            private var startedIDs: Set<String> = []

            func markStartedAndWait(key: String) async throws -> SkillItemDTO {
                startedIDs.insert(key)
                if let cont = startedContinuations.removeValue(forKey: key) {
                    cont.resume()
                }
                return try await withCheckedThrowingContinuation { cont in
                    releaseContinuations[key] = cont
                }
            }

            func waitUntilStarted(key: String) async {
                if startedIDs.contains(key) { return }
                await withCheckedContinuation { cont in
                    startedContinuations[key] = cont
                }
            }

            func release(key: String, returning value: SkillItemDTO) {
                if let cont = releaseContinuations.removeValue(forKey: key) {
                    cont.resume(returning: value)
                }
            }
        }

        let gate = Gate()
        let mockClient = MockAPIClient()
        let slowSkillA = makeSkill(id: "sk-slow", name: "Slow Skill Stale", rawDocument: "# Stale A")
        let fastSkillB = makeSkill(id: "sk-fast", name: "Fast Skill", rawDocument: "# Fast B")
        let abaStale = makeSkill(id: "sk-aba", name: "ABA Stale", rawDocument: "# ABA Stale")
        let abaFresh = makeSkill(id: "sk-aba", name: "ABA Fresh", rawDocument: "# ABA Fresh")

        let abaCounter = OSAllocatedUnfairLock(initialState: 0)
        mockClient.getSkillHandler = { id in
            switch id {
            case "sk-slow":
                return try await gate.markStartedAndWait(key: "slow-a")
            case "sk-fast":
                return fastSkillB
            case "sk-aba":
                let attempt = abaCounter.withLock { count -> Int in
                    count += 1
                    return count
                }
                if attempt == 1 {
                    return try await gate.markStartedAndWait(key: "aba-1")
                }
                return abaFresh
            default:
                throw APIError.httpStatus(404, "not found")
            }
        }

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.skillGroups = [makeGroup(id: "g1", skills: [
            makeSkill(id: "sk-slow", name: "Slow Summary"),
            makeSkill(id: "sk-fast", name: "Fast Summary"),
            makeSkill(id: "sk-aba", name: "ABA Summary"),
        ])]
        // Enable inspector preview to verify didSet -> syncInspectorPreview() does not leak a duplicate uncancelled Task.
        store.selectedSection = .skills
        store.inspectorPresented = true

        // 1. A -> B: late A must not overwrite B.
        store.openSkillDetail(id: "sk-slow")
        await gate.waitUntilStarted(key: "slow-a")

        // Exactly one request should have been issued for sk-slow (no duplicate preloadSkillDetail task).
        XCTAssertEqual(mockClient.recordedCalls.filter { $0 == "getSkill:sk-slow" }.count, 1)

        store.openSkillDetail(id: "sk-fast")
        for _ in 0..<40 {
            if store.detailedSkill?.id == "sk-fast" && !store.skillDetailLoading { break }
            try await Task.sleep(for: .milliseconds(10))
        }
        XCTAssertEqual(store.selectedSkillID, "sk-fast")
        XCTAssertEqual(store.detailedSkill?.id, "sk-fast")
        XCTAssertEqual(store.detailedSkill?.name, "Fast Skill")
        XCTAssertFalse(store.skillDetailLoading)

        await gate.release(key: "slow-a", returning: slowSkillA)
        try await Task.sleep(for: .milliseconds(40))
        XCTAssertEqual(store.selectedSkillID, "sk-fast")
        XCTAssertEqual(store.detailedSkill?.id, "sk-fast")
        XCTAssertEqual(store.detailedSkill?.name, "Fast Skill")
        XCTAssertFalse(store.skillDetailLoading)
        XCTAssertNil(store.lastError)

        // 2. A -> B -> A: late first request for sk-aba must not overwrite newer fresh sk-aba response.
        store.openSkillDetail(id: "sk-aba")
        await gate.waitUntilStarted(key: "aba-1")
        store.openSkillDetail(id: "sk-fast")
        store.openSkillDetail(id: "sk-aba")
        for _ in 0..<40 {
            if store.detailedSkill?.name == "ABA Fresh" && !store.skillDetailLoading { break }
            try await Task.sleep(for: .milliseconds(10))
        }
        XCTAssertEqual(store.selectedSkillID, "sk-aba")
        XCTAssertEqual(store.detailedSkill?.name, "ABA Fresh")

        await gate.release(key: "aba-1", returning: abaStale)
        try await Task.sleep(for: .milliseconds(40))
        XCTAssertEqual(store.selectedSkillID, "sk-aba")
        XCTAssertEqual(store.detailedSkill?.name, "ABA Fresh")
        XCTAssertFalse(store.skillDetailLoading)
        XCTAssertNil(store.lastError)
    }

    func testExistingCustomGroupsDeduplicatesCaseVariantsAndSortsDeterministicallyAcrossRuns() {
        let store = AppStore(apiClient: MockAPIClient(), userDefaults: defaults)
        let rawGroups: [String?] = [
            "zeta",
            "Alpha",
            "alpha",
            "  beta  ",
            "Beta",
            "ZETA",
            "   ",
            "",
            nil,
            "gamma",
            "ALPHA",
        ]

        let permutations: [[String?]] = [
            rawGroups,
            rawGroups.reversed(),
            Array(rawGroups.dropFirst(3) + rawGroups.prefix(3)),
            Array(rawGroups.dropFirst(6) + rawGroups.prefix(6)),
        ]

        let expected = ["ALPHA", "Beta", "gamma", "ZETA"]

        for iteration in 0..<50 {
            let order = permutations[iteration % permutations.count]
            let skills = order.enumerated().map { idx, groupName in
                makeSkill(id: "s-\(iteration)-\(idx)", name: "Skill \(idx)", customGroup: groupName)
            }
            store.skillGroups = [makeGroup(id: "g1", skills: skills)]
            XCTAssertEqual(
                store.existingCustomGroups,
                expected,
                "existingCustomGroups must deduplicate case-insensitively and sort deterministically on run \(iteration)"
            )
        }
    }

    func testSettingsAndDoctorLifecycleUpdatesStoreState() async {
        let mockClient = MockAPIClient()
        let updatedSettings = AppSettingsResponseDTO(
            general: GeneralSettingsDTO(
                locale: "en",
                theme: "dark",
                autoCheckUpdates: false,
                openBrowserOnStart: true,
                scanOnStartup: true,
                onboardingDoctorCompleted: true
            ),
            harnesses: [
                HarnessSettingDTO(id: "codex", label: "Codex", enabled: false, customPath: nil, defaultPath: "/tmp/.agents/skills")
            ],
            backup: BackupPolicyDTO(autoBackup: true, confirmBeforeApply: true, retentionDays: 60, maxBackups: 90),
            storage: StoragePathsDTO(
                dataDir: "/tmp/sk",
                sharedSkillsDir: "/tmp/sk/shared/skills",
                pluginPackagesDir: "/tmp/sk/plugins/packages",
                pluginInstallationsDir: "/tmp/sk/plugins/installations",
                manifestDir: "/tmp/sk/manifests",
                backupDir: "/tmp/sk/backups",
                databaseFile: "/tmp/sk/skill-king.db",
                marketplaceCacheDir: "/tmp/sk/cache/marketplace",
                logFile: "/tmp/sk/runtime/server.log",
                settingsFile: "/tmp/sk/settings.json"
            ),
            tools: nil,
            updatedAt: "2026-12-17T12:30:00Z"
        )
        mockClient.updateAppSettingsResult = .success(updatedSettings)
        mockClient.doctorResult = .success(
            DoctorReportDTO(
                checkedAt: "2026-12-17T12:31:00Z",
                version: "1.0.0",
                platform: DoctorPlatformInfoDTO(os: "darwin", arch: "arm64"),
                service: DoctorServiceInfoDTO(name: "skill-king", status: "running", version: "1.0.0", apiRevision: 3, pid: 100),
                summary: DoctorSummaryDTO(overallStatus: "warning", total: 2, healthy: 1, warnings: 1, errors: 0, notInstalled: 0, disabled: 0),
                harnesses: [],
                storage: [],
                sanitizedReport: "Report"
            )
        )

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.loadAppSettings()
        XCTAssertEqual(store.appSettings?.backup.retentionDays, 30)
        XCTAssertNil(store.settingsError)

        let ok = await store.saveAppSettings(
            AppSettingsUpdateBody(
                general: GeneralSettingsPatchBody(locale: "en", theme: "dark"),
                harnesses: [HarnessSettingPatchBody(id: "codex", enabled: false)],
                backup: BackupPolicyPatchBody(retentionDays: 60, maxBackups: 90)
            )
        )
        XCTAssertTrue(ok)
        XCTAssertEqual(store.appSettings?.backup.retentionDays, 60)
        XCTAssertEqual(store.locale, .en)
        XCTAssertTrue(mockClient.recordedCalls.contains("updateSettings"))
        XCTAssertTrue(mockClient.recordedCalls.contains("getDoctor"))

        await store.runDoctor()
        XCTAssertEqual(store.doctorReport?.summary.warnings, 1)
        XCTAssertTrue(mockClient.recordedCalls.contains("runDoctor"))
        XCTAssertTrue(SettingsSection.assetItems.contains(.doctor))

        mockClient.updateAppSettingsResult = .failure(APIError.httpStatus(400, "invalid path"))
        let failed = await store.saveAppSettings(AppSettingsUpdateBody(backup: BackupPolicyPatchBody(retentionDays: 0)))
        XCTAssertFalse(failed)
        XCTAssertNotNil(store.settingsError)
    }

    // MARK: - Stage 2-B MCP Unified Management Flows

    private func makeMCPServer(
        id: String,
        adopted: Bool? = nil,
        managementState: String = "managed",
        ownershipClass: String = "portable",
        readonlyReason: String? = nil,
        bindings: [String: Bool] = ["codex": true, "gemini": false],
        harnessStates: [String: String]? = nil,
        health: String = "healthy",
        issues: [MCPIssueDTO] = []
    ) -> MCPServerItemDTO {
        MCPServerItemDTO(
            id: id,
            name: id,
            transport: "stdio",
            command: "npx",
            args: ["-y", id],
            adopted: adopted,
            managementState: managementState,
            ownershipClass: ownershipClass,
            readonlyReason: readonlyReason,
            bindings: bindings,
            harnessStates: harnessStates,
            health: health,
            healthNote: health,
            issues: issues
        )
    }

    func testMCPScanFilteringAndDetailLoad() async {
        let mockClient = MockAPIClient()
        let managed = makeMCPServer(id: "codegraph", managementState: "managed")
        let observed = makeMCPServer(id: "rea", managementState: "observed", bindings: ["antigravity": true])
        let drifted = makeMCPServer(
            id: "context7",
            managementState: "drifted",
            bindings: ["codex": true, "claude": true],
            harnessStates: ["codex": "drifted", "claude": "synced"],
            health: "drift"
        )
        let readonly = makeMCPServer(
            id: "Dimo-superagent-mcp",
            managementState: "external_readonly",
            ownershipClass: "external_ephemeral",
            readonlyReason: "dynamic --parent-pid host",
            bindings: ["antigravity": true],
            harnessStates: ["antigravity": "readonly_external"]
        )

        mockClient.mcpScanResult = .success(
            MCPListResponseDTO(
                servers: [managed, observed, drifted, readonly],
                summary: MCPSummaryDTO(total: 4, healthy: 3, issues: 1, managed: 1, observed: 1, drifted: 1, readonly: 1)
            )
        )
        mockClient.mcpDetailByID["rea"] = .success(observed)

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.scanMCPServers()

        XCTAssertFalse(store.isScanningMCP)
        XCTAssertEqual(store.mcpSummary.total, 4)
        XCTAssertEqual(store.filteredMCPServers.count, 4)

        store.mcpFilter = "managed"
        XCTAssertEqual(store.filteredMCPServers.map(\.id), ["codegraph"])

        store.mcpFilter = "observed"
        XCTAssertEqual(store.filteredMCPServers.map(\.id), ["rea"])

        store.mcpFilter = "attention"
        XCTAssertEqual(store.filteredMCPServers.map(\.id), ["context7"])

        store.mcpFilter = "readonly"
        XCTAssertEqual(store.filteredMCPServers.map(\.id), ["Dimo-superagent-mcp"])

        store.mcpFilter = "all"
        store.mcpSearch = "dimo"
        XCTAssertEqual(store.filteredMCPServers.map(\.id), ["Dimo-superagent-mcp"])

        let detail = await store.loadMCPServerDetail(id: "rea")
        XCTAssertEqual(detail?.id, "rea")
        XCTAssertEqual(store.selectedMCPDetail?.id, "rea")
    }

    func testMCPHarnessCapsuleFlowBindUnbindAdoptSyncDeleteAndApplyRefreshesState() async {
        let mockClient = MockAPIClient()
        let managed = makeMCPServer(
            id: "codegraph",
            managementState: "managed",
            bindings: ["codex": true, "gemini": false],
            harnessStates: ["codex": "synced", "gemini": "disabled"]
        )
        let observed = makeMCPServer(
            id: "rea",
            managementState: "observed",
            bindings: ["antigravity": true, "gemini": false],
            harnessStates: ["antigravity": "unmanaged", "gemini": "disabled"]
        )
        let drifted = makeMCPServer(
            id: "ctx",
            managementState: "drifted",
            bindings: ["codex": true],
            harnessStates: ["codex": "drifted"],
            health: "drift"
        )

        let updatedAfterBind = makeMCPServer(
            id: "codegraph",
            managementState: "managed",
            bindings: ["codex": true, "gemini": true],
            harnessStates: ["codex": "synced", "gemini": "synced"]
        )
        mockClient.applyPlanHandler = { planId, skipBackup in
            XCTAssertFalse(skipBackup, "MCP apply must never pass skipBackup=true")
            return PlanApplyResponse(
                operationId: "op-\(planId)",
                planId: planId,
                status: "succeeded",
                applied: true,
                rolledBack: false,
                mcpSnapshot: MCPListResponseDTO(
                    servers: [updatedAfterBind],
                    summary: MCPSummaryDTO(total: 1, healthy: 1, issues: 0, managed: 1)
                )
            )
        }
        mockClient.operationsResult = .success(
            OperationListResponse(operations: [
                OperationRecordDTO(id: "op-plan-mcp-bind-codegraph", mcpServerId: "codegraph", kind: "mcp_bind", status: "succeeded")
            ])
        )

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.mcpServers = [managed, observed, drifted]

        // 1. Tap disabled gemini pill on managed server -> bind plan -> apply
        await store.handleMCPHarnessCapsuleTap(server: managed, harness: "gemini")
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_bind")
        XCTAssertTrue(mockClient.recordedCalls.contains("createMCPBindPlan:codegraph:gemini"))

        let applied = await store.applyPendingMCPPlan()
        XCTAssertTrue(applied)
        XCTAssertNil(store.pendingMCPPlan)
        XCTAssertEqual(store.mcpServers.first?.bindings["gemini"], true)
        XCTAssertTrue(mockClient.recordedCalls.contains("applyPlan:plan-mcp-bind-codegraph:skipBackup=false"))
        XCTAssertTrue(mockClient.recordedCalls.contains("listOperations"))
        XCTAssertEqual(store.operations.first?.mcpServerId, "codegraph")

        // 2. Tap synced codex pill on managed server -> unbind plan
        await store.handleMCPHarnessCapsuleTap(server: managed, harness: "codex")
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_unbind")
        XCTAssertTrue(mockClient.recordedCalls.contains("createMCPUnbindPlan:codegraph:codex"))

        // 3. Tap disabled gemini pill on observed server -> opens guided adopt chooser, then adopt + bindTargets
        await store.handleMCPHarnessCapsuleTap(server: observed, harness: "gemini")
        XCTAssertEqual(store.pendingMCPDriftAdoptServer?.id, "rea")
        XCTAssertEqual(store.pendingMCPDriftAdoptBindTargets, ["gemini"])
        XCTAssertEqual(store.pendingMCPDriftAdoptGuidance, L10n.mcpAdoptGuidance(locale: .zh))
        XCTAssertFalse(mockClient.recordedCalls.contains("createMCPBindPlan:rea:gemini"))
        let adoptOK = await store.requestMCPAdoptPlan(server: observed, sourceHarness: "antigravity", bindTargets: ["gemini"])
        XCTAssertTrue(adoptOK)
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_adopt")
        XCTAssertTrue(mockClient.recordedCalls.contains("createMCPAdoptPlan:rea:targets=gemini"))

        // 4. Tap drifted pill -> opens drift resolution sheet, then sync plan
        await store.handleMCPHarnessCapsuleTap(server: drifted, harness: "codex")
        XCTAssertEqual(store.pendingMCPDriftAdoptServer?.id, "ctx")
        let syncOK = await store.requestMCPSyncPlan(server: drifted, direction: "push_canonical", targetHarnesses: ["codex"])
        XCTAssertTrue(syncOK)
        XCTAssertNil(store.pendingMCPDriftAdoptServer)
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_sync")

        // 5. Delete routes through Plan/Apply (no skipBackup)
        let delOK = await store.requestMCPDeletePlan(server: managed, scope: "all")
        XCTAssertTrue(delOK)
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_delete")
        XCTAssertTrue(mockClient.recordedCalls.contains("createMCPDeletePlan:codegraph:all"))
    }

    func testMCPConflictAndExpiredPlanBlockApply() async {
        let mockClient = MockAPIClient()
        let store = AppStore(apiClient: mockClient, userDefaults: defaults)

        // Conflict plan (canApply == false, e.g. OpenCode .jsonc)
        store.pendingMCPPlan = SkillPlanDTO(
            id: "plan-blocked",
            mcpServerId: "rea",
            kind: "mcp_bind",
            conflicts: [
                SkillPlanConflictDTO(
                    code: "opencode_jsonc_migration_required",
                    message: "Migrate opencode.jsonc to opencode.json first",
                    path: "/sandbox/.config/opencode/opencode.jsonc"
                )
            ],
            mcp: MCPPlanContextDTO(serverId: "rea", affectedHarnesses: ["opencode"], fileDiffs: []),
            canApply: false
        )

        let conflictApplied = await store.applyPendingMCPPlan()
        XCTAssertFalse(conflictApplied)
        XCTAssertNotNil(store.mcpError)
        XCTAssertNotNil(store.pendingMCPPlan)
        XCTAssertFalse(mockClient.recordedCalls.contains(where: { $0.hasPrefix("applyPlan:") }))

        // Expired plan (TTL passed)
        store.mcpError = nil
        store.pendingMCPPlan = SkillPlanDTO(
            id: "plan-expired",
            mcpServerId: "rea",
            kind: "mcp_bind",
            mcp: MCPPlanContextDTO(serverId: "rea", affectedHarnesses: ["codex"], fileDiffs: []),
            canApply: true,
            expiresAt: "2020-01-01T00:00:00Z"
        )

        let expiredApplied = await store.applyPendingMCPPlan()
        XCTAssertFalse(expiredApplied)
        XCTAssertNotNil(store.mcpError)
        XCTAssertFalse(mockClient.recordedCalls.contains(where: { $0.hasPrefix("applyPlan:") }))
    }

    func testMCPExternalReadonlyProtectionAdoptConflictAndApplyErrorPropagation() async {
        let mockClient = MockAPIClient()
        let dimo = makeMCPServer(
            id: "Dimo-superagent-mcp",
            managementState: "external_readonly",
            ownershipClass: "external_ephemeral",
            readonlyReason: "由 Dimo.app 动态注入，禁止跨端同步",
            bindings: ["antigravity": true],
            harnessStates: ["antigravity": "readonly_external"]
        )
        let observedConflict = makeMCPServer(
            id: "shared-srv",
            managementState: "observed",
            bindings: ["codex": true, "claude": true]
        )

        mockClient.mcpAdoptPlanHandler = { _, _ in
            throw APIError.httpStatus(
                409,
                #"{"error":{"code":"mcp_adopt_conflict","message":"Conflicting definitions across harnesses"}}"#
            )
        }
        mockClient.applyPlanHandler = { _, _ in
            throw APIError.httpStatus(
                409,
                #"{"error":{"code":"stale_content","message":"Target config changed externally"}}"#
            )
        }

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.mcpServers = [dimo, observedConflict]

        // 1. All write actions on external_readonly server must be blocked locally with zero API calls.
        await store.handleMCPHarnessCapsuleTap(server: dimo, harness: "gemini")
        let adoptBlocked = await store.requestMCPAdoptPlan(server: dimo)
        let bindBlocked = await store.requestMCPBindPlan(server: dimo, harnesses: ["codex"])
        let unbindBlocked = await store.requestMCPUnbindPlan(server: dimo, harnesses: ["antigravity"])
        let syncBlocked = await store.requestMCPSyncPlan(server: dimo, direction: "push_canonical")
        let fixBlocked = await store.requestMCPFixPlan(server: dimo)
        let deleteBlocked = await store.requestMCPDeletePlan(server: dimo)
        let upsertBlocked = await store.requestMCPUpsertPlan(
            UpsertMCPRequestBody(name: dimo.id, transport: "stdio", command: "x", args: [], url: "", env: [:], targets: ["codex": true])
        )

        XCTAssertFalse(adoptBlocked)
        XCTAssertFalse(bindBlocked)
        XCTAssertFalse(unbindBlocked)
        XCTAssertFalse(syncBlocked)
        XCTAssertFalse(fixBlocked)
        XCTAssertFalse(deleteBlocked)
        XCTAssertFalse(upsertBlocked)
        XCTAssertNil(store.pendingMCPPlan)
        XCTAssertEqual(store.mcpError, "由 Dimo.app 动态注入，禁止跨端同步")
        XCTAssertTrue(mockClient.recordedCalls.isEmpty)

        // 2. 409 mcp_adopt_conflict opens drift/adopt source picker preserving bindTargets.
        let adoptRes = await store.requestMCPAdoptPlan(server: observedConflict, bindTargets: ["gemini"])
        XCTAssertFalse(adoptRes)
        XCTAssertEqual(store.pendingMCPDriftAdoptServer?.id, "shared-srv")
        XCTAssertEqual(store.pendingMCPDriftAdoptBindTargets, ["gemini"])

        // 3. Apply failure propagates readable error message without dismissing plan.
        store.pendingMCPPlan = SkillPlanDTO(
            id: "plan-stale",
            mcpServerId: "shared-srv",
            kind: "mcp_bind",
            mcp: MCPPlanContextDTO(serverId: "shared-srv", affectedHarnesses: ["gemini"], fileDiffs: []),
            canApply: true
        )
        let applied = await store.applyPendingMCPPlan()
        XCTAssertFalse(applied)
        XCTAssertEqual(
            store.mcpError,
            L10n.mcpErrorMessage(code: "stale_content", locale: .zh)
        )
        XCTAssertEqual(store.mcpPlanError, store.mcpError)
        XCTAssertNil(store.toastMessage, "Plan apply error inside sheet must not also spawn duplicate bottom toast")
        XCTAssertNotNil(store.pendingMCPPlan)
    }

    // MARK: - Stage 3-B Phase 2 MCP Protocol Probe & 0600 Secret Vault Flows

    func testMCPProbeSuccessFailureAndLastProbeSync() async {
        let mockClient = MockAPIClient()
        let initialProbe = MCPProbeResultDTO(
            serverId: "codegraph",
            ok: true,
            reachable: true,
            status: "ok",
            latencyMs: 88,
            protocolVersion: "2025-03-26",
            toolCount: 12,
            tools: [MCPProbeToolSummaryDTO(name: "codegraph_search", description: "Search symbols")],
            probedAt: "2026-12-19T11:30:00Z"
        )
        let serverWithCachedProbe = MCPServerItemDTO(
            id: "codegraph",
            name: "codegraph",
            transport: "stdio",
            command: "codegraph",
            args: ["serve"],
            managementState: "managed",
            ownershipClass: "portable",
            bindings: ["codex": true],
            health: "healthy",
            healthNote: "ok",
            issues: [],
            lastProbe: initialProbe
        )
        mockClient.mcpResult = .success(
            MCPListResponseDTO(servers: [serverWithCachedProbe], summary: MCPSummaryDTO(total: 1, healthy: 1, managed: 1))
        )

        mockClient.mcpProbeHandler = { id, _, _ in
            if id == "codegraph" {
                return MCPProbeResultDTO(
                    serverId: id,
                    ok: true,
                    reachable: true,
                    status: "ok",
                    latencyMs: 120,
                    protocolVersion: "2025-03-26",
                    toolCount: 229,
                    tools: [
                        MCPProbeToolSummaryDTO(name: "search_nodes", description: "AST search"),
                        MCPProbeToolSummaryDTO(name: "trace_callers", description: "Call graph trace"),
                    ],
                    toolsTruncated: true,
                    probedAt: "2026-12-19T11:45:00Z"
                )
            }
            return MCPProbeResultDTO(
                serverId: id,
                ok: false,
                reachable: false,
                status: "auth_error",
                latencyMs: 42,
                toolCount: 0,
                tools: [],
                errorMessage: "HTTP 401 unauthorized",
                probedAt: "2026-12-19T11:46:00Z"
            )
        }

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.loadMCPServers()
        XCTAssertEqual(store.probeResult(for: serverWithCachedProbe)?.latencyMs, 88)

        let fresh = await store.probeMCPServer(id: "codegraph")
        XCTAssertFalse(store.probingMCPServerIDs.contains("codegraph"))
        XCTAssertEqual(fresh?.toolCount, 229)
        XCTAssertEqual(store.mcpProbeResults["codegraph"]?.tools.count, 2)
        XCTAssertTrue(store.toastMessage?.contains("229") == true)

        let failed = await store.probeMCPServer(id: "remote-auth")
        XCTAssertEqual(failed?.status, "auth_error")
        XCTAssertFalse(failed?.isHealthy ?? true)
        XCTAssertEqual(store.mcpProbeResults["remote-auth"]?.errorMessage, "HTTP 401 unauthorized")
    }

    func testMCPSecretVaultCRUDAnd409SecretInUseHandling() async {
        let mockClient = MockAPIClient()
        let githubSecret = MCPSecretMetadataDTO(
            name: "GITHUB_TOKEN",
            description: "GitHub MCP token",
            referencedBy: ["github"],
            updatedAt: "2026-12-19T12:00:00Z"
        )
        let tempSecret = MCPSecretMetadataDTO(
            name: "TEMP_KEY",
            description: nil,
            referencedBy: [],
            updatedAt: "2026-12-19T12:01:00Z"
        )
        mockClient.mcpSecretsResult = .success(
            MCPSecretsResponseDTO(
                vaultPath: "/sandbox/sk/secrets/mcp_secrets.json",
                permissionsOk: true,
                secrets: [githubSecret, tempSecret]
            )
        )
        mockClient.mcpDeleteSecretHandler = { name in
            if name == "GITHUB_TOKEN" {
                throw APIError.httpStatus(
                    409,
                    #"{"error":{"code":"secret_in_use","message":"Secret is still referenced by managed MCP servers and cannot be deleted","detail":"github"}}"#
                )
            }
            return DeleteMCPSecretResponseDTO(deleted: true, name: name)
        }

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        await store.loadMCPSecrets()
        XCTAssertTrue(store.mcpSecretsPermissionsOK)
        XCTAssertEqual(store.mcpSecrets.count, 2)

        // Empty validation fails locally without calling API
        let invalidSave = await store.saveMCPSecret(name: " ", value: "")
        XCTAssertFalse(invalidSave)
        XCTAssertNotNil(store.mcpSecretsError)
        XCTAssertFalse(mockClient.recordedCalls.contains(where: { $0.hasPrefix("upsertMCPSecret:") }))

        // Valid save calls PUT and refreshes vault
        let saved = await store.saveMCPSecret(name: "LINEAR_KEY", value: "lin_api_123", description: "Linear")
        XCTAssertTrue(saved)
        XCTAssertNil(store.mcpSecretsError)
        XCTAssertTrue(mockClient.recordedCalls.contains("upsertMCPSecret:LINEAR_KEY"))

        // Deleting referenced secret surfaces 409 secret_in_use clearly
        let blockedDelete = await store.deleteMCPSecret(name: "GITHUB_TOKEN")
        XCTAssertFalse(blockedDelete)
        XCTAssertFalse(store.deletingMCPSecretNames.contains("GITHUB_TOKEN"))
        XCTAssertTrue(store.mcpSecretsError?.contains("GITHUB_TOKEN") == true)
        XCTAssertTrue(store.mcpSecretsError?.contains("github") == true)

        // Deleting unreferenced secret succeeds
        let deleted = await store.deleteMCPSecret(name: "TEMP_KEY")
        XCTAssertTrue(deleted)
        XCTAssertNil(store.mcpSecretsError)
        XCTAssertTrue(mockClient.recordedCalls.contains("deleteMCPSecret:TEMP_KEY"))
    }

    func testMCPUnadoptedDriftedGuidedAdoptErrorLocalizationAndToastTone() async {
        let mockClient = MockAPIClient()
        let unadoptedDrifted = makeMCPServer(
            id: "rea",
            adopted: false,
            managementState: "drifted",
            bindings: ["codex": true, "antigravity": true, "gemini": false],
            harnessStates: ["codex": "unmanaged", "antigravity": "unmanaged", "gemini": "disabled"],
            health: "drift"
        )
        XCTAssertFalse(unadoptedDrifted.isAdopted)
        XCTAssertFalse(unadoptedDrifted.isManaged)
        XCTAssertTrue(unadoptedDrifted.isUnadoptedDrifted)
        XCTAssertFalse(unadoptedDrifted.isManagedDrifted)

        let store = AppStore(apiClient: mockClient, userDefaults: defaults)
        store.mcpServers = [unadoptedDrifted]

        // 1. Tapping disabled Gemini pill on unadopted drifted MCP opens guided adopt chooser (never bind/sync)
        await store.handleMCPHarnessCapsuleTap(server: unadoptedDrifted, harness: "gemini")
        XCTAssertEqual(store.pendingMCPDriftAdoptServer?.id, "rea")
        XCTAssertEqual(store.pendingMCPDriftAdoptBindTargets, ["gemini"])
        XCTAssertEqual(store.pendingMCPDriftAdoptGuidance, "跨端同步前，请先选定主源并采纳到统一库存")
        XCTAssertTrue(mockClient.recordedCalls.isEmpty)

        // English locale guidance switches cleanly
        store.locale = .en
        await store.handleMCPHarnessCapsuleTap(server: unadoptedDrifted, harness: "gemini")
        XCTAssertEqual(
            store.pendingMCPDriftAdoptGuidance,
            "Choose a primary source and adopt into the canonical store before syncing across harnesses."
        )

        // 2. Submitting adopt with chosen source calls plans/adopt (not plans/sync)
        let adoptedOK = await store.requestMCPAdoptPlan(
            server: unadoptedDrifted,
            sourceHarness: "antigravity",
            alignOtherHarnesses: true,
            bindTargets: ["gemini"]
        )
        XCTAssertTrue(adoptedOK)
        XCTAssertNil(store.pendingMCPDriftAdoptServer)
        XCTAssertEqual(store.pendingMCPPlan?.kind, "mcp_adopt")
        XCTAssertTrue(mockClient.recordedCalls.contains("createMCPAdoptPlan:rea:targets=gemini"))
        XCTAssertFalse(mockClient.recordedCalls.contains(where: { $0.hasPrefix("createMCPSyncPlan:") }))

        // 3. Error inside DriftAdoptSheet stays in sheet error (no background mcpError, no duplicate toast)
        store.locale = .zh
        store.openMCPDriftAdoptSheet(server: unadoptedDrifted)
        mockClient.mcpSyncPlanHandler = { _, _ in
            throw APIError.httpStatus(
                409,
                #"{"error":{"code":"mcp_not_adopted","message":"MCP server must be adopted into canonical registry before binding"}}"#
            )
        }
        let syncFailed = await store.requestMCPSyncPlan(server: unadoptedDrifted, direction: "push_canonical", targetHarnesses: ["codex"])
        XCTAssertFalse(syncFailed)
        XCTAssertNotNil(store.mcpDriftAdoptError)
        XCTAssertFalse(store.mcpDriftAdoptError?.contains("MCP server must be adopted") ?? true)
        XCTAssertTrue(L10n.containsCJK(store.mcpDriftAdoptError ?? ""))
        XCTAssertNil(store.mcpError, "Sheet error must not also duplicate into workspace top banner")
        XCTAssertNil(store.toastMessage, "Sheet error must not also duplicate into bottom toast")

        // 4. Error toast tone is strictly .error (never .success green dot)
        mockClient.mcpProbeHandler = { id, _, _ in
            MCPProbeResultDTO(
                serverId: id,
                ok: false,
                reachable: false,
                status: "timeout",
                latencyMs: 5000,
                toolCount: 0,
                tools: [],
                errorMessage: "timed out",
                probedAt: "2026-12-19T12:00:00Z"
            )
        }
        _ = await store.probeMCPServer(id: "rea")
        XCTAssertNotNil(store.toastMessage)
        XCTAssertEqual(store.toastTone, .error)
        XCTAssertNotEqual(store.toastTone, .success)

        // 5. Scan failure sets mcpError once without spawning duplicate bottom toast
        store.toastMessage = nil
        mockClient.mcpScanResult = .failure(
            APIError.httpStatus(503, #"{"error":{"code":"service_unavailable","message":"MCP service unavailable"}}"#)
        )
        await store.scanMCPServers()
        XCTAssertEqual(store.mcpError, L10n.mcpErrorMessage(code: "service_unavailable", locale: .zh))
        XCTAssertNil(store.toastMessage)
    }
}
