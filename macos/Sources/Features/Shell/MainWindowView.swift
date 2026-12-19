import AppKit
import SkillKingCore
import SwiftUI

// MARK: - Toolbar Subviews (Strictly scoped to Detail column)

struct ToolbarTitleView: View {
    @Bindable var store: AppStore

    var body: some View {
        Text(store.selectedSection.title(for: store.locale))
            .font(.system(size: 16, weight: .bold))
            .foregroundStyle(.primary)
            .lineLimit(1)
            .fixedSize(horizontal: true, vertical: false)
            .frame(minWidth: 100, alignment: .leading)
            .padding(.leading, 4)
    }
}

struct ToolbarCenterSegmentView: View {
    @Bindable var store: AppStore

    var body: some View {
        Group {
            if store.isShowingDetailPage {
                Color.clear.frame(width: 1, height: 1)
            } else if store.selectedSection == .skills {
                Picker("视图", selection: Binding(
                    get: { store.skillFilter },
                    set: { v in Task { await store.loadSkills(view: v) } }
                )) {
                    Text("使用中 (\(store.overview?.summary.skills.inUse ?? 0))").tag("managed")
                    Text("待确认 (\(store.overview?.summary.skills.needsReview ?? 0))").tag("review")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else if store.selectedSection == .plugins {
                Picker("插件筛选", selection: $store.pluginFilter) {
                    Text("已安装 (\(store.plugins.count))").tag("all")
                    Text("可更新 (\(store.plugins.filter { $0.updateState == "update_available" }.count))").tag("update")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else if store.selectedSection == .rules {
                Picker("规则分组", selection: $store.rulesTab) {
                    Text("通用基线 (\(store.rules.filter { $0.scope == "base" }.count))").tag("base")
                    Text("工具专属 (\(store.rules.filter { $0.scope == "harness" }.count))").tag("harness")
                    Text("各端生效状态 (\(store.ruleTargets.count))").tag("targets")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else if store.selectedSection == .mcp {
                let attentionCount = store.mcpServers.filter { $0.isDrifted || $0.health != "healthy" || !$0.issues.isEmpty }.count
                Picker(L10n.t("MCP 筛选", "MCP Filter", locale: store.locale), selection: $store.mcpFilter) {
                    Text(L10n.t("全部 (\(store.mcpSummary.total))", "All (\(store.mcpSummary.total))", locale: store.locale)).tag("all")
                    Text(L10n.t("已纳管 (\(store.mcpSummary.managed))", "Managed (\(store.mcpSummary.managed))", locale: store.locale)).tag("managed")
                    Text(L10n.t("待采纳 (\(store.mcpSummary.observed))", "Observed (\(store.mcpSummary.observed))", locale: store.locale)).tag("observed")
                    Text(L10n.t("异常与漂移 (\(attentionCount))", "Issues & Drift (\(attentionCount))", locale: store.locale)).tag("attention")
                    Text(L10n.t("只读 (\(store.mcpSummary.readonly))", "Readonly (\(store.mcpSummary.readonly))", locale: store.locale)).tag("readonly")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else if store.selectedSection == .hooks {
                Picker("Hooks 筛选", selection: $store.hooksFilter) {
                    Text("全部 (\(store.hooksSummary.total))").tag("all")
                    Text("僵尸 Hook (\(store.hooksSummary.zombie))").tag("zombie")
                    Text("正常 / 插件 (\(store.hooksSummary.healthy + store.hooksSummary.disabled))").tag("healthy")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else if store.selectedSection == .logs {
                Picker("日志类型", selection: $store.logsTab) {
                    Text("应用日志").tag("application")
                    Text("操作日志").tag("operations")
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
                .pointingHand()
                .padding(.horizontal, 4)
                .frame(height: 36)
                .glassEffect(.regular, in: .capsule)
            } else {
                Color.clear.frame(width: 1, height: 1)
            }
        }
    }
}

struct ToolbarDetailActionsView: View {
    @Bindable var store: AppStore
    @State private var isSearchExpanded = false
    @FocusState private var isSearchFocused: Bool

    var body: some View {
        HStack(spacing: 4) {
            if store.selectedSection == .skills {
                ToolbarGlyphButton(symbol: "folder.badge.plus", help: "导入文件夹") {
                    openImportFolderPicker(store: store)
                }
            }

            ToolbarGlyphButton(symbol: "command", help: "命令面板 (⌘K)") {
                store.commandPalettePresented = true
            }

            ToolbarGlyphButton(symbol: "arrow.clockwise", help: "重新扫描本机", disabled: store.isRefreshing) {
                Task { await store.rescanAll() }
            }

            if isSearchExpanded {
                HStack(spacing: 6) {
                    Image(systemName: "magnifyingglass")
                        .font(.system(size: 13))
                        .foregroundStyle(.secondary)
                    TextField(
                        store.selectedSection == .marketplace ? "搜索发现商城…" : "搜索 Skill…",
                        text: store.selectedSection == .marketplace ? $store.marketplaceQuery : $store.skillSearch
                    )
                    .textFieldStyle(.plain)
                    .font(SKFont.body)
                    .frame(width: 155)
                    .focused($isSearchFocused)
                    .onSubmit {
                        if store.selectedSection == .marketplace {
                            Task { await store.loadMarketplace() }
                        }
                    }
                    .onExitCommand {
                        withAnimation(.easeInOut(duration: 0.16)) { isSearchExpanded = false }
                    }
                    Button {
                        if store.selectedSection == .marketplace {
                            if !store.marketplaceQuery.isEmpty {
                                store.marketplaceQuery = ""
                                Task { await store.loadMarketplace() }
                            } else {
                                withAnimation(.easeInOut(duration: 0.16)) { isSearchExpanded = false }
                            }
                        } else {
                            if !store.skillSearch.isEmpty {
                                store.skillSearch = ""
                            } else {
                                withAnimation(.easeInOut(duration: 0.16)) { isSearchExpanded = false }
                            }
                        }
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .font(.system(size: 12))
                            .foregroundStyle(.secondary)
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                }
                .padding(.horizontal, 10)
                .frame(height: 28)
                .background(.quaternary.opacity(0.65), in: Capsule())
                .overlay(Capsule().stroke(Color.accentColor.opacity(0.6), lineWidth: 1))
            } else {
                ToolbarGlyphButton(symbol: "magnifyingglass", help: "搜索 (⌘F)") {
                    withAnimation(.easeInOut(duration: 0.16)) { isSearchExpanded = true }
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.05) { isSearchFocused = true }
                }
            }
        }
        .padding(.horizontal, 6)
        .frame(height: 36)
        .glassEffect(.regular, in: .capsule)
    }
}

private struct ToolbarGlyphButton: View {
    let symbol: String
    let help: String
    var disabled: Bool = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Image(systemName: symbol)
                .font(.system(size: 13.5, weight: .medium))
                .foregroundStyle(.primary)
                .frame(width: 30, height: 30)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .disabled(disabled)
        .opacity(disabled ? 0.45 : 1)
        .pointingHand(!disabled)
        .help(help)
    }
}

@MainActor
private func openImportFolderPicker(store: AppStore) {
    let panel = NSOpenPanel()
    panel.canChooseFiles = false
    panel.canChooseDirectories = true
    panel.allowsMultipleSelection = false
    panel.prompt = "选择 Skill 目录"
    if panel.runModal() == .OK, let url = panel.url {
        store.importFolderPath = url.path
        let entries = (try? FileManager.default.contentsOfDirectory(atPath: url.path)) ?? []
        store.importedFolderCandidates = entries.filter { name in
            FileManager.default.fileExists(atPath: url.appendingPathComponent(name).appendingPathComponent("SKILL.md").path)
        }.sorted()
        store.notify("在 \(url.lastPathComponent) 中扫描到 \(store.importedFolderCandidates.count) 个包含 SKILL.md 的目录")
    }
}

// MARK: - Column 1: Sidebar

struct SidebarColumnView: View {
    @Bindable var store: AppStore

    var body: some View {
        if store.settingsModeActive {
            SettingsSidebarView(store: store)
        } else {
            workspaceSidebar
        }
    }

    private var workspaceSidebar: some View {
        List(selection: $store.selectedSection) {
            Section {
                ForEach(NavSection.workspaceItems) { item in
                    Label {
                        Text(item.title(for: store.locale)).font(SKFont.sidebarItem)
                    } icon: {
                        Image(systemName: item.symbol).font(.system(size: 15, weight: .medium))
                    }
                    .padding(.vertical, 3)
                    .badge(badgeCount(for: item))
                    .pointingHand()
                    .tag(item)
                }
            } header: {
                Text(L10n.t("工作区", "Workspace", locale: store.locale)).font(SKFont.sidebarHeader)
            }

            Section {
                ForEach(NavSection.ecosystemItems) { item in
                    Label {
                        Text(item.title(for: store.locale)).font(SKFont.sidebarItem)
                    } icon: {
                        Image(systemName: item.symbol).font(.system(size: 15, weight: .medium))
                    }
                    .padding(.vertical, 3)
                    .badge(badgeCount(for: item))
                    .pointingHand()
                    .tag(item)
                }
            } header: {
                Text(L10n.t("系统与生态", "Ecosystem", locale: store.locale)).font(SKFont.sidebarHeader)
            }
        }
        .listStyle(.sidebar)
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 0) {
                Divider().opacity(0.5)
                VStack(spacing: 8) {
                    Button {
                        store.openSettings()
                    } label: {
                        HStack(spacing: 8) {
                            Image(systemName: "gearshape")
                                .font(.system(size: 14, weight: .medium))
                            Text(L10n.t("设置", "Settings", locale: store.locale))
                                .font(SKFont.sidebarItem)
                            Spacer()
                            Text("⌘,")
                                .font(.system(size: 11, design: .monospaced))
                                .foregroundStyle(.tertiary)
                        }
                        .foregroundStyle(.primary)
                        .padding(.horizontal, 10)
                        .padding(.vertical, 7)
                        .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 8))
                        .contentShape(RoundedRectangle(cornerRadius: 8))
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                    .help(L10n.t("打开设置 (⌘,)", "Open Settings (⌘,)", locale: store.locale))

                    HStack(spacing: 8) {
                        Circle().fill(statusColor).frame(width: 8, height: 8)
                        Text(statusText).font(SKFont.secondary).foregroundStyle(.secondary).lineLimit(1)
                        Spacer()
                        Button(store.locale.shortLabel) {
                            store.locale = store.locale == .zh ? .en : .zh
                        }
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                        .pointingHand()
                        .help(L10n.t("切换界面语言", "Switch Language", locale: store.locale))
                    }
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 10)
            }
        }
    }

    private var statusColor: Color {
        switch store.engineStatus {
        case .connected: return .green
        case .starting, .idle: return .orange
        case .failed: return .red
        }
    }

    private var statusText: String {
        switch store.engineStatus {
        case .idle: return "准备启动 Core…"
        case .starting: return "正在连接 Go Core…"
        case .connected(let port, _): return "Core :\(port)"
        case .failed: return "Core 连接失败"
        }
    }

    private func badgeCount(for section: NavSection) -> Int {
        switch section {
        case .skills: return store.overview?.summary.skills.needsReview ?? 0
        case .plugins: return store.plugins.filter { $0.updateState == "update_available" }.count
        case .rules: return store.ruleTargets.filter { $0.needsSync == true }.count
        case .mcp: return store.mcpSummary.issues
        case .commands: return store.commandsSummary.drifted
        case .hooks: return store.hooksSummary.zombie
        case .tools: return store.tools.filter { $0.latestVersion != nil && $0.currentVersion != nil && $0.latestVersion != $0.currentVersion }.count
        default: return 0
        }
    }
}

// MARK: - Column 2: Detail Main Canvas

struct DetailColumnView: View {
    @Bindable var store: AppStore
    @State private var detailSize: CGSize = CGSize(width: 1100, height: 800)

    var body: some View {
        ZStack(alignment: .bottom) {
            contentView
                .frame(maxWidth: .infinity, maxHeight: .infinity)

            if let busy = store.busyMessage {
                HStack(spacing: 10) {
                    ProgressView()
                        .controlSize(.small)
                    Text(busy)
                        .font(.callout.weight(.medium))
                }
                .padding(.horizontal, 18)
                .padding(.vertical, 10)
                .background(.regularMaterial, in: Capsule())
                .overlay(
                    Capsule().stroke(Color.primary.opacity(0.14), lineWidth: 1)
                )
                .shadow(color: .black.opacity(0.28), radius: 14, y: 6)
                .padding(.bottom, store.bulkSelectedSkillIDs.isEmpty ? 18 : 78)
                .transition(.move(edge: .bottom).combined(with: .opacity))
            } else if let toast = store.toastMessage {
                let isError = store.toastTone == .error
                let isInfo = store.toastTone == .info
                HStack(spacing: 8) {
                    if isError {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .font(.system(size: 13, weight: .semibold))
                            .foregroundStyle(.red)
                    } else if isInfo {
                        Image(systemName: "info.circle.fill")
                            .font(.system(size: 13, weight: .semibold))
                            .foregroundStyle(.secondary)
                    } else {
                        Circle().fill(Color.green).frame(width: 8, height: 8)
                    }
                    Text(toast)
                        .font(.callout.weight(.medium))
                        .foregroundStyle(isError ? Color.red : Color.primary)
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 10)
                .background(.regularMaterial, in: Capsule())
                .overlay(
                    Capsule().fill(isError ? Color.red.opacity(0.08) : Color.clear)
                )
                .overlay(
                    Capsule().stroke(isError ? Color.red.opacity(0.45) : Color.primary.opacity(0.12), lineWidth: 1)
                )
                .shadow(radius: 12)
                .padding(.bottom, store.bulkSelectedSkillIDs.isEmpty ? 18 : 78)
                .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.easeOut(duration: 0.2), value: store.busyMessage)
        .animation(.easeOut(duration: 0.2), value: store.toastMessage)
        .onGeometryChange(for: CGSize.self) { proxy in
            proxy.size
        } action: { newSize in
            detailSize = newSize
        }
        .sheet(isPresented: $store.commandPalettePresented) {
            CommandPaletteSheet(store: store)
        }
        .sheet(isPresented: $store.toolOperationSheetPresented) {
            ToolOperationSheet(store: store)
        }
        .sheet(item: $store.pendingPlan) { plan in
            if plan.isMCPPlan {
                MCPPlanPreviewSheet(store: store, plan: plan) {
                    store.pendingPlan = nil
                }
            } else {
                PlanReviewSheet(store: store, plan: plan)
            }
        }
        .task {
            await store.bootstrap()
        }
    }

    @ViewBuilder
    private var contentView: some View {
        if store.settingsModeActive {
            SettingsDetailCanvasView(store: store)
        } else if case .failed(let msg) = store.engineStatus {
            ContentUnavailableView {
                Label("Go Core Sidecar 启动失败", systemImage: "exclamationmark.triangle")
            } description: {
                Text(msg)
            } actions: {
                Button("重试连接") { Task { await store.restartEngine() } }
                    .buttonStyle(.borderedProminent)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            switch store.selectedSection {
            case .overview:
                overviewContent
            case .skills:
                if store.skillDetailSheetPresented {
                    SkillDetailSheet(store: store)
                } else {
                    SkillsWorkspaceView(store: store)
                }
            case .plugins:
                if store.pluginDetailSheetPresented {
                    PluginDetailSheet(store: store)
                } else {
                    PluginsWorkspaceView(store: store)
                }
            case .rules:
                RulesWorkspaceView(store: store)
            case .mcp:
                MCPWorkspaceView(store: store)
            case .commands:
                CommandsWorkspaceView(store: store)
            case .hooks:
                HooksWorkspaceView(store: store)
            case .tools:
                if store.toolManageSheetPresented {
                    ToolManageSheet(store: store)
                } else {
                    ToolsWorkspaceView(store: store)
                }
            case .marketplace:
                if store.marketplaceDetailSheetPresented {
                    MarketplaceDetailSheet(store: store)
                } else {
                    MarketplaceWorkspaceView(store: store)
                }
            case .logs:
                LogsWorkspaceView(store: store)
            }
        }
    }

    private var overviewContent: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                if let overview = store.overview {
                    let inUseSkills = overview.summary.skills.inUse
                    let pendingSkills = overview.summary.skills.needsReview
                    let totalSkills = inUseSkills + pendingSkills
                    let updatablePlugins = store.plugins.filter { $0.updateState == "update_available" }.count
                    let installedTools = store.tools.filter { $0.installState == "installed" || $0.installState == "update_available" }.count
                    let updatableTools = store.tools.filter { overviewToolIsUpdatable($0) }.count
                    let totalOps = store.operations.count + store.toolOperations.count + store.pluginOperations.count

                    // Top Header + Primary Actions
                    HStack(alignment: .bottom, spacing: 16) {
                        VStack(alignment: .leading, spacing: 4) {
                            Text("总览")
                                .font(.system(size: 22, weight: .bold))
                            Text("本地能力控制面 · 统一确认、安装与同步 Skill、Plugin 与本机 AI 工具")
                                .font(SKFont.body)
                                .foregroundStyle(.secondary)
                        }
                        Spacer()
                        HStack(spacing: 10) {
                            Button("探索发现商城") {
                                store.selectedSection = .marketplace
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.large)

                            if pendingSkills > 0 {
                                Button("处理待确认 (\(pendingSkills))") {
                                    store.selectedSection = .skills
                                    Task { await store.loadSkills(view: "review") }
                                }
                                .buttonStyle(.borderedProminent)
                                .controlSize(.large)
                            }
                        }
                    }

                    // 4 Unified Core Metric Cards
                    LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 14), count: 4), spacing: 14) {
                        OverviewMetricCard(
                            title: "Skills",
                            badgeText: pendingSkills > 0 ? "\(pendingSkills) 待确认" : "已同步",
                            badgeColor: pendingSkills > 0 ? .orange : .green,
                            value: "\(inUseSkills)",
                            subtitle: "使用中 · 共 \(totalSkills) 项"
                        ) {
                            store.selectedSection = .skills
                        }
                        OverviewMetricCard(
                            title: "Plugin",
                            badgeText: updatablePlugins > 0 ? "\(updatablePlugins) 可更新" : "已安装",
                            badgeColor: updatablePlugins > 0 ? .orange : .purple,
                            value: "\(store.plugins.count)",
                            subtitle: "已安装 · \(updatablePlugins) 个可更新"
                        ) {
                            store.selectedSection = .plugins
                        }
                        OverviewMetricCard(
                            title: "AI 工具",
                            badgeText: updatableTools > 0 ? "\(updatableTools) 可更新" : "已检测",
                            badgeColor: updatableTools > 0 ? .orange : .green,
                            value: "\(installedTools)",
                            subtitle: "已检测 · 共 \(store.tools.count) 个工具"
                        ) {
                            store.selectedSection = .tools
                        }
                        OverviewMetricCard(
                            title: "操作日志",
                            badgeText: "可追踪",
                            badgeColor: .secondary,
                            value: "\(totalOps)",
                            subtitle: "Skill / Plugin / AI 工具统一审计"
                        ) {
                            store.selectedSection = .logs
                        }
                    }

                    // Two-Column Body: Left (Pending + Recent Ops), Right (Local AI Tools)
                    HStack(alignment: .top, spacing: 16) {
                        VStack(spacing: 16) {
                            // Pending Items
                            let todoCount = (pendingSkills > 0 ? 1 : 0) + (updatableTools > 0 ? 1 : 0) + (updatablePlugins > 0 ? 1 : 0)
                            VStack(spacing: 0) {
                                HStack {
                                    Text("待处理事项")
                                        .font(SKFont.secondary.weight(.bold))
                                        .foregroundStyle(.secondary)
                                    Spacer()
                                    StatusTag(
                                        text: todoCount > 0 ? "\(todoCount) 类待办" : "一切就绪",
                                        color: todoCount > 0 ? .orange : .green
                                    )
                                }
                                .padding(.horizontal, 16)
                                .padding(.vertical, 11)
                                .background(Color.primary.opacity(0.045))

                                Divider()

                                VStack(spacing: 6) {
                                    if todoCount == 0 {
                                        Text("当前无待处理差异，所有本地能力均已同步。")
                                            .font(SKFont.body)
                                            .foregroundStyle(.secondary)
                                            .frame(maxWidth: .infinity)
                                            .padding(.vertical, 24)
                                    } else {
                                        if pendingSkills > 0 {
                                            overviewTodoRow(
                                                count: pendingSkills,
                                                color: .orange,
                                                title: "待确认 Skill",
                                                subtitle: "\(pendingSkills) 个本地发现的 Skill 等待接管到共享库",
                                                buttonTitle: "前往处理"
                                            ) {
                                                store.selectedSection = .skills
                                                Task { await store.loadSkills(view: "review") }
                                            }
                                        }
                                        if updatableTools > 0 {
                                            overviewTodoRow(
                                                count: updatableTools,
                                                color: .orange,
                                                title: "AI 工具可更新",
                                                subtitle: "\(updatableTools) 个本机工具检测到新版本",
                                                buttonTitle: "查看更新"
                                            ) {
                                                store.selectedSection = .tools
                                            }
                                        }
                                        if updatablePlugins > 0 {
                                            overviewTodoRow(
                                                count: updatablePlugins,
                                                color: .purple,
                                                title: "Plugin 可更新",
                                                subtitle: "\(updatablePlugins) 个已安装 Plugin 有可用上游更新",
                                                buttonTitle: "检查更新"
                                            ) {
                                                store.pluginFilter = "update"
                                                store.selectedSection = .plugins
                                            }
                                        }
                                    }
                                }
                                .padding(10)
                            }
                            .background(Color.secondary.opacity(0.08))
                            .clipShape(RoundedRectangle(cornerRadius: 14))
                            .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))

                            // Recent Operations
                            VStack(spacing: 0) {
                                HStack {
                                    Text("最近操作日志")
                                        .font(SKFont.secondary.weight(.bold))
                                        .foregroundStyle(.secondary)
                                    Spacer()
                                    Button("查看全部") {
                                        store.logsTab = "operations"
                                        store.selectedSection = .logs
                                    }
                                    .buttonStyle(.bordered)
                                    .controlSize(.small)
                                }
                                .padding(.horizontal, 16)
                                .padding(.vertical, 10)
                                .background(Color.primary.opacity(0.045))

                                Divider()

                                let recentOps = overviewRecentOperations
                                VStack(spacing: 4) {
                                    if recentOps.isEmpty {
                                        Text("暂无操作记录")
                                            .font(SKFont.body)
                                            .foregroundStyle(.secondary)
                                            .frame(maxWidth: .infinity)
                                            .padding(.vertical, 24)
                                    } else {
                                        ForEach(recentOps, id: \.id) { row in
                                            HStack(spacing: 10) {
                                                VStack(alignment: .leading, spacing: 3) {
                                                    HStack(spacing: 7) {
                                                        Text("\(row.action) · \(row.target)")
                                                            .font(SKFont.rowTitle)
                                                            .lineLimit(1)
                                                        StatusTag(text: row.typeLabel, color: row.typeColor)
                                                    }
                                                    Text(row.time)
                                                        .font(SKFont.mono)
                                                        .foregroundStyle(.tertiary)
                                                }
                                                Spacer()
                                                StatusTag(text: row.statusLabel, color: row.statusColor)
                                            }
                                            .padding(.horizontal, 12)
                                            .padding(.vertical, 9)
                                            .contentShape(Rectangle())
                                            .pointingHand()
                                            .onTapGesture {
                                                store.logsTab = "operations"
                                                store.selectedSection = .logs
                                            }
                                        }
                                    }
                                }
                                .padding(8)
                            }
                            .background(Color.secondary.opacity(0.08))
                            .clipShape(RoundedRectangle(cornerRadius: 14))
                            .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
                        }
                        .frame(maxWidth: .infinity)

                        // Right: Local AI Tools
                        VStack(spacing: 0) {
                            HStack {
                                Text("本机 AI 工具")
                                    .font(SKFont.secondary.weight(.bold))
                                    .foregroundStyle(.secondary)
                                Spacer()
                                Button("管理全部") {
                                    store.selectedSection = .tools
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.small)
                            }
                            .padding(.horizontal, 16)
                            .padding(.vertical, 10)
                            .background(Color.primary.opacity(0.045))

                            Divider()

                            VStack(spacing: 6) {
                                ForEach(store.tools) { tool in
                                    let isInstalled = tool.installState == "installed" || tool.installState == "update_available"
                                    let isUnhealthy = tool.healthState == "path_invalid" || tool.healthState == "version_unreadable" || tool.healthState == "detection_failed"
                                    let isUpdatable = overviewToolIsUpdatable(tool)
                                    HStack(spacing: 11) {
                                        HarnessLogoView(harnessID: tool.id, label: tool.definition.name, isEnabled: isInstalled, size: 24)
                                            .frame(width: 32, height: 32)
                                            .background(.quaternary.opacity(0.45), in: RoundedRectangle(cornerRadius: 8))
                                        VStack(alignment: .leading, spacing: 2) {
                                            Text(tool.definition.name)
                                                .font(SKFont.rowTitle)
                                                .lineLimit(1)
                                            Text(overviewToolVersionText(tool, updatable: isUpdatable))
                                                .font(SKFont.mono)
                                                .foregroundStyle(isUnhealthy ? Color.red : (isUpdatable ? Color.orange : Color.secondary))
                                                .lineLimit(1)
                                        }
                                        Spacer()
                                        StatusTag(
                                            text: isUnhealthy ? "安装异常" : (isUpdatable ? "可更新" : (isInstalled ? "已安装" : "未安装")),
                                            color: isUnhealthy ? .red : (isUpdatable ? .orange : (isInstalled ? .green : .secondary))
                                        )
                                    }
                                    .padding(.horizontal, 12)
                                    .padding(.vertical, 9)
                                    .contentShape(RoundedRectangle(cornerRadius: 9))
                                    .pointingHand()
                                    .onTapGesture {
                                        store.selectedToolID = tool.id
                                        store.selectedSection = .tools
                                        store.toolManageSheetPresented = true
                                    }
                                }
                            }
                            .padding(10)
                        }
                        .frame(width: 340)
                        .background(Color.secondary.opacity(0.08))
                        .clipShape(RoundedRectangle(cornerRadius: 14))
                        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
                    }
                } else {
                    OverviewSkeletonView()
                }
            }
            .padding(24)
        }
    }

    private func overviewToolIsUpdatable(_ tool: ToolSnapshotDTO) -> Bool {
        if tool.installState == "update_available" { return true }
        if let latest = tool.latestVersion, let cur = tool.currentVersion, !latest.isEmpty, !cur.isEmpty, latest != cur {
            return true
        }
        return false
    }

    private func overviewToolVersionText(_ tool: ToolSnapshotDTO, updatable: Bool) -> String {
        guard let cur = tool.currentVersion, !cur.isEmpty else { return "未检测到版本" }
        if updatable, let latest = tool.latestVersion, !latest.isEmpty {
            return "v\(cur) → v\(latest)"
        }
        return "v\(cur)"
    }

    private func overviewTodoRow(count: Int, color: Color, title: String, subtitle: String, buttonTitle: String, action: @escaping () -> Void) -> some View {
        HStack(spacing: 12) {
            Text("\(count)")
                .font(SKFont.cardTitle.monospacedDigit())
                .foregroundStyle(color)
                .frame(width: 36, height: 36)
                .background(color.opacity(0.14), in: RoundedRectangle(cornerRadius: 9))
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(SKFont.rowTitle)
                Text(subtitle).font(SKFont.secondary).foregroundStyle(.secondary).lineLimit(1)
            }
            Spacer()
            Button(buttonTitle, action: action)
                .buttonStyle(.bordered)
                .controlSize(.regular)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 9)
        .contentShape(RoundedRectangle(cornerRadius: 9))
        .pointingHand()
        .onTapGesture(perform: action)
    }

    private var overviewRecentOperations: [(id: String, action: String, target: String, typeLabel: String, typeColor: Color, time: String, statusLabel: String, statusColor: Color)] {
        var rows: [(id: String, action: String, target: String, typeLabel: String, typeColor: Color, time: String, rawTime: String, statusLabel: String, statusColor: Color)] = []

        for op in store.operations {
            let kind = (op.kind ?? "skill").lowercased()
            let isMCPOp = kind.hasPrefix("mcp_") || (op.mcpServerId != nil && !(op.mcpServerId ?? "").isEmpty)
            let label: String = {
                if isMCPOp {
                    return L10n.mcpPlanKind(kind, locale: store.locale)
                }
                switch kind {
                case "bind": return "启用绑定"
                case "unbind": return "停用绑定"
                case "marketplace_install": return "商城安装"
                case "adopt": return "接管 Skill"
                case "edit": return "编辑文档"
                case "delete": return "删除 Skill"
                case "update": return "更新"
                default: return kind
                }
            }()
            var target = isMCPOp
                ? (op.mcpServerId ?? String(op.id.prefix(8)))
                : (op.skillId.map { "Skill (\($0.prefix(8)))" } ?? String(op.id.prefix(8)))
            if !isMCPOp, let sid = op.skillId {
                for g in store.skillGroups {
                    if let hit = g.skills.first(where: { $0.id == sid }) {
                        target = hit.name
                        break
                    }
                }
            }
            let ok = ["succeeded", "completed", "applied", "success"].contains(op.status.lowercased())
            let failed = ["failed", "error"].contains(op.status.lowercased())
            let rawTime = op.startedAt ?? ""
            let formatted = rawTime.replacingOccurrences(of: "T", with: " ").replacingOccurrences(of: "Z", with: "").split(separator: ".").first.map(String.init) ?? "-"
            rows.append((
                id: "op-\(op.id)",
                action: label,
                target: target,
                typeLabel: isMCPOp ? "MCP" : "Skill",
                typeColor: isMCPOp ? .teal : .accentColor,
                time: formatted,
                rawTime: rawTime,
                statusLabel: ok ? "成功" : (failed ? "失败" : op.status),
                statusColor: ok ? .green : (failed ? .red : .orange)
            ))
        }

        for op in store.toolOperations {
            let act = (op.action ?? "tool").lowercased()
            let label: String = {
                switch act {
                case "install": return "安装"
                case "update": return "更新"
                case "repair": return "修复"
                case "uninstall": return "卸载"
                default: return act
                }
            }()
            let target = store.tools.first(where: { $0.id == op.toolId })?.definition.name ?? op.toolId ?? "-"
            let ok = op.status.lowercased() == "succeeded"
            let failed = op.status.lowercased() == "failed"
            let rawTime = op.startedAt ?? ""
            let formatted = rawTime.replacingOccurrences(of: "T", with: " ").replacingOccurrences(of: "Z", with: "").split(separator: ".").first.map(String.init) ?? "-"
            rows.append((
                id: "tool-\(op.id)",
                action: label,
                target: target,
                typeLabel: "AI 工具",
                typeColor: .orange,
                time: formatted,
                rawTime: rawTime,
                statusLabel: ok ? "成功" : (failed ? "失败" : op.status),
                statusColor: ok ? .green : (failed ? .red : .orange)
            ))
        }

        return rows
            .sorted { $0.rawTime > $1.rawTime }
            .prefix(4)
            .map { ($0.id, $0.action, $0.target, $0.typeLabel, $0.typeColor, $0.time, $0.statusLabel, $0.statusColor) }
    }
}

private struct OverviewMetricCard: View {
    let title: String
    let badgeText: String
    let badgeColor: Color
    let value: String
    let subtitle: String
    let action: () -> Void
    @State private var isHovered = false

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text(title)
                    .font(SKFont.secondary.weight(.semibold))
                    .foregroundStyle(.secondary)
                Spacer()
                StatusTag(text: badgeText, color: badgeColor)
            }
            Text(value)
                .font(SKFont.metricValue)
            Text(subtitle)
                .font(SKFont.secondary)
                .foregroundStyle(.tertiary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(16)
        .background(
            isHovered ? Color.primary.opacity(0.065) : Color.secondary.opacity(0.09),
            in: RoundedRectangle(cornerRadius: 12)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(Color.primary.opacity(isHovered ? 0.16 : 0.08), lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 12))
        .pointingHand()
        .onHover { isHovered = $0 }
        .onTapGesture(perform: action)
    }
}

// MARK: - Column 3: Inspector

struct InspectorColumnView: View {
    @Bindable var store: AppStore

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                switch store.selectedSection {
                case .skills:
                    if let skill = store.selectedSkill {
                        skillInspectorContent(skill)
                    } else {
                        Text("选择任意 Skill 查看详情")
                            .font(SKFont.body)
                            .foregroundStyle(.secondary)
                    }
                case .plugins:
                    if let plugin = store.selectedPlugin {
                        pluginInspectorContent(plugin)
                    } else {
                        Text("选择任意插件查看详情")
                            .font(SKFont.body)
                            .foregroundStyle(.secondary)
                    }
                case .tools:
                    if let tool = store.selectedTool {
                        VStack(alignment: .leading, spacing: 14) {
                            HStack(alignment: .firstTextBaseline) {
                                Text(tool.definition.name).font(.title3.bold())
                                Spacer()
                                StatusTag(
                                    text: tool.installState == "installed" ? "已安装" : "未安装",
                                    color: tool.installState == "installed" ? .green : .secondary
                                )
                            }
                            inspectorCard {
                                inspectorKV("当前版本", tool.currentVersion ?? "-")
                                Divider().opacity(0.45)
                                inspectorKV("最新版本", tool.latestVersion ?? "-")
                                Divider().opacity(0.45)
                                inspectorKV("渠道", tool.installChannel ?? "-")
                            }
                            if let path = tool.executablePath, !path.isEmpty {
                                inspectorCard {
                                    HStack {
                                        Text("可执行路径").font(SKFont.secondary).foregroundStyle(.secondary)
                                        Spacer()
                                        Button("复制路径") { copyToClipboard(path, label: "已复制可执行路径") }
                                            .buttonStyle(.bordered)
                                            .controlSize(.small)
                                    }
                                    Text(path)
                                        .font(.system(size: 11, design: .monospaced))
                                        .foregroundStyle(.secondary)
                                        .lineLimit(2)
                                        .truncationMode(.middle)
                                }
                            }
                            Button("打开工具管理") { store.toolManageSheetPresented = true }
                                .buttonStyle(.borderedProminent)
                                .controlSize(.regular)
                                .frame(maxWidth: .infinity)
                        }
                    }
                default:
                    if let health = store.health {
                        Text("Go Core 运行状态").font(SKFont.cardTitle)
                        inspectorCard {
                            inspectorKV("服务", health.service)
                            Divider().opacity(0.45)
                            inspectorKV("版本", health.version)
                            Divider().opacity(0.45)
                            inspectorKV("状态", health.ok ? "健康" : "异常")
                        }
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(16)
        }
        .task(id: "\(store.inspectorPresented)-\(store.selectedSection.rawValue)-\(store.selectedSkill?.id ?? "")") {
            if store.inspectorPresented, store.selectedSection == .skills, let id = store.selectedSkill?.id {
                store.preloadSkillDetail(id: id)
            }
        }
    }

    @ViewBuilder
    private func skillInspectorContent(_ skill: SkillItemDTO) -> some View {
        let enabledCount = skill.bindings?.filter(\.isEnabled).count ?? 0
        let managedDir = skill.document?.path?.replacingOccurrences(of: "/SKILL.md", with: "")
        let discoveredCount = (skill.physicalLocations ?? []).filter { $0.path != managedDir }.count
        let repoLabel = skill.repositoryLabel ?? skill.provenance?.repositoryLabel ?? "本地共享库"

        // 1. Header
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .center, spacing: 8) {
                Text(skill.name)
                    .font(.system(size: 17, weight: .bold))
                    .lineLimit(1)
                Spacer(minLength: 4)
                StatusTag(
                    text: L10n.managementState(skill.managementState, locale: store.locale),
                    color: skill.managementState == "managed" ? .green : (skill.managementState == "candidate" ? .orange : .purple)
                )
            }
            Text(repoLabel)
                .font(.system(size: 11.5, design: .monospaced))
                .foregroundStyle(.secondary)
                .lineLimit(1)
                .truncationMode(.middle)
        }

        // 2. HARNESS Quick Toggle Card
        VStack(alignment: .leading, spacing: 8) {
            Text("HARNESS (\(enabledCount)/6 已启用)")
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(.secondary)

            inspectorCard(padding: 0) {
                ForEach(KnownHarness.all) { h in
                    let isEnabled = skill.bindings?.contains(where: { $0.harness == h.id && $0.isEnabled }) ?? false
                    let installed = store.isClientInstalled(h.id)
                    HStack(spacing: 8) {
                        Circle()
                            .fill(isEnabled ? Color.green : (installed ? Color.orange : Color.gray.opacity(0.45)))
                            .frame(width: 7, height: 7)
                        Text(h.label)
                            .font(.system(size: 12.5, weight: .medium))
                            .lineLimit(1)
                        Spacer(minLength: 4)
                        if installed || isEnabled {
                            Button {
                                Task { await store.requestSkillBinding(skill: skill, harness: h.id, enable: !isEnabled) }
                            } label: {
                                Text(isEnabled ? "停用" : "启用")
                                    .font(.system(size: 11.5, weight: .semibold))
                                    .foregroundStyle(isEnabled ? Color.red : Color.primary)
                                    .padding(.horizontal, 10)
                                    .padding(.vertical, 4)
                                    .background(
                                        isEnabled ? Color.red.opacity(0.18) : Color.primary.opacity(0.08),
                                        in: RoundedRectangle(cornerRadius: 6)
                                    )
                                    .overlay(
                                        RoundedRectangle(cornerRadius: 6)
                                            .stroke(isEnabled ? Color.red.opacity(0.45) : Color.primary.opacity(0.20), lineWidth: 1)
                                    )
                            }
                            .buttonStyle(.plain)
                            .pointingHand()
                        } else {
                            Text("未检测")
                                .font(.system(size: 11.5))
                                .foregroundStyle(.tertiary)
                        }
                    }
                    .padding(.horizontal, 12)
                    .padding(.vertical, 8)
                    if h.id != KnownHarness.all.last?.id {
                        Divider().opacity(0.45)
                    }
                }
            }
        }

        // 3. Upstream & Disk Locations Card
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text("上游与磁盘位置")
                    .font(.system(size: 11.5, weight: .semibold))
                    .foregroundStyle(.secondary)
                Spacer()
                Text("\(managedDir == nil ? 0 : 1) 管理 · \(discoveredCount) 发现")
                    .font(.system(size: 11, design: .monospaced))
                    .foregroundStyle(.tertiary)
            }

            inspectorCard {
                inspectorKV("上游状态", L10n.upstreamState(skill.upstreamState, locale: store.locale))
                Divider().opacity(0.45)
                inspectorKV("本地修改", L10n.customizationState(skill.customizationState, locale: store.locale))
                Divider().opacity(0.45)
                HStack {
                    Text("管理路径")
                        .font(.system(size: 12.5))
                        .foregroundStyle(.secondary)
                    Spacer()
                    if let targetPath = managedDir ?? skill.physicalLocations?.first?.path {
                        Button("复制路径") { copyToClipboard(targetPath, label: "已复制 Skill 路径") }
                            .buttonStyle(.bordered)
                            .controlSize(.small)
                    } else {
                        Text("-")
                            .font(.system(size: 12.5))
                            .foregroundStyle(.tertiary)
                    }
                }
            }
        }

        // 4. SKILL.md Preview Card
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text("SKILL.MD 预览")
                    .font(.system(size: 11.5, weight: .semibold))
                    .foregroundStyle(.secondary)
                Spacer()
                Button("在线编辑") {
                    store.openSkillDetail(id: skill.id)
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }

            Group {
                if store.skillDetailLoading && skill.document?.raw == nil {
                    HStack(spacing: 8) {
                        ProgressView().controlSize(.small)
                        Text("正在加载 SKILL.md…")
                            .font(.system(size: 12))
                            .foregroundStyle(.secondary)
                    }
                    .frame(maxWidth: .infinity, minHeight: 110)
                } else {
                    ScrollView {
                        let rawText = skill.document?.raw ?? "（暂无 SKILL.md 正文）"
                        let previewText = rawText.count > 1200 ? String(rawText.prefix(1200)) + "\n\n…（点击右上角「在线编辑」查看完整内容）" : rawText
                        Text(previewText)
                            .font(.system(size: 11.5, design: .monospaced))
                            .foregroundStyle(.secondary)
                            .lineSpacing(3)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .frame(height: 180)
                }
            }
            .padding(11)
            .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 10))
            .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.07), lineWidth: 1))
        }
    }

    @ViewBuilder
    private func pluginInspectorContent(_ plugin: PluginRecordDTO) -> some View {
        // 1. Header (same structure as Skills Inspector)
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .center, spacing: 8) {
                Text(plugin.name)
                    .font(.system(size: 17, weight: .bold))
                    .lineLimit(1)
                Spacer(minLength: 4)
                StatusTag(
                    text: plugin.enabledState == "enabled" ? "已启用" : "已停用",
                    color: plugin.enabledState == "enabled" ? .green : .orange
                )
            }
            Text(plugin.selector ?? plugin.id)
                .font(.system(size: 11.5, design: .monospaced))
                .foregroundStyle(.secondary)
                .lineLimit(1)
                .truncationMode(.middle)
        }

        // 2. Host & Status Card (matching Skills HARNESS card button style)
        VStack(alignment: .leading, spacing: 8) {
            Text("宿主与状态")
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(.secondary)
            inspectorCard(padding: 0) {
                HStack(spacing: 8) {
                    Circle()
                        .fill(plugin.enabledState == "enabled" ? Color.green : Color.orange)
                        .frame(width: 7, height: 7)
                    Text("Codex")
                        .font(.system(size: 12.5, weight: .medium))
                    Spacer(minLength: 4)
                    if plugin.computedActions.contains("disable") {
                        inspectorActionButton(title: "停用", destructive: true) {
                            Task { await store.requestPluginAction(plugin: plugin, action: "disable") }
                        }
                    } else if plugin.computedActions.contains("enable") {
                        inspectorActionButton(title: "启用", destructive: false) {
                            Task { await store.requestPluginAction(plugin: plugin, action: "enable") }
                        }
                    }
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 8)

                Divider().opacity(0.45)

                HStack {
                    Text("更新策略")
                        .font(.system(size: 12.5))
                        .foregroundStyle(.secondary)
                    Spacer(minLength: 8)
                    if plugin.computedActions.contains("update") {
                        inspectorActionButton(title: "更新", destructive: false) {
                            Task { await store.requestPluginAction(plugin: plugin, action: "update") }
                        }
                    } else {
                        Text(plugin.updateState == "auto_managed" ? "由 Codex 更新" : "已是最新")
                            .font(.system(size: 12.5, weight: .medium))
                    }
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
            }
        }

        // 3. Package Info Card
        VStack(alignment: .leading, spacing: 8) {
            Text("PACKAGE 信息")
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(.secondary)
            inspectorCard {
                inspectorKV("来源", plugin.marketplaceName ?? "local")
                Divider().opacity(0.45)
                inspectorKV("已安装版本", plugin.installedVersion ?? "-")
                if let avail = plugin.availableVersion, !avail.isEmpty {
                    Divider().opacity(0.45)
                    inspectorKV("最新版本", avail)
                }
                Divider().opacity(0.45)
                inspectorKV("包含组件", "\(plugin.components?.count ?? 0) 项")
            }
        }

        // 4. Host Paths Card
        VStack(alignment: .leading, spacing: 8) {
            Text("宿主路径")
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(.secondary)
            inspectorCard {
                HStack {
                    Text("Marketplace 源").font(.system(size: 12.5)).foregroundStyle(.secondary)
                    Spacer()
                    if let p = plugin.sourcePath, !p.isEmpty {
                        Button("复制") { copyToClipboard(p, label: "已复制 Marketplace 路径") }
                            .buttonStyle(.bordered)
                            .controlSize(.small)
                            .pointingHand()
                    }
                }
                Divider().opacity(0.45)
                HStack {
                    Text("已安装副本").font(.system(size: 12.5)).foregroundStyle(.secondary)
                    Spacer()
                    if let p = plugin.runtimePath, !p.isEmpty {
                        Button("复制") { copyToClipboard(p, label: "已复制运行副本路径") }
                            .buttonStyle(.bordered)
                            .controlSize(.small)
                            .pointingHand()
                    }
                }
            }
        }

        // 5. Components List Card
        VStack(alignment: .leading, spacing: 8) {
            Text("组件清单")
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(.secondary)
            if let comps = plugin.components, !comps.isEmpty {
                inspectorCard(padding: 0) {
                    ForEach(comps) { comp in
                        HStack(spacing: 8) {
                            StatusTag(text: comp.kind.uppercased(), color: .secondary)
                            Text(comp.name)
                                .font(.system(size: 12.5, weight: .medium))
                                .lineLimit(1)
                            Spacer()
                        }
                        .padding(.horizontal, 12)
                        .padding(.vertical, 8)
                        if comp.id != comps.last?.id {
                            Divider().opacity(0.45)
                        }
                    }
                }
            } else {
                inspectorCard {
                    Text("未声明组件")
                        .font(.system(size: 12))
                        .foregroundStyle(.tertiary)
                }
            }
        }

        // 6. Bottom Primary Action (matching design mockup)
        Button {
            store.openPluginDetail(id: plugin.id)
        } label: {
            Text("打开完整 Plugin 详情")
                .font(.system(size: 13, weight: .semibold))
                .frame(maxWidth: .infinity)
                .padding(.vertical, 7)
        }
        .buttonStyle(.borderedProminent)
        .pointingHand()
        .padding(.top, 4)
    }

    private func inspectorActionButton(title: String, destructive: Bool, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(title)
                .font(.system(size: 11.5, weight: .semibold))
                .foregroundStyle(destructive ? Color.red : Color.primary)
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(
                    destructive ? Color.red.opacity(0.18) : Color.primary.opacity(0.08),
                    in: RoundedRectangle(cornerRadius: 6)
                )
                .overlay(
                    RoundedRectangle(cornerRadius: 6)
                        .stroke(destructive ? Color.red.opacity(0.45) : Color.primary.opacity(0.20), lineWidth: 1)
                )
        }
        .buttonStyle(.plain)
        .pointingHand()
    }

    private func inspectorCard<Content: View>(padding: CGFloat = 11, @ViewBuilder content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: padding == 0 ? 0 : 8) {
            content()
        }
        .padding(padding)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 10))
        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.07), lineWidth: 1))
    }

    private func inspectorKV(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label)
                .font(.system(size: 12.5))
                .foregroundStyle(.secondary)
            Spacer(minLength: 8)
            Text(value)
                .font(.system(size: 12.5, weight: .medium))
                .lineLimit(1)
                .truncationMode(.middle)
        }
    }

    private func copyToClipboard(_ text: String, label: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(text, forType: .string)
        store.notify(label)
    }
}

// MARK: - Supporting Sheets & Tiles

private struct PlanReviewSheet: View {
    @Bindable var store: AppStore
    let plan: SkillPlanDTO

    private var localizedKindTitle: String {
        switch plan.kind {
        case "adopt": return "接管到共享库"
        case "delete": return "删除 Skill"
        case "bind": return "启用到 AI 工具"
        case "unbind": return "从 AI 工具停用"
        case "edit": return "保存文档修改"
        case "update": return "更新上游版本"
        case "copy": return "复制为独立 Skill"
        case "marketplace_install": return "安装商城 Skill"
        case "plugin_enable": return "启用 Plugin"
        case "plugin_disable": return "停用 Plugin"
        case "plugin_uninstall": return "卸载 Plugin"
        case "plugin_install": return "安装 Plugin"
        case "plugin_update": return "更新 Plugin"
        default: return plan.kind
        }
    }

    private func localizedRisk(_ raw: String) -> String {
        switch raw {
        case "writes a new canonical skill directory":
            return "将复制一份到 Skill King 共享库并纳入统一托管"
        case "replaces the discovered user Skill directory with a managed symlink":
            return "将用受管理的软链接替换外部发现的目录"
        case "removes the legacy discovered Skill directory after migrating to managed symlink":
            return "迁移为受管软链接后，将自动移除旧目录中的残留副本"
        case "stops future upstream update checks":
            return "将脱离上游仓库，后续不再检查远程更新"
        case "updates the canonical Skill while preserving active bindings":
            return "将更新共享库中的 Skill 内容，同时保留当前已启用的 AI 工具绑定"
        case "replaces local Skill content with the latest upstream version":
            return "将用上游最新版本覆盖本地 Skill 内容"
        case "preserves active Harness bindings":
            return "保留当前所有已启用的 AI 工具绑定"
        case "updates the canonical Skill used by every active binding":
            return "将更新共享库文件，所有已绑定的 AI 工具会立即生效"
        case "creates an independently managed copy of a Plugin Component":
            return "将从 Plugin 复制一份成为独立托管的 Skill"
        case "registers the reviewed marketplace Skill without enabling a Harness":
            return "将把该商城 Skill 注册到共享库（暂不自动启用到具体 AI 工具）"
        case "registers an existing canonical Skill directory without enabling a Harness":
            return "将把共享库中已有目录纳入管理（暂不自动启用到具体 AI 工具）"
        case "creates a harness symlink":
            return "将在目标 AI 工具目录中创建软链接"
        case "removes only the managed harness symlink":
            return "仅移除目标 AI 工具中的软链接，不删除共享库源文件"
        case "low risk: binding already points to the canonical skill":
            return "目标软链接已指向共享库，无需额外改动"
        case "existing target is preserved":
            return "目标位置已有文件，已保留原有内容未覆盖"
        case "broken target is preserved":
            return "目标位置存在失效软链接，已保留未覆盖"
        case "foreign target is preserved":
            return "目标位置存在非 Skill King 管理的目录，已保留未覆盖"
        case "target state could not be verified":
            return "无法校验目标路径状态"
        case "harness binding support is deferred":
            return "该 AI 工具暂未开放自动绑定支持"
        case "harness unbinding support is deferred":
            return "该 AI 工具暂未开放自动停用支持"
        case "Quit Codex Desktop before Apply; restart it after the Plugin operation completes":
            return "执行前请先退出 Codex Desktop，操作完成后重新打开即可生效"
        default:
            if raw.hasPrefix("removes ") && raw.contains("managed harness bindings and deletes the canonical Skill") {
                let count = raw.split(separator: " ").dropFirst().first ?? "0"
                return "将移除 \(count) 个已绑定的 AI 工具软链接，并删除共享库中的 Skill 目录"
            }
            if raw.hasPrefix("deletes ") && raw.contains("discovered external Skill path") {
                let count = raw.split(separator: " ").dropFirst().first ?? "1"
                return "将删除外部发现的 \(count) 个 Skill 目录/文件"
            }
            return raw
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text("变更计划预览").font(.title3.bold())
                    Text(
                        plan.kind == "delete"
                            ? "操作：\(localizedKindTitle) · 可直接删除，或先备份再删除"
                            : (plan.kind == "plugin_uninstall"
                                ? "操作：\(localizedKindTitle) · 卸载不会占用额外备份空间"
                                : "操作：\(localizedKindTitle) · 可直接应用，或先备份再应用")
                    )
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                StatusTag(text: plan.canApply ? "可安全应用" : "需处理冲突", color: plan.canApply ? .green : .orange)
            }
            .padding(18)
            Divider()
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    if let target = plan.targetPath, !target.isEmpty {
                        LabeledContent("目标路径", value: target).font(SKFont.mono)
                    }
                    if let rev = plan.targetRevision, !rev.isEmpty {
                        LabeledContent("目标 Revision", value: String(rev.prefix(12))).font(SKFont.mono)
                    }
                    if let changes = plan.fileChanges, !changes.isEmpty {
                        Text("文件变更 (\(changes.count))").font(SKFont.cardTitle)
                        ForEach(changes) { c in
                            HStack {
                                StatusTag(text: c.kind.uppercased(), color: .accentColor)
                                Text(c.path).font(SKFont.mono)
                            }
                        }
                    }
                    if let conflicts = plan.conflicts, !conflicts.isEmpty {
                        Text("冲突项 (\(conflicts.count))").font(SKFont.cardTitle).foregroundStyle(.red)
                        ForEach(conflicts) { c in
                            Text("⚠ \(c.path) \(c.reason ?? "")").font(SKFont.mono).foregroundStyle(.red)
                        }
                    }
                    if let risks = plan.risks, !risks.isEmpty {
                        Text("变更说明").font(SKFont.cardTitle).foregroundStyle(plan.kind == "delete" ? .orange : .primary)
                        ForEach(risks, id: \.self) { r in
                            Text("• \(localizedRisk(r))")
                                .font(SKFont.body)
                                .foregroundStyle(plan.kind == "delete" ? .orange : .secondary)
                        }
                    }
                }
                .padding(18)
            }
            Divider()
            HStack(spacing: 10) {
                Button("取消") { store.pendingPlan = nil }
                    .keyboardShortcut(.cancelAction)
                Spacer()
                if plan.kind == "delete" {
                    Button(store.isApplyingPlan ? "删除中…" : "备份并删除") {
                        Task { await store.applyPendingPlan(skipBackup: false) }
                    }
                    .buttonStyle(.bordered)
                    .disabled(!plan.canApply || store.isApplyingPlan)

                    Button(store.isApplyingPlan ? "删除中…" : "直接删除", role: .destructive) {
                        Task { await store.applyPendingPlan(skipBackup: true) }
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.red)
                    .disabled(!plan.canApply || store.isApplyingPlan)
                } else if plan.kind == "plugin_uninstall" {
                    Button(store.isApplyingPlan ? "卸载中…" : "直接卸载", role: .destructive) {
                        Task { await store.applyPendingPlan(skipBackup: true) }
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.red)
                    .disabled(!plan.canApply || store.isApplyingPlan)
                } else {
                    Button(store.isApplyingPlan ? "应用中…" : "备份并应用") {
                        Task { await store.applyPendingPlan(skipBackup: false) }
                    }
                    .buttonStyle(.bordered)
                    .disabled(!plan.canApply || store.isApplyingPlan)

                    Button(store.isApplyingPlan ? "应用中…" : "直接应用") {
                        Task { await store.applyPendingPlan(skipBackup: true) }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(!plan.canApply || store.isApplyingPlan)
                }
            }
            .padding(16)
        }
        .frame(width: 580, height: 420)
    }
}

private struct MetricTile: View {
    let title: String
    let value: String
    let subtitle: String

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(title).font(SKFont.secondary.weight(.semibold)).foregroundStyle(.secondary)
            Text(value).font(SKFont.metricValue)
            Text(subtitle).font(SKFont.secondary).foregroundStyle(.tertiary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(16)
        .background(.quaternary.opacity(0.45), in: RoundedRectangle(cornerRadius: 12))
    }
}

private struct CommandPaletteSheet: View {
    @Bindable var store: AppStore
    @State private var query = ""

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Image(systemName: "magnifyingglass").foregroundStyle(.secondary)
                TextField("跳转模块、搜索 Skill 或执行扫描…", text: $query)
                    .textFieldStyle(.plain)
                    .font(.title3)
                Button("关闭") { store.commandPalettePresented = false }
                    .keyboardShortcut(.cancelAction)
            }
            .padding(14)
            Divider()
            List {
                Section("快捷操作") {
                    Button {
                        store.commandPalettePresented = false
                        Task { await store.rescanAll() }
                    } label: {
                        Label("重新扫描全部本机 Harness 与资产", systemImage: "arrow.clockwise")
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                }
                Section("导航模块") {
                    ForEach(NavSection.allCases.filter { query.isEmpty || $0.title.localizedCaseInsensitiveContains(query) }) { section in
                        Button {
                            store.selectedSection = section
                            store.commandPalettePresented = false
                        } label: {
                            Label(section.title, systemImage: section.symbol)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .pointingHand()
                    }
                }
                let matchingSkills = store.skillGroups.flatMap(\.skills).filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
                if !matchingSkills.isEmpty {
                    Section("Skills") {
                        ForEach(matchingSkills.prefix(8)) { skill in
                            Button {
                                store.commandPalettePresented = false
                                store.selectedSection = .skills
                                store.openSkillDetail(id: skill.id)
                            } label: {
                                Label(skill.name, systemImage: "sparkles")
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .pointingHand()
                        }
                    }
                }
            }
            .frame(height: 300)
        }
        .frame(width: 520)
    }
}
