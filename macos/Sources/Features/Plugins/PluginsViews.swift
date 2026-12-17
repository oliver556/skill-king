import AppKit
import SkillKingCore
import SwiftUI

struct PluginsWorkspaceView: View {
    @Bindable var store: AppStore

    private var availableSources: [String] {
        var seen = Set<String>()
        var result: [String] = []
        for p in store.plugins {
            let key = (p.marketplaceName?.isEmpty == false ? p.marketplaceName! : "local")
            if seen.insert(key).inserted { result.append(key) }
        }
        return result
    }

    private var visiblePlugins: [PluginRecordDTO] {
        let q = store.skillSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        var list = store.plugins.filter { plugin in
            if store.pluginFilter == "update", plugin.updateState != "update_available" {
                return false
            }
            switch store.pluginStatusFilter {
            case "enabled":
                if plugin.enabledState != "enabled" { return false }
            case "disabled":
                if plugin.enabledState != "disabled" { return false }
            case "with_components":
                if (plugin.components?.count ?? 0) == 0 { return false }
            default:
                break
            }
            let srcKey = (plugin.marketplaceName?.isEmpty == false ? plugin.marketplaceName! : "local")
            if store.pluginSourceFilter != "all", srcKey != store.pluginSourceFilter {
                return false
            }
            if !q.isEmpty {
                let hay = "\(plugin.name) \(plugin.description ?? "") \(plugin.marketplaceName ?? "") \(plugin.selector ?? "")".lowercased()
                if !hay.contains(q) { return false }
            }
            return true
        }
        if store.pluginSortBy == "components" {
            list.sort { ($0.components?.count ?? 0) > ($1.components?.count ?? 0) }
        } else {
            list.sort { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
        }
        return list
    }

    private var groupedPlugins: [(key: String, sourceKind: String?, plugins: [PluginRecordDTO])] {
        var order: [String] = []
        var map: [String: (sourceKind: String?, plugins: [PluginRecordDTO])] = [:]
        for p in visiblePlugins {
            let key = (p.marketplaceName?.isEmpty == false ? p.marketplaceName! : "local")
            if map[key] == nil {
                order.append(key)
                map[key] = (p.sourceKind, [])
            }
            map[key]?.plugins.append(p)
        }
        return order.compactMap { key in
            guard let entry = map[key] else { return nil }
            return (key: key, sourceKind: entry.sourceKind, plugins: entry.plugins)
        }
    }

    private var totalComponentCount: Int {
        visiblePlugins.reduce(0) { $0 + ($1.components?.count ?? 0) }
    }

    var body: some View {
        VStack(spacing: 0) {
            nativeFilterBar
            Divider()

            if (store.isInitialLoading || store.isRefreshing) && store.plugins.isEmpty {
                PluginsSkeletonView(viewMode: store.pluginViewMode)
            } else if visiblePlugins.isEmpty {
                ContentUnavailableView(
                    store.pluginFilter == "update" ? "暂无可更新插件" : "暂无匹配的插件",
                    systemImage: "shippingbox",
                    description: Text("调整筛选条件，或点击顶部刷新按钮重新扫描 Codex / Claude Code 插件目录。")
                )
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else if store.pluginGroupBySource {
                ScrollView {
                    LazyVStack(spacing: 14) {
                        ForEach(groupedPlugins, id: \.key) { group in
                            PluginSourceGroupCard(
                                title: group.key,
                                sourceKind: group.sourceKind,
                                plugins: group.plugins,
                                viewMode: store.pluginViewMode,
                                store: store
                            )
                        }
                    }
                    .padding(20)
                }
            } else if store.pluginViewMode == "grid" {
                ScrollView {
                    LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 14)], spacing: 14) {
                        ForEach(visiblePlugins) { plugin in
                            PluginGridCard(plugin: plugin, store: store)
                        }
                    }
                    .padding(20)
                }
            } else {
                ScrollView {
                    LazyVStack(spacing: 8) {
                        ForEach(visiblePlugins) { plugin in
                            PluginRowCard(plugin: plugin, store: store)
                        }
                    }
                    .padding(20)
                }
            }
        }
    }

    private var nativeFilterBar: some View {
        HStack(spacing: 10) {
            Picker("状态", selection: $store.pluginStatusFilter) {
                Text("全部状态").tag("all")
                Text("已启用").tag("enabled")
                Text("已停用").tag("disabled")
                Text("含组件").tag("with_components")
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Picker("来源", selection: $store.pluginSourceFilter) {
                Text("全部来源").tag("all")
                ForEach(availableSources, id: \.self) { src in
                    Text(src).tag(src)
                }
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Picker("排序", selection: $store.pluginSortBy) {
                Text("按名称").tag("name")
                Text("按组件数").tag("components")
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Spacer()

            Text("\(visiblePlugins.count) 个 Plugin · \(groupedPlugins.count) 来源 · \(totalComponentCount) 组件")
                .font(SKFont.secondary)
                .foregroundStyle(.secondary)
                .lineLimit(1)

            Picker("分组", selection: $store.pluginGroupBySource) {
                Text("不分组").tag(false)
                Text("按来源").tag(true)
            }
            .labelsHidden()
            .pickerStyle(.segmented)
            .fixedSize()
            .pointingHand()

            Picker("视图", selection: $store.pluginViewMode) {
                Image(systemName: "list.bullet").tag("list")
                Image(systemName: "square.grid.2x2").tag("grid")
            }
            .labelsHidden()
            .pickerStyle(.segmented)
            .fixedSize()
            .pointingHand()
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 10)
    }
}

private struct PluginSourceGroupCard: View {
    let title: String
    let sourceKind: String?
    let plugins: [PluginRecordDTO]
    let viewMode: String
    @Bindable var store: AppStore
    @State private var isExpanded = true

    private var isOfficial: Bool {
        title == "openai-bundled" || title == "openai-primary-runtime"
    }

    private var monogram: String {
        let parts = title.split(separator: "-").compactMap { $0.first.map(String.init) }
        if parts.count >= 2 {
            return parts.prefix(2).joined().uppercased()
        }
        return String(title.prefix(2)).uppercased()
    }

    private var sourceKindLabel: String {
        switch title {
        case "openai-bundled": return "内置"
        case "openai-primary-runtime": return "运行时"
        default:
            switch sourceKind {
            case "bundled": return "内置"
            case "primary_runtime": return "运行时"
            case "curated": return "精选"
            case "local": return "本地"
            default: return "Marketplace"
            }
        }
    }

    private var sourceDescription: String {
        switch title {
        case "openai-bundled":
            return "随 Codex 内置，更新策略由 Codex 控制。"
        case "openai-primary-runtime":
            return "由 Codex 维护的主要运行时能力。"
        default:
            return "由 \(title) 发布的 Plugin。"
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            Button {
                withAnimation(.easeInOut(duration: 0.16)) { isExpanded.toggle() }
            } label: {
                HStack(spacing: 12) {
                    Text(monogram)
                        .font(.system(size: 11.5, weight: .bold, design: .monospaced))
                        .foregroundStyle(isOfficial ? Color.green : Color.secondary)
                        .frame(width: 34, height: 34)
                        .background(
                            isOfficial ? Color.green.opacity(0.14) : Color.primary.opacity(0.06),
                            in: RoundedRectangle(cornerRadius: 8)
                        )
                        .overlay(
                            RoundedRectangle(cornerRadius: 8)
                                .stroke(isOfficial ? Color.green.opacity(0.32) : Color.primary.opacity(0.08), lineWidth: 1)
                        )

                    VStack(alignment: .leading, spacing: 3) {
                        HStack(spacing: 7) {
                            Text(title)
                                .font(SKFont.rowTitle)
                                .foregroundStyle(.primary)

                            if isOfficial {
                                StatusTag(text: "OpenAI 官方", color: .green)
                            }

                            StatusTag(text: sourceKindLabel, color: .secondary)
                        }

                        Text(sourceDescription)
                            .font(SKFont.secondary)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    }

                    Spacer()

                    Text("\(plugins.count) 个 Plugin")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)

                    Image(systemName: isExpanded ? "chevron.up" : "chevron.down")
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(.secondary)
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 12)
                .background(Color.primary.opacity(0.045))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .pointingHand()

            if isExpanded {
                Divider()
                Group {
                    if viewMode == "grid" {
                        LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 12)], spacing: 12) {
                            ForEach(plugins) { plugin in
                                PluginGridCard(plugin: plugin, store: store)
                            }
                        }
                        .padding(12)
                    } else {
                        VStack(spacing: 6) {
                            ForEach(plugins) { plugin in
                                PluginRowCard(plugin: plugin, store: store)
                            }
                        }
                        .padding(8)
                    }
                }
                .background(Color.black.opacity(0.14))
            }
        }
        .background(Color.secondary.opacity(0.08))
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
    }
}

private struct PluginRowCard: View {
    let plugin: PluginRecordDTO
    @Bindable var store: AppStore
    @State private var isHovered = false

    private var isSelected: Bool { store.selectedPluginID == plugin.id }

    private var componentBadges: [(kind: String, count: Int)] {
        let comps = plugin.components ?? []
        var counts: [String: Int] = [:]
        var order: [String] = []
        for c in comps {
            let k = c.kind.uppercased()
            if counts[k] == nil { order.append(k) }
            counts[k, default: 0] += 1
        }
        return order.map { ($0, counts[$0] ?? 0) }
    }

    var body: some View {
        HStack(spacing: 14) {
            Text(String(plugin.name.prefix(2)).uppercased())
                .font(.system(size: 11, weight: .bold, design: .monospaced))
                .foregroundStyle(.secondary)
                .frame(width: 30, height: 30)
                .background(.quaternary.opacity(0.65), in: RoundedRectangle(cornerRadius: 7))

            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Text(plugin.name)
                        .font(SKFont.rowTitle)
                        .lineLimit(1)
                    StatusTag(text: "已安装", color: .green)
                    if plugin.enabledState == "enabled" {
                        StatusTag(text: "已启用", color: .green)
                    } else if plugin.enabledState == "disabled" {
                        StatusTag(text: "已停用", color: .orange)
                    }
                    if plugin.updateState == "auto_managed" {
                        StatusTag(text: "由 Codex 更新", color: .secondary)
                    } else if plugin.updateState == "update_available" {
                        StatusTag(text: "可更新", color: .orange)
                    }
                }
                if let desc = plugin.description, !desc.isEmpty {
                    Text(desc)
                        .font(SKFont.body)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .truncationMode(.tail)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            VStack(alignment: .leading, spacing: 2) {
                if let ver = plugin.installedVersion, !ver.isEmpty {
                    Text("版本").font(.system(size: 10.5)).foregroundStyle(.tertiary)
                    Text(ver).font(SKFont.mono).foregroundStyle(.secondary).lineLimit(1)
                }
            }
            .frame(width: 124, alignment: .leading)

            HStack(spacing: 5) {
                ForEach(componentBadges, id: \.kind) { badge in
                    StatusTag(text: "\(badge.kind) \(badge.count)", color: .secondary)
                }
            }
            .frame(width: 122, alignment: .leading)

            HStack(spacing: 6) {
                if plugin.computedActions.contains("disable") {
                    Button("停用") {
                        Task { await store.requestPluginAction(plugin: plugin, action: "disable") }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.regular)
                } else if plugin.computedActions.contains("enable") {
                    Button("启用") {
                        Task { await store.requestPluginAction(plugin: plugin, action: "enable") }
                    }
                    .buttonStyle(.borderedProminent)
                    .controlSize(.regular)
                }
                Button("查看") {
                    store.openPluginDetail(id: plugin.id)
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                if plugin.computedActions.contains("uninstall") {
                    Button(role: .destructive) {
                        Task { await store.requestPluginAction(plugin: plugin, action: "uninstall") }
                    } label: {
                        Image(systemName: "trash")
                    }
                    .buttonStyle(.bordered)
                    .tint(.red)
                    .controlSize(.regular)
                    .help("卸载 Plugin")
                }
            }
            .frame(minWidth: 148, alignment: .trailing)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 11)
        .background(
            RoundedRectangle(cornerRadius: 10)
                .fill(isSelected ? Color.primary.opacity(0.065) : (isHovered ? Color.primary.opacity(0.035) : Color.clear))
        )
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke(isSelected ? Color.primary.opacity(0.11) : Color.clear, lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 10))
        .pointingHand()
        .onHover { isHovered = $0 }
        .onTapGesture { store.selectedPluginID = plugin.id }
    }
}

private struct PluginGridCard: View {
    let plugin: PluginRecordDTO
    @Bindable var store: AppStore
    @State private var isHovered = false

    private var isSelected: Bool { store.selectedPluginID == plugin.id }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 10) {
                Text(String(plugin.name.prefix(2)).uppercased())
                    .font(.system(size: 11, weight: .bold, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .frame(width: 28, height: 28)
                    .background(.quaternary.opacity(0.65), in: RoundedRectangle(cornerRadius: 7))

                VStack(alignment: .leading, spacing: 2) {
                    Text(plugin.name).font(SKFont.rowTitle).lineLimit(1)
                    if let ver = plugin.installedVersion, !ver.isEmpty {
                        Text(ver).font(SKFont.mono).foregroundStyle(.secondary).lineLimit(1)
                    }
                }
                Spacer()
                if plugin.enabledState == "enabled" {
                    StatusTag(text: "已启用", color: .green)
                } else if plugin.enabledState == "disabled" {
                    StatusTag(text: "已停用", color: .orange)
                }
            }

            if let desc = plugin.description, !desc.isEmpty {
                Text(desc)
                    .font(SKFont.body)
                    .foregroundStyle(.secondary)
                    .lineLimit(2)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }

            Spacer(minLength: 0)

            HStack {
                let count = plugin.components?.count ?? 0
                if count > 0 {
                    StatusTag(text: "\(count) 组件", color: .secondary)
                }
                Spacer()
                if plugin.computedActions.contains("disable") {
                    Button("停用") {
                        Task { await store.requestPluginAction(plugin: plugin, action: "disable") }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                } else if plugin.computedActions.contains("enable") {
                    Button("启用") {
                        Task { await store.requestPluginAction(plugin: plugin, action: "enable") }
                    }
                    .buttonStyle(.borderedProminent)
                    .controlSize(.small)
                }
                Button("查看") {
                    store.openPluginDetail(id: plugin.id)
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }
        }
        .padding(14)
        .frame(minHeight: 132)
        .background(
            isSelected ? Color.primary.opacity(0.085) : (isHovered ? Color.primary.opacity(0.05) : Color.secondary.opacity(0.10)),
            in: RoundedRectangle(cornerRadius: 12)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(Color.primary.opacity(isSelected ? 0.18 : 0.08), lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 12))
        .pointingHand()
        .onHover { isHovered = $0 }
        .onTapGesture { store.selectedPluginID = plugin.id }
    }
}

struct PluginDetailSheet: View {
    @Bindable var store: AppStore
    @State private var tab = "overview"

    var body: some View {
        if let plugin = store.selectedPlugin {
            VStack(spacing: 0) {
                DetailBreadcrumbBar(sectionTitle: "Plugin", itemTitle: plugin.id) {
                    store.pluginDetailSheetPresented = false
                }
                Divider()

                ScrollView {
                    VStack(alignment: .leading, spacing: 22) {
                        // Header
                        HStack(alignment: .top, spacing: 16) {
                            VStack(alignment: .leading, spacing: 8) {
                                Text(plugin.name)
                                    .font(.system(size: 24, weight: .bold))
                                if let desc = plugin.description, !desc.isEmpty {
                                    Text(desc)
                                        .font(SKFont.body)
                                        .foregroundStyle(.secondary)
                                        .lineSpacing(3)
                                }
                                HStack(spacing: 7) {
                                    StatusTag(text: "已安装", color: .green)
                                    if plugin.enabledState == "enabled" {
                                        StatusTag(text: "已启用", color: .green)
                                    } else if plugin.enabledState == "disabled" {
                                        StatusTag(text: "已停用", color: .orange)
                                    }
                                    if let market = plugin.marketplaceName, !market.isEmpty {
                                        StatusTag(text: market, color: .secondary)
                                    }
                                    if plugin.updateState == "auto_managed" {
                                        StatusTag(text: "由 Codex 更新", color: .secondary)
                                    } else if plugin.updateState == "update_available" {
                                        StatusTag(text: "可更新", color: .orange)
                                    }
                                }
                            }
                            Spacer()
                            HStack(spacing: 8) {
                                if plugin.computedActions.contains("enable") {
                                    Button("启用") { Task { await store.requestPluginAction(plugin: plugin, action: "enable") } }
                                        .buttonStyle(.borderedProminent)
                                }
                                if plugin.computedActions.contains("disable") {
                                    Button("停用") { Task { await store.requestPluginAction(plugin: plugin, action: "disable") } }
                                        .buttonStyle(.bordered)
                                }
                                if plugin.computedActions.contains("update") {
                                    Button("更新") { Task { await store.requestPluginAction(plugin: plugin, action: "update") } }
                                        .buttonStyle(.borderedProminent)
                                }
                                if plugin.computedActions.contains("uninstall") {
                                    Button("卸载", role: .destructive) { Task { await store.requestPluginAction(plugin: plugin, action: "uninstall") } }
                                        .buttonStyle(.bordered)
                                        .tint(.red)
                                }
                            }
                        }

                        Divider()

                        // Host Lifecycle (宿主生命周期)
                        VStack(alignment: .leading, spacing: 12) {
                            VStack(alignment: .leading, spacing: 3) {
                                Text("宿主生命周期")
                                    .font(SKFont.pageSection)
                                Text("Marketplace 来源、已安装运行副本和启停配置均由 Codex 持有。")
                                    .font(SKFont.secondary)
                                    .foregroundStyle(.secondary)
                            }

                            VStack(spacing: 10) {
                                PluginLifecycleRow(
                                    step: "1",
                                    symbol: "cylinder",
                                    title: "Marketplace Package",
                                    subtitle: "Codex 安装和更新使用的来源。",
                                    value: plugin.sourcePath ?? "-",
                                    onCopy: { val in copyText(val, label: "已复制 Marketplace 路径") }
                                )
                                PluginLifecycleRow(
                                    step: "2",
                                    symbol: "shippingbox",
                                    title: "Codex 已安装副本",
                                    subtitle: "Codex 实际加载的版本化运行 Package。",
                                    value: plugin.runtimePath ?? "-",
                                    onCopy: { val in copyText(val, label: "已复制已安装副本路径") }
                                )
                                PluginLifecycleRow(
                                    step: "3",
                                    symbol: "slider.horizontal.3",
                                    title: "Codex 配置",
                                    subtitle: "Codex 保存的 Selector 与启停状态。",
                                    value: "\(plugin.selector ?? plugin.id) · \(plugin.enabledState ?? "unknown")",
                                    onCopy: { val in copyText(val, label: "已复制 Selector 配置") }
                                )
                            }
                        }

                        Divider()

                        // Tabs (left-aligned, no redundant label)
                        Picker("", selection: $tab) {
                            Text("概览").tag("overview")
                            Text("组件 (\(plugin.components?.count ?? 0))").tag("components")
                            Text("操作记录").tag("operations")
                        }
                        .labelsHidden()
                        .pickerStyle(.segmented)
                        .fixedSize()
                        .pointingHand()

                        // Tab Body
                        if tab == "overview" {
                            VStack(alignment: .leading, spacing: 14) {
                                Text("Package 信息")
                                    .font(SKFont.pageSection)

                                VStack(spacing: 0) {
                                    PluginInfoRow(label: "Selector", value: plugin.selector ?? plugin.id)
                                    Divider().opacity(0.5)
                                    PluginInfoRow(label: "版本", value: plugin.installedVersion ?? "-")
                                    if let avail = plugin.availableVersion, !avail.isEmpty, avail != plugin.installedVersion {
                                        Divider().opacity(0.5)
                                        PluginInfoRow(label: "最新可用版本", value: avail)
                                    }
                                    Divider().opacity(0.5)
                                    PluginInfoRow(
                                        label: "Checksum",
                                        value: plugin.contentHash ?? "-",
                                        onCopy: plugin.contentHash.map { hash in { copyText(hash, label: "已复制 Checksum") } }
                                    )
                                }
                                .background(.quaternary.opacity(0.25), in: RoundedRectangle(cornerRadius: 10))
                                .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.08), lineWidth: 1))

                                if let diags = plugin.diagnostics, !diags.isEmpty {
                                    VStack(alignment: .leading, spacing: 8) {
                                        Text("诊断信息").font(SKFont.cardTitle)
                                        ForEach(diags) { d in
                                            VStack(alignment: .leading, spacing: 4) {
                                                Text(d.message).font(SKFont.body.weight(.semibold)).foregroundStyle(.orange)
                                                if let detail = d.detail, !detail.isEmpty {
                                                    Text(detail).font(SKFont.secondary).foregroundStyle(.secondary)
                                                }
                                            }
                                            .padding(12)
                                            .frame(maxWidth: .infinity, alignment: .leading)
                                            .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                                        }
                                    }
                                }
                            }
                        } else if tab == "components" {
                            let comps = plugin.components ?? []
                            if comps.isEmpty {
                                Text("未声明组件。")
                                    .font(SKFont.body)
                                    .foregroundStyle(.secondary)
                                    .padding(.vertical, 8)
                            } else {
                                VStack(spacing: 8) {
                                    ForEach(comps) { comp in
                                        HStack(spacing: 12) {
                                            StatusTag(text: comp.type.uppercased(), color: .accentColor)
                                            Text(comp.name).font(SKFont.rowTitle)
                                            Spacer()
                                            Text(comp.relativePath)
                                                .font(SKFont.mono)
                                                .foregroundStyle(.secondary)
                                                .textSelection(.enabled)
                                        }
                                        .padding(12)
                                        .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 9))
                                    }
                                }
                            }
                        } else {
                            let ops = store.pluginOperations.filter { $0.pluginId == nil || $0.pluginId == plugin.id }
                            if ops.isEmpty {
                                Text("暂无 Plugin 操作记录。")
                                    .font(SKFont.body)
                                    .foregroundStyle(.secondary)
                                    .padding(.vertical, 8)
                            } else {
                                VStack(spacing: 8) {
                                    ForEach(ops) { op in
                                        VStack(alignment: .leading, spacing: 4) {
                                            HStack {
                                                Text(op.kind).font(SKFont.rowTitle)
                                                Spacer()
                                                StatusTag(text: op.status, color: op.status == "failed" ? .red : .green)
                                            }
                                            if let ts = op.startedAt {
                                                Text(ts).font(SKFont.mono).foregroundStyle(.secondary)
                                            }
                                        }
                                        .padding(12)
                                        .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 9))
                                    }
                                }
                            }
                        }
                    }
                    .padding(24)
                    .frame(maxWidth: 1080, alignment: .leading)
                    .frame(maxWidth: .infinity, alignment: .center)
                }
            }
        }
    }

    private func copyText(_ text: String, label: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(text, forType: .string)
        store.notify(label)
    }
}

private struct PluginLifecycleRow: View {
    let step: String
    let symbol: String
    let title: String
    let subtitle: String
    let value: String
    let onCopy: (String) -> Void

    var body: some View {
        HStack(spacing: 14) {
            Image(systemName: symbol)
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(.secondary)
                .frame(width: 32, height: 32)
                .background(.quaternary.opacity(0.65), in: RoundedRectangle(cornerRadius: 8))

            VStack(alignment: .leading, spacing: 2) {
                HStack(spacing: 6) {
                    Text(step)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                    Text(title)
                        .font(SKFont.rowTitle)
                }
                Text(subtitle)
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
            }
            .frame(width: 260, alignment: .leading)

            HStack(spacing: 8) {
                Text(value)
                    .font(SKFont.mono)
                    .foregroundStyle(.primary.opacity(0.9))
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .textSelection(.enabled)
                Spacer(minLength: 8)
                if value != "-" {
                    Button {
                        onCopy(value)
                    } label: {
                        Image(systemName: "doc.on.doc")
                            .font(.system(size: 11.5))
                            .foregroundStyle(.secondary)
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                    .help("复制")
                }
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 9)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 8))
            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.06), lineWidth: 1))
        }
    }
}

private struct PluginInfoRow: View {
    let label: String
    let value: String
    var onCopy: (() -> Void)? = nil

    var body: some View {
        HStack(spacing: 16) {
            Text(label)
                .font(SKFont.body)
                .foregroundStyle(.secondary)
                .frame(width: 140, alignment: .leading)
            Text(value)
                .font(SKFont.mono)
                .foregroundStyle(.primary)
                .textSelection(.enabled)
                .lineLimit(1)
                .truncationMode(.middle)
            Spacer()
            if let onCopy, value != "-" {
                Button(action: onCopy) {
                    Image(systemName: "doc.on.doc")
                        .font(.system(size: 11.5))
                        .foregroundStyle(.secondary)
                }
                .buttonStyle(.plain)
                .pointingHand()
                .help("复制")
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
    }
}
