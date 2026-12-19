import Foundation
import Observation

public enum NavSection: String, CaseIterable, Identifiable, Hashable {
    case overview, skills, plugins, rules, mcp, commands, hooks, tools, marketplace, logs

    public var id: String { rawValue }

    public func title(for locale: AppLocale) -> String {
        switch self {
        case .overview: return L10n.t("总览", "Overview", locale: locale)
        case .skills: return "Skills"
        case .plugins: return "Plugin"
        case .rules: return L10n.t("全局规则", "Global Rules", locale: locale)
        case .mcp: return L10n.t("MCP 服务器", "MCP Servers", locale: locale)
        case .commands: return "Slash command"
        case .hooks: return "Hooks"
        case .tools: return L10n.t("AI 工具", "AI Tools", locale: locale)
        case .marketplace: return L10n.t("发现商城", "Marketplace", locale: locale)
        case .logs: return L10n.t("日志与审计", "Logs & Audit", locale: locale)
        }
    }

    public var title: String { title(for: .zh) }

    public var symbol: String {
        switch self {
        case .overview: return "square.grid.2x2"
        case .skills: return "sparkles"
        case .plugins: return "shippingbox"
        case .rules: return "text.badge.checkmark"
        case .mcp: return "server.rack"
        case .commands: return "slash.circle"
        case .hooks: return "bolt.horizontal.circle"
        case .tools: return "cpu"
        case .marketplace: return "safari"
        case .logs: return "clock.arrow.circlepath"
        }
    }

    public static var workspaceItems: [NavSection] { [.overview, .skills, .plugins, .rules, .mcp, .commands, .hooks, .tools] }
    public static var ecosystemItems: [NavSection] { [.marketplace, .logs] }
}

public enum EngineStatus: Equatable {
    case idle
    case starting
    case connected(port: Int, version: String)
    case failed(String)
}

public struct KnownHarness: Identifiable, Sendable {
    public let id: String
    public let label: String
    public static let all: [KnownHarness] = [
        .init(id: "codex", label: "Codex"),
        .init(id: "claude_code", label: "Claude Code"),
        .init(id: "cursor", label: "Cursor"),
        .init(id: "opencode", label: "OpenCode"),
        .init(id: "openclaw", label: "OpenClaw"),
        .init(id: "antigravity", label: "Antigravity"),
    ]
}

@MainActor
@Observable
public final class AppStore {
    public let supervisor: any SidecarSupervising
    private let apiClientFactory: @Sendable (URL, String) -> any SkillKingAPIClientProtocol
    private let userDefaults: UserDefaults

    // Navigation & Shell
    public var locale: AppLocale = .zh {
        didSet { userDefaults.set(locale.rawValue, forKey: "skillking.locale") }
    }
    public var selectedSection: NavSection = .overview {
        didSet {
            if selectedSection != oldValue {
                skillDetailSheetPresented = false
                pluginDetailSheetPresented = false
                toolManageSheetPresented = false
                marketplaceDetailSheetPresented = false
                syncInspectorPreview()
            }
        }
    }

    public var isShowingDetailPage: Bool {
        switch selectedSection {
        case .skills: return skillDetailSheetPresented
        case .plugins: return pluginDetailSheetPresented
        case .tools: return toolManageSheetPresented
        case .marketplace: return marketplaceDetailSheetPresented
        default: return false
        }
    }
    public var inspectorPresented: Bool = false {
        didSet {
            if inspectorPresented {
                syncInspectorPreview()
            }
        }
    }
    public enum ToastTone: String, Sendable, Equatable {
        case success
        case error
        case info
    }

    public var commandPalettePresented: Bool = false
    public var toastMessage: String?
    public var toastTone: ToastTone = .success
    public var busyMessage: String?

    // Engine & Core Data
    public var engineStatus: EngineStatus = .idle
    public var health: HealthResponse?
    public var overview: OverviewResponse?
    public var clients: [ClientProductDTO] = []
    public var isRefreshing: Bool = false
    public var skillsLoading: Bool = false
    public var lastError: String?

    public var isInitialLoading: Bool {
        engineStatus == .idle || engineStatus == .starting || (isRefreshing && overview == nil)
    }

    // Skills
    public var skillFilter: String = "managed" // managed | review
    public var skillHarnessFilter: String = "all"
    public var skillStatusFilter: String = "all" // all | enabled | disabled | modified
    public var skillSortBy: String = "name" // name | bindings
    public var skillGroupBySource: Bool = true
    public var skillViewMode: String = "list" // list | grid
    public var skillSearch: String = ""
    public var skillGroups: [SkillSourceGroupDTO] = []
    public var selectedSkillID: String? {
        didSet {
            if selectedSkillID != oldValue, !suppressInspectorPreviewSync {
                syncInspectorPreview()
            }
        }
    }
    public var bulkSelectedSkillIDs: Set<String> = []
    public var isBulkOperating: Bool = false
    public var detailedSkill: SkillItemDTO?
    public var skillDetailLoading: Bool = false
    public var skillDetailSheetPresented: Bool = false
    public var isUpdatingSkillSource: Bool = false

    public var existingCustomGroups: [String] {
        var canonicalByKey: [String: String] = [:]
        for group in skillGroups {
            for skill in group.skills {
                if let g = skill.customGroup?.trimmingCharacters(in: .whitespacesAndNewlines), !g.isEmpty {
                    let key = g.lowercased()
                    if let existing = canonicalByKey[key] {
                        if g < existing {
                            canonicalByKey[key] = g
                        }
                    } else {
                        canonicalByKey[key] = g
                    }
                }
            }
        }
        return canonicalByKey.values.sorted { lhs, rhs in
            let caseInsensitive = lhs.localizedCaseInsensitiveCompare(rhs)
            if caseInsensitive != .orderedSame {
                return caseInsensitive == .orderedAscending
            }
            return lhs < rhs
        }
    }
    private var skillDetailTask: Task<Void, Never>?
    private var skillDetailRequestToken: UInt64 = 0
    private var suppressInspectorPreviewSync: Bool = false
    public var importFolderPath: String?
    public var importedFolderCandidates: [String] = []
    public var importSheetPresented: Bool = false

    // Plugins
    public var pluginFilter: String = "all" // all | update
    public var pluginStatusFilter: String = "all" // all | enabled | disabled | with_components
    public var pluginSourceFilter: String = "all"
    public var pluginSortBy: String = "name" // name | components
    public var pluginGroupBySource: Bool = true
    public var pluginViewMode: String = "list" // list | grid
    public var plugins: [PluginRecordDTO] = []
    public var pluginOperations: [PluginOperationRecordDTO] = []
    public var selectedPluginID: String?
    public var pluginDetailSheetPresented: Bool = false

    // Settings (Orca-style in-window workspace)
    public var settingsModeActive: Bool = false
    public var selectedSettingsSection: SettingsSection = .general
    public var settingsSearch: String = ""
    public var appSettings: AppSettingsResponseDTO?
    public var doctorReport: DoctorReportDTO?
    public var isLoadingSettings: Bool = false
    public var isRunningDoctor: Bool = false
    public var settingsError: String?
    public var doctorError: String?

    // AI Tools
    public var tools: [ToolSnapshotDTO] = []
    public var toolSettings: ToolSettingsDTO?
    public var toolSettingsSheetPresented: Bool = false
    public var toolSearch: String = ""
    public var toolKindFilter: String = "all" // all | cli | desktop_app
    public var toolStatusFilter: String = "all" // all | installed | updatable | not_installed
    public var toolViewMode: String = "list" // list | grid
    public var selectedToolID: String?
    public var toolManageSheetPresented: Bool = false
    public var activeToolOperation: ToolOperationDTO?
    public var activeToolOperationOutput: String = ""
    public var toolOperationSheetPresented: Bool = false
    private var activeToolOperationTask: Task<Void, Never>?

    // Global Rules
    public var rulesTab: String = "base" // base | harness | targets
    public var rules: [RuleItemDTO] = []
    public var ruleTargets: [RuleTargetStatusDTO] = []

    // MCP Servers
    public var mcpFilter: String = "all" // all | managed | observed | attention | readonly
    public var mcpSearch: String = ""
    public var mcpServers: [MCPServerItemDTO] = []
    public var mcpSummary: MCPSummaryDTO = MCPSummaryDTO()
    public var isScanningMCP: Bool = false
    public var isLoadingMCPDetail: Bool = false
    public var mcpError: String?
    public var mcpDriftAdoptError: String?
    public var mcpPlanError: String?
    public var mcpUpsertError: String?
    public var selectedMCPDetail: MCPServerItemDTO?
    public var pendingMCPPlan: SkillPlanDTO?
    public var isApplyingMCPPlan: Bool = false
    public var pendingMCPDriftAdoptServer: MCPServerItemDTO?
    public var pendingMCPDriftAdoptSourceHarness: String?
    public var pendingMCPDriftAdoptBindTargets: [String] = []
    public var pendingMCPDriftAdoptGuidance: String?
    public var probingMCPServerIDs: Set<String> = []
    public var mcpProbeResults: [String: MCPProbeResultDTO] = [:]
    public var mcpSecretsVaultPath: String = ""
    public var mcpSecretsPermissionsOK: Bool = true
    public var mcpSecrets: [MCPSecretMetadataDTO] = []
    public var isLoadingMCPSecrets: Bool = false
    public var isSavingMCPSecret: Bool = false
    public var deletingMCPSecretNames: Set<String> = []
    public var mcpSecretsError: String?
    private var lastMCPPlanRetrySpec: MCPPlanRetrySpec?

    private enum MCPPlanRetrySpec {
        case adopt(serverId: String, sourceHarness: String?, alignOtherHarnesses: Bool, bindTargets: [String])
        case bind(serverId: String, harnesses: [String])
        case unbind(serverId: String, harnesses: [String])
        case sync(serverId: String, direction: String, sourceHarness: String?, targetHarnesses: [String])
        case fix(serverId: String, harness: String?)
        case delete(serverId: String, scope: String, harnesses: [String])
        case upsert(UpsertMCPRequestBody)
    }

    public var filteredMCPServers: [MCPServerItemDTO] {
        let query = mcpSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        return mcpServers.filter { server in
            let matchesFilter: Bool = {
                switch mcpFilter {
                case "managed":
                    let state = server.effectiveManagementState
                    return state == "managed" || state == "disabled"
                case "observed":
                    return server.effectiveManagementState == "observed"
                case "attention", "issues":
                    return server.isDrifted || server.health != "healthy" || !server.issues.isEmpty
                case "readonly":
                    return server.isExternalReadonly
                case "healthy":
                    return server.health == "healthy"
                default:
                    return true
                }
            }()
            guard matchesFilter else { return false }
            guard !query.isEmpty else { return true }
            return server.name.lowercased().contains(query)
                || server.id.lowercased().contains(query)
                || server.displayCommandLine.lowercased().contains(query)
                || (server.sourceLabel?.lowercased().contains(query) ?? false)
        }
    }

    // Hooks
    public var hooksFilter: String = "all" // all | zombie | healthy
    public var hooks: [HookItemDTO] = []
    public var hooksSummary: HooksSummaryDTO = HooksSummaryDTO(total: 0, healthy: 0, zombie: 0, disabled: 0)

    // Slash Commands
    public var commands: [CommandItemDTO] = []
    public var commandsSummary: CommandsSummaryDTO = CommandsSummaryDTO(total: 0, synced: 0, drifted: 0)
    public var commandSearch: String = ""

    // Marketplace
    public var marketplaceQuery: String = ""
    public var marketplaceSubmittedQuery: String = ""
    public var marketplaceItems: [MarketplaceSkillItemDTO] = []
    private var marketplacePopularCache: [MarketplaceSkillItemDTO] = []
    private var marketplaceSearchTask: Task<Void, Never>?
    public var selectedMarketplaceID: String?
    public var marketplaceDetail: MarketplaceSkillDetailResponse?
    public var marketplaceDetailError: String?
    public var marketplaceDetailSheetPresented: Bool = false
    public var marketplaceLoading: Bool = false

    // Logs & Operations
    public var logsTab: String = "application" // application | operations
    public var operations: [OperationRecordDTO] = []
    public var toolOperations: [ToolOperationDTO] = []
    public var applicationLogs: [ApplicationLogEntryDTO] = []
    public var logSearch: String = ""
    public var logLevel: String = "all"
    public var logModule: String = "all"
    public var logPaused: Bool = false

    // Universal Pending Plan Sheet
    public var pendingPlan: SkillPlanDTO?
    public var isApplyingPlan: Bool = false

    private var apiClient: (any SkillKingAPIClientProtocol)?

    public init(
        supervisor: any SidecarSupervising = SidecarSupervisor(),
        apiClient: (any SkillKingAPIClientProtocol)? = nil,
        apiClientFactory: @escaping @Sendable (URL, String) -> any SkillKingAPIClientProtocol = { baseURL, token in
            SkillKingAPIClient(baseURL: baseURL, bearerToken: token)
        },
        userDefaults: UserDefaults = .standard
    ) {
        self.supervisor = supervisor
        self.apiClient = apiClient
        self.apiClientFactory = apiClientFactory
        self.userDefaults = userDefaults
        self.locale = AppLocale(rawValue: userDefaults.string(forKey: "skillking.locale") ?? "zh-CN") ?? .zh
    }

    public var selectedSkill: SkillItemDTO? {
        let targetID = selectedSkillID ?? skillGroups.first?.skills.first?.id
        if let detailedSkill, let targetID, detailedSkill.id == targetID { return detailedSkill }
        if let targetID {
            for g in skillGroups {
                if let hit = g.skills.first(where: { $0.id == targetID }) { return hit }
            }
        }
        return skillGroups.first?.skills.first
    }

    public var selectedPlugin: PluginRecordDTO? {
        plugins.first(where: { $0.id == selectedPluginID }) ?? plugins.first
    }

    public var selectedTool: ToolSnapshotDTO? {
        tools.first(where: { $0.id == selectedToolID }) ?? tools.first
    }

    public func isClientInstalled(_ harnessID: String) -> Bool {
        if let hit = clients.first(where: { $0.id == harnessID }), let installed = hit.installed {
            return installed
        }
        if let h = overview?.harnesses.first(where: { $0.id == harnessID }) {
            return h.detected
        }
        return false
    }

    public func notify(_ msg: String, tone: ToastTone = .success) {
        toastMessage = msg
        toastTone = tone
        Task {
            try? await Task.sleep(for: .seconds(tone == .error ? 4.2 : 2.8))
            if toastMessage == msg { toastMessage = nil }
        }
    }

    // MARK: - Lifecycle

    public func bootstrap() async {
        guard engineStatus == .idle else { return }
        engineStatus = .starting
        lastError = nil
        do {
            let (handshake, token) = try await supervisor.start()
            apiClient = apiClientFactory(handshake.baseURL, token)
            engineStatus = .connected(port: handshake.port, version: handshake.version)
            await refreshAll()
            refreshToolsInBackground()
        } catch {
            engineStatus = .failed(error.localizedDescription)
            lastError = error.localizedDescription
        }
    }

    public func restartEngine() async {
        engineStatus = .starting
        lastError = nil
        do {
            let (handshake, token) = try await supervisor.restart()
            apiClient = apiClientFactory(handshake.baseURL, token)
            engineStatus = .connected(port: handshake.port, version: handshake.version)
            await refreshAll()
            refreshToolsInBackground()
            notify("Go Core Sidecar 已重启并连接")
        } catch {
            engineStatus = .failed(error.localizedDescription)
            lastError = error.localizedDescription
        }
    }

    private func refreshToolsInBackground() {
        guard let client = apiClient else { return }
        Task { [weak self] in
            guard let self else { return }
            if let scanned = try? await client.scanTools(), let list = scanned.tools {
                self.tools = list
            }
        }
    }

    public func shutdown() {
        Task { await supervisor.stop() }
    }

    // MARK: - Refresh & Queries

    public func refreshAll() async {
        guard let client = apiClient else { return }
        isRefreshing = true
        defer { isRefreshing = false }

        async let healthReq = try? client.getHealth()
        async let overviewReq = try? client.getOverview()
        async let skillsReq = try? client.listSkills(view: skillFilter).sourceGroups
        async let clientsReq = try? client.listClients().clients
        async let pluginsReq = try? client.listPlugins().allPlugins
        async let toolsReq = try? client.listTools().tools
        async let toolSettingsReq = try? client.getToolSettings()
        async let opsReq = try? client.listOperations()
        async let toolOpsReq = try? client.listToolOperations()
        async let pluginOpsReq = try? client.listPluginOperations()
        async let logsReq = logPaused ? nil : (try? client.listApplicationLogs().entries)

        if let v = await healthReq { health = v }
        if let v = await toolsReq { tools = v }
        if let v = await toolSettingsReq { toolSettings = v }
        if let v = await overviewReq { overview = v }
        if let v = await skillsReq { skillGroups = v }
        if let v = await clientsReq { clients = v }
        if let v = await pluginsReq { plugins = v }
        if let v = await opsReq { operations = v.operations ?? [] }
        if let v = await toolOpsReq { toolOperations = v.operations ?? [] }
        if let v = await pluginOpsReq { pluginOperations = v.operations ?? [] }
        if !logPaused, let v = await logsReq { applicationLogs = v }

        async let rulesTask: Void = loadRules()
        async let mcpTask: Void = loadMCPServers()
        async let hooksTask: Void = loadHooks()
        async let commandsTask: Void = loadCommands()
        _ = await (rulesTask, mcpTask, hooksTask, commandsTask)

        if selectedSkillID == nil { selectedSkillID = skillGroups.first?.skills.first?.id }
        if selectedPluginID == nil { selectedPluginID = plugins.first?.id }
        if selectedToolID == nil { selectedToolID = tools.first?.id }
        if let sid = selectedSkillID, detailedSkill?.id == sid,
           let fresh = try? await client.getSkill(id: sid),
           selectedSkillID == sid {
            detailedSkill = fresh
        }
        syncInspectorPreview()
    }

    public func rescanAll() async {
        guard let client = apiClient else { return }
        isRefreshing = true
        busyMessage = "正在重新扫描本机全部资产…"
        defer {
            isRefreshing = false
            busyMessage = nil
        }
        _ = try? await client.scanSkills()
        _ = try? await client.scanClients()
        _ = try? await client.scanPlugins()
        _ = try? await client.scanTools()
        _ = try? await client.scanMCPServers()
        await refreshAll()
        notify("已完成本机全部 Harness 与资产重新扫描")
    }

    public func loadSkills(view: String) async {
        skillFilter = view
        bulkSelectedSkillIDs.removeAll()
        skillsLoading = true
        defer { skillsLoading = false }
        guard let client = apiClient else { return }
        do {
            skillGroups = (try await client.listSkills(view: view)).sourceGroups ?? []
            if !skillDetailSheetPresented {
                let stillExists = selectedSkillID.map { id in
                    skillGroups.contains(where: { $0.skills.contains(where: { $0.id == id }) })
                } ?? false
                if !stillExists {
                    selectedSkillID = skillGroups.first?.skills.first?.id
                }
            }
        } catch {
            lastError = error.localizedDescription
        }
    }

    public func toggleBulkSelection(_ skillID: String) {
        if bulkSelectedSkillIDs.contains(skillID) {
            bulkSelectedSkillIDs.remove(skillID)
        } else {
            bulkSelectedSkillIDs.insert(skillID)
        }
    }

    public func bulkAdoptSelected() async {
        guard let client = apiClient, !bulkSelectedSkillIDs.isEmpty else { return }
        isBulkOperating = true
        defer {
            isBulkOperating = false
            busyMessage = nil
        }
        let targets = skillGroups.flatMap(\.skills).filter { bulkSelectedSkillIDs.contains($0.id) && $0.managementState == "candidate" }
        var succeeded = 0
        for (idx, skill) in targets.enumerated() {
            busyMessage = "正在接管 Skill (\(idx + 1)/\(targets.count))：\(skill.name)…"
            guard let hash = skill.contentHash else { continue }
            if let plan = try? await client.createAdoptPlan(skillId: skill.id, expectedHash: hash), plan.canApply {
                if (try? await client.applyPlan(planId: plan.id, skipBackup: true)) != nil { succeeded += 1 }
            }
        }
        busyMessage = "正在刷新资产列表…"
        bulkSelectedSkillIDs.removeAll()
        await refreshAll()
        notify("批量接管完成：成功 \(succeeded)/\(targets.count) 个 Skill")
    }

    public func bulkSetBindingSelected(enable: Bool) async {
        guard let client = apiClient, !bulkSelectedSkillIDs.isEmpty else { return }
        isBulkOperating = true
        defer {
            isBulkOperating = false
            busyMessage = nil
        }
        let targets = skillGroups.flatMap(\.skills).filter { bulkSelectedSkillIDs.contains($0.id) && $0.managementState == "managed" }
        let activeHarnesses = KnownHarness.all.filter { isClientInstalled($0.id) }
        var ops = 0
        for (idx, skill) in targets.enumerated() {
            busyMessage = "正在\(enable ? "启用" : "停用") Skill (\(idx + 1)/\(targets.count))：\(skill.name)…"
            guard let hash = skill.contentHash else { continue }
            for h in activeHarnesses {
                let currentlyOn = skill.bindings?.contains(where: { $0.harness == h.id && $0.isEnabled }) ?? false
                if currentlyOn == enable { continue }
                let plan = enable
                    ? (try? await client.createBindPlan(skillId: skill.id, harness: h.id, expectedHash: hash))
                    : (try? await client.createUnbindPlan(skillId: skill.id, harness: h.id, expectedHash: hash))
                if let plan, plan.canApply, (try? await client.applyPlan(planId: plan.id, skipBackup: true)) != nil {
                    ops += 1
                }
            }
        }
        busyMessage = "正在刷新资产列表…"
        bulkSelectedSkillIDs.removeAll()
        await refreshAll()
        notify("批量\(enable ? "启用" : "停用")完成：已应用 \(ops) 项绑定变更")
    }

    public func bulkDeleteSelected(skipBackup: Bool = true) async {
        guard let client = apiClient, !bulkSelectedSkillIDs.isEmpty else { return }
        isBulkOperating = true
        defer {
            isBulkOperating = false
            busyMessage = nil
        }
        let targets = skillGroups.flatMap(\.skills).filter {
            bulkSelectedSkillIDs.contains($0.id) && ($0.managementState == "managed" || $0.managementState == "candidate")
        }
        var deleted = 0
        for (idx, skill) in targets.enumerated() {
            busyMessage = "正在删除 Skill (\(idx + 1)/\(targets.count))：\(skill.name)…"
            guard let hash = skill.contentHash else { continue }
            if let plan = try? await client.createDeletePlan(skillId: skill.id, expectedHash: hash), plan.canApply {
                if (try? await client.applyPlan(planId: plan.id, skipBackup: skipBackup)) != nil { deleted += 1 }
            }
        }
        busyMessage = "正在刷新资产列表…"
        bulkSelectedSkillIDs.removeAll()
        await refreshAll()
        notify(skipBackup ? "批量删除完成：已直接删除 \(deleted) 个 Skill" : "批量删除完成：已备份并删除 \(deleted) 个 Skill")
    }

    public func syncInspectorPreview() {
        guard inspectorPresented, selectedSection == .skills, let id = selectedSkill?.id else { return }
        preloadSkillDetail(id: id)
    }

    public func preloadSkillDetail(id: String) {
        if selectedSkillID == nil {
            suppressInspectorPreviewSync = true
            selectedSkillID = id
            suppressInspectorPreviewSync = false
        }
        if detailedSkill?.id == id, detailedSkill?.document?.raw != nil { return }
        skillDetailTask?.cancel()
        skillDetailTask = nil
        skillDetailRequestToken &+= 1
        let requestToken = skillDetailRequestToken
        skillDetailLoading = true
        skillDetailTask = Task { [weak self] in
            guard let self else { return }
            defer {
                if self.skillDetailRequestToken == requestToken && (self.selectedSkillID ?? id) == id {
                    self.skillDetailLoading = false
                }
            }
            guard !Task.isCancelled, self.skillDetailRequestToken == requestToken else { return }
            guard let client = self.apiClient else { return }
            do {
                let detail = try await client.getSkill(id: id)
                guard !Task.isCancelled, self.skillDetailRequestToken == requestToken, (self.selectedSkillID ?? id) == id else { return }
                self.detailedSkill = detail
            } catch {
                if !Task.isCancelled && !(error is CancellationError) && self.skillDetailRequestToken == requestToken && (self.selectedSkillID ?? id) == id {
                    self.lastError = "Skill 详情加载失败：\(error.localizedDescription)"
                }
            }
        }
    }

    public func openSkillDetail(id: String) {
        skillDetailTask?.cancel()
        skillDetailTask = nil
        skillDetailRequestToken &+= 1
        let requestToken = skillDetailRequestToken

        suppressInspectorPreviewSync = true
        selectedSkillID = id
        suppressInspectorPreviewSync = false

        if detailedSkill?.id != id {
            detailedSkill = nil
        }
        skillDetailLoading = true
        skillDetailSheetPresented = true

        skillDetailTask = Task { [weak self] in
            guard let self else { return }
            defer {
                if self.skillDetailRequestToken == requestToken && self.selectedSkillID == id {
                    self.skillDetailLoading = false
                }
            }
            guard !Task.isCancelled, self.skillDetailRequestToken == requestToken, self.selectedSkillID == id else { return }
            guard let client = self.apiClient else { return }
            do {
                let detail = try await client.getSkill(id: id)
                guard !Task.isCancelled, self.skillDetailRequestToken == requestToken, self.selectedSkillID == id else { return }
                self.detailedSkill = detail
            } catch {
                if !Task.isCancelled && !(error is CancellationError) && self.skillDetailRequestToken == requestToken && self.selectedSkillID == id {
                    self.lastError = "Skill 详情加载失败：\(error.localizedDescription)"
                }
            }
        }
    }

    // MARK: - Skill Plans (Bind / Unbind / Adopt / Edit / Update / Copy / Delete)

    public func requestSkillBinding(skill: SkillItemDTO, harness: String, enable: Bool) async {
        guard let client = apiClient, let hash = skill.contentHash else {
            notify("缺少内容校验 Hash，请先刷新资产", tone: .error)
            return
        }
        do {
            let plan = enable
                ? try await client.createBindPlan(skillId: skill.id, harness: harness, expectedHash: hash)
                : try await client.createUnbindPlan(skillId: skill.id, harness: harness, expectedHash: hash)
            pendingPlan = plan
        } catch {
            notify("生成绑定 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func requestSkillAdopt(skill: SkillItemDTO) async {
        guard let client = apiClient, let hash = skill.contentHash else { return }
        do {
            pendingPlan = try await client.createAdoptPlan(skillId: skill.id, expectedHash: hash)
        } catch {
            notify("生成接管 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func requestSkillCopy(skill: SkillItemDTO) async {
        guard let client = apiClient, let hash = skill.contentHash else { return }
        do {
            pendingPlan = try await client.createCopyPlan(skillId: skill.id, expectedHash: hash)
        } catch {
            notify("生成复制 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func requestSkillEdit(skill: SkillItemDTO, raw: String) async {
        guard let client = apiClient, let hash = skill.contentHash else { return }
        do {
            pendingPlan = try await client.createEditPlan(skillId: skill.id, expectedHash: hash, raw: raw)
        } catch {
            notify("生成编辑 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func requestSkillUpdate(skill: SkillItemDTO, strategy: String) async {
        guard let client = apiClient, let hash = skill.contentHash else { return }
        do {
            pendingPlan = try await client.createUpdatePlan(skillId: skill.id, expectedHash: hash, strategy: strategy)
        } catch {
            notify("检查更新失败：\(error.localizedDescription)", tone: .error)
        }
    }

    @discardableResult
    public func updateSkillSource(
        skillId: String,
        mode: String,
        repositoryUrl: String? = nil,
        sourcePath: String? = nil,
        customGroup: String? = nil,
        successMessage: String = "已更新来源归属"
    ) async -> Bool {
        guard let client = apiClient else { return false }
        isUpdatingSkillSource = true
        busyMessage = "正在更新来源归属…"
        defer {
            isUpdatingSkillSource = false
            busyMessage = nil
        }
        do {
            let updated = try await client.updateSkillSource(
                skillId: skillId,
                mode: mode,
                repositoryUrl: repositoryUrl,
                sourcePath: sourcePath,
                customGroup: customGroup
            )
            if selectedSkillID == skillId {
                detailedSkill = updated
            }
            await loadSkills(view: skillFilter)
            notify(successMessage)
            return true
        } catch {
            notify("更新来源失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func requestSkillDelete(skill: SkillItemDTO) async {
        guard let client = apiClient, let hash = skill.contentHash else { return }
        do {
            pendingPlan = try await client.createDeletePlan(skillId: skill.id, expectedHash: hash)
        } catch {
            notify("生成删除 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func applyPendingPlan(skipBackup: Bool = false) async {
        guard let client = apiClient, let plan = pendingPlan else { return }
        let effectiveSkipBackup = plan.isMCPPlan ? false : skipBackup
        isApplyingPlan = true
        busyMessage = plan.kind == "delete" ? "正在删除 Skill…" : (plan.kind == "adopt" ? "正在接管 Skill…" : "正在应用变更…")
        defer {
            isApplyingPlan = false
            busyMessage = nil
        }
        do {
            let result = try await client.applyPlan(planId: plan.id, skipBackup: effectiveSkipBackup)
            pendingPlan = nil
            if let snap = result.mcpSnapshot {
                mcpServers = snap.servers
                mcpSummary = snap.summary
            }
            await refreshAll()
            if plan.kind == "delete" {
                skillDetailTask?.cancel()
                skillDetailTask = nil
                skillDetailRequestToken &+= 1
                if skillDetailSheetPresented {
                    skillDetailSheetPresented = false
                }
                if detailedSkill?.id == plan.skillId || detailedSkill?.id == selectedSkillID {
                    detailedSkill = nil
                }
            } else if let sid = selectedSkillID,
                      skillDetailSheetPresented || inspectorPresented || detailedSkill?.id == sid {
                if let detail = try? await client.getSkill(id: sid), selectedSkillID == sid {
                    detailedSkill = detail
                }
            }
            if plan.kind == "delete" {
                notify(effectiveSkipBackup ? "已直接删除 Skill" : "已备份并删除 Skill")
            } else if plan.kind == "plugin_uninstall" {
                notify("已卸载 Plugin")
            } else if plan.isMCPPlan {
                notify(L10n.t("已自动备份并应用 MCP 变更计划", "Backed up and applied MCP Plan", locale: locale))
            } else {
                notify(effectiveSkipBackup ? "已直接应用变更 Plan" : "已备份并成功应用变更 Plan")
            }
        } catch {
            notify("应用 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - Plugins

    public func openPluginDetail(id: String) {
        selectedPluginID = id
        pluginDetailSheetPresented = true
        Task {
            guard let client = apiClient else { return }
            if let ops = try? await client.listPluginOperations() {
                pluginOperations = ops.operations ?? []
            }
        }
    }

    public func requestPluginAction(plugin: PluginRecordDTO, action: String) async {
        guard let client = apiClient else { return }
        do {
            pendingPlan = try await client.createPluginPlan(id: plugin.id, action: action, expectedHash: plugin.contentHash ?? "")
        } catch {
            notify("生成 Plugin Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - AI Tools

    public func closeToolOperationSheet() {
        activeToolOperationTask?.cancel()
        activeToolOperationTask = nil
        toolOperationSheetPresented = false
        activeToolOperation = nil
        activeToolOperationOutput = ""
    }

    public func openSettings(_ section: SettingsSection? = nil) {
        if let section {
            selectedSettingsSection = section
        }
        settingsSearch = ""
        settingsModeActive = true
        Task {
            await loadAppSettings()
            await loadToolSettings()
            await loadDoctor()
        }
    }

    public func closeSettings() {
        settingsModeActive = false
        settingsSearch = ""
    }

    public func loadAppSettings() async {
        guard let client = apiClient else { return }
        isLoadingSettings = true
        settingsError = nil
        defer { isLoadingSettings = false }
        do {
            let loaded = try await client.getSettings()
            appSettings = loaded
            if let tools = loaded.tools {
                toolSettings = tools
            }
        } catch {
            settingsError = error.localizedDescription
        }
    }

    public func saveAppSettings(_ body: AppSettingsUpdateBody) async -> Bool {
        guard let client = apiClient else { return false }
        settingsError = nil
        do {
            let updated = try await client.updateSettings(body)
            appSettings = updated
            if let tools = updated.tools {
                toolSettings = tools
            }
            if let nextLocale = AppLocale(rawValue: updated.general.locale), nextLocale != locale {
                locale = nextLocale
            }
            notify("设置已保存")
            if body.harnesses != nil {
                await loadDoctor()
            }
            return true
        } catch {
            settingsError = error.localizedDescription
            notify("保存设置失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func loadDoctor() async {
        guard let client = apiClient else { return }
        isRunningDoctor = true
        doctorError = nil
        defer { isRunningDoctor = false }
        do {
            doctorReport = try await client.getDoctor()
        } catch {
            doctorError = error.localizedDescription
        }
    }

    public func runDoctor() async {
        guard let client = apiClient else { return }
        isRunningDoctor = true
        doctorError = nil
        defer { isRunningDoctor = false }
        do {
            let report = try await client.runDoctor()
            doctorReport = report
            notify("环境诊断完成：\(report.summary.healthy) 项健康，\(report.summary.warnings) 项警告，\(report.summary.errors) 项异常")
        } catch {
            doctorError = error.localizedDescription
            notify("环境诊断失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func scanToolsOnly() async {
        guard let client = apiClient else { return }
        if let scanned = try? await client.scanTools(), let list = scanned.tools {
            tools = list
            notify("已重新扫描本机 \(list.count) 个 AI 工具")
        }
    }

    public func loadToolSettings() async {
        guard let client = apiClient else { return }
        if let settings = try? await client.getToolSettings() {
            toolSettings = settings
        }
    }

    public func saveToolSettings(mode: String, customRegistry: String, fallbackToOfficial: Bool) async -> Bool {
        guard let client = apiClient else { return false }
        do {
            let updated = try await client.updateToolSettings(
                ToolSettingsUpdateBody(
                    npmRegistryMode: mode,
                    customNpmRegistry: customRegistry,
                    fallbackToOfficial: fallbackToOfficial
                )
            )
            toolSettings = updated
            notify("已更新工具安装源设置：\(updated.effectiveNpmRegistry)")
            _ = try? await client.scanTools()
            tools = (try? await client.listTools())?.tools ?? tools
            return true
        } catch {
            notify("保存工具更新源失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func runToolAction(tool: ToolSnapshotDTO, action: String, forceOfficialRegistry: Bool = false) async {
        guard let client = apiClient else { return }
        activeToolOperationTask?.cancel()
        activeToolOperationTask = nil
        do {
            let accepted = try await client.startToolAction(id: tool.id, action: action, forceOfficialRegistry: forceOfficialRegistry)
            let opID = accepted.operationId
            let actionLabel = action == "repair" ? (forceOfficialRegistry ? "官方源重装" : "重新安装") : action
            activeToolOperationOutput = "正在启动 \(actionLabel) \(tool.definition.name)…\n"
            activeToolOperation = ToolOperationDTO(
                id: opID,
                toolId: tool.id,
                action: action,
                status: accepted.status ?? "queued",
                startedAt: nil,
                completedAt: nil,
                finishedAt: nil,
                output: nil,
                summary: nil,
                failure: nil
            )
            toolOperationSheetPresented = true

            activeToolOperationTask = Task { [weak self] in
                guard let self else { return }
                let streamTask = Task { [weak self] in
                    guard let self else { return }
                    do {
                        for try await event in client.streamToolOperation(id: opID) {
                            guard !Task.isCancelled else { break }
                            if event.type == "output", let chunk = event.data, !chunk.isEmpty {
                                self.activeToolOperationOutput += chunk
                            } else if event.type == "status", let status = event.status, let current = self.activeToolOperation, current.id == opID {
                                self.activeToolOperation = ToolOperationDTO(
                                    id: current.id,
                                    toolId: current.toolId,
                                    action: current.action,
                                    status: status,
                                    startedAt: current.startedAt,
                                    completedAt: current.completedAt,
                                    finishedAt: current.finishedAt,
                                    output: current.output,
                                    summary: current.summary,
                                    failure: current.failure
                                )
                            }
                        }
                    } catch {
                        // Stream errors fall back cleanly to status polling below.
                    }
                }
                defer { streamTask.cancel() }

                let terminalStates: Set<String> = ["succeeded", "failed", "cancelled", "interrupted"]
                for _ in 0..<360 {
                    if Task.isCancelled { break }
                    if let op = try? await client.getToolOperation(id: opID) {
                        self.activeToolOperation = op
                        let lowered = op.status.lowercased()
                        if terminalStates.contains(lowered) {
                            if lowered == "failed", let failure = op.failure {
                                var line = "\n[失败] \(failure.message)"
                                if let detail = failure.detail, !detail.isEmpty {
                                    line += "\n\(detail)"
                                }
                                self.activeToolOperationOutput += line + "\n"
                            } else if lowered == "succeeded" {
                                self.activeToolOperationOutput += "\n[完成] \(tool.definition.name) \(action) 已完成。\n"
                            }
                            await self.refreshAll()
                            break
                        }
                    }
                    try? await Task.sleep(for: .seconds(1))
                }
            }
        } catch {
            notify("启动工具操作失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - Marketplace

    public func scheduleMarketplaceSearch(immediate: Bool = false) {
        let trimmed = marketplaceQuery.trimmingCharacters(in: .whitespacesAndNewlines)
        let target = trimmed.count >= 2 ? trimmed : ""

        // If cleared back to empty and we already have the popular cache, restore immediately without flicker
        if target.isEmpty {
            marketplaceSearchTask?.cancel()
            if marketplaceSubmittedQuery != "" {
                marketplaceSubmittedQuery = ""
                if !marketplacePopularCache.isEmpty {
                    marketplaceItems = marketplacePopularCache
                    marketplaceLoading = false
                    return
                }
            } else if !marketplaceItems.isEmpty {
                return
            }
        } else if target == marketplaceSubmittedQuery && !marketplaceItems.isEmpty && !immediate {
            return
        }

        marketplaceSearchTask?.cancel()
        marketplaceSearchTask = Task {
            if !immediate && !target.isEmpty {
                try? await Task.sleep(for: .milliseconds(300))
            }
            guard !Task.isCancelled else { return }
            marketplaceSubmittedQuery = target
            await loadMarketplace(queryOverride: target)
        }
    }

    public func loadMarketplace(queryOverride: String? = nil) async {
        guard let client = apiClient else { return }
        let query = queryOverride ?? marketplaceQuery.trimmingCharacters(in: .whitespacesAndNewlines)
        marketplaceLoading = true
        defer {
            if marketplaceSubmittedQuery == query || queryOverride == nil {
                marketplaceLoading = false
            }
        }
        do {
            let items = (try await client.listMarketplaceSkills(query: query)).items ?? []
            guard !Task.isCancelled else { return }
            marketplaceItems = items
            if query.isEmpty {
                marketplacePopularCache = items
            }
        } catch {
            if !Task.isCancelled && (error as? URLError)?.code != .cancelled {
                notify("加载商城失败：\(error.localizedDescription)", tone: .error)
            }
        }
    }

    public func openMarketplaceDetail(id: String) {
        selectedMarketplaceID = id
        marketplaceDetail = nil
        marketplaceDetailError = nil
        marketplaceDetailSheetPresented = true
        Task {
            guard let client = apiClient else { return }
            do {
                marketplaceDetail = try await client.getMarketplaceSkill(id: id)
            } catch {
                marketplaceDetailError = error.localizedDescription
                notify("加载源码证据失败：\(error.localizedDescription)", tone: .error)
            }
        }
    }

    public func requestMarketplaceInstall(itemId: String) async {
        guard let client = apiClient else { return }
        do {
            let intent = try await client.createMarketplaceInstallIntent(itemId: itemId)
            pendingPlan = try await client.createMarketplaceInstallPlan(intentId: intent.id)
        } catch {
            notify("生成商城安装 Plan 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - Logs

    public func refreshLogs() async {
        guard let client = apiClient else { return }
        async let opsReq = try? client.listOperations()
        async let toolOpsReq = try? client.listToolOperations()
        async let pluginOpsReq = try? client.listPluginOperations()
        async let logsReq = logPaused ? nil : (try? client.listApplicationLogs())

        if let ops = await opsReq { operations = ops.operations ?? [] }
        if let tops = await toolOpsReq { toolOperations = tops.operations ?? [] }
        if let pops = await pluginOpsReq { pluginOperations = pops.operations ?? [] }
        if !logPaused, let logs = await logsReq { applicationLogs = logs.entries ?? [] }
    }

    // MARK: - Global Rules

    public func loadRules() async {
        guard let client = apiClient else { return }
        if let snap = try? await client.getRulesSnapshot() {
            rules = snap.rules
            ruleTargets = snap.targets
        }
    }

    public func saveRule(_ rule: RuleItemDTO) async {
        guard let client = apiClient else { return }
        do {
            _ = try await client.saveRule(rule)
            await loadRules()
            notify("已保存规则「\(rule.title)」")
        } catch {
            notify("保存规则失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func deleteRule(id: String) async {
        guard let client = apiClient else { return }
        do {
            try await client.deleteRule(id: id)
            await loadRules()
            notify("已删除规则")
        } catch {
            notify("删除规则失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func reorderRules(scope: String, ids: [String]) async {
        guard let client = apiClient else { return }
        do {
            let snap = try await client.reorderRules(scope: scope, ids: ids)
            rules = snap.rules
            ruleTargets = snap.targets
        } catch {
            notify("调整规则顺序失败：\(error.localizedDescription)", tone: .error)
        }
    }

    public func setTargetRuleOrder(targetId: String, ids: [String]) async -> Bool {
        guard let client = apiClient else { return false }
        do {
            let snap = try await client.setTargetRuleOrder(targetId: targetId, ids: ids)
            rules = snap.rules
            ruleTargets = snap.targets
            notify(ids.isEmpty ? "已恢复默认规则顺序" : "已保存该端规则生效顺序")
            return true
        } catch {
            notify("保存生效顺序失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func adoptRuleBlocks(targetId: String, decisions: [RuleAdoptDecisionBody], skipBackup: Bool = false) async -> Bool {
        guard let client = apiClient else { return false }
        do {
            let snap = try await client.adoptRuleBlocks(targetId: targetId, decisions: decisions, skipBackup: skipBackup)
            rules = snap.rules
            ruleTargets = snap.targets
            return true
        } catch {
            notify("收编失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func previewRuleDiff(targetId: String) async -> TargetDiffPreviewDTO? {
        guard let client = apiClient else { return nil }
        return try? await client.previewRuleDiff(targetId: targetId)
    }

    public func syncRules(targetIds: [String] = []) async {
        guard let client = apiClient else { return }
        busyMessage = "正在同步全局规则到客户端…"
        defer { busyMessage = nil }
        do {
            let res = try await client.syncRules(targetIds: targetIds)
            await loadRules()
            notify("已备份并同步 \(res.syncedTargets.count) 个客户端规则文件")
        } catch {
            notify("同步规则失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - MCP Servers

    public func loadMCPServers() async {
        guard let client = apiClient else { return }
        do {
            let res = try await client.listMCPServers()
            mcpServers = res.servers
            mcpSummary = res.summary
            syncLastProbeResults(from: res.servers)
            mcpError = nil
        } catch {
            mcpError = readableMCPError(error)
        }
    }

    public func scanMCPServers() async {
        guard let client = apiClient else { return }
        isScanningMCP = true
        mcpError = nil
        defer { isScanningMCP = false }
        do {
            let res = try await client.scanMCPServers()
            mcpServers = res.servers
            mcpSummary = res.summary
            syncLastProbeResults(from: res.servers)
            notify(L10n.t(
                "已扫描 6 端 MCP 配置，共发现 \(res.summary.total) 项",
                "Scanned 6 harnesses: \(res.summary.total) MCP servers found",
                locale: locale
            ))
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("扫描 MCP 配置失败。", "Failed to scan MCP configurations.", locale: locale))
        }
    }

    @discardableResult
    public func loadMCPServerDetail(id: String) async -> MCPServerItemDTO? {
        guard let client = apiClient else { return nil }
        isLoadingMCPDetail = true
        defer { isLoadingMCPDetail = false }
        do {
            let detail = try await client.getMCPServer(id: id)
            selectedMCPDetail = detail
            if let lastProbe = detail.lastProbe {
                mcpProbeResults[detail.id] = lastProbe
            }
            return detail
        } catch {
            mcpError = readableMCPError(error)
            let fallback = mcpServers.first(where: { $0.id == id })
            selectedMCPDetail = fallback
            return fallback
        }
    }

    public func probeResult(for server: MCPServerItemDTO) -> MCPProbeResultDTO? {
        mcpProbeResults[server.id] ?? server.lastProbe
    }

    @discardableResult
    public func probeMCPServer(id: String, harness: String? = nil, timeoutMs: Int? = nil) async -> MCPProbeResultDTO? {
        guard let client = apiClient else { return nil }
        guard !probingMCPServerIDs.contains(id) else { return nil }
        probingMCPServerIDs.insert(id)
        mcpError = nil
        defer { probingMCPServerIDs.remove(id) }
        do {
            let result = try await client.probeMCPServer(id: id, harness: harness, timeoutMs: timeoutMs)
            mcpProbeResults[id] = result
            if result.isHealthy {
                notify(L10n.t(
                    "探测成功：\(id) · \(result.latencyMs)ms · \(result.toolCount) 个工具",
                    "Probe succeeded: \(id) · \(result.latencyMs)ms · \(result.toolCount) tools",
                    locale: locale
                ))
            } else {
                let statusText = L10n.mcpProbeStatus(result.status, locale: locale)
                let detail = result.errorMessage.map { "（\($0)）" } ?? ""
                notify(L10n.t(
                    "探测未通过：\(id) · \(statusText)\(detail)",
                    "Probe failed: \(id) · \(statusText)\(detail)",
                    locale: locale
                ), tone: .error)
            }
            return result
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("MCP 协议探测失败。", "MCP protocol probe failed.", locale: locale))
            return nil
        }
    }

    public func loadMCPSecrets() async {
        guard let client = apiClient else { return }
        isLoadingMCPSecrets = true
        mcpSecretsError = nil
        defer { isLoadingMCPSecrets = false }
        do {
            let res = try await client.listMCPSecrets()
            mcpSecretsVaultPath = res.vaultPath
            mcpSecretsPermissionsOK = res.permissionsOk
            mcpSecrets = res.secrets
        } catch {
            if let apiErr = error as? APIError, apiErr.apiErrorCode == "secret_vault_insecure_permissions" {
                mcpSecretsPermissionsOK = false
            }
            mcpSecretsError = readableMCPError(error)
        }
    }

    @discardableResult
    public func saveMCPSecret(name: String, value: String, description: String? = nil) async -> Bool {
        guard let client = apiClient else { return false }
        let trimmedName = name.trimmingCharacters(in: .whitespacesAndNewlines)
        let trimmedDesc = description?.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmedName.isEmpty, !value.isEmpty else {
            mcpSecretsError = L10n.t(
                "Secret 名称和值不能为空",
                "Secret name and value are required",
                locale: locale
            )
            return false
        }
        isSavingMCPSecret = true
        mcpSecretsError = nil
        defer { isSavingMCPSecret = false }
        do {
            let saved = try await client.upsertMCPSecret(
                name: trimmedName,
                value: value,
                description: (trimmedDesc?.isEmpty == false) ? trimmedDesc : nil
            )
            await loadMCPSecrets()
            if saved.referencedBy.isEmpty {
                notify(L10n.t(
                    "已保存 Secret「\(saved.name)」至 0600 保险库",
                    "Saved secret \"\(saved.name)\" to 0600 vault",
                    locale: locale
                ))
            } else {
                let refs = saved.referencedBy.joined(separator: ", ")
                notify(L10n.t(
                    "已更新 Secret「\(saved.name)」（被 \(refs) 引用，如需刷新宿主配置请执行同步）",
                    "Updated secret \"\(saved.name)\" (referenced by \(refs); sync to refresh harness configs)",
                    locale: locale
                ))
            }
            return true
        } catch {
            mcpSecretsError = readableMCPError(error, fallback: L10n.t("保存 Secret 失败。", "Failed to save secret.", locale: locale))
            return false
        }
    }

    @discardableResult
    public func deleteMCPSecret(name: String) async -> Bool {
        guard let client = apiClient else { return false }
        guard !deletingMCPSecretNames.contains(name) else { return false }
        deletingMCPSecretNames.insert(name)
        mcpSecretsError = nil
        defer { deletingMCPSecretNames.remove(name) }
        do {
            _ = try await client.deleteMCPSecret(name: name)
            mcpSecrets.removeAll { $0.name == name }
            await loadMCPSecrets()
            notify(L10n.t("已删除 Secret「\(name)」", "Deleted secret \"\(name)\"", locale: locale))
            return true
        } catch {
            let message: String
            if let apiErr = error as? APIError, apiErr.apiErrorCode == "secret_in_use" {
                let detail = apiErr.parsedErrorBody?.detail ?? ""
                let refsHint = detail.isEmpty ? "" : "（\(detail)）"
                message = L10n.t(
                    "无法删除 Secret「\(name)」：仍被受管 MCP 引用\(refsHint)，请先移除对应的 ${secret:\(name)} 引用后再删除。",
                    "Cannot delete secret \"\(name)\": still referenced by managed MCP servers\(refsHint). Remove ${secret:\(name)} references first.",
                    locale: locale
                )
            } else {
                message = readableMCPError(error)
            }
            mcpSecretsError = message
            return false
        }
    }

    private func syncLastProbeResults(from servers: [MCPServerItemDTO]) {
        for srv in servers {
            if let probe = srv.lastProbe {
                mcpProbeResults[srv.id] = probe
            }
        }
    }

    public func openMCPDriftAdoptSheet(
        server: MCPServerItemDTO,
        sourceHarness: String? = nil,
        bindTargets: [String] = [],
        guidance: String? = nil
    ) {
        guard guardMutableMCP(server) else { return }
        mcpError = nil
        mcpDriftAdoptError = nil
        pendingMCPDriftAdoptSourceHarness = sourceHarness
        pendingMCPDriftAdoptBindTargets = bindTargets
        pendingMCPDriftAdoptGuidance = guidance
        pendingMCPDriftAdoptServer = server
    }

    public func dismissMCPDriftAdoptSheet() {
        pendingMCPDriftAdoptServer = nil
        pendingMCPDriftAdoptSourceHarness = nil
        pendingMCPDriftAdoptBindTargets = []
        pendingMCPDriftAdoptGuidance = nil
        mcpDriftAdoptError = nil
    }

    public func dismissPendingMCPPlan() {
        pendingMCPPlan = nil
        mcpPlanError = nil
        mcpError = nil
        lastMCPPlanRetrySpec = nil
    }

    public func handleMCPHarnessCapsuleTap(server: MCPServerItemDTO, harness: String) async {
        guard guardMutableMCP(server) else { return }
        let state = server.bindingState(for: harness)
        if state == "readonly_external" {
            _ = guardMutableMCP(server)
            return
        }
        if state == "broken_path" {
            await requestMCPFixPlan(server: server, harness: harness)
            return
        }
        if !server.isAdopted {
            openMCPDriftAdoptSheet(
                server: server,
                sourceHarness: state == "unmanaged" ? harness : nil,
                bindTargets: state == "disabled" ? [harness] : [],
                guidance: L10n.mcpAdoptGuidance(locale: locale)
            )
            return
        }
        switch state {
        case "synced":
            await requestMCPUnbindPlan(server: server, harnesses: [harness])
        case "drifted":
            openMCPDriftAdoptSheet(server: server, sourceHarness: harness)
        default:
            await requestMCPBindPlan(server: server, harnesses: [harness])
        }
    }

    @discardableResult
    public func requestMCPAdoptPlan(
        server: MCPServerItemDTO,
        sourceHarness: String? = nil,
        alignOtherHarnesses: Bool = false,
        bindTargets: [String] = []
    ) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        mcpDriftAdoptError = nil
        let spec = MCPPlanRetrySpec.adopt(
            serverId: server.id,
            sourceHarness: sourceHarness,
            alignOtherHarnesses: alignOtherHarnesses,
            bindTargets: bindTargets
        )
        do {
            let body = MCPAdoptPlanRequestBody(
                sourceHarness: sourceHarness,
                alignOtherHarnesses: alignOtherHarnesses ? true : nil,
                bindTargets: bindTargets.isEmpty ? nil : bindTargets
            )
            let plan = try await client.createMCPAdoptPlan(id: server.id, body: body)
            lastMCPPlanRetrySpec = spec
            dismissMCPDriftAdoptSheet()
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            if let apiErr = error as? APIError, apiErr.apiErrorCode == "mcp_adopt_conflict" {
                pendingMCPDriftAdoptBindTargets = bindTargets
                pendingMCPDriftAdoptServer = server
                return false
            }
            let message = readableMCPError(error, fallback: L10n.t("生成 MCP 采纳计划失败。", "Failed to create MCP adopt plan.", locale: locale))
            if pendingMCPDriftAdoptServer != nil {
                mcpDriftAdoptError = message
            } else {
                mcpError = message
            }
            return false
        }
    }

    @discardableResult
    public func requestMCPBindPlan(server: MCPServerItemDTO, harnesses: [String]) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        do {
            let plan = try await client.createMCPBindPlan(id: server.id, harnesses: harnesses)
            lastMCPPlanRetrySpec = .bind(serverId: server.id, harnesses: harnesses)
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("生成 MCP 启用计划失败。", "Failed to create MCP bind plan.", locale: locale))
            return false
        }
    }

    @discardableResult
    public func requestMCPUnbindPlan(server: MCPServerItemDTO, harnesses: [String]) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        do {
            let plan = try await client.createMCPUnbindPlan(id: server.id, harnesses: harnesses)
            lastMCPPlanRetrySpec = .unbind(serverId: server.id, harnesses: harnesses)
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("生成 MCP 停用计划失败。", "Failed to create MCP unbind plan.", locale: locale))
            return false
        }
    }

    @discardableResult
    public func requestMCPSyncPlan(
        server: MCPServerItemDTO,
        direction: String,
        sourceHarness: String? = nil,
        targetHarnesses: [String] = []
    ) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        mcpDriftAdoptError = nil
        do {
            let body = MCPSyncPlanRequestBody(
                direction: direction,
                sourceHarness: sourceHarness,
                targetHarnesses: targetHarnesses.isEmpty ? nil : targetHarnesses
            )
            let plan = try await client.createMCPSyncPlan(id: server.id, body: body)
            lastMCPPlanRetrySpec = .sync(
                serverId: server.id,
                direction: direction,
                sourceHarness: sourceHarness,
                targetHarnesses: targetHarnesses
            )
            dismissMCPDriftAdoptSheet()
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            let message = readableMCPError(error, fallback: L10n.t("生成 MCP 漂移同步计划失败。", "Failed to create MCP sync plan.", locale: locale))
            if pendingMCPDriftAdoptServer != nil {
                mcpDriftAdoptError = message
            } else {
                mcpError = message
            }
            return false
        }
    }

    @discardableResult
    public func requestMCPFixPlan(server: MCPServerItemDTO, harness: String? = nil) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        do {
            let plan = try await client.createMCPFixPlan(id: server.id, harness: harness)
            lastMCPPlanRetrySpec = .fix(serverId: server.id, harness: harness)
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("生成 MCP 修复计划失败。", "Failed to create MCP fix plan.", locale: locale))
            return false
        }
    }

    @discardableResult
    public func requestMCPDeletePlan(
        server: MCPServerItemDTO,
        scope: String = "all",
        harnesses: [String] = []
    ) async -> Bool {
        guard let client = apiClient else { return false }
        guard guardMutableMCP(server) else { return false }
        mcpError = nil
        do {
            let body = MCPDeletePlanRequestBody(
                scope: scope,
                harnesses: harnesses.isEmpty ? nil : harnesses
            )
            let plan = try await client.createMCPDeletePlan(id: server.id, body: body)
            lastMCPPlanRetrySpec = .delete(serverId: server.id, scope: scope, harnesses: harnesses)
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            mcpError = readableMCPError(error, fallback: L10n.t("生成 MCP 删除计划失败。", "Failed to create MCP delete plan.", locale: locale))
            return false
        }
    }

    @discardableResult
    public func requestMCPUpsertPlan(_ body: UpsertMCPRequestBody) async -> Bool {
        guard let client = apiClient else { return false }
        if let existing = mcpServers.first(where: { $0.id == body.name }), !guardMutableMCP(existing) {
            return false
        }
        mcpError = nil
        mcpUpsertError = nil
        do {
            let plan = try await client.createMCPUpsertPlan(body)
            lastMCPPlanRetrySpec = .upsert(body)
            mcpPlanError = nil
            pendingMCPPlan = plan
            return true
        } catch {
            let message = readableMCPError(error, fallback: L10n.t("生成 MCP 写入计划失败。", "Failed to create MCP save plan.", locale: locale))
            mcpUpsertError = message
            return false
        }
    }

    public func retryPendingMCPPlan() async {
        guard let spec = lastMCPPlanRetrySpec else {
            await scanMCPServers()
            return
        }
        await scanMCPServers()
        switch spec {
        case .adopt(let serverId, let sourceHarness, let align, let bindTargets):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPAdoptPlan(
                    server: srv,
                    sourceHarness: sourceHarness,
                    alignOtherHarnesses: align,
                    bindTargets: bindTargets
                )
            }
        case .bind(let serverId, let harnesses):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPBindPlan(server: srv, harnesses: harnesses)
            }
        case .unbind(let serverId, let harnesses):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPUnbindPlan(server: srv, harnesses: harnesses)
            }
        case .sync(let serverId, let direction, let sourceHarness, let targetHarnesses):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPSyncPlan(
                    server: srv,
                    direction: direction,
                    sourceHarness: sourceHarness,
                    targetHarnesses: targetHarnesses
                )
            }
        case .fix(let serverId, let harness):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPFixPlan(server: srv, harness: harness)
            }
        case .delete(let serverId, let scope, let harnesses):
            if let srv = mcpServers.first(where: { $0.id == serverId }) {
                await requestMCPDeletePlan(server: srv, scope: scope, harnesses: harnesses)
            }
        case .upsert(let body):
            await requestMCPUpsertPlan(body)
        }
    }

    @discardableResult
    public func applyPendingMCPPlan() async -> Bool {
        guard let client = apiClient, let plan = pendingMCPPlan else { return false }
        if !plan.canApply {
            let message = L10n.t(
                "该计划存在阻断冲突，无法执行。请处理冲突或重新扫描后生成新计划。",
                "This plan has blocking conflicts and cannot be applied. Resolve conflicts or rescan to create a new plan.",
                locale: locale
            )
            mcpPlanError = message
            mcpError = message
            return false
        }
        if plan.isExpired() {
            let message = L10n.t(
                "该变更计划已超过 15 分钟有效期，请重新扫描并生成新计划。",
                "This plan has expired (15-minute TTL). Rescan and generate a fresh plan.",
                locale: locale
            )
            mcpPlanError = message
            mcpError = message
            return false
        }

        isApplyingMCPPlan = true
        mcpPlanError = nil
        mcpError = nil
        busyMessage = L10n.t("正在自动备份并执行 MCP 变更…", "Backing up and applying MCP plan…", locale: locale)
        defer {
            isApplyingMCPPlan = false
            busyMessage = nil
        }

        do {
            // Mandatory backup invariant: never pass skipBackup=true for MCP operations.
            let result = try await client.applyPlan(planId: plan.id, skipBackup: false)
            pendingMCPPlan = nil
            mcpPlanError = nil
            lastMCPPlanRetrySpec = nil

            if let snap = result.mcpSnapshot {
                mcpServers = snap.servers
                mcpSummary = snap.summary
            } else {
                await loadMCPServers()
            }

            if plan.kind == "mcp_delete" {
                if selectedMCPDetail?.id == plan.mcpServerId {
                    selectedMCPDetail = nil
                }
            } else if let targetID = plan.mcpServerId ?? plan.mcp?.serverId,
                      selectedMCPDetail?.id == targetID {
                _ = await loadMCPServerDetail(id: targetID)
            }

            async let logsTask: Void = refreshLogs()
            async let overviewReq = try? client.getOverview()
            _ = await logsTask
            if let freshOverview = await overviewReq {
                overview = freshOverview
            }

            notify(L10n.t(
                "已自动备份并应用：\(L10n.mcpPlanKind(plan.kind, locale: locale))（可在日志页一键回滚）",
                "Backed up & applied: \(L10n.mcpPlanKind(plan.kind, locale: locale)) (rollback available in Logs)",
                locale: locale
            ), tone: .success)
            return true
        } catch {
            let message = readableMCPError(error, fallback: L10n.t("执行 MCP 变更计划失败。", "Failed to apply MCP plan.", locale: locale))
            mcpPlanError = message
            mcpError = message
            return false
        }
    }

    private func guardMutableMCP(_ server: MCPServerItemDTO) -> Bool {
        if server.isExternalReadonly {
            let reason = server.readonlyReason ?? L10n.t(
                "该 MCP 由外部宿主只读托管，禁止修改、同步或删除",
                "This MCP server is managed by an external readonly host and cannot be modified, synced, or deleted",
                locale: locale
            )
            mcpError = reason
            return false
        }
        return true
    }

    private func readableMCPError(_ error: Error, fallback: String? = nil) -> String {
        if let apiErr = error as? APIError {
            return apiErr.localizedMessage(locale: locale, fallback: fallback)
        }
        let desc = error.localizedDescription.trimmingCharacters(in: .whitespacesAndNewlines)
        if locale == .zh && !desc.isEmpty && !L10n.containsCJK(desc), let fallback {
            return fallback
        }
        return desc.isEmpty ? (fallback ?? L10n.t("操作失败，请重试。", "Operation failed. Please try again.", locale: locale)) : desc
    }

    // MARK: - Hooks

    public func loadHooks() async {
        guard let client = apiClient else { return }
        if let res = try? await client.listHooks() {
            hooks = res.items
            hooksSummary = res.summary
        }
    }

    public func cleanHooks(ids: [String] = [], backup: Bool = false) async {
        guard let client = apiClient else { return }
        busyMessage = "正在清理 Hook 配置…"
        defer { busyMessage = nil }
        do {
            let res = try await client.cleanHooks(ids: ids, backup: backup)
            hooks = res.snapshot.items
            hooksSummary = res.snapshot.summary
            notify(backup ? "已备份并清理 \(res.cleanedIds.count) 处 Hook 配置" : "已直接清理 \(res.cleanedIds.count) 处 Hook 配置")
        } catch {
            notify("清理 Hook 失败：\(error.localizedDescription)", tone: .error)
        }
    }

    // MARK: - Slash Commands

    public func loadCommands() async {
        guard let client = apiClient else { return }
        if let res = try? await client.listCommands() {
            commands = res.items
            commandsSummary = res.summary
        }
    }

    public func saveCommand(name: String, body: String, targets: [String: Bool]) async -> Bool {
        guard let client = apiClient else { return false }
        do {
            let res = try await client.saveCommand(SaveCommandRequestBody(name: name, body: body, targets: targets))
            commands = res.items
            commandsSummary = res.summary
            notify("已备份并同步保存 /\(name)")
            return true
        } catch {
            notify("保存斜杠命令失败：\(error.localizedDescription)", tone: .error)
            return false
        }
    }

    public func deleteCommand(name: String, skipBackup: Bool = true) async {
        guard let client = apiClient else { return }
        busyMessage = "正在删除 /\(name)…"
        defer { busyMessage = nil }
        do {
            let res = try await client.deleteCommand(name: name, skipBackup: skipBackup)
            commands = res.items
            commandsSummary = res.summary
            notify(skipBackup ? "已直接从所有客户端删除 /\(name)" : "已备份并从所有客户端删除 /\(name)")
        } catch {
            notify("删除斜杠命令失败：\(error.localizedDescription)", tone: .error)
        }
    }
}
