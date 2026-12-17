import AppKit
import SkillKingCore
import SwiftUI

private let primaryToolIDs: Set<String> = [
    "codex", "claude_code", "cursor", "antigravity", "opencode", "openclaw",
]

struct ToolsWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var expandedToolIDs: Set<String> = []
    @State private var cliMoreExpanded: Bool = false
    @State private var desktopMoreExpanded: Bool = false
    @State private var scanningTools: Bool = false
    @State private var pendingUninstallTool: ToolSnapshotDTO?

    private var installedCount: Int {
        store.tools.filter { isToolInstalled($0) }.count
    }

    private var updatableCount: Int {
        store.tools.filter { isToolUpdatable($0) }.count
    }

    private var missingCount: Int {
        store.tools.filter { !isToolInstalled($0) }.count
    }

    private var unhealthyCount: Int {
        store.tools.filter { isToolUnhealthy($0) }.count
    }

    private var query: String {
        store.toolSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
    }

    private var filteredTools: [ToolSnapshotDTO] {
        store.tools.filter { tool in
            if store.toolKindFilter == "cli" && !isCLITool(tool) { return false }
            if store.toolKindFilter == "desktop_app" && isCLITool(tool) { return false }

            switch store.toolStatusFilter {
            case "installed":
                if !isToolInstalled(tool) { return false }
            case "updatable":
                if !isToolUpdatable(tool) { return false }
            case "not_installed":
                if isToolInstalled(tool) { return false }
            default:
                break
            }

            if !query.isEmpty {
                let haystack = [
                    tool.definition.name,
                    tool.definition.id,
                    tool.definition.description ?? "",
                    tool.executablePath ?? "",
                    tool.installChannel ?? "",
                    tool.currentVersion ?? "",
                ].joined(separator: " ").lowercased()
                if !haystack.contains(query) { return false }
            }
            return true
        }
    }

    private var cliTools: [ToolSnapshotDTO] {
        sortTools(filteredTools.filter { isCLITool($0) })
    }

    private var desktopTools: [ToolSnapshotDTO] {
        sortTools(filteredTools.filter { !isCLITool($0) })
    }

    private var shouldFoldUninstalled: Bool {
        query.isEmpty && store.toolStatusFilter == "all" && store.toolKindFilter == "all"
    }

    private var registrySummaryText: String {
        guard let settings = store.toolSettings else { return "官方源" }
        switch settings.npmRegistryMode {
        case "official": return "官方源"
        case "system": return "跟随系统"
        case "custom": return "自定义镜像"
        default: return settings.npmRegistryMode
        }
    }

    private func sortTools(_ list: [ToolSnapshotDTO]) -> [ToolSnapshotDTO] {
        list.sorted { lhs, rhs in
            let li = isToolInstalled(lhs)
            let ri = isToolInstalled(rhs)
            if li != ri { return li && !ri }
            let lu = isToolUpdatable(lhs)
            let ru = isToolUpdatable(rhs)
            if lu != ru { return lu && !ru }
            return false
        }
    }

    private func splitGroup(_ items: [ToolSnapshotDTO]) -> (primary: [ToolSnapshotDTO], more: [ToolSnapshotDTO]) {
        guard shouldFoldUninstalled else { return (items, []) }
        let primary = items.filter { isToolInstalled($0) || primaryToolIDs.contains($0.id) }
        let more = items.filter { !isToolInstalled($0) && !primaryToolIDs.contains($0.id) }
        return (primary, more)
    }

    var body: some View {
        Group {
            if (store.isInitialLoading || store.isRefreshing) && store.tools.isEmpty {
                ToolsSkeletonView()
            } else if store.tools.isEmpty {
                ContentUnavailableView("未检测到 AI 工具", systemImage: "cpu", description: Text("点击顶部刷新按钮重新检测本机 AI CLI 与应用。"))
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 18) {
                        headerControlBar

                        if cliTools.isEmpty && desktopTools.isEmpty {
                            VStack(spacing: 10) {
                                Image(systemName: "magnifyingglass")
                                    .font(.system(size: 24))
                                    .foregroundStyle(.tertiary)
                                Text("当前筛选条件下没有匹配的 AI 工具")
                                    .font(SKFont.body)
                                    .foregroundStyle(.secondary)
                                Button("重置筛选") {
                                    store.toolSearch = ""
                                    store.toolKindFilter = "all"
                                    store.toolStatusFilter = "all"
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.small)
                            }
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 48)
                            .background(Color.primary.opacity(0.03), in: RoundedRectangle(cornerRadius: 14))
                            .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.primary.opacity(0.08), lineWidth: 1))
                        } else {
                            if store.toolKindFilter != "desktop_app" && !cliTools.isEmpty {
                                let split = splitGroup(cliTools)
                                toolCategorySection(
                                    title: "AI CLI 工具",
                                    subtitle: "命令行编程 Agent · 支持一键安装、更新与官方源重装",
                                    symbol: "terminal",
                                    totalCount: cliTools.count,
                                    installedCount: cliTools.filter { isToolInstalled($0) }.count,
                                    primary: split.primary,
                                    more: split.more,
                                    moreLabel: "更多 CLI 工具",
                                    moreExpanded: $cliMoreExpanded
                                )
                            }

                            if store.toolKindFilter != "cli" && !desktopTools.isEmpty {
                                let split = splitGroup(desktopTools)
                                toolCategorySection(
                                    title: "桌面应用 / IDE",
                                    subtitle: "本地 AI 编辑器与桌面客户端 · 支持版本检测、启动应用与前往更新",
                                    symbol: "macwindow",
                                    totalCount: desktopTools.count,
                                    installedCount: desktopTools.filter { isToolInstalled($0) }.count,
                                    primary: split.primary,
                                    more: split.more,
                                    moreLabel: "更多桌面应用",
                                    moreExpanded: $desktopMoreExpanded
                                )
                            }
                        }
                    }
                    .padding(20)
                }
            }
        }
        .alert(
            "确认卸载 \(pendingUninstallTool?.definition.name ?? "")？",
            isPresented: Binding(
                get: { pendingUninstallTool != nil },
                set: { if !$0 { pendingUninstallTool = nil } }
            )
        ) {
            Button("取消", role: .cancel) { pendingUninstallTool = nil }
            Button("确认卸载", role: .destructive) {
                if let target = pendingUninstallTool {
                    pendingUninstallTool = nil
                    Task { await store.runToolAction(tool: target, action: "uninstall") }
                }
            }
        } message: {
            Text("程序将通过已识别的原安装渠道卸载。Skill、MCP、Plugin、规则与 Skill King 数据都会保留。")
        }
    }

    private var headerControlBar: some View {
        VStack(alignment: .leading, spacing: 12) {
            // Row 1: Summary tags + Update Source + Scan
            HStack(spacing: 8) {
                StatusTag(text: "\(installedCount) 个已检测", color: .green)
                if unhealthyCount > 0 {
                    StatusTag(text: "\(unhealthyCount) 个异常", color: .red)
                }
                if updatableCount > 0 {
                    StatusTag(text: "\(updatableCount) 个可更新", color: .orange)
                }
                if missingCount > 0 {
                    StatusTag(text: "\(missingCount) 个未安装", color: .secondary)
                }
                Spacer()
                Button {
                    store.openSettings(.toolSources)
                } label: {
                    HStack(spacing: 5) {
                        Image(systemName: "shippingbox")
                            .font(.caption)
                        Text("更新源：\(registrySummaryText)")
                            .font(SKFont.secondary)
                    }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                .pointingHand()
                .help(store.toolSettings?.effectiveNpmRegistry ?? "打开工具更新源设置")

                Button {
                    Task {
                        scanningTools = true
                        await store.scanToolsOnly()
                        scanningTools = false
                    }
                } label: {
                    Image(systemName: "arrow.clockwise")
                        .font(.system(size: 12, weight: .medium))
                        .rotationEffect(.degrees(scanningTools ? 360 : 0))
                        .animation(scanningTools ? .linear(duration: 0.9).repeatForever(autoreverses: false) : .default, value: scanningTools)
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                .pointingHand()
                .disabled(scanningTools)
                .help("重新扫描本机 AI 工具与最新版本")
            }

            // Row 2: Search + Category Filter + Status Filter + List/Grid View Switcher
            HStack(spacing: 10) {
                HStack(spacing: 7) {
                    Image(systemName: "magnifyingglass")
                        .font(.system(size: 12.5))
                        .foregroundStyle(.tertiary)
                    TextField("搜索工具、路径或渠道…", text: $store.toolSearch)
                        .textFieldStyle(.plain)
                        .font(.system(size: 13))
                    if !store.toolSearch.isEmpty {
                        Button {
                            store.toolSearch = ""
                        } label: {
                            Image(systemName: "xmark.circle.fill")
                                .font(.system(size: 12))
                                .foregroundStyle(.tertiary)
                        }
                        .buttonStyle(.plain)
                        .pointingHand()
                    }
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 6.5)
                .background(Color.primary.opacity(0.045), in: RoundedRectangle(cornerRadius: 8))
                .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.09), lineWidth: 1))
                .frame(maxWidth: 320)

                Picker("类型", selection: $store.toolKindFilter) {
                    Text("全部").tag("all")
                    Text("AI CLI").tag("cli")
                    Text("桌面应用").tag("desktop_app")
                }
                .labelsHidden()
                .pickerStyle(.segmented)
                .fixedSize()
                .pointingHand()

                Picker("状态", selection: $store.toolStatusFilter) {
                    Text("全部状态").tag("all")
                    Text("已安装").tag("installed")
                    Text("可更新").tag("updatable")
                    Text("未安装").tag("not_installed")
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()

                Spacer()

                Picker("视图", selection: $store.toolViewMode) {
                    Image(systemName: "list.bullet").tag("list")
                    Image(systemName: "square.grid.2x2").tag("grid")
                }
                .labelsHidden()
                .pickerStyle(.segmented)
                .fixedSize()
                .pointingHand()
                .help("切换列表视图 / 网格视图")
            }
        }
    }

    @ViewBuilder
    private func toolCategorySection(
        title: String,
        subtitle: String,
        symbol: String,
        totalCount: Int,
        installedCount: Int,
        primary: [ToolSnapshotDTO],
        more: [ToolSnapshotDTO],
        moreLabel: String,
        moreExpanded: Binding<Bool>
    ) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Image(systemName: symbol)
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(.secondary)
                    .frame(width: 24, height: 24)
                    .background(Color.primary.opacity(0.06), in: RoundedRectangle(cornerRadius: 6))
                Text(title)
                    .font(.system(size: 14.5, weight: .bold))
                Text("\(installedCount)/\(totalCount) 已检测")
                    .font(.system(size: 11.5, weight: .medium, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, 7)
                    .padding(.vertical, 2)
                    .background(Color.primary.opacity(0.06), in: Capsule())
                Text("· \(subtitle)")
                    .font(.system(size: 12))
                    .foregroundStyle(.tertiary)
                    .lineLimit(1)
                Spacer()
            }
            .padding(.horizontal, 2)

            if store.toolViewMode == "grid" {
                let gridColumns = [GridItem(.adaptive(minimum: 290, maximum: 440), spacing: 12)]
                VStack(alignment: .leading, spacing: 12) {
                    LazyVGrid(columns: gridColumns, spacing: 12) {
                        ForEach(primary) { tool in
                            ToolGridCard(tool: tool, store: store)
                        }
                    }

                    if !more.isEmpty {
                        Button {
                            withAnimation(.easeInOut(duration: 0.18)) {
                                moreExpanded.wrappedValue.toggle()
                            }
                        } label: {
                            HStack(spacing: 7) {
                                Text(moreLabel)
                                    .font(.system(size: 12.5, weight: .medium))
                                    .foregroundStyle(.secondary)
                                Text("\(more.count)")
                                    .font(.system(size: 11, weight: .medium, design: .monospaced))
                                    .foregroundStyle(.tertiary)
                                    .padding(.horizontal, 6)
                                    .padding(.vertical, 1)
                                    .background(Color.primary.opacity(0.06), in: Capsule())
                                Image(systemName: moreExpanded.wrappedValue ? "chevron.up" : "chevron.down")
                                    .font(.system(size: 10.5, weight: .semibold))
                                    .foregroundStyle(.tertiary)
                            }
                            .padding(.horizontal, 12)
                            .padding(.vertical, 7)
                            .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 8))
                            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.08), lineWidth: 1))
                        }
                        .buttonStyle(.plain)
                        .pointingHand()

                        if moreExpanded.wrappedValue {
                            LazyVGrid(columns: gridColumns, spacing: 12) {
                                ForEach(more) { tool in
                                    ToolGridCard(tool: tool, store: store)
                                }
                            }
                        }
                    }
                }
            } else {
                VStack(spacing: 0) {
                    ForEach(Array(primary.enumerated()), id: \.element.id) { index, tool in
                        if index > 0 {
                            Divider().opacity(0.45).padding(.leading, 56)
                        }
                        ExpandableToolRow(
                            tool: tool,
                            store: store,
                            isExpanded: expandedToolIDs.contains(tool.id),
                            onToggleExpand: { toggleExpand(tool.id) },
                            onRequestUninstall: { pendingUninstallTool = tool }
                        )
                    }

                    if !more.isEmpty {
                        Divider().opacity(0.55)
                        Button {
                            withAnimation(.easeInOut(duration: 0.18)) {
                                moreExpanded.wrappedValue.toggle()
                            }
                        } label: {
                            HStack(spacing: 8) {
                                Text(moreLabel)
                                    .font(.system(size: 13, weight: .medium))
                                    .foregroundStyle(.secondary)
                                Text("\(more.count)")
                                    .font(.system(size: 11.5, weight: .medium, design: .monospaced))
                                    .foregroundStyle(.tertiary)
                                    .padding(.horizontal, 6)
                                    .padding(.vertical, 1.5)
                                    .background(Color.primary.opacity(0.06), in: Capsule())
                                Spacer()
                                Image(systemName: moreExpanded.wrappedValue ? "chevron.up" : "chevron.down")
                                    .font(.system(size: 11.5, weight: .semibold))
                                    .foregroundStyle(.tertiary)
                            }
                            .padding(.horizontal, 16)
                            .padding(.vertical, 12)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .pointingHand()

                        if moreExpanded.wrappedValue {
                            ForEach(more) { tool in
                                Divider().opacity(0.45).padding(.leading, 56)
                                ExpandableToolRow(
                                    tool: tool,
                                    store: store,
                                    isExpanded: expandedToolIDs.contains(tool.id),
                                    onToggleExpand: { toggleExpand(tool.id) },
                                    onRequestUninstall: { pendingUninstallTool = tool }
                                )
                            }
                        }
                    }
                }
                .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 14))
                .overlay(
                    RoundedRectangle(cornerRadius: 14)
                        .stroke(Color.primary.opacity(0.09), lineWidth: 1)
                )
            }
        }
    }

    private func toggleExpand(_ id: String) {
        withAnimation(.easeInOut(duration: 0.18)) {
            if expandedToolIDs.contains(id) {
                expandedToolIDs.remove(id)
            } else {
                expandedToolIDs.insert(id)
            }
        }
    }
}

private func isCLITool(_ tool: ToolSnapshotDTO) -> Bool {
    tool.definition.managementMode == "full"
}

private func isToolInstalled(_ tool: ToolSnapshotDTO) -> Bool {
    tool.installState == "installed" || tool.installState == "update_available"
}

private func isToolUnhealthy(_ tool: ToolSnapshotDTO) -> Bool {
    guard let health = tool.healthState else { return false }
    return health == "path_invalid" || health == "version_unreadable" || health == "detection_failed"
}

private func isToolUpdatable(_ tool: ToolSnapshotDTO) -> Bool {
    if tool.updateState == "available" || tool.installState == "update_available" { return true }
    if let latest = tool.latestVersion, let cur = tool.currentVersion, !latest.isEmpty, !cur.isEmpty, latest != cur {
        return true
    }
    return false
}

private func toolStateBadge(_ tool: ToolSnapshotDTO) -> (text: String, color: Color) {
    if isToolUnhealthy(tool) { return ("安装异常", .red) }
    if isToolUpdatable(tool) { return ("可更新", .orange) }
    switch tool.installState {
    case "installed": return ("已安装", .green)
    case "not_installed": return ("未安装", .secondary)
    default: return (tool.installState ?? "未检测", .secondary)
    }
}

private func toolHealthLabel(_ health: String?) -> String {
    switch health {
    case "healthy": return "正常"
    case "path_invalid": return "路径异常"
    case "version_unreadable": return "启动/版本读取失败"
    case "channel_unknown": return "渠道未知"
    case "detection_failed": return "检测失败"
    default: return health ?? "未知"
    }
}

private func toolScopeLabel(_ scope: String?) -> String {
    switch scope {
    case "user": return "当前用户"
    case "system": return "系统"
    case "unknown", nil, "": return "未知"
    default: return scope!
    }
}

private func toolChannelLabel(_ channel: String?) -> String {
    guard let channel, !channel.isEmpty else { return "未知" }
    return channel == "unknown" ? "未知" : channel
}

private func desktopDownloadURL(for tool: ToolSnapshotDTO) -> URL? {
    switch tool.id {
    case "cursor":
        return URL(string: "https://cursor.com/downloads")
    case "antigravity":
        return URL(string: "https://antigravity.google/download")
    case "windsurf":
        return URL(string: "https://windsurf.com/download")
    case "vscode":
        return URL(string: "https://code.visualstudio.com/download")
    case "trae":
        return URL(string: "https://www.trae.ai/download")
    case "kiro":
        return URL(string: "https://kiro.dev/downloads/")
    default:
        if let docs = tool.definition.officialDocs {
            return URL(string: docs)
        }
        return nil
    }
}

// MARK: - Grid Card View

private struct ToolGridCard: View {
    let tool: ToolSnapshotDTO
    @Bindable var store: AppStore
    @State private var isHovered = false

    private var isInstalled: Bool { isToolInstalled(tool) }
    private var updatable: Bool { isToolUpdatable(tool) }
    private var unhealthy: Bool { isToolUnhealthy(tool) }
    private var hasAlternates: Bool { !(tool.alternatePaths ?? []).isEmpty }

    private var versionText: String {
        guard isInstalled else { return "未安装" }
        let cur = (tool.currentVersion?.isEmpty == false) ? tool.currentVersion! : "-"
        if updatable, let latest = tool.latestVersion, !latest.isEmpty {
            return "\(cur) → \(latest)"
        }
        return cur
    }

    var body: some View {
        let badge = toolStateBadge(tool)
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .top, spacing: 11) {
                HarnessLogoView(harnessID: tool.id, label: tool.definition.name, isEnabled: isInstalled, size: 30)
                    .frame(width: 38, height: 38)
                    .background(Color.primary.opacity(0.055), in: RoundedRectangle(cornerRadius: 9))

                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 6) {
                        Text(tool.definition.name)
                            .font(.system(size: 14.5, weight: .semibold))
                            .foregroundStyle(isInstalled ? .primary : .secondary)
                            .lineLimit(1)
                        Spacer(minLength: 4)
                        StatusTag(text: badge.text, color: badge.color)
                    }
                    HStack(spacing: 6) {
                        Text(versionText)
                            .font(.system(size: 12, weight: .medium, design: .monospaced))
                            .foregroundStyle(unhealthy ? Color.red : (updatable ? Color.orange : .secondary))
                        if isInstalled {
                            Text("· \(toolChannelLabel(tool.installChannel))")
                                .font(.system(size: 11.5, design: .monospaced))
                                .foregroundStyle(.tertiary)
                        }
                        if hasAlternates {
                            StatusTag(text: "多路径", color: .orange)
                        }
                    }
                }
            }

            Text(tool.executablePath ?? (tool.definition.description ?? "未检测到可执行文件"))
                .font(tool.executablePath != nil ? SKFont.mono : .system(size: 12))
                .foregroundStyle(unhealthy ? Color.red : .secondary)
                .lineLimit(1)
                .truncationMode(.middle)
                .padding(.horizontal, 9)
                .padding(.vertical, 6)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(Color.primary.opacity(0.03), in: RoundedRectangle(cornerRadius: 7))

            HStack(spacing: 6) {
                if isInstalled {
                    let skills = tool.assetCounts?.skills ?? 0
                    let mcps = tool.assetCounts?.mcpServers ?? 0
                    let plugins = tool.assetCounts?.plugins ?? 0
                    if skills > 0 || mcps > 0 || plugins > 0 {
                        StatusTag(text: "Skill \(skills)", color: .secondary)
                        if mcps > 0 { StatusTag(text: "MCP \(mcps)", color: .secondary) }
                        if plugins > 0 { StatusTag(text: "Plugin \(plugins)", color: .secondary) }
                    } else {
                        Text(toolScopeLabel(tool.installScope))
                            .font(.system(size: 11.5))
                            .foregroundStyle(.tertiary)
                    }
                }
                Spacer()
                gridActionButton
                Button {
                    store.selectedToolID = tool.id
                    store.toolManageSheetPresented = true
                } label: {
                    Image(systemName: "slider.horizontal.3")
                        .font(.system(size: 12, weight: .medium))
                        .foregroundStyle(.secondary)
                        .frame(width: 26, height: 26)
                        .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 6))
                }
                .buttonStyle(.plain)
                .pointingHand()
                .help("管理 \(tool.definition.name)")
            }
        }
        .padding(14)
        .background(
            RoundedRectangle(cornerRadius: 13)
                .fill(isHovered ? Color.primary.opacity(0.055) : Color.primary.opacity(0.035))
        )
        .overlay(
            RoundedRectangle(cornerRadius: 13)
                .stroke(isHovered ? Color.primary.opacity(0.16) : Color.primary.opacity(0.09), lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 13))
        .onHover { isHovered = $0 }
        .onTapGesture {
            store.selectedToolID = tool.id
            store.toolManageSheetPresented = true
        }
    }

    @ViewBuilder
    private var gridActionButton: some View {
        if isCLITool(tool) {
            if unhealthy {
                Button("重新安装") {
                    Task { await store.runToolAction(tool: tool, action: "repair") }
                }
                .buttonStyle(.borderedProminent)
                .tint(.orange)
                .controlSize(.small)
            } else if updatable {
                Button("更新") {
                    Task { await store.runToolAction(tool: tool, action: "update") }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else if !isInstalled {
                Button("安装") {
                    Task { await store.runToolAction(tool: tool, action: "install") }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else {
                Button("重装") {
                    Task { await store.runToolAction(tool: tool, action: "repair") }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }
        } else if updatable, let url = desktopDownloadURL(for: tool) {
            Button("前往更新 ↗") {
                NSWorkspace.shared.open(url)
            }
            .buttonStyle(.borderedProminent)
            .tint(.orange)
            .controlSize(.small)
        } else if !isInstalled, let url = desktopDownloadURL(for: tool) {
            Button("前往下载 ↗") {
                NSWorkspace.shared.open(url)
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
        } else if let path = tool.executablePath, path.hasSuffix(".app") {
            Button("打开") {
                NSWorkspace.shared.open(URL(fileURLWithPath: path))
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
        }
    }
}

// MARK: - Expandable Tool Row (List View)

private struct ExpandableToolRow: View {
    let tool: ToolSnapshotDTO
    @Bindable var store: AppStore
    let isExpanded: Bool
    let onToggleExpand: () -> Void
    let onRequestUninstall: () -> Void

    @State private var isHovered = false

    private var isInstalled: Bool { isToolInstalled(tool) }
    private var updatable: Bool { isToolUpdatable(tool) }
    private var unhealthy: Bool { isToolUnhealthy(tool) }
    private var hasAlternates: Bool { !(tool.alternatePaths ?? []).isEmpty }

    private var versionSummary: String {
        guard isInstalled else { return "未安装" }
        let cur = (tool.currentVersion?.isEmpty == false) ? tool.currentVersion! : "-"
        if updatable, let latest = tool.latestVersion, !latest.isEmpty {
            return "\(cur) → \(latest)"
        }
        return cur
    }

    var body: some View {
        let badge = toolStateBadge(tool)
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                HarnessLogoView(harnessID: tool.id, label: tool.definition.name, isEnabled: isInstalled, size: 26)
                    .frame(width: 32, height: 32)
                    .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 8))

                VStack(alignment: .leading, spacing: 3) {
                    HStack(spacing: 7) {
                        Text(tool.definition.name)
                            .font(.system(size: 14, weight: .semibold))
                            .foregroundStyle(isInstalled ? .primary : .secondary)
                            .lineLimit(1)
                        StatusTag(text: badge.text, color: badge.color)
                        if hasAlternates {
                            StatusTag(text: "多路径", color: .orange)
                        }
                    }
                    Text(tool.executablePath ?? (tool.definition.description ?? "未检测到可执行文件"))
                        .font(tool.executablePath != nil ? SKFont.mono : .system(size: 12))
                        .foregroundStyle(unhealthy ? Color.red : .secondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                VStack(alignment: .trailing, spacing: 2) {
                    Text(versionSummary)
                        .font(.system(size: 12.5, weight: .medium, design: .monospaced))
                        .foregroundStyle(unhealthy ? Color.red : (updatable ? Color.orange : (isInstalled ? Color.primary : Color.secondary)))
                    if isInstalled {
                        Text("\(toolChannelLabel(tool.installChannel)) · \(toolScopeLabel(tool.installScope))")
                            .font(.system(size: 11.5, design: .monospaced))
                            .foregroundStyle(.tertiary)
                    }
                }
                .frame(width: 170, alignment: .trailing)

                HStack(spacing: 6) {
                    rowPrimaryButton

                    Button {
                        store.selectedToolID = tool.id
                        store.toolManageSheetPresented = true
                    } label: {
                        Image(systemName: "slider.horizontal.3")
                            .font(.system(size: 12.5, weight: .medium))
                            .foregroundStyle(.secondary)
                            .frame(width: 28, height: 28)
                            .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 7))
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                    .help("打开 \(tool.definition.name) 完整管理页")

                    Button(action: onToggleExpand) {
                        Image(systemName: isExpanded ? "chevron.up" : "chevron.down")
                            .font(.system(size: 11.5, weight: .semibold))
                            .foregroundStyle(.tertiary)
                            .frame(width: 24, height: 28)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                }
                .frame(width: 174, alignment: .trailing)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 13)
            .background(isHovered ? Color.primary.opacity(0.03) : Color.clear)
            .contentShape(Rectangle())
            .onHover { isHovered = $0 }
            .onTapGesture {
                store.selectedToolID = tool.id
                onToggleExpand()
            }

            if isExpanded {
                expandedDetailDrawer
                    .transition(.opacity.combined(with: .move(edge: .top)))
            }
        }
    }

    @ViewBuilder
    private var rowPrimaryButton: some View {
        if isCLITool(tool) {
            if unhealthy {
                Button("重新安装") {
                    Task { await store.runToolAction(tool: tool, action: "repair") }
                }
                .buttonStyle(.borderedProminent)
                .tint(.orange)
                .controlSize(.small)
            } else if updatable {
                Button("更新") {
                    Task { await store.runToolAction(tool: tool, action: "update") }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else if !isInstalled {
                Button("安装") {
                    Task { await store.runToolAction(tool: tool, action: "install") }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else {
                Button("重装") {
                    Task { await store.runToolAction(tool: tool, action: "repair") }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }
        } else if updatable, let url = desktopDownloadURL(for: tool) {
            Button("前往更新 ↗") {
                NSWorkspace.shared.open(url)
            }
            .buttonStyle(.borderedProminent)
            .tint(.orange)
            .controlSize(.small)
        } else if !isInstalled, let url = desktopDownloadURL(for: tool) {
            Button("前往下载 ↗") {
                NSWorkspace.shared.open(url)
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
        } else if let path = tool.executablePath, path.hasSuffix(".app") {
            Button("打开") {
                NSWorkspace.shared.open(URL(fileURLWithPath: path))
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
        }
    }

    private var expandedDetailDrawer: some View {
        VStack(alignment: .leading, spacing: 12) {
            if let desc = tool.definition.description, !desc.isEmpty {
                Text(desc)
                    .font(.system(size: 12.5))
                    .foregroundStyle(.secondary)
            }

            HStack(spacing: 10) {
                Text(isInstalled ? (tool.executablePath ?? "-") : "本机尚未检测到该工具，点击右侧按钮安装或前往官网下载")
                    .font(isInstalled ? SKFont.mono : .system(size: 12.5))
                    .foregroundStyle(isInstalled ? .primary : .secondary)
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .textSelection(.enabled)
                Spacer()
                if let path = tool.executablePath, !path.isEmpty {
                    Button("复制路径") {
                        NSPasteboard.general.clearContents()
                        NSPasteboard.general.setString(path, forType: .string)
                        store.notify("已复制路径：\(path)")
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)

                    Button("Finder 显示") {
                        let expanded = (path as NSString).expandingTildeInPath
                        if FileManager.default.fileExists(atPath: expanded) {
                            NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: expanded)])
                        } else {
                            store.notify("路径不存在：\(path)")
                        }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                }
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 9)
            .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 8))
            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.07), lineWidth: 1))

            if let alternates = tool.alternatePaths, !alternates.isEmpty {
                VStack(alignment: .leading, spacing: 4) {
                    Text("⚠ 检测到 \(alternates.count) 处其他同名安装路径（如多版本 nvm），不同终端或应用可能启动了不同版本：")
                        .font(.system(size: 12, weight: .medium))
                        .foregroundStyle(.orange)
                    ForEach(alternates, id: \.self) { alt in
                        Text("• \(alt)")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                            .textSelection(.enabled)
                    }
                }
                .padding(10)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
            }

            if let diags = tool.diagnostics?.filter({ $0.code != "multiple_installations" }), !diags.isEmpty {
                ForEach(diags) { d in
                    VStack(alignment: .leading, spacing: 3) {
                        Text("⚠ \(d.message)")
                            .font(.system(size: 12, weight: .medium))
                            .foregroundStyle(unhealthy ? .red : .orange)
                        if let detail = d.detail, !detail.isEmpty {
                            Text(detail)
                                .font(SKFont.mono)
                                .foregroundStyle(.secondary)
                                .lineLimit(4)
                                .textSelection(.enabled)
                        }
                    }
                    .padding(10)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background((unhealthy ? Color.red : Color.orange).opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                }
            }

            HStack(spacing: 8) {
                if isInstalled {
                    StatusTag(text: "Skill \(tool.assetCounts?.skills ?? 0)", color: .secondary)
                    StatusTag(text: "MCP \(tool.assetCounts?.mcpServers ?? 0)", color: .secondary)
                    StatusTag(text: "Slash \(tool.assetCounts?.slashCommands ?? 0)", color: .secondary)
                    StatusTag(text: "Plugin \(tool.assetCounts?.plugins ?? 0)", color: .secondary)
                }
                Spacer()
                if isCLITool(tool) {
                    if isInstalled && tool.installChannel != "homebrew" {
                        Button("官方源重装") {
                            Task { await store.runToolAction(tool: tool, action: "repair", forceOfficialRegistry: true) }
                        }
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                    }
                    if isInstalled {
                        Button("卸载", role: .destructive) {
                            onRequestUninstall()
                        }
                        .buttonStyle(.bordered)
                        .tint(.red)
                        .controlSize(.small)
                    }
                } else {
                    if let path = tool.executablePath, path.hasSuffix(".app") {
                        Button("打开应用") {
                            NSWorkspace.shared.open(URL(fileURLWithPath: path))
                        }
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                    }
                    if let docs = tool.definition.officialDocs, let url = URL(string: docs) {
                        Link("官网 ↗", destination: url)
                            .buttonStyle(.bordered)
                            .controlSize(.small)
                    }
                }
                Button("详细管理") {
                    store.selectedToolID = tool.id
                    store.toolManageSheetPresented = true
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }
        }
        .padding(.leading, 60)
        .padding(.trailing, 16)
        .padding(.bottom, 14)
        .padding(.top, 2)
    }
}

// MARK: - Tool Detail Manage View

struct ToolManageSheet: View {
    @Bindable var store: AppStore
    @State private var confirmUninstall = false

    var body: some View {
        if let tool = store.selectedTool {
            VStack(spacing: 0) {
                DetailBreadcrumbBar(sectionTitle: "AI 工具", itemTitle: tool.definition.name) {
                    store.toolManageSheetPresented = false
                }
                Divider()
                ScrollView {
                    VStack(alignment: .leading, spacing: 20) {
                        HStack(alignment: .top) {
                            HStack(spacing: 12) {
                                HarnessLogoView(harnessID: tool.id, label: tool.definition.name, isEnabled: isToolInstalled(tool), size: 36)
                                    .frame(width: 44, height: 44)
                                    .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 10))
                                VStack(alignment: .leading, spacing: 4) {
                                    Text(tool.definition.name).font(.system(size: 24, weight: .bold))
                                    Text(tool.definition.description ?? "环境版本、可执行路径与资产接入管理")
                                        .font(SKFont.body)
                                        .foregroundStyle(.secondary)
                                }
                            }
                            Spacer()
                            HStack(spacing: 8) {
                                if let docs = tool.definition.officialDocs, let url = URL(string: docs) {
                                    Link("官方文档 ↗", destination: url)
                                        .buttonStyle(.bordered)
                                }
                                if isCLITool(tool) {
                                    Button("重新安装") {
                                        Task { await store.runToolAction(tool: tool, action: "repair") }
                                    }
                                    .buttonStyle(.bordered)
                                    if tool.installChannel != "homebrew" {
                                        Button("官方源重装") {
                                            Task { await store.runToolAction(tool: tool, action: "repair", forceOfficialRegistry: true) }
                                        }
                                        .buttonStyle(.bordered)
                                    }
                                    Button(isToolInstalled(tool) ? "更新" : "安装") {
                                        Task { await store.runToolAction(tool: tool, action: isToolInstalled(tool) ? "update" : "install") }
                                    }
                                    .buttonStyle(.borderedProminent)
                                    if isToolInstalled(tool) {
                                        Button("卸载", role: .destructive) {
                                            confirmUninstall = true
                                        }
                                        .buttonStyle(.bordered)
                                        .tint(.red)
                                    }
                                } else {
                                    if let path = tool.executablePath, path.hasSuffix(".app") {
                                        Button("打开应用") {
                                            NSWorkspace.shared.open(URL(fileURLWithPath: path))
                                        }
                                        .buttonStyle(.bordered)
                                    }
                                    if let url = desktopDownloadURL(for: tool) {
                                        Button(isToolUpdatable(tool) ? "前往下载更新 ↗" : "前往下载 ↗") {
                                            NSWorkspace.shared.open(url)
                                        }
                                        .buttonStyle(.borderedProminent)
                                        .tint(isToolUpdatable(tool) ? .orange : .accentColor)
                                    }
                                }
                            }
                        }

                        Divider()

                        VStack(spacing: 0) {
                            toolInfoRow("健康状态", toolHealthLabel(tool.healthState))
                            Divider().opacity(0.5)
                            toolInfoRow("当前版本", tool.currentVersion?.isEmpty == false ? tool.currentVersion! : "-")
                            Divider().opacity(0.5)
                            toolInfoRow("最新版本", tool.latestVersion?.isEmpty == false ? tool.latestVersion! : "-")
                            Divider().opacity(0.5)
                            toolInfoRow("安装渠道", toolChannelLabel(tool.installChannel))
                            Divider().opacity(0.5)
                            toolInfoRow("安装范围", toolScopeLabel(tool.installScope))
                            if isCLITool(tool) && tool.installChannel != "homebrew" {
                                Divider().opacity(0.5)
                                HStack(spacing: 16) {
                                    Text("npm 更新源").font(SKFont.body).foregroundStyle(.secondary).frame(width: 140, alignment: .leading)
                                    Text(store.toolSettings?.effectiveNpmRegistry ?? "https://registry.npmjs.org/")
                                        .font(SKFont.mono)
                                        .foregroundStyle(.primary)
                                        .textSelection(.enabled)
                                    Spacer()
                                    Button("前往设置更新源") {
                                        store.openSettings(.toolSources)
                                    }
                                    .controlSize(.small)
                                }
                                .padding(.horizontal, 14)
                                .padding(.vertical, 12)
                            }
                            if let detectedAt = tool.detectedAt, !detectedAt.isEmpty {
                                Divider().opacity(0.5)
                                toolInfoRow("最后检测", detectedAt)
                            }
                            Divider().opacity(0.5)
                            HStack(spacing: 16) {
                                Text("可执行路径").font(SKFont.body).foregroundStyle(.secondary).frame(width: 140, alignment: .leading)
                                Text(tool.executablePath ?? "未检测到路径")
                                    .font(SKFont.mono)
                                    .foregroundStyle(.primary)
                                    .lineLimit(1)
                                    .truncationMode(.middle)
                                    .textSelection(.enabled)
                                Spacer()
                                if let path = tool.executablePath, !path.isEmpty {
                                    Button("复制") {
                                        NSPasteboard.general.clearContents()
                                        NSPasteboard.general.setString(path, forType: .string)
                                        store.notify("已复制路径：\(path)")
                                    }
                                    .controlSize(.small)
                                    Button("在 Finder 中显示") {
                                        let expanded = (path as NSString).expandingTildeInPath
                                        if FileManager.default.fileExists(atPath: expanded) {
                                            NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: expanded)])
                                        } else {
                                            store.notify("路径不存在：\(path)")
                                        }
                                    }
                                    .controlSize(.small)
                                }
                            }
                            .padding(.horizontal, 14)
                            .padding(.vertical, 12)
                        }
                        .background(.quaternary.opacity(0.25), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.08), lineWidth: 1))

                        HStack(spacing: 8) {
                            StatusTag(text: "Skill \(tool.assetCounts?.skills ?? 0)", color: .secondary)
                            StatusTag(text: "MCP \(tool.assetCounts?.mcpServers ?? 0)", color: .secondary)
                            StatusTag(text: "Slash \(tool.assetCounts?.slashCommands ?? 0)", color: .secondary)
                            StatusTag(text: "Plugin \(tool.assetCounts?.plugins ?? 0)", color: .secondary)
                        }

                        if let alternates = tool.alternatePaths, !alternates.isEmpty {
                            VStack(alignment: .leading, spacing: 8) {
                                Text("检测到多路径安装").font(SKFont.cardTitle)
                                VStack(alignment: .leading, spacing: 6) {
                                    Text("本机存在多份同名可执行文件，不同终端、nvm 版本或桌面客户端可能启动了不同安装路径：")
                                        .font(SKFont.body)
                                        .foregroundStyle(.orange)
                                    ForEach(alternates, id: \.self) { alt in
                                        Text("• \(alt)")
                                            .font(SKFont.mono)
                                            .foregroundStyle(.secondary)
                                            .textSelection(.enabled)
                                    }
                                }
                                .padding(12)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                            }
                        }

                        if let diags = tool.diagnostics, !diags.isEmpty {
                            VStack(alignment: .leading, spacing: 8) {
                                Text("诊断提示").font(SKFont.cardTitle)
                                ForEach(diags) { d in
                                    VStack(alignment: .leading, spacing: 4) {
                                        Text("⚠ \(d.message)")
                                            .font(SKFont.body)
                                            .foregroundStyle(.orange)
                                        if let detail = d.detail, !detail.isEmpty {
                                            Text(detail)
                                                .font(SKFont.mono)
                                                .foregroundStyle(.secondary)
                                                .textSelection(.enabled)
                                        }
                                    }
                                    .padding(12)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                                }
                            }
                        }
                    }
                    .padding(24)
                    .frame(maxWidth: 960, alignment: .leading)
                    .frame(maxWidth: .infinity, alignment: .center)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .alert("确认卸载 \(tool.definition.name)？", isPresented: $confirmUninstall) {
                Button("取消", role: .cancel) {}
                Button("确认卸载", role: .destructive) {
                    Task { await store.runToolAction(tool: tool, action: "uninstall") }
                }
            } message: {
                Text("程序将通过已识别的原安装渠道卸载。Skill、MCP、Plugin、规则与 Skill King 数据都会保留。")
            }
        }
    }

    private func toolInfoRow(_ label: String, _ value: String) -> some View {
        HStack(spacing: 16) {
            Text(label).font(SKFont.body).foregroundStyle(.secondary).frame(width: 140, alignment: .leading)
            Text(value).font(SKFont.mono).foregroundStyle(.primary).textSelection(.enabled)
            Spacer()
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
    }
}

struct ToolOperationSheet: View {
    @Bindable var store: AppStore

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text("工具实时执行流").font(.headline)
                    Text("stdout/stderr 仅在当前执行窗口临时展示，关闭后自动释放").font(.caption).foregroundStyle(.secondary)
                }
                Spacer()
                if let op = store.activeToolOperation {
                    StatusTag(text: op.status, color: op.status == "failed" ? .red : (op.status == "succeeded" ? .green : .orange))
                }
            }
            .padding(16)
            Divider()
            ScrollViewReader { proxy in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        Text(store.activeToolOperationOutput.isEmpty ? "正在等待输出…" : store.activeToolOperationOutput)
                            .font(.system(.caption, design: .monospaced))
                            .foregroundStyle(Color.white.opacity(0.9))
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .textSelection(.enabled)
                            .padding(14)
                        Color.clear
                            .frame(height: 1)
                            .id("tool-op-bottom")
                    }
                }
                .onChange(of: store.activeToolOperationOutput) { _, _ in
                    proxy.scrollTo("tool-op-bottom", anchor: .bottom)
                }
            }
            .background(Color.black.opacity(0.88))
            .frame(minHeight: 240)
            Divider()
            HStack {
                Spacer()
                Button("关闭窗口") {
                    store.closeToolOperationSheet()
                }
                .buttonStyle(.borderedProminent)
                .keyboardShortcut(.cancelAction)
            }
            .padding(14)
        }
        .frame(width: 620, height: 380)
        .onDisappear {
            store.closeToolOperationSheet()
        }
    }
}
