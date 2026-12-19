import Foundation

// MARK: - Health & Overview

public struct HealthResponse: Decodable, Sendable {
    public let ok: Bool
    public let version: String
    public let service: String
    public let apiRevision: Int?
}

public struct OverviewCount: Decodable, Sendable {
    public let total: Int
    public let inUse: Int
    public let needsReview: Int
}

public struct OverviewServiceStatus: Decodable, Sendable {
    public let running: Bool
    public let version: String
    public let address: String?
    public let port: Int?
    public let recentScanAt: String?
    public let inventoryHealthy: Bool
    public let degradedModules: [String]?

    public init(
        running: Bool,
        version: String,
        address: String? = nil,
        port: Int? = nil,
        recentScanAt: String? = nil,
        inventoryHealthy: Bool,
        degradedModules: [String]? = nil
    ) {
        self.running = running
        self.version = version
        self.address = address
        self.port = port
        self.recentScanAt = recentScanAt
        self.inventoryHealthy = inventoryHealthy
        self.degradedModules = degradedModules
    }
}

public struct OverviewSummary: Decodable, Sendable {
    public let skills: OverviewCount
    public let slashCommands: OverviewCount
    public let mcpServers: OverviewCount
    public let harnessRoots: Int
    public let plugins: OverviewCount?
    public let rules: OverviewCount?
    public let hooks: OverviewCount?

    public init(
        skills: OverviewCount,
        slashCommands: OverviewCount,
        mcpServers: OverviewCount,
        harnessRoots: Int,
        plugins: OverviewCount? = nil,
        rules: OverviewCount? = nil,
        hooks: OverviewCount? = nil
    ) {
        self.skills = skills
        self.slashCommands = slashCommands
        self.mcpServers = mcpServers
        self.harnessRoots = harnessRoots
        self.plugins = plugins
        self.rules = rules
        self.hooks = hooks
    }
}

public struct OverviewQueue: Decodable, Identifiable, Sendable {
    public let kind: String
    public let label: String
    public let count: Int
    public let route: String
    public let description: String
    public var id: String { kind }
}

public struct OverviewHarness: Decodable, Identifiable, Sendable {
    public let id: String
    public let label: String
    public let enabled: Bool
    public let detected: Bool
}

public struct OverviewResponse: Decodable, Sendable {
    public let summary: OverviewSummary
    public let queues: [OverviewQueue]
    public let harnesses: [OverviewHarness]
    public let serviceStatus: OverviewServiceStatus?

    public init(
        summary: OverviewSummary,
        queues: [OverviewQueue],
        harnesses: [OverviewHarness],
        serviceStatus: OverviewServiceStatus? = nil
    ) {
        self.summary = summary
        self.queues = queues
        self.harnesses = harnesses
        self.serviceStatus = serviceStatus
    }
}

// MARK: - Clients

public struct ClientProductDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let name: String?
    public let installed: Bool?
}

public struct ClientListResponse: Decodable, Sendable {
    public let clients: [ClientProductDTO]?
}

// MARK: - Skills

public struct SkillBindingSummary: Decodable, Identifiable, Sendable {
    public let harness: String
    public let scope: String?
    public let bindingState: String?
    public let availabilityState: String?
    public let targetPath: String?
    public var id: String { "\(harness)-\(scope ?? "user")" }
    public var isEnabled: Bool { bindingState == "direct_enabled" || bindingState == "plugin_provided" }
}

public struct SkillDocumentDTO: Decodable, Sendable {
    public let path: String?
    public let raw: String?
}

public struct SkillProvenanceDTO: Decodable, Sendable {
    public let kind: String?
    public let evidenceKind: String?
    public let repositoryId: String?
    public let repositoryUrl: String?
    public let sourcePath: String?
    public let sourceUrl: String?
    public let repositoryLabel: String?
}

public struct SkillPhysicalLocationDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let path: String
}

public struct SkillItemDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let name: String
    public let description: String?
    public let managementState: String?
    public let version: String?
    public let contentHash: String?
    public let originPluginId: String?
    public let repositoryLabel: String?
    public let repositoryUrl: String?
    public let upstreamState: String?
    public let customizationState: String?
    public let customGroup: String?
    public let provenance: SkillProvenanceDTO?
    public let document: SkillDocumentDTO?
    public let physicalLocations: [SkillPhysicalLocationDTO]?
    public let bindings: [SkillBindingSummary]?
}

public struct SkillSourceDTO: Decodable, Sendable {
    public let id: String
    public let name: String?
    public let label: String?
    public let kind: String?
    public let repository: String?
    public let repositoryUrl: String?

    public init(
        id: String,
        name: String?,
        label: String?,
        kind: String?,
        repository: String?,
        repositoryUrl: String?
    ) {
        self.id = id
        self.name = name
        self.label = label
        self.kind = kind
        self.repository = repository
        self.repositoryUrl = repositoryUrl
    }

    public var displayName: String { name ?? label ?? repository ?? id }
}

public struct SkillSourceGroupDTO: Decodable, Identifiable, Sendable {
    public let source: SkillSourceDTO
    public let skills: [SkillItemDTO]

    public init(source: SkillSourceDTO, skills: [SkillItemDTO]) {
        self.source = source
        self.skills = skills
    }

    public var id: String { source.id }
    public var label: String { source.displayName }
}

public struct SkillListResponse: Decodable, Sendable {
    public let sourceGroups: [SkillSourceGroupDTO]?
}

public struct SkillPlanActionDTO: Decodable, Identifiable, Sendable {
    public let kind: String?
    public let description: String?
    public let sourcePath: String?
    public let targetPath: String?
    public let summary: String?
    public var id: String { "\(kind ?? "act")-\(targetPath ?? UUID().uuidString)" }

    public init(
        kind: String? = nil,
        description: String? = nil,
        sourcePath: String? = nil,
        targetPath: String? = nil,
        summary: String? = nil
    ) {
        self.kind = kind
        self.description = description
        self.sourcePath = sourcePath
        self.targetPath = targetPath
        self.summary = summary
    }
}

public struct SkillFileChangeDTO: Decodable, Identifiable, Sendable {
    public let kind: String
    public let path: String
    public var id: String { "\(kind):\(path)" }
}

public struct SkillPlanConflictDTO: Decodable, Identifiable, Sendable {
    public let code: String?
    public let message: String?
    public let path: String
    public let reason: String?
    public var id: String { "\(code ?? "conflict"):\(path)" }

    public init(
        code: String? = nil,
        message: String? = nil,
        path: String,
        reason: String? = nil
    ) {
        self.code = code
        self.message = message
        self.path = path
        self.reason = reason
    }
}

public struct MCPFileDiffDTO: Decodable, Identifiable, Sendable, Equatable {
    public let harness: String?
    public let path: String
    public let kind: String
    public let unifiedDiff: String

    public var id: String { "\(harness ?? "file"):\(path):\(kind)" }

    public init(harness: String? = nil, path: String, kind: String, unifiedDiff: String) {
        self.harness = harness
        self.path = path
        self.kind = kind
        self.unifiedDiff = unifiedDiff
    }
}

public struct MCPPlanContextDTO: Decodable, Sendable, Equatable {
    public let serverId: String
    public let sourceHarness: String?
    public let direction: String?
    public let scope: String?
    public let alignOtherHarnesses: Bool?
    public let affectedHarnesses: [String]
    public let bindTargets: [String]?
    public let fileDiffs: [MCPFileDiffDTO]

    private enum CodingKeys: String, CodingKey {
        case serverId, sourceHarness, direction, scope, alignOtherHarnesses, affectedHarnesses, bindTargets, fileDiffs
    }

    public init(
        serverId: String,
        sourceHarness: String? = nil,
        direction: String? = nil,
        scope: String? = nil,
        alignOtherHarnesses: Bool? = nil,
        affectedHarnesses: [String] = [],
        bindTargets: [String]? = nil,
        fileDiffs: [MCPFileDiffDTO] = []
    ) {
        self.serverId = serverId
        self.sourceHarness = sourceHarness
        self.direction = direction
        self.scope = scope
        self.alignOtherHarnesses = alignOtherHarnesses
        self.affectedHarnesses = affectedHarnesses
        self.bindTargets = bindTargets
        self.fileDiffs = fileDiffs
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.serverId = try c.decode(String.self, forKey: .serverId)
        self.sourceHarness = try c.decodeIfPresent(String.self, forKey: .sourceHarness)
        self.direction = try c.decodeIfPresent(String.self, forKey: .direction)
        self.scope = try c.decodeIfPresent(String.self, forKey: .scope)
        self.alignOtherHarnesses = try c.decodeIfPresent(Bool.self, forKey: .alignOtherHarnesses)
        self.affectedHarnesses = try c.decodeIfPresent([String].self, forKey: .affectedHarnesses) ?? []
        self.bindTargets = try c.decodeIfPresent([String].self, forKey: .bindTargets)
        self.fileDiffs = try c.decodeIfPresent([MCPFileDiffDTO].self, forKey: .fileDiffs) ?? []
    }
}

public struct SkillPlanDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let skillId: String?
    public let pluginId: String?
    public let mcpServerId: String?
    public let rollbackOperationId: String?
    public let kind: String
    public let status: String?
    public let sourcePath: String?
    public let targetPath: String?
    public let targetRevision: String?
    public let updateStrategy: String?
    public let fileChanges: [SkillFileChangeDTO]?
    public let risks: [String]?
    public let conflicts: [SkillPlanConflictDTO]?
    public let actions: [SkillPlanActionDTO]?
    public let mcp: MCPPlanContextDTO?
    public let canApply: Bool
    public let createdAt: String?
    public let expiresAt: String?

    public var isMCPPlan: Bool {
        kind.hasPrefix("mcp_") || mcp != nil || mcpServerId != nil
    }

    public func isExpired(referenceDate: Date = Date()) -> Bool {
        guard let expiresAt, !expiresAt.isEmpty else { return false }
        if let parsed = Self.parseISO8601Date(expiresAt) {
            return parsed < referenceDate
        }
        return false
    }

    private static func parseISO8601Date(_ raw: String) -> Date? {
        let fractional = ISO8601DateFormatter()
        fractional.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        if let d = fractional.date(from: raw) {
            return d
        }
        let standard = ISO8601DateFormatter()
        standard.formatOptions = [.withInternetDateTime]
        return standard.date(from: raw)
    }

    public init(
        id: String,
        skillId: String? = nil,
        pluginId: String? = nil,
        mcpServerId: String? = nil,
        rollbackOperationId: String? = nil,
        kind: String,
        status: String? = nil,
        sourcePath: String? = nil,
        targetPath: String? = nil,
        targetRevision: String? = nil,
        updateStrategy: String? = nil,
        fileChanges: [SkillFileChangeDTO]? = nil,
        risks: [String]? = nil,
        conflicts: [SkillPlanConflictDTO]? = nil,
        actions: [SkillPlanActionDTO]? = nil,
        mcp: MCPPlanContextDTO? = nil,
        canApply: Bool,
        createdAt: String? = nil,
        expiresAt: String? = nil
    ) {
        self.id = id
        self.skillId = skillId
        self.pluginId = pluginId
        self.mcpServerId = mcpServerId
        self.rollbackOperationId = rollbackOperationId
        self.kind = kind
        self.status = status
        self.sourcePath = sourcePath
        self.targetPath = targetPath
        self.targetRevision = targetRevision
        self.updateStrategy = updateStrategy
        self.fileChanges = fileChanges
        self.risks = risks
        self.conflicts = conflicts
        self.actions = actions
        self.mcp = mcp
        self.canApply = canApply
        self.createdAt = createdAt
        self.expiresAt = expiresAt
    }
}

public struct PlanApplyResponse: Decodable, Sendable {
    public let operationId: String?
    public let planId: String?
    public let status: String?
    public let applied: Bool?
    public let rolledBack: Bool?
    public let completedAt: String?
    public let mcpSnapshot: MCPListResponseDTO?

    public init(
        operationId: String? = nil,
        planId: String? = nil,
        status: String? = nil,
        applied: Bool? = nil,
        rolledBack: Bool? = nil,
        completedAt: String? = nil,
        mcpSnapshot: MCPListResponseDTO? = nil
    ) {
        self.operationId = operationId
        self.planId = planId
        self.status = status
        self.applied = applied
        self.rolledBack = rolledBack
        self.completedAt = completedAt
        self.mcpSnapshot = mcpSnapshot
    }
}

// MARK: - Plugins

public struct PluginComponentDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let name: String
    public let kind: String
    public let relativePath: String
    public let contentHash: String?

    public var type: String { kind }
}

public struct PluginCapabilitiesDTO: Decodable, Sendable {
    public let discover: Bool?
    public let remove: Bool?
    public let updateMode: String?
    public let enableDisable: Bool?
    public let hotReload: Bool?
    public let scope: String?
}

public struct PluginDiagnosticDTO: Decodable, Identifiable, Sendable {
    public let code: String
    public let message: String
    public let detail: String?
    public var id: String { code + message }
}

public struct PluginRecordDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let name: String
    public let description: String?
    public let selector: String?
    public let marketplaceName: String?
    public let sourceKind: String?
    public let sourcePath: String?
    public let runtimePath: String?
    public let installedVersion: String?
    public let availableVersion: String?
    public let contentHash: String?
    public let installationState: String?
    public let enabledState: String?
    public let updateState: String?
    public let healthState: String?
    public let actions: [String]?
    public let capabilities: PluginCapabilitiesDTO?
    public let components: [PluginComponentDTO]?
    public let diagnostics: [PluginDiagnosticDTO]?

    public var computedActions: [String] {
        if let explicit = actions, !explicit.isEmpty { return explicit }
        var result: [String] = ["view"]
        guard installationState == nil || installationState == "installed" else { return result }
        if capabilities?.enableDisable == true {
            if enabledState == "enabled" { result.append("disable") }
            if enabledState == "disabled" { result.append("enable") }
        }
        if updateState == "update_available", capabilities?.updateMode == "reinstall", capabilities?.remove == true {
            result.append("update")
        }
        if capabilities?.remove == true {
            result.append("uninstall")
        }
        return result
    }
}

public struct PluginSourceGroupDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let label: String?
    public let name: String?
    public let plugins: [PluginRecordDTO]
}

public struct PluginSnapshotResponse: Decodable, Sendable {
    public let sourceGroups: [PluginSourceGroupDTO]?
    public let plugins: [PluginRecordDTO]?

    public var allPlugins: [PluginRecordDTO] {
        if let groups = sourceGroups, !groups.isEmpty {
            return groups.flatMap(\.plugins)
        }
        return plugins ?? []
    }
}

public struct PluginOperationEventDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let kind: String?
    public let message: String
    public let path: String?
}

public struct PluginOperationRecordDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let pluginId: String?
    public let kind: String
    public let status: String
    public let startedAt: String?
    public let events: [PluginOperationEventDTO]?
}

public struct PluginOperationListResponse: Decodable, Sendable {
    public let operations: [PluginOperationRecordDTO]?
}

// MARK: - AI Tools

public struct ToolDefinitionDTO: Decodable, Sendable {
    public let id: String
    public let name: String
    public let description: String?
    public let managementMode: String?
    public let officialDocs: String?
}

public struct ToolAssetCountsDTO: Decodable, Sendable {
    public let skills: Int?
    public let mcpServers: Int?
    public let slashCommands: Int?
    public let plugins: Int?
}

public struct ToolDiagnosticDTO: Decodable, Identifiable, Sendable {
    public let code: String
    public let message: String
    public let detail: String?
    public var id: String { code + message }
}

public struct ToolSnapshotDTO: Decodable, Identifiable, Sendable {
    public let definition: ToolDefinitionDTO
    public let installState: String?
    public let healthState: String?
    public let updateState: String?
    public let currentVersion: String?
    public let latestVersion: String?
    public let installChannel: String?
    public let installScope: String?
    public let executablePath: String?
    public let resolvedExecutablePath: String?
    public let alternatePaths: [String]?
    public let detectedAt: String?
    public let assetCounts: ToolAssetCountsDTO?
    public let diagnostics: [ToolDiagnosticDTO]?

    public var id: String { definition.id }
}

public struct ToolSettingsDTO: Decodable, Sendable, Equatable {
    public let npmRegistryMode: String
    public let customNpmRegistry: String?
    public let fallbackToOfficial: Bool
    public let effectiveNpmRegistry: String
    public let systemNpmRegistry: String?
    public let officialNpmRegistry: String
}

public struct ToolSettingsUpdateBody: Encodable, Sendable {
    public let npmRegistryMode: String
    public let customNpmRegistry: String
    public let fallbackToOfficial: Bool

    public init(npmRegistryMode: String, customNpmRegistry: String, fallbackToOfficial: Bool) {
        self.npmRegistryMode = npmRegistryMode
        self.customNpmRegistry = customNpmRegistry
        self.fallbackToOfficial = fallbackToOfficial
    }
}

// MARK: - Application Settings & Doctor

public struct GeneralSettingsDTO: Decodable, Sendable, Equatable {
    public let locale: String
    public let theme: String
    public let autoCheckUpdates: Bool
    public let openBrowserOnStart: Bool
    public let scanOnStartup: Bool
    public let onboardingDoctorCompleted: Bool

    public init(
        locale: String,
        theme: String,
        autoCheckUpdates: Bool,
        openBrowserOnStart: Bool,
        scanOnStartup: Bool,
        onboardingDoctorCompleted: Bool
    ) {
        self.locale = locale
        self.theme = theme
        self.autoCheckUpdates = autoCheckUpdates
        self.openBrowserOnStart = openBrowserOnStart
        self.scanOnStartup = scanOnStartup
        self.onboardingDoctorCompleted = onboardingDoctorCompleted
    }
}

public struct GeneralSettingsPatchBody: Encodable, Sendable {
    public let locale: String?
    public let theme: String?
    public let autoCheckUpdates: Bool?
    public let openBrowserOnStart: Bool?
    public let scanOnStartup: Bool?
    public let onboardingDoctorCompleted: Bool?

    public init(
        locale: String? = nil,
        theme: String? = nil,
        autoCheckUpdates: Bool? = nil,
        openBrowserOnStart: Bool? = nil,
        scanOnStartup: Bool? = nil,
        onboardingDoctorCompleted: Bool? = nil
    ) {
        self.locale = locale
        self.theme = theme
        self.autoCheckUpdates = autoCheckUpdates
        self.openBrowserOnStart = openBrowserOnStart
        self.scanOnStartup = scanOnStartup
        self.onboardingDoctorCompleted = onboardingDoctorCompleted
    }
}

public struct HarnessSettingDTO: Decodable, Identifiable, Sendable, Equatable {
    public let id: String
    public let label: String
    public let enabled: Bool
    public let customPath: String?
    public let defaultPath: String

    public init(id: String, label: String, enabled: Bool, customPath: String?, defaultPath: String) {
        self.id = id
        self.label = label
        self.enabled = enabled
        self.customPath = customPath
        self.defaultPath = defaultPath
    }
}

public struct HarnessSettingPatchBody: Encodable, Sendable {
    public let id: String
    public let enabled: Bool?
    public let customPath: String?

    public init(id: String, enabled: Bool? = nil, customPath: String? = nil) {
        self.id = id
        self.enabled = enabled
        self.customPath = customPath
    }
}

public struct BackupPolicyDTO: Decodable, Sendable, Equatable {
    public let autoBackup: Bool
    public let confirmBeforeApply: Bool
    public let retentionDays: Int
    public let maxBackups: Int

    public init(autoBackup: Bool, confirmBeforeApply: Bool, retentionDays: Int, maxBackups: Int) {
        self.autoBackup = autoBackup
        self.confirmBeforeApply = confirmBeforeApply
        self.retentionDays = retentionDays
        self.maxBackups = maxBackups
    }
}

public struct BackupPolicyPatchBody: Encodable, Sendable {
    public let autoBackup: Bool?
    public let confirmBeforeApply: Bool?
    public let retentionDays: Int?
    public let maxBackups: Int?

    public init(
        autoBackup: Bool? = nil,
        confirmBeforeApply: Bool? = nil,
        retentionDays: Int? = nil,
        maxBackups: Int? = nil
    ) {
        self.autoBackup = autoBackup
        self.confirmBeforeApply = confirmBeforeApply
        self.retentionDays = retentionDays
        self.maxBackups = maxBackups
    }
}

public struct StoragePathsDTO: Decodable, Sendable, Equatable {
    public let dataDir: String
    public let sharedSkillsDir: String
    public let pluginPackagesDir: String
    public let pluginInstallationsDir: String
    public let manifestDir: String
    public let backupDir: String
    public let databaseFile: String
    public let marketplaceCacheDir: String
    public let logFile: String
    public let settingsFile: String

    public init(
        dataDir: String,
        sharedSkillsDir: String,
        pluginPackagesDir: String,
        pluginInstallationsDir: String,
        manifestDir: String,
        backupDir: String,
        databaseFile: String,
        marketplaceCacheDir: String,
        logFile: String,
        settingsFile: String
    ) {
        self.dataDir = dataDir
        self.sharedSkillsDir = sharedSkillsDir
        self.pluginPackagesDir = pluginPackagesDir
        self.pluginInstallationsDir = pluginInstallationsDir
        self.manifestDir = manifestDir
        self.backupDir = backupDir
        self.databaseFile = databaseFile
        self.marketplaceCacheDir = marketplaceCacheDir
        self.logFile = logFile
        self.settingsFile = settingsFile
    }
}

public struct AppSettingsResponseDTO: Decodable, Sendable, Equatable {
    public let general: GeneralSettingsDTO
    public let harnesses: [HarnessSettingDTO]
    public let backup: BackupPolicyDTO
    public let storage: StoragePathsDTO
    public let tools: ToolSettingsDTO?
    public let updatedAt: String?

    public init(
        general: GeneralSettingsDTO,
        harnesses: [HarnessSettingDTO],
        backup: BackupPolicyDTO,
        storage: StoragePathsDTO,
        tools: ToolSettingsDTO? = nil,
        updatedAt: String? = nil
    ) {
        self.general = general
        self.harnesses = harnesses
        self.backup = backup
        self.storage = storage
        self.tools = tools
        self.updatedAt = updatedAt
    }
}

public struct AppSettingsUpdateBody: Encodable, Sendable {
    public let general: GeneralSettingsPatchBody?
    public let harnesses: [HarnessSettingPatchBody]?
    public let backup: BackupPolicyPatchBody?
    public let tools: ToolSettingsUpdateBody?

    public init(
        general: GeneralSettingsPatchBody? = nil,
        harnesses: [HarnessSettingPatchBody]? = nil,
        backup: BackupPolicyPatchBody? = nil,
        tools: ToolSettingsUpdateBody? = nil
    ) {
        self.general = general
        self.harnesses = harnesses
        self.backup = backup
        self.tools = tools
    }
}

public struct DoctorPlatformInfoDTO: Decodable, Sendable, Equatable {
    public let os: String
    public let arch: String

    public init(os: String, arch: String) {
        self.os = os
        self.arch = arch
    }
}

public struct DoctorServiceInfoDTO: Decodable, Sendable, Equatable {
    public let name: String
    public let status: String
    public let version: String
    public let apiRevision: Int
    public let pid: Int

    public init(name: String, status: String, version: String, apiRevision: Int, pid: Int) {
        self.name = name
        self.status = status
        self.version = version
        self.apiRevision = apiRevision
        self.pid = pid
    }
}

public struct DoctorSummaryDTO: Decodable, Sendable, Equatable {
    public let overallStatus: String
    public let total: Int
    public let healthy: Int
    public let warnings: Int
    public let errors: Int
    public let notInstalled: Int
    public let disabled: Int

    public init(
        overallStatus: String,
        total: Int,
        healthy: Int,
        warnings: Int,
        errors: Int,
        notInstalled: Int,
        disabled: Int
    ) {
        self.overallStatus = overallStatus
        self.total = total
        self.healthy = healthy
        self.warnings = warnings
        self.errors = errors
        self.notInstalled = notInstalled
        self.disabled = disabled
    }
}

public struct HarnessDiagnosticDTO: Decodable, Identifiable, Sendable, Equatable {
    public let id: String
    public let label: String
    public let enabled: Bool
    public let installed: Bool
    public let status: String
    public let assetPath: String
    public let configPath: String
    public let usingCustomPath: Bool
    public let exists: Bool
    public let readable: Bool
    public let writable: Bool
    public let message: String
    public let remediation: String?

    public init(
        id: String,
        label: String,
        enabled: Bool,
        installed: Bool,
        status: String,
        assetPath: String,
        configPath: String,
        usingCustomPath: Bool,
        exists: Bool,
        readable: Bool,
        writable: Bool,
        message: String,
        remediation: String? = nil
    ) {
        self.id = id
        self.label = label
        self.enabled = enabled
        self.installed = installed
        self.status = status
        self.assetPath = assetPath
        self.configPath = configPath
        self.usingCustomPath = usingCustomPath
        self.exists = exists
        self.readable = readable
        self.writable = writable
        self.message = message
        self.remediation = remediation
    }
}

public struct StorageDiagnosticDTO: Decodable, Identifiable, Sendable, Equatable {
    public let id: String
    public let label: String
    public let kind: String
    public let path: String
    public let status: String
    public let exists: Bool
    public let readable: Bool
    public let writable: Bool
    public let message: String
    public let remediation: String?

    public init(
        id: String,
        label: String,
        kind: String,
        path: String,
        status: String,
        exists: Bool,
        readable: Bool,
        writable: Bool,
        message: String,
        remediation: String? = nil
    ) {
        self.id = id
        self.label = label
        self.kind = kind
        self.path = path
        self.status = status
        self.exists = exists
        self.readable = readable
        self.writable = writable
        self.message = message
        self.remediation = remediation
    }
}

public struct DoctorReportDTO: Decodable, Sendable, Equatable {
    public let checkedAt: String
    public let version: String
    public let platform: DoctorPlatformInfoDTO
    public let service: DoctorServiceInfoDTO
    public let summary: DoctorSummaryDTO
    public let harnesses: [HarnessDiagnosticDTO]
    public let storage: [StorageDiagnosticDTO]
    public let sanitizedReport: String

    public init(
        checkedAt: String,
        version: String,
        platform: DoctorPlatformInfoDTO,
        service: DoctorServiceInfoDTO,
        summary: DoctorSummaryDTO,
        harnesses: [HarnessDiagnosticDTO],
        storage: [StorageDiagnosticDTO],
        sanitizedReport: String
    ) {
        self.checkedAt = checkedAt
        self.version = version
        self.platform = platform
        self.service = service
        self.summary = summary
        self.harnesses = harnesses
        self.storage = storage
        self.sanitizedReport = sanitizedReport
    }
}

public struct ToolListResponse: Decodable, Sendable {
    public let tools: [ToolSnapshotDTO]?
}

public struct ToolActionAcceptedDTO: Decodable, Sendable {
    public let operationId: String
    public let status: String?
}

public struct ToolOperationFailureDTO: Decodable, Sendable {
    public let code: String
    public let message: String
    public let detail: String?
}

public struct ToolOperationDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let toolId: String?
    public let action: String?
    public let status: String
    public let startedAt: String?
    public let completedAt: String?
    public let finishedAt: String?
    public let output: String?
    public let summary: String?
    public let failure: ToolOperationFailureDTO?
}

public struct ToolOperationStreamEventDTO: Decodable, Sendable {
    public let type: String
    public let status: String?
    public let stream: String?
    public let data: String?
    public let occurredAt: String?
}

public struct ToolOperationListResponse: Decodable, Sendable {
    public let operations: [ToolOperationDTO]?
}

// MARK: - Marketplace

public struct MarketplaceSkillItemDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let name: String
    public let description: String?
    public let repository: String?
    public let catalogUrl: String?
    public let installationStatus: String?
    public let localSkillId: String?
    public let stars: Int?
    public let installs: Int?
}

public struct MarketplaceSkillPageResponse: Decodable, Sendable {
    public let items: [MarketplaceSkillItemDTO]?
}

public struct MarketplaceSkillFileDTO: Decodable, Sendable {
    public let path: String
    public let size: Int?
}

public struct MarketplaceResolvedDTO: Decodable, Sendable {
    public let repository: String?
    public let repositoryUrl: String?
    public let sourceUrl: String?
    public let sourcePath: String?
    public let revision: String?
    public let contentHash: String?
    public let document: String?
    public let files: [MarketplaceSkillFileDTO]?
    public let totalBytes: Int?
}

public struct MarketplaceSkillDetailResponse: Decodable, Sendable {
    public let item: MarketplaceSkillItemDTO
    public let resolved: MarketplaceResolvedDTO?
}

public struct MarketplaceInstallIntentResponse: Decodable, Sendable {
    public let id: String
}

// MARK: - Operations & Application Logs

public struct OperationEventDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let operationId: String?
    public let kind: String
    public let message: String
    public let succeeded: Bool?
    public let occurredAt: String?
    public let path: String?
}

public struct OperationRecordDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let planId: String?
    public let skillId: String?
    public let pluginId: String?
    public let mcpServerId: String?
    public let kind: String?
    public let status: String
    public let rolledBack: Bool?
    public let backupPath: String?
    public let canRollback: Bool?
    public let backupId: String?
    public let startedAt: String?
    public let completedAt: String?
    public let summary: String?
    public let events: [OperationEventDTO]?

    public init(
        id: String,
        planId: String? = nil,
        skillId: String? = nil,
        pluginId: String? = nil,
        mcpServerId: String? = nil,
        kind: String? = nil,
        status: String,
        rolledBack: Bool? = nil,
        backupPath: String? = nil,
        canRollback: Bool? = nil,
        backupId: String? = nil,
        startedAt: String? = nil,
        completedAt: String? = nil,
        summary: String? = nil,
        events: [OperationEventDTO]? = nil
    ) {
        self.id = id
        self.planId = planId
        self.skillId = skillId
        self.pluginId = pluginId
        self.mcpServerId = mcpServerId
        self.kind = kind
        self.status = status
        self.rolledBack = rolledBack
        self.backupPath = backupPath
        self.canRollback = canRollback
        self.backupId = backupId
        self.startedAt = startedAt
        self.completedAt = completedAt
        self.summary = summary
        self.events = events
    }
}

public struct OperationListResponse: Decodable, Sendable {
    public let operations: [OperationRecordDTO]?
}

public struct ApplicationLogEntryDTO: Decodable, Identifiable, Sendable {
    public let timestamp: String
    public let level: String
    public let module: String
    public let message: String
    public var id: String { "\(timestamp)-\(module)-\(message.prefix(24))" }
}

public struct ApplicationLogListResponse: Decodable, Sendable {
    public let entries: [ApplicationLogEntryDTO]?
}

// MARK: - Global Rules

public struct RuleItemDTO: Codable, Identifiable, Sendable {
    public let id: String
    public let scope: String
    public let harness: String?
    public let order: Int?
    public let title: String
    public let summary: String
    public let body: String
    public let targets: [String: Bool]
    public let updatedAt: String?

    public init(
        id: String,
        scope: String,
        harness: String?,
        order: Int?,
        title: String,
        summary: String,
        body: String,
        targets: [String: Bool],
        updatedAt: String?
    ) {
        self.id = id
        self.scope = scope
        self.harness = harness
        self.order = order
        self.title = title
        self.summary = summary
        self.body = body
        self.targets = targets
        self.updatedAt = updatedAt
    }
}

public struct DiscoveredRuleBlockDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let title: String
    public let status: String
    public let matchedRuleId: String?
    public let localText: String
    public let baseText: String?
}

public struct RuleTargetStatusDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let label: String
    public let path: String
    public let exists: Bool
    public let status: String
    public let needsSync: Bool?
    public let customOrder: Bool?
    public let effectiveOrder: [String]?
    public let note: String
    public let activeRuleCount: Int
    public let discoveredBlocks: [DiscoveredRuleBlockDTO]
}

public struct RulesSnapshotDTO: Decodable, Sendable {
    public let rules: [RuleItemDTO]
    public let targets: [RuleTargetStatusDTO]
}

public struct RuleDiffLineDTO: Decodable, Sendable {
    public let type: String
    public let text: String
}

public struct TargetDiffPreviewDTO: Decodable, Sendable {
    public let targetId: String
    public let label: String
    public let path: String
    public let status: String
    public let backupPath: String
    public let activeRuleCount: Int
    public let lines: [RuleDiffLineDTO]
}

public struct RuleAdoptDecisionBody: Encodable, Sendable {
    public let blockId: String
    public let title: String
    public let choice: String
    public let mergedText: String

    public init(blockId: String, title: String, choice: String, mergedText: String) {
        self.blockId = blockId
        self.title = title
        self.choice = choice
        self.mergedText = mergedText
    }
}

public struct RuleSyncResultDTO: Decodable, Sendable {
    public let syncedTargets: [String]
    public let backupDir: String
}

// MARK: - MCP Servers

public enum MCPHarness {
    public static let all: [String] = [
        "codex",
        "antigravity",
        "claude",
        "cursor",
        "opencode",
        "gemini",
    ]
}

public struct MCPIssueDTO: Decodable, Identifiable, Sendable, Equatable {
    public let harness: String
    public let configPath: String
    public let reason: String
    public let currentCommand: String?
    public let suggestedCommand: String?

    public var id: String { "\(harness):\(configPath):\(reason)" }

    public init(
        harness: String,
        configPath: String,
        reason: String,
        currentCommand: String? = nil,
        suggestedCommand: String? = nil
    ) {
        self.harness = harness
        self.configPath = configPath
        self.reason = reason
        self.currentCommand = currentCommand
        self.suggestedCommand = suggestedCommand
    }
}

public struct MCPRedactionSummaryDTO: Decodable, Sendable, Equatable {
    public let envCount: Int
    public let argCount: Int
    public let headerCount: Int
    public let urlRedacted: Bool

    public var totalRedacted: Int {
        envCount + argCount + headerCount + (urlRedacted ? 1 : 0)
    }

    public init(envCount: Int = 0, argCount: Int = 0, headerCount: Int = 0, urlRedacted: Bool = false) {
        self.envCount = envCount
        self.argCount = argCount
        self.headerCount = headerCount
        self.urlRedacted = urlRedacted
    }
}

public struct MCPVariantSnapshotDTO: Decodable, Identifiable, Sendable, Equatable {
    public let harness: String
    public let configPath: String
    public let transport: String
    public let command: String?
    public let args: [String]?
    public let url: String?
    public let maskedEnv: [String: String]?
    public let maskedHeaders: [String: String]?
    public let bindingState: String
    public let fingerprint: String
    public let diffSummary: String?

    public var id: String { harness }

    public var displayCommandLine: String {
        if let command, !command.isEmpty {
            let joinedArgs = (args ?? []).joined(separator: " ")
            return joinedArgs.isEmpty ? command : "\(command) \(joinedArgs)"
        }
        return url ?? "-"
    }

    public init(
        harness: String,
        configPath: String,
        transport: String,
        command: String? = nil,
        args: [String]? = nil,
        url: String? = nil,
        maskedEnv: [String: String]? = nil,
        maskedHeaders: [String: String]? = nil,
        bindingState: String,
        fingerprint: String,
        diffSummary: String? = nil
    ) {
        self.harness = harness
        self.configPath = configPath
        self.transport = transport
        self.command = command
        self.args = args
        self.url = url
        self.maskedEnv = maskedEnv
        self.maskedHeaders = maskedHeaders
        self.bindingState = bindingState
        self.fingerprint = fingerprint
        self.diffSummary = diffSummary
    }
}

public struct MCPServerItemDTO: Decodable, Identifiable, Sendable, Equatable {
    public let id: String
    public let name: String
    public let transport: String
    public let command: String?
    public let args: [String]?
    public let redactedCommand: String?
    public let redactedArgs: [String]?
    public let url: String?
    public let cwd: String?
    public let timeoutMs: Int?
    public let sourceType: String?
    public let sourceLabel: String?
    public let sourceDetail: String?
    public let adopted: Bool?
    public let managementState: String?
    public let ownershipClass: String?
    public let readonlyReason: String?
    public let originPluginId: String?
    public let originHarness: String?
    public let contentHash: String?
    public let configPaths: [String: String]?
    public let maskedEnv: [String: String]?
    public let maskedHeaders: [String: String]?
    public let secretRefs: [String]?
    public let redactionSummary: MCPRedactionSummaryDTO?
    public let bindings: [String: Bool]
    public let harnessStates: [String: String]?
    public let driftedHarnesses: [String]?
    public let variants: [String: MCPVariantSnapshotDTO]?
    public let health: String
    public let healthNote: String
    public let issues: [MCPIssueDTO]
    public let lastProbe: MCPProbeResultDTO?

    public var effectiveManagementState: String {
        managementState ?? "observed"
    }

    public var isExternalReadonly: Bool {
        effectiveManagementState == "external_readonly"
    }

    public var isAdopted: Bool {
        if let adopted {
            return adopted
        }
        let state = effectiveManagementState
        if state == "managed" || state == "disabled" {
            return true
        }
        if state == "observed" || state == "external_readonly" {
            return false
        }
        if let originHarness, !originHarness.isEmpty {
            return true
        }
        if let harnessStates, harnessStates.values.contains(where: { $0 == "synced" || $0 == "drifted" }) {
            return true
        }
        return false
    }

    public var isManaged: Bool {
        isAdopted
    }

    public var isUnadoptedDrifted: Bool {
        !isExternalReadonly && !isAdopted && isDrifted
    }

    public var isManagedDrifted: Bool {
        !isExternalReadonly && isAdopted && isDrifted
    }

    public var effectiveCommand: String? {
        if let redactedCommand, !redactedCommand.isEmpty {
            return redactedCommand
        }
        return command
    }

    public var effectiveArgs: [String] {
        redactedArgs ?? args ?? []
    }

    public var displayCommandLine: String {
        if let cmd = effectiveCommand, !cmd.isEmpty {
            let joinedArgs = effectiveArgs.joined(separator: " ")
            return joinedArgs.isEmpty ? cmd : "\(cmd) \(joinedArgs)"
        }
        if let url, !url.isEmpty {
            return url
        }
        return healthNote
    }

    public var effectiveDriftedHarnesses: [String] {
        if let driftedHarnesses, !driftedHarnesses.isEmpty {
            return driftedHarnesses
        }
        if let harnessStates {
            let drifted = MCPHarness.all.filter { harnessStates[$0] == "drifted" }
            if !drifted.isEmpty {
                return drifted
            }
        }
        if let variants, variants.count > 1 {
            let uniqueFingerprints = Set(variants.values.map(\.fingerprint).filter { !$0.isEmpty })
            if uniqueFingerprints.count > 1 {
                return MCPHarness.all.filter { variants[$0] != nil }
            }
        }
        return []
    }

    public var isDrifted: Bool {
        effectiveManagementState == "drifted" || health == "drift" || !effectiveDriftedHarnesses.isEmpty
    }

    public var hasMultiVariantConflict: Bool {
        guard let variants, variants.count > 1 else { return false }
        let uniqueFingerprints = Set(variants.values.map(\.fingerprint).filter { !$0.isEmpty })
        return uniqueFingerprints.count > 1
    }

    public var activeHarnessList: [String] {
        MCPHarness.all.filter { bindings[$0] == true || variants?[$0] != nil }
    }

    public func bindingState(for harness: String) -> String {
        if let explicit = harnessStates?[harness], !explicit.isEmpty {
            return explicit
        }
        let isBound = bindings[harness] ?? false
        if isExternalReadonly {
            return isBound ? "readonly_external" : "disabled"
        }
        if issues.contains(where: { $0.harness == harness }) {
            return "broken_path"
        }
        if effectiveDriftedHarnesses.contains(harness) {
            return "drifted"
        }
        if isBound {
            return effectiveManagementState == "observed" ? "unmanaged" : "synced"
        }
        return "disabled"
    }

    public init(
        id: String,
        name: String,
        transport: String,
        command: String? = nil,
        args: [String]? = nil,
        redactedCommand: String? = nil,
        redactedArgs: [String]? = nil,
        url: String? = nil,
        cwd: String? = nil,
        timeoutMs: Int? = nil,
        sourceType: String? = nil,
        sourceLabel: String? = nil,
        sourceDetail: String? = nil,
        adopted: Bool? = nil,
        managementState: String? = nil,
        ownershipClass: String? = nil,
        readonlyReason: String? = nil,
        originPluginId: String? = nil,
        originHarness: String? = nil,
        contentHash: String? = nil,
        configPaths: [String: String]? = nil,
        maskedEnv: [String: String]? = nil,
        maskedHeaders: [String: String]? = nil,
        secretRefs: [String]? = nil,
        redactionSummary: MCPRedactionSummaryDTO? = nil,
        bindings: [String: Bool] = [:],
        harnessStates: [String: String]? = nil,
        driftedHarnesses: [String]? = nil,
        variants: [String: MCPVariantSnapshotDTO]? = nil,
        health: String = "healthy",
        healthNote: String = "",
        issues: [MCPIssueDTO] = [],
        lastProbe: MCPProbeResultDTO? = nil
    ) {
        self.id = id
        self.name = name
        self.transport = transport
        self.command = command
        self.args = args
        self.redactedCommand = redactedCommand
        self.redactedArgs = redactedArgs
        self.url = url
        self.cwd = cwd
        self.timeoutMs = timeoutMs
        self.sourceType = sourceType
        self.sourceLabel = sourceLabel
        self.sourceDetail = sourceDetail
        self.adopted = adopted
        self.managementState = managementState
        self.ownershipClass = ownershipClass
        self.readonlyReason = readonlyReason
        self.originPluginId = originPluginId
        self.originHarness = originHarness
        self.contentHash = contentHash
        self.configPaths = configPaths
        self.maskedEnv = maskedEnv
        self.maskedHeaders = maskedHeaders
        self.secretRefs = secretRefs
        self.redactionSummary = redactionSummary
        self.bindings = bindings
        self.harnessStates = harnessStates
        self.driftedHarnesses = driftedHarnesses
        self.variants = variants
        self.health = health
        self.healthNote = healthNote
        self.issues = issues
        self.lastProbe = lastProbe
    }

    private enum CodingKeys: String, CodingKey {
        case id, name, transport, command, args, redactedCommand, redactedArgs, url, cwd, timeoutMs
        case sourceType, sourceLabel, sourceDetail, adopted, managementState, ownershipClass, readonlyReason
        case originPluginId, originHarness, contentHash, configPaths, maskedEnv, maskedHeaders, secretRefs
        case redactionSummary, bindings, harnessStates, driftedHarnesses, variants, health, healthNote, issues, lastProbe
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decode(String.self, forKey: .id)
        self.name = try c.decode(String.self, forKey: .name)
        self.transport = try c.decode(String.self, forKey: .transport)
        self.command = try c.decodeIfPresent(String.self, forKey: .command)
        self.args = try c.decodeIfPresent([String].self, forKey: .args)
        self.redactedCommand = try c.decodeIfPresent(String.self, forKey: .redactedCommand)
        self.redactedArgs = try c.decodeIfPresent([String].self, forKey: .redactedArgs)
        self.url = try c.decodeIfPresent(String.self, forKey: .url)
        self.cwd = try c.decodeIfPresent(String.self, forKey: .cwd)
        self.timeoutMs = try c.decodeIfPresent(Int.self, forKey: .timeoutMs)
        self.sourceType = try c.decodeIfPresent(String.self, forKey: .sourceType)
        self.sourceLabel = try c.decodeIfPresent(String.self, forKey: .sourceLabel)
        self.sourceDetail = try c.decodeIfPresent(String.self, forKey: .sourceDetail)
        self.adopted = try c.decodeIfPresent(Bool.self, forKey: .adopted)
        self.managementState = try c.decodeIfPresent(String.self, forKey: .managementState)
        self.ownershipClass = try c.decodeIfPresent(String.self, forKey: .ownershipClass)
        self.readonlyReason = try c.decodeIfPresent(String.self, forKey: .readonlyReason)
        self.originPluginId = try c.decodeIfPresent(String.self, forKey: .originPluginId)
        self.originHarness = try c.decodeIfPresent(String.self, forKey: .originHarness)
        self.contentHash = try c.decodeIfPresent(String.self, forKey: .contentHash)
        self.configPaths = try c.decodeIfPresent([String: String].self, forKey: .configPaths)
        self.maskedEnv = try c.decodeIfPresent([String: String].self, forKey: .maskedEnv)
        self.maskedHeaders = try c.decodeIfPresent([String: String].self, forKey: .maskedHeaders)
        self.secretRefs = try c.decodeIfPresent([String].self, forKey: .secretRefs)
        self.redactionSummary = try c.decodeIfPresent(MCPRedactionSummaryDTO.self, forKey: .redactionSummary)
        self.bindings = try c.decodeIfPresent([String: Bool].self, forKey: .bindings) ?? [:]
        self.harnessStates = try c.decodeIfPresent([String: String].self, forKey: .harnessStates)
        self.driftedHarnesses = try c.decodeIfPresent([String].self, forKey: .driftedHarnesses)
        self.variants = try c.decodeIfPresent([String: MCPVariantSnapshotDTO].self, forKey: .variants)
        self.health = try c.decodeIfPresent(String.self, forKey: .health) ?? "healthy"
        self.healthNote = try c.decodeIfPresent(String.self, forKey: .healthNote) ?? ""
        self.issues = try c.decodeIfPresent([MCPIssueDTO].self, forKey: .issues) ?? []
        self.lastProbe = try c.decodeIfPresent(MCPProbeResultDTO.self, forKey: .lastProbe)
    }
}

public struct MCPSummaryDTO: Decodable, Sendable, Equatable {
    public let total: Int
    public let healthy: Int
    public let issues: Int
    public let managed: Int
    public let observed: Int
    public let drifted: Int
    public let readonly: Int

    private enum CodingKeys: String, CodingKey {
        case total, healthy, issues, managed, observed, drifted, readonly
    }

    public init(
        total: Int = 0,
        healthy: Int = 0,
        issues: Int = 0,
        managed: Int = 0,
        observed: Int = 0,
        drifted: Int = 0,
        readonly: Int = 0
    ) {
        self.total = total
        self.healthy = healthy
        self.issues = issues
        self.managed = managed
        self.observed = observed
        self.drifted = drifted
        self.readonly = readonly
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.total = try c.decode(Int.self, forKey: .total)
        self.healthy = try c.decode(Int.self, forKey: .healthy)
        self.issues = try c.decode(Int.self, forKey: .issues)
        self.managed = try c.decodeIfPresent(Int.self, forKey: .managed) ?? 0
        self.observed = try c.decodeIfPresent(Int.self, forKey: .observed) ?? 0
        self.drifted = try c.decodeIfPresent(Int.self, forKey: .drifted) ?? 0
        self.readonly = try c.decodeIfPresent(Int.self, forKey: .readonly) ?? 0
    }
}

public struct MCPListResponseDTO: Decodable, Sendable, Equatable {
    public let servers: [MCPServerItemDTO]
    public let summary: MCPSummaryDTO

    private enum CodingKeys: String, CodingKey {
        case servers, summary
    }

    public init(servers: [MCPServerItemDTO], summary: MCPSummaryDTO) {
        self.servers = servers
        self.summary = summary
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.servers = try c.decodeIfPresent([MCPServerItemDTO].self, forKey: .servers) ?? []
        self.summary = try c.decode(MCPSummaryDTO.self, forKey: .summary)
    }
}

public struct UpsertMCPRequestBody: Encodable, Sendable, Equatable {
    public let name: String
    public let transport: String
    public let command: String
    public let args: [String]
    public let url: String
    public let cwd: String?
    public let timeoutMs: Int?
    public let env: [String: String]
    public let headers: [String: String]?
    public let targets: [String: Bool]

    public init(
        name: String,
        transport: String,
        command: String,
        args: [String],
        url: String,
        cwd: String? = nil,
        timeoutMs: Int? = nil,
        env: [String: String],
        headers: [String: String]? = nil,
        targets: [String: Bool]
    ) {
        self.name = name
        self.transport = transport
        self.command = command
        self.args = args
        self.url = url
        self.cwd = cwd
        self.timeoutMs = timeoutMs
        self.env = env
        self.headers = headers
        self.targets = targets
    }
}

public struct MCPAdoptPlanRequestBody: Encodable, Sendable, Equatable {
    public let sourceHarness: String?
    public let alignOtherHarnesses: Bool?
    public let bindTargets: [String]?

    public init(
        sourceHarness: String? = nil,
        alignOtherHarnesses: Bool? = nil,
        bindTargets: [String]? = nil
    ) {
        self.sourceHarness = sourceHarness
        self.alignOtherHarnesses = alignOtherHarnesses
        self.bindTargets = bindTargets
    }
}

public struct MCPBindPlanRequestBody: Encodable, Sendable, Equatable {
    public let harnesses: [String]

    public init(harnesses: [String]) {
        self.harnesses = harnesses
    }
}

public struct MCPUnbindPlanRequestBody: Encodable, Sendable, Equatable {
    public let harnesses: [String]

    public init(harnesses: [String]) {
        self.harnesses = harnesses
    }
}

public struct MCPSyncPlanRequestBody: Encodable, Sendable, Equatable {
    public let direction: String
    public let sourceHarness: String?
    public let targetHarnesses: [String]?

    public init(
        direction: String,
        sourceHarness: String? = nil,
        targetHarnesses: [String]? = nil
    ) {
        self.direction = direction
        self.sourceHarness = sourceHarness
        self.targetHarnesses = targetHarnesses
    }
}

public struct MCPFixPlanRequestBody: Encodable, Sendable, Equatable {
    public let harness: String?

    public init(harness: String? = nil) {
        self.harness = harness
    }
}

public struct MCPDeletePlanRequestBody: Encodable, Sendable, Equatable {
    public let scope: String?
    public let harnesses: [String]?

    public init(scope: String? = "all", harnesses: [String]? = nil) {
        self.scope = scope
        self.harnesses = harnesses
    }
}

// MARK: - MCP Phase 2: Protocol Probe & 0600 Secret Vault

public struct MCPProbeRequestBody: Encodable, Sendable, Equatable {
    public let harness: String?
    public let timeoutMs: Int?

    public init(harness: String? = nil, timeoutMs: Int? = nil) {
        self.harness = harness
        self.timeoutMs = timeoutMs
    }
}

public struct MCPProbeToolSummaryDTO: Decodable, Identifiable, Sendable, Equatable {
    public let name: String
    public let description: String?

    public var id: String { name }

    public init(name: String, description: String? = nil) {
        self.name = name
        self.description = description
    }
}

public typealias MCPProbeToolSummary = MCPProbeToolSummaryDTO

public struct MCPProbeResultDTO: Decodable, Sendable, Equatable {
    public let serverId: String
    public let harness: String?
    public let ok: Bool
    public let reachable: Bool
    public let status: String
    public let latencyMs: Int
    public let protocolVersion: String?
    public let serverName: String?
    public let serverVersion: String?
    public let toolCount: Int
    public let tools: [MCPProbeToolSummaryDTO]
    public let toolsTruncated: Bool
    public let errorMessage: String?
    public let stderrSnippet: String?
    public let probedAt: String

    public var isHealthy: Bool { ok || reachable || status == "ok" }

    private enum CodingKeys: String, CodingKey {
        case serverId, harness, ok, reachable, status, latencyMs
        case protocolVersion, serverName, serverVersion
        case toolCount, tools, toolsTruncated
        case errorMessage, stderrSnippet, probedAt
    }

    public init(
        serverId: String,
        harness: String? = nil,
        ok: Bool,
        reachable: Bool? = nil,
        status: String,
        latencyMs: Int,
        protocolVersion: String? = nil,
        serverName: String? = nil,
        serverVersion: String? = nil,
        toolCount: Int = 0,
        tools: [MCPProbeToolSummaryDTO] = [],
        toolsTruncated: Bool = false,
        errorMessage: String? = nil,
        stderrSnippet: String? = nil,
        probedAt: String = ""
    ) {
        self.serverId = serverId
        self.harness = harness
        self.ok = ok
        self.reachable = reachable ?? ok
        self.status = status
        self.latencyMs = latencyMs
        self.protocolVersion = protocolVersion
        self.serverName = serverName
        self.serverVersion = serverVersion
        self.toolCount = toolCount
        self.tools = tools
        self.toolsTruncated = toolsTruncated
        self.errorMessage = errorMessage
        self.stderrSnippet = stderrSnippet
        self.probedAt = probedAt
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.serverId = try c.decode(String.self, forKey: .serverId)
        self.harness = try c.decodeIfPresent(String.self, forKey: .harness)
        let decodedOK = try c.decodeIfPresent(Bool.self, forKey: .ok)
        let decodedReachable = try c.decodeIfPresent(Bool.self, forKey: .reachable)
        self.ok = decodedOK ?? decodedReachable ?? false
        self.reachable = decodedReachable ?? decodedOK ?? false
        self.status = try c.decodeIfPresent(String.self, forKey: .status) ?? (self.ok ? "ok" : "protocol_error")
        self.latencyMs = try c.decodeIfPresent(Int.self, forKey: .latencyMs) ?? 0
        self.protocolVersion = try c.decodeIfPresent(String.self, forKey: .protocolVersion)
        self.serverName = try c.decodeIfPresent(String.self, forKey: .serverName)
        self.serverVersion = try c.decodeIfPresent(String.self, forKey: .serverVersion)
        let decodedTools = try c.decodeIfPresent([MCPProbeToolSummaryDTO].self, forKey: .tools) ?? []
        self.tools = decodedTools
        self.toolCount = try c.decodeIfPresent(Int.self, forKey: .toolCount) ?? decodedTools.count
        self.toolsTruncated = try c.decodeIfPresent(Bool.self, forKey: .toolsTruncated) ?? false
        self.errorMessage = try c.decodeIfPresent(String.self, forKey: .errorMessage)
        self.stderrSnippet = try c.decodeIfPresent(String.self, forKey: .stderrSnippet)
        self.probedAt = try c.decodeIfPresent(String.self, forKey: .probedAt) ?? ""
    }
}

public typealias MCPProbeResult = MCPProbeResultDTO

public struct MCPSecretMetadataDTO: Decodable, Identifiable, Sendable, Equatable {
    public let name: String
    public let description: String?
    public let referencedBy: [String]
    public let updatedAt: String

    public var id: String { name }

    private enum CodingKeys: String, CodingKey {
        case name, description, referencedBy, updatedAt
    }

    public init(
        name: String,
        description: String? = nil,
        referencedBy: [String] = [],
        updatedAt: String = ""
    ) {
        self.name = name
        self.description = description
        self.referencedBy = referencedBy
        self.updatedAt = updatedAt
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.name = try c.decode(String.self, forKey: .name)
        self.description = try c.decodeIfPresent(String.self, forKey: .description)
        self.referencedBy = try c.decodeIfPresent([String].self, forKey: .referencedBy) ?? []
        self.updatedAt = try c.decodeIfPresent(String.self, forKey: .updatedAt) ?? ""
    }
}

public typealias MCPSecretMetadata = MCPSecretMetadataDTO

public struct MCPSecretsResponseDTO: Decodable, Sendable, Equatable {
    public let vaultPath: String
    public let permissionsOk: Bool
    public let secrets: [MCPSecretMetadataDTO]

    private enum CodingKeys: String, CodingKey {
        case vaultPath, permissionsOk, secrets
    }

    public init(
        vaultPath: String = "",
        permissionsOk: Bool = true,
        secrets: [MCPSecretMetadataDTO] = []
    ) {
        self.vaultPath = vaultPath
        self.permissionsOk = permissionsOk
        self.secrets = secrets
    }

    public init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.vaultPath = try c.decodeIfPresent(String.self, forKey: .vaultPath) ?? ""
        self.permissionsOk = try c.decodeIfPresent(Bool.self, forKey: .permissionsOk) ?? true
        self.secrets = try c.decodeIfPresent([MCPSecretMetadataDTO].self, forKey: .secrets) ?? []
    }
}

public typealias MCPSecretsResponse = MCPSecretsResponseDTO

public struct PutMCPSecretRequestBody: Encodable, Sendable, Equatable {
    public let value: String
    public let description: String?

    public init(value: String, description: String? = nil) {
        self.value = value
        self.description = description
    }
}

public struct DeleteMCPSecretResponseDTO: Decodable, Sendable, Equatable {
    public let deleted: Bool
    public let name: String

    public init(deleted: Bool, name: String) {
        self.deleted = deleted
        self.name = name
    }
}

// MARK: - Hooks

public struct HookItemDTO: Decodable, Identifiable, Sendable {
    public let id: String
    public let harness: String
    public let harnessLabel: String
    public let group: String
    public let source: String
    public let configPath: String
    public let scriptPath: String?
    public let events: [String]
    public let command: String
    public let status: String // healthy | zombie | disabled
    public let reason: String?
    public let removable: Bool
}

public struct HooksSummaryDTO: Decodable, Sendable {
    public let total: Int
    public let healthy: Int
    public let zombie: Int
    public let disabled: Int
}

public struct HooksListResponseDTO: Decodable, Sendable {
    public let items: [HookItemDTO]
    public let summary: HooksSummaryDTO
}

public struct CleanHooksResponseDTO: Decodable, Sendable {
    public let cleanedIds: [String]
    public let backupDir: String?
    public let snapshot: HooksListResponseDTO
}

// MARK: - Slash Commands

public struct CommandItemDTO: Decodable, Identifiable, Sendable {
    public var id: String { name }
    public let name: String
    public let slash: String
    public let description: String
    public let body: String
    public let targets: [String: Bool]
    public let paths: [String: String]
    public let inSync: Bool
    public let updatedAt: String?
}

public struct CommandsSummaryDTO: Decodable, Sendable {
    public let total: Int
    public let synced: Int
    public let drifted: Int
}

public struct CommandsListResponseDTO: Decodable, Sendable {
    public let items: [CommandItemDTO]
    public let summary: CommandsSummaryDTO
}

public struct SaveCommandRequestBody: Encodable, Sendable {
    public let name: String
    public let body: String
    public let targets: [String: Bool]

    public init(name: String, body: String, targets: [String: Bool]) {
        self.name = name
        self.body = body
        self.targets = targets
    }
}

// MARK: - API Client

public struct APIErrorPayload: Decodable, Sendable, Equatable {
    public struct Body: Decodable, Sendable, Equatable {
        public let code: String?
        public let message: String?
        public let detail: String?
    }

    public let error: Body?
}

public enum APIError: LocalizedError, Sendable, Equatable {
    case httpStatus(Int, String)

    public var statusCode: Int {
        switch self {
        case .httpStatus(let code, _):
            return code
        }
    }

    public var parsedErrorBody: APIErrorPayload.Body? {
        switch self {
        case .httpStatus(_, let body):
            guard let data = body.data(using: .utf8),
                  let payload = try? JSONDecoder().decode(APIErrorPayload.self, from: data) else {
                return nil
            }
            return payload.error
        }
    }

    public var apiErrorCode: String? {
        parsedErrorBody?.code
    }

    public var readableMessage: String {
        if let parsed = parsedErrorBody {
            if let message = parsed.message, !message.isEmpty {
                if let detail = parsed.detail, !detail.isEmpty, detail != message {
                    return "\(message) (\(detail))"
                }
                return message
            }
        }
        return errorDescription ?? ""
    }

    public func localizedMessage(locale: AppLocale, fallback: String? = nil) -> String {
        if let mapped = L10n.mcpErrorMessage(code: apiErrorCode, detail: parsedErrorBody?.detail, locale: locale) {
            return mapped
        }
        if let parsed = parsedErrorBody, let message = parsed.message?.trimmingCharacters(in: .whitespacesAndNewlines), !message.isEmpty {
            if locale == .zh && !L10n.containsCJK(message) {
                return fallback ?? L10n.t("操作失败，请稍后重试。", "Operation failed. Please try again.", locale: locale)
            }
            return message
        }
        return fallback ?? L10n.t("请求失败，请稍后重试。", "Request failed. Please try again.", locale: locale)
    }

    public var errorDescription: String? {
        switch self {
        case .httpStatus(let code, let body):
            return "HTTP \(code): \(body)"
        }
    }
}

public protocol SkillKingAPIClientProtocol: Sendable {
    func getHealth() async throws -> HealthResponse
    func getOverview() async throws -> OverviewResponse
    func listClients() async throws -> ClientListResponse
    func scanClients() async throws -> ClientListResponse

    func listSkills(view: String) async throws -> SkillListResponse
    func getSkill(id: String) async throws -> SkillItemDTO
    func updateSkillSource(
        skillId: String,
        mode: String,
        repositoryUrl: String?,
        sourcePath: String?,
        customGroup: String?
    ) async throws -> SkillItemDTO
    func scanSkills() async throws -> SkillListResponse
    func createAdoptPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO
    func createCopyPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO
    func createDeletePlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO
    func createBindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO
    func createUnbindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO
    func createEditPlan(skillId: String, expectedHash: String, raw: String) async throws -> SkillPlanDTO
    func createUpdatePlan(skillId: String, expectedHash: String, strategy: String) async throws -> SkillPlanDTO
    func applyPlan(planId: String, skipBackup: Bool) async throws -> PlanApplyResponse

    func listPlugins() async throws -> PluginSnapshotResponse
    func scanPlugins() async throws -> PluginSnapshotResponse
    func getPlugin(id: String) async throws -> PluginRecordDTO
    func createPluginPlan(id: String, action: String, expectedHash: String) async throws -> SkillPlanDTO
    func listPluginOperations() async throws -> PluginOperationListResponse

    func listTools() async throws -> ToolListResponse
    func scanTools() async throws -> ToolListResponse
    func getToolSettings() async throws -> ToolSettingsDTO
    func updateToolSettings(_ body: ToolSettingsUpdateBody) async throws -> ToolSettingsDTO
    func startToolAction(id: String, action: String, forceOfficialRegistry: Bool) async throws -> ToolActionAcceptedDTO
    func getToolOperation(id: String) async throws -> ToolOperationDTO
    func listToolOperations() async throws -> ToolOperationListResponse
    func streamToolOperation(id: String) -> AsyncThrowingStream<ToolOperationStreamEventDTO, Error>

    func listMarketplaceSkills(query: String, limit: Int) async throws -> MarketplaceSkillPageResponse
    func getMarketplaceSkill(id: String) async throws -> MarketplaceSkillDetailResponse
    func createMarketplaceInstallIntent(itemId: String) async throws -> MarketplaceInstallIntentResponse
    func createMarketplaceInstallPlan(intentId: String) async throws -> SkillPlanDTO

    func listOperations(limit: Int) async throws -> OperationListResponse
    func listApplicationLogs(limit: Int) async throws -> ApplicationLogListResponse

    func getRulesSnapshot() async throws -> RulesSnapshotDTO
    func saveRule(_ rule: RuleItemDTO) async throws -> RuleItemDTO
    func deleteRule(id: String) async throws
    func reorderRules(scope: String, ids: [String]) async throws -> RulesSnapshotDTO
    func setTargetRuleOrder(targetId: String, ids: [String]) async throws -> RulesSnapshotDTO
    func adoptRuleBlocks(targetId: String, decisions: [RuleAdoptDecisionBody], skipBackup: Bool) async throws -> RulesSnapshotDTO
    func previewRuleDiff(targetId: String) async throws -> TargetDiffPreviewDTO
    func syncRules(targetIds: [String]) async throws -> RuleSyncResultDTO

    func listMCPServers() async throws -> MCPListResponseDTO
    func scanMCPServers() async throws -> MCPListResponseDTO
    func getMCPServer(id: String) async throws -> MCPServerItemDTO
    func createMCPAdoptPlan(id: String, body: MCPAdoptPlanRequestBody) async throws -> SkillPlanDTO
    func createMCPUpsertPlan(_ body: UpsertMCPRequestBody) async throws -> SkillPlanDTO
    func createMCPBindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO
    func createMCPUnbindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO
    func createMCPSyncPlan(id: String, body: MCPSyncPlanRequestBody) async throws -> SkillPlanDTO
    func createMCPFixPlan(id: String, harness: String?) async throws -> SkillPlanDTO
    func createMCPDeletePlan(id: String, body: MCPDeletePlanRequestBody) async throws -> SkillPlanDTO
    func probeMCPServer(id: String, harness: String?, timeoutMs: Int?) async throws -> MCPProbeResultDTO
    func listMCPSecrets() async throws -> MCPSecretsResponseDTO
    func upsertMCPSecret(name: String, value: String, description: String?) async throws -> MCPSecretMetadataDTO
    func deleteMCPSecret(name: String) async throws -> DeleteMCPSecretResponseDTO
    func upsertMCPServer(_ body: UpsertMCPRequestBody) async throws -> MCPListResponseDTO
    func fixMCPServer(id: String, harness: String) async throws -> MCPListResponseDTO
    func deleteMCPServer(id: String) async throws -> MCPListResponseDTO

    func listHooks() async throws -> HooksListResponseDTO
    func cleanHooks(ids: [String], backup: Bool) async throws -> CleanHooksResponseDTO

    func listCommands() async throws -> CommandsListResponseDTO
    func saveCommand(_ body: SaveCommandRequestBody) async throws -> CommandsListResponseDTO
    func deleteCommand(name: String, skipBackup: Bool) async throws -> CommandsListResponseDTO

    func getSettings() async throws -> AppSettingsResponseDTO
    func updateSettings(_ body: AppSettingsUpdateBody) async throws -> AppSettingsResponseDTO
    func getDoctor() async throws -> DoctorReportDTO
    func runDoctor() async throws -> DoctorReportDTO
}

public extension SkillKingAPIClientProtocol {
    func listSkills(view: String = "managed") async throws -> SkillListResponse {
        try await listSkills(view: view)
    }

    func applyPlan(planId: String, skipBackup: Bool = false) async throws -> PlanApplyResponse {
        try await applyPlan(planId: planId, skipBackup: skipBackup)
    }

    func startToolAction(id: String, action: String, forceOfficialRegistry: Bool = false) async throws -> ToolActionAcceptedDTO {
        try await startToolAction(id: id, action: action, forceOfficialRegistry: forceOfficialRegistry)
    }

    func listMarketplaceSkills(query: String = "", limit: Int = 20) async throws -> MarketplaceSkillPageResponse {
        try await listMarketplaceSkills(query: query, limit: limit)
    }

    func listOperations(limit: Int = 50) async throws -> OperationListResponse {
        try await listOperations(limit: limit)
    }

    func listApplicationLogs(limit: Int = 200) async throws -> ApplicationLogListResponse {
        try await listApplicationLogs(limit: limit)
    }

    func adoptRuleBlocks(targetId: String, decisions: [RuleAdoptDecisionBody], skipBackup: Bool = false) async throws -> RulesSnapshotDTO {
        try await adoptRuleBlocks(targetId: targetId, decisions: decisions, skipBackup: skipBackup)
    }

    func createMCPAdoptPlan(id: String, body: MCPAdoptPlanRequestBody = MCPAdoptPlanRequestBody()) async throws -> SkillPlanDTO {
        try await createMCPAdoptPlan(id: id, body: body)
    }

    func createMCPFixPlan(id: String, harness: String? = nil) async throws -> SkillPlanDTO {
        try await createMCPFixPlan(id: id, harness: harness)
    }

    func createMCPDeletePlan(id: String, body: MCPDeletePlanRequestBody = MCPDeletePlanRequestBody()) async throws -> SkillPlanDTO {
        try await createMCPDeletePlan(id: id, body: body)
    }

    func probeMCPServer(id: String, harness: String? = nil, timeoutMs: Int? = nil) async throws -> MCPProbeResultDTO {
        try await probeMCPServer(id: id, harness: harness, timeoutMs: timeoutMs)
    }

    func upsertMCPSecret(name: String, value: String, description: String? = nil) async throws -> MCPSecretMetadataDTO {
        try await upsertMCPSecret(name: name, value: value, description: description)
    }

    func cleanHooks(ids: [String], backup: Bool = false) async throws -> CleanHooksResponseDTO {
        try await cleanHooks(ids: ids, backup: backup)
    }

    func deleteCommand(name: String, skipBackup: Bool = false) async throws -> CommandsListResponseDTO {
        try await deleteCommand(name: name, skipBackup: skipBackup)
    }
}

public struct SkillKingAPIClient: SkillKingAPIClientProtocol, Sendable {
    public let baseURL: URL
    public let bearerToken: String
    public let session: URLSession

    public init(baseURL: URL, bearerToken: String, session: URLSession = .shared) {
        self.baseURL = baseURL
        self.bearerToken = bearerToken
        self.session = session
    }

    // Health & Overview & Clients
    public func getHealth() async throws -> HealthResponse { try await request("GET", "/api/health") }
    public func getOverview() async throws -> OverviewResponse { try await request("GET", "/api/overview") }
    public func listClients() async throws -> ClientListResponse { try await request("GET", "/api/clients") }
    public func scanClients() async throws -> ClientListResponse { try await request("POST", "/api/clients/scan") }

    // Skills
    public func listSkills(view: String = "managed") async throws -> SkillListResponse {
        try await request("GET", "/api/skills", queryItems: [URLQueryItem(name: "view", value: view)])
    }
    public func getSkill(id: String) async throws -> SkillItemDTO {
        try await request("GET", "/api/skills/\(encode(id))")
    }
    public func updateSkillSource(
        skillId: String,
        mode: String,
        repositoryUrl: String? = nil,
        sourcePath: String? = nil,
        customGroup: String? = nil
    ) async throws -> SkillItemDTO {
        try await request(
            "PATCH",
            "/api/skills/\(encode(skillId))/source",
            body: SkillSourceUpdateBody(
                mode: mode,
                repositoryUrl: repositoryUrl,
                sourcePath: sourcePath,
                customGroup: customGroup
            )
        )
    }
    public func scanSkills() async throws -> SkillListResponse {
        try await request("POST", "/api/skills/scan", body: EmptyBody())
    }
    public func createAdoptPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/adopt", body: HashBody(expectedContentHash: expectedHash))
    }
    public func createCopyPlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/copy", body: HashBody(expectedContentHash: expectedHash))
    }
    public func createDeletePlan(skillId: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/delete", body: HashBody(expectedContentHash: expectedHash))
    }
    public func createBindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/bind", body: BindBody(harness: harness, scope: "user", expectedContentHash: expectedHash))
    }
    public func createUnbindPlan(skillId: String, harness: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/unbind", body: BindBody(harness: harness, scope: "user", expectedContentHash: expectedHash))
    }
    public func createEditPlan(skillId: String, expectedHash: String, raw: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/edit", body: EditBody(expectedContentHash: expectedHash, raw: raw))
    }
    public func createUpdatePlan(skillId: String, expectedHash: String, strategy: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/skills/\(encode(skillId))/plans/update", body: UpdateBody(expectedContentHash: expectedHash, strategy: strategy))
    }
    public func applyPlan(planId: String, skipBackup: Bool = false) async throws -> PlanApplyResponse {
        if skipBackup {
            return try await request("POST", "/api/plans/\(encode(planId))/apply", body: SkipBackupBody(skipBackup: true))
        }
        return try await request("POST", "/api/plans/\(encode(planId))/apply")
    }

    // Plugins
    public func listPlugins() async throws -> PluginSnapshotResponse { try await request("GET", "/api/plugins") }
    public func scanPlugins() async throws -> PluginSnapshotResponse { try await request("POST", "/api/plugins/scan") }
    public func getPlugin(id: String) async throws -> PluginRecordDTO { try await request("GET", "/api/plugins/\(encode(id))") }
    public func createPluginPlan(id: String, action: String, expectedHash: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/plugins/\(encode(id))/plans/\(encode(action))", body: HashBody(expectedContentHash: expectedHash))
    }
    public func listPluginOperations() async throws -> PluginOperationListResponse { try await request("GET", "/api/plugin-operations") }

    // Tools
    public func listTools() async throws -> ToolListResponse { try await request("GET", "/api/tools") }
    public func scanTools() async throws -> ToolListResponse { try await request("POST", "/api/tools/scan", body: ToolScanBody(refreshVersions: true)) }
    public func getToolSettings() async throws -> ToolSettingsDTO { try await request("GET", "/api/tools/settings") }
    public func updateToolSettings(_ body: ToolSettingsUpdateBody) async throws -> ToolSettingsDTO {
        try await request("PUT", "/api/tools/settings", body: body)
    }

    // Settings & Doctor
    public func getSettings() async throws -> AppSettingsResponseDTO {
        try await request("GET", "/api/settings")
    }
    public func updateSettings(_ body: AppSettingsUpdateBody) async throws -> AppSettingsResponseDTO {
        try await request("PUT", "/api/settings", body: body)
    }
    public func getDoctor() async throws -> DoctorReportDTO {
        try await request("GET", "/api/doctor")
    }
    public func runDoctor() async throws -> DoctorReportDTO {
        try await request("POST", "/api/doctor/run", body: EmptyBody())
    }
    public func startToolAction(id: String, action: String, forceOfficialRegistry: Bool = false) async throws -> ToolActionAcceptedDTO {
        try await request(
            "POST",
            "/api/tools/\(encode(id))/actions/\(encode(action))",
            body: ToolActionBody(version: "stable", channel: "auto", forceOfficialRegistry: forceOfficialRegistry),
            extraHeaders: ["Idempotency-Key": UUID().uuidString]
        )
    }
    public func getToolOperation(id: String) async throws -> ToolOperationDTO { try await request("GET", "/api/tool-operations/\(encode(id))") }
    public func listToolOperations() async throws -> ToolOperationListResponse { try await request("GET", "/api/tool-operations") }
    public func streamToolOperation(id: String) -> AsyncThrowingStream<ToolOperationStreamEventDTO, Error> {
        let path = "/api/tool-operations/\(encode(id))/stream"
        let baseURL = self.baseURL
        let token = self.bearerToken
        let session = self.session
        return AsyncThrowingStream { continuation in
            let task = Task {
                do {
                    guard let url = URL(string: path, relativeTo: baseURL) else {
                        throw URLError(.badURL)
                    }
                    var req = URLRequest(url: url)
                    req.httpMethod = "GET"
                    req.timeoutInterval = 600
                    req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
                    req.setValue("text/event-stream", forHTTPHeaderField: "Accept")
                    req.setValue("no-cache", forHTTPHeaderField: "Cache-Control")

                    let (bytes, response) = try await session.bytes(for: req)
                    guard let http = response as? HTTPURLResponse else {
                        throw URLError(.badServerResponse)
                    }
                    guard (200...299).contains(http.statusCode) else {
                        throw APIError.httpStatus(http.statusCode, "stream connection failed")
                    }

                    let decoder = JSONDecoder()
                    for try await line in bytes.lines {
                        if Task.isCancelled { break }
                        guard line.hasPrefix("data:") else { continue }
                        let payload = line.dropFirst(5).trimmingCharacters(in: .whitespaces)
                        guard !payload.isEmpty, let data = payload.data(using: .utf8) else { continue }
                        if let event = try? decoder.decode(ToolOperationStreamEventDTO.self, from: data) {
                            continuation.yield(event)
                        }
                    }
                    continuation.finish()
                } catch is CancellationError {
                    continuation.finish()
                } catch {
                    continuation.finish(throwing: error)
                }
            }
            continuation.onTermination = { _ in
                task.cancel()
            }
        }
    }

    // Marketplace
    public func listMarketplaceSkills(query: String = "", limit: Int = 20) async throws -> MarketplaceSkillPageResponse {
        let trimmed = query.trimmingCharacters(in: .whitespacesAndNewlines)
        if trimmed.isEmpty {
            return try await request(
                "GET",
                "/api/marketplace/skills/popular",
                queryItems: [
                    URLQueryItem(name: "limit", value: String(limit)),
                    URLQueryItem(name: "offset", value: "0"),
                ]
            )
        }
        return try await request(
            "GET",
            "/api/marketplace/skills/search",
            queryItems: [
                URLQueryItem(name: "q", value: trimmed),
                URLQueryItem(name: "limit", value: String(limit)),
                URLQueryItem(name: "offset", value: "0"),
            ]
        )
    }
    public func getMarketplaceSkill(id: String) async throws -> MarketplaceSkillDetailResponse {
        try await request("GET", "/api/marketplace/skills/items/\(encode(id))")
    }
    public func createMarketplaceInstallIntent(itemId: String) async throws -> MarketplaceInstallIntentResponse {
        try await request("POST", "/api/marketplace/skills/items/\(encode(itemId))/install-intents")
    }
    public func createMarketplaceInstallPlan(intentId: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/marketplace/skill-install-intents/\(encode(intentId))/plans", body: EmptyBody())
    }

    // Operations & Logs
    public func listOperations(limit: Int = 50) async throws -> OperationListResponse {
        try await request("GET", "/api/operations", queryItems: [URLQueryItem(name: "limit", value: String(limit))])
    }
    public func createRollbackPlan(operationId: String) async throws -> SkillPlanDTO {
        try await request("POST", "/api/operations/\(encode(operationId))/plans/rollback", body: EmptyBody())
    }
    public func listApplicationLogs(limit: Int = 200) async throws -> ApplicationLogListResponse {
        try await request("GET", "/api/logs/application", queryItems: [URLQueryItem(name: "limit", value: String(limit))])
    }

    // Global Rules
    public func getRulesSnapshot() async throws -> RulesSnapshotDTO {
        try await request("GET", "/api/rules")
    }
    public func saveRule(_ rule: RuleItemDTO) async throws -> RuleItemDTO {
        try await request("POST", "/api/rules", body: rule)
    }
    public func deleteRule(id: String) async throws {
        struct OKResp: Decodable { let ok: Bool }
        let _: OKResp = try await request("DELETE", "/api/rules/\(encode(id))")
    }
    public func reorderRules(scope: String, ids: [String]) async throws -> RulesSnapshotDTO {
        struct ReorderBody: Encodable { let scope: String; let ids: [String] }
        return try await request("POST", "/api/rules/reorder", body: ReorderBody(scope: scope, ids: ids))
    }
    public func setTargetRuleOrder(targetId: String, ids: [String]) async throws -> RulesSnapshotDTO {
        struct OrderBody: Encodable { let ids: [String] }
        return try await request("POST", "/api/rules/targets/\(encode(targetId))/order", body: OrderBody(ids: ids))
    }
    public func adoptRuleBlocks(targetId: String, decisions: [RuleAdoptDecisionBody], skipBackup: Bool = false) async throws -> RulesSnapshotDTO {
        struct AdoptBody: Encodable { let decisions: [RuleAdoptDecisionBody]; let skipBackup: Bool }
        return try await request("POST", "/api/rules/targets/\(encode(targetId))/adopt", body: AdoptBody(decisions: decisions, skipBackup: skipBackup))
    }
    public func previewRuleDiff(targetId: String) async throws -> TargetDiffPreviewDTO {
        try await request("GET", "/api/rules/targets/\(encode(targetId))/diff")
    }
    public func syncRules(targetIds: [String]) async throws -> RuleSyncResultDTO {
        struct SyncBody: Encodable { let targetIds: [String] }
        return try await request("POST", "/api/rules/sync", body: SyncBody(targetIds: targetIds))
    }

    // MCP Servers
    public func listMCPServers() async throws -> MCPListResponseDTO {
        try await request("GET", "/api/mcp/servers")
    }
    public func scanMCPServers() async throws -> MCPListResponseDTO {
        try await request("POST", "/api/mcp/servers/scan", body: EmptyBody())
    }
    public func getMCPServer(id: String) async throws -> MCPServerItemDTO {
        try await request("GET", "/api/mcp/servers/\(encode(id))")
    }
    public func createMCPAdoptPlan(id: String, body: MCPAdoptPlanRequestBody = MCPAdoptPlanRequestBody()) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/adopt", body: body)
    }
    public func createMCPUpsertPlan(_ body: UpsertMCPRequestBody) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/plans/upsert", body: body)
    }
    public func createMCPBindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/bind", body: MCPBindPlanRequestBody(harnesses: harnesses))
    }
    public func createMCPUnbindPlan(id: String, harnesses: [String]) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/unbind", body: MCPUnbindPlanRequestBody(harnesses: harnesses))
    }
    public func createMCPSyncPlan(id: String, body: MCPSyncPlanRequestBody) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/sync", body: body)
    }
    public func createMCPFixPlan(id: String, harness: String? = nil) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/fix", body: MCPFixPlanRequestBody(harness: harness))
    }
    public func createMCPDeletePlan(id: String, body: MCPDeletePlanRequestBody = MCPDeletePlanRequestBody()) async throws -> SkillPlanDTO {
        try await request("POST", "/api/mcp/servers/\(encode(id))/plans/delete", body: body)
    }
    public func probeMCPServer(id: String, harness: String? = nil, timeoutMs: Int? = nil) async throws -> MCPProbeResultDTO {
        try await request(
            "POST",
            "/api/mcp/servers/\(encode(id))/probe",
            body: MCPProbeRequestBody(harness: harness, timeoutMs: timeoutMs)
        )
    }
    public func listMCPSecrets() async throws -> MCPSecretsResponseDTO {
        try await request("GET", "/api/mcp/secrets")
    }
    public func upsertMCPSecret(name: String, value: String, description: String? = nil) async throws -> MCPSecretMetadataDTO {
        try await request(
            "PUT",
            "/api/mcp/secrets/\(encode(name))",
            body: PutMCPSecretRequestBody(value: value, description: description)
        )
    }
    public func deleteMCPSecret(name: String) async throws -> DeleteMCPSecretResponseDTO {
        try await request("DELETE", "/api/mcp/secrets/\(encode(name))")
    }
    public func upsertMCPServer(_ body: UpsertMCPRequestBody) async throws -> MCPListResponseDTO {
        try await request("POST", "/api/mcp/servers", body: body)
    }
    public func fixMCPServer(id: String, harness: String) async throws -> MCPListResponseDTO {
        struct FixBody: Encodable { let harness: String }
        return try await request("POST", "/api/mcp/servers/\(encode(id))/fix", body: FixBody(harness: harness))
    }
    public func deleteMCPServer(id: String) async throws -> MCPListResponseDTO {
        try await request("DELETE", "/api/mcp/servers/\(encode(id))")
    }

    // Hooks
    public func listHooks() async throws -> HooksListResponseDTO {
        try await request("GET", "/api/hooks")
    }
    public func cleanHooks(ids: [String], backup: Bool = false) async throws -> CleanHooksResponseDTO {
        struct CleanBody: Encodable { let ids: [String]; let backup: Bool }
        return try await request("POST", "/api/hooks/clean", body: CleanBody(ids: ids, backup: backup))
    }

    // Slash Commands
    public func listCommands() async throws -> CommandsListResponseDTO {
        try await request("GET", "/api/commands")
    }
    public func saveCommand(_ body: SaveCommandRequestBody) async throws -> CommandsListResponseDTO {
        try await request("POST", "/api/commands", body: body)
    }
    public func deleteCommand(name: String, skipBackup: Bool = false) async throws -> CommandsListResponseDTO {
        let queryItems = skipBackup ? [URLQueryItem(name: "backup", value: "false")] : []
        return try await request("DELETE", "/api/commands/\(encode(name))", queryItems: queryItems)
    }

    // MARK: - Core HTTP Helper

    private func encode(_ value: String) -> String {
        let allowed = CharacterSet.urlPathAllowed.subtracting(CharacterSet(charactersIn: "/"))
        return value.addingPercentEncoding(withAllowedCharacters: allowed) ?? value
    }

    private func makeURL(path: String, queryItems: [URLQueryItem] = []) throws -> URL {
        guard let relativeURL = URL(string: path, relativeTo: baseURL),
              var components = URLComponents(url: relativeURL, resolvingAgainstBaseURL: true) else {
            throw URLError(.badURL)
        }
        if !queryItems.isEmpty {
            components.queryItems = queryItems
            // URLComponents leaves '+' unencoded per RFC 3986, while Go net/http's
            // url.ParseQuery decodes literal '+' in query strings as space.
            if let encodedQuery = components.percentEncodedQuery {
                components.percentEncodedQuery = encodedQuery.replacingOccurrences(of: "+", with: "%2B")
            }
        }
        guard let url = components.url else {
            throw URLError(.badURL)
        }
        return url
    }

    private func request<T: Decodable>(
        _ method: String,
        _ path: String,
        queryItems: [URLQueryItem] = [],
        extraHeaders: [String: String] = [:]
    ) async throws -> T {
        try await requestWithOptionalBody(method, path, queryItems: queryItems, bodyData: nil, extraHeaders: extraHeaders)
    }

    private func request<T: Decodable, Body: Encodable>(
        _ method: String,
        _ path: String,
        queryItems: [URLQueryItem] = [],
        body: Body,
        extraHeaders: [String: String] = [:]
    ) async throws -> T {
        let data = try JSONEncoder().encode(body)
        return try await requestWithOptionalBody(method, path, queryItems: queryItems, bodyData: data, extraHeaders: extraHeaders)
    }

    private func requestWithOptionalBody<T: Decodable>(
        _ method: String,
        _ path: String,
        queryItems: [URLQueryItem],
        bodyData: Data?,
        extraHeaders: [String: String]
    ) async throws -> T {
        let url = try makeURL(path: path, queryItems: queryItems)
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue("Bearer \(bearerToken)", forHTTPHeaderField: "Authorization")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        if let bodyData {
            req.httpBody = bodyData
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        }
        for (k, v) in extraHeaders { req.setValue(v, forHTTPHeaderField: k) }

        let (data, response) = try await session.data(for: req)
        guard let http = response as? HTTPURLResponse else { throw URLError(.badServerResponse) }
        guard (200...299).contains(http.statusCode) else {
            let text = String(data: data, encoding: .utf8) ?? ""
            throw APIError.httpStatus(http.statusCode, text)
        }
        return try JSONDecoder().decode(T.self, from: data)
    }
}

private struct EmptyBody: Encodable {}
private struct HashBody: Encodable { let expectedContentHash: String }
private struct BindBody: Encodable { let harness: String; let scope: String; let expectedContentHash: String }
private struct EditBody: Encodable { let expectedContentHash: String; let raw: String }
private struct UpdateBody: Encodable { let expectedContentHash: String; let strategy: String }
private struct SkipBackupBody: Encodable { let skipBackup: Bool }
private struct SkillSourceUpdateBody: Encodable {
    let mode: String
    let repositoryUrl: String?
    let sourcePath: String?
    let customGroup: String?
}
private struct ToolScanBody: Encodable { let refreshVersions: Bool }
private struct ToolActionBody: Encodable {
    let version: String
    let channel: String
    let forceOfficialRegistry: Bool
}
