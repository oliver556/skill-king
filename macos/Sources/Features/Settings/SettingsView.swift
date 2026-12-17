import AppKit
import SkillKingCore
import SwiftUI

// MARK: - Orca-Style Settings Sidebar

struct SettingsSidebarView: View {
    @Bindable var store: AppStore

    private var query: String {
        store.settingsSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
    }

    private func filtered(_ items: [SettingsSection]) -> [SettingsSection] {
        guard !query.isEmpty else { return items }
        return items.filter {
            $0.title.lowercased().contains(query) || $0.searchKeywords.lowercased().contains(query)
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button {
                store.closeSettings()
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "arrow.left")
                        .font(.system(size: 13, weight: .semibold))
                    Text("返回应用")
                        .font(.system(size: 13.5, weight: .medium))
                    Spacer()
                }
                .foregroundStyle(.secondary)
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .pointingHand()
            .padding(.horizontal, 8)
            .padding(.top, 8)

            HStack(spacing: 7) {
                Image(systemName: "magnifyingglass")
                    .font(.system(size: 12))
                    .foregroundStyle(.tertiary)
                TextField("搜索设置", text: $store.settingsSearch)
                    .textFieldStyle(.plain)
                    .font(.system(size: 13))
                if !store.settingsSearch.isEmpty {
                    Button {
                        store.settingsSearch = ""
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .font(.system(size: 12))
                            .foregroundStyle(.tertiary)
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 7)
            .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 8))
            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.09), lineWidth: 1))
            .padding(.horizontal, 12)
            .padding(.top, 8)
            .padding(.bottom, 12)

            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    sectionGroup(title: "偏好设置", items: filtered(SettingsSection.preferenceItems))
                    sectionGroup(title: "AI 工具与资产", items: filtered(SettingsSection.assetItems))
                    sectionGroup(title: "系统", items: filtered(SettingsSection.systemItems))
                }
                .padding(.horizontal, 10)
                .padding(.bottom, 16)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    @ViewBuilder
    private func sectionGroup(title: String, items: [SettingsSection]) -> some View {
        if !items.isEmpty {
            VStack(alignment: .leading, spacing: 4) {
                Text(title)
                    .font(.system(size: 11.5, weight: .semibold))
                    .foregroundStyle(.tertiary)
                    .padding(.horizontal, 10)
                    .padding(.bottom, 2)

                ForEach(items) { item in
                    SettingsSidebarRow(
                        section: item,
                        isSelected: store.selectedSettingsSection == item
                    ) {
                        store.selectedSettingsSection = item
                    }
                }
            }
        }
    }
}

private struct SettingsSidebarRow: View {
    let section: SettingsSection
    let isSelected: Bool
    let action: () -> Void
    @State private var hovered = false

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                Image(systemName: section.symbol)
                    .font(.system(size: 14, weight: .medium))
                    .foregroundStyle(isSelected ? Color.primary : Color.secondary)
                    .frame(width: 18)
                Text(section.title)
                    .font(.system(size: 13.5, weight: isSelected ? .semibold : .regular))
                    .foregroundStyle(isSelected ? Color.primary : Color.secondary)
                Spacer()
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 7.5)
            .background(
                RoundedRectangle(cornerRadius: 8)
                    .fill(isSelected ? Color.primary.opacity(0.09) : (hovered ? Color.primary.opacity(0.045) : Color.clear))
            )
            .contentShape(RoundedRectangle(cornerRadius: 8))
        }
        .buttonStyle(.plain)
        .pointingHand()
        .onHover { hovered = $0 }
    }
}

// MARK: - Orca-Style Settings Detail Canvas

struct SettingsDetailCanvasView: View {
    @Bindable var store: AppStore

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 8) {
                Text("设置")
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
                Image(systemName: "chevron.right")
                    .font(.system(size: 10, weight: .semibold))
                    .foregroundStyle(.tertiary)
                Text(store.selectedSettingsSection.title)
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(.primary)
                Spacer()
                Button {
                    store.closeSettings()
                } label: {
                    Image(systemName: "xmark")
                        .font(.system(size: 13, weight: .medium))
                        .foregroundStyle(.secondary)
                        .frame(width: 26, height: 26)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .pointingHand()
                .keyboardShortcut(.escape, modifiers: [])
                .help("退出设置 (ESC)")
            }
            .padding(.horizontal, 22)
            .padding(.vertical, 12)

            Divider().opacity(0.5)

            ScrollView {
                VStack(alignment: .leading, spacing: 26) {
                    Text(store.selectedSettingsSection.title)
                        .font(.system(size: 26, weight: .bold))
                        .padding(.top, 4)

                    switch store.selectedSettingsSection {
                    case .general:
                        generalSection
                    case .shortcuts:
                        shortcutsSection
                    case .toolSources:
                        toolSourcesSection
                    case .storage:
                        storageSection
                    case .engine:
                        engineSection
                    case .about:
                        aboutSection
                    }
                }
                .padding(.horizontal, 36)
                .padding(.vertical, 24)
                .frame(maxWidth: 820, alignment: .leading)
                .frame(maxWidth: .infinity, alignment: .center)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .onAppear {
            Task { await store.loadToolSettings() }
        }
    }

    private var generalSection: some View {
        VStack(alignment: .leading, spacing: 22) {
            SettingsCardGroup(title: "语言与显示") {
                SettingsItemRow(
                    icon: "globe",
                    title: "界面语言 / Language",
                    subtitle: "即时切换 Skill King 桌面端的界面显示语言"
                ) {
                    Picker("", selection: $store.locale) {
                        ForEach(AppLocale.allCases) { loc in
                            Text(loc.fullLabel).tag(loc)
                        }
                    }
                    .labelsHidden()
                    .frame(width: 150)
                }
            }

            SettingsCardGroup(title: "安全与更新策略") {
                SettingsItemRow(
                    icon: "checkmark.shield",
                    title: "写入前自动备份",
                    subtitle: "每次修改 Harness 配置文件或 Skill 绑定前自动留存快照，支持操作日志追溯"
                ) {
                    StatusTag(text: "强制开启", color: .green)
                }
                Divider().opacity(0.45)
                SettingsItemRow(
                    icon: "arrow.triangle.2.circlepath",
                    title: "资产版本更新方式",
                    subtitle: "检测到上游或工具新版本时仅高亮提示，由你确认后手动应用，避免静默覆盖"
                ) {
                    StatusTag(text: "手动确认", color: .secondary)
                }
            }
        }
    }

    private var shortcutsSection: some View {
        SettingsCardGroup(title: "全局键盘快捷键") {
            shortcutRow(icon: "command", title: "全局命令面板", subtitle: "快速搜索并跳转到页面、Skill 或常用操作", keys: "⌘K")
            Divider().opacity(0.45)
            shortcutRow(icon: "arrow.clockwise", title: "重新扫描本机全部资产", subtitle: "刷新本机 AI 工具、Skill、Plugin、MCP 与规则状态", keys: "⌘R")
            Divider().opacity(0.45)
            shortcutRow(icon: "gearshape", title: "打开设置", subtitle: "进入应用内设置中心", keys: "⌘,")
            Divider().opacity(0.45)
            shortcutRow(icon: "escape", title: "返回 / 关闭弹窗", subtitle: "退出设置页或关闭当前抽屉与弹窗", keys: "ESC")
        }
    }

    private func shortcutRow(icon: String, title: String, subtitle: String, keys: String) -> some View {
        SettingsItemRow(icon: icon, title: title, subtitle: subtitle) {
            Text(keys)
                .font(.system(size: 12, weight: .semibold, design: .monospaced))
                .foregroundStyle(.primary)
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(Color.primary.opacity(0.08), in: RoundedRectangle(cornerRadius: 6))
                .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.primary.opacity(0.12), lineWidth: 1))
        }
    }

    private var toolSourcesSection: some View {
        ToolRegistrySettingsCards(store: store)
    }

    private var storageSection: some View {
        SettingsCardGroup(title: "本地规范源目录") {
            storagePathRow(
                icon: "folder",
                title: "共享库存路径",
                subtitle: "存放 Skill、MCP、Rules 与 Prompt 的唯一规范源",
                path: "~/Library/Application Support/skill-king/shared"
            )
            Divider().opacity(0.45)
            storagePathRow(
                icon: "shippingbox",
                title: "Plugin 安装包目录",
                subtitle: "缓存与登记受管 Plugin Package 数据",
                path: "~/Library/Application Support/skill-king/plugins/packages"
            )
            Divider().opacity(0.45)
            storagePathRow(
                icon: "list.bullet.rectangle",
                title: "Plugin 归属登记",
                subtitle: "记录各 Harness 已安装 Plugin 与组件所有权",
                path: "~/Library/Application Support/skill-king/plugins/installations"
            )
            Divider().opacity(0.45)
            storagePathRow(
                icon: "clock.arrow.circlepath",
                title: "自动备份目录",
                subtitle: "保存写入前的配置备份与快照文件",
                path: "~/Library/Application Support/skill-king/backups"
            )
        }
    }

    private func storagePathRow(icon: String, title: String, subtitle: String, path: String) -> some View {
        SettingsItemRow(icon: icon, title: title, subtitle: path, monoSubtitle: true) {
            HStack(spacing: 6) {
                Button("复制") {
                    NSPasteboard.general.clearContents()
                    NSPasteboard.general.setString(path, forType: .string)
                    store.notify("已复制路径：\(path)")
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                Button("打开") {
                    let expanded = (path as NSString).expandingTildeInPath
                    let url = URL(fileURLWithPath: expanded)
                    if FileManager.default.fileExists(atPath: expanded) {
                        NSWorkspace.shared.activateFileViewerSelecting([url])
                    } else {
                        store.notify("目录尚未创建：\(path)")
                    }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }
        }
    }

    private var engineSection: some View {
        VStack(alignment: .leading, spacing: 22) {
            SettingsCardGroup(title: "Go Core Sidecar 状态") {
                SettingsItemRow(
                    icon: "bolt.horizontal.circle",
                    title: "运行状态",
                    subtitle: engineStatusLabel
                ) {
                    StatusTag(
                        text: engineConnected ? "已连接" : "未就绪",
                        color: engineConnected ? .green : .orange
                    )
                }
                if let health = store.health {
                    Divider().opacity(0.45)
                    SettingsItemRow(
                        icon: "tag",
                        title: "Core 版本与协议",
                        subtitle: "Version \(health.version) · API Revision \(health.apiRevision ?? 0)"
                    ) {
                        Text("Bearer Auth")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                    }
                }
                Divider().opacity(0.45)
                SettingsItemRow(
                    icon: "arrow.triangle.2.circlepath.circle",
                    title: "重启 Go Core Sidecar",
                    subtitle: "重新拉起本地 Go 引擎并重新捕获登录 Shell 的 PATH / nvm 环境"
                ) {
                    Button("重启引擎") {
                        Task { await store.restartEngine() }
                    }
                    .buttonStyle(.borderedProminent)
                    .controlSize(.regular)
                }
            }

            SettingsCardGroup(title: "多进程共存") {
                SettingsItemRow(
                    icon: "lock.shield",
                    title: "CLI 与桌面端共存模式",
                    subtitle: "动态随机端口隔离 + 文件锁 / SQLite WAL，可与命令行与 Web 端安全并行"
                ) {
                    StatusTag(text: "已启用", color: .secondary)
                }
            }
        }
    }

    private var aboutSection: some View {
        SettingsCardGroup(title: "Skill King 桌面端") {
            SettingsItemRow(
                icon: "sparkles",
                title: "Skill King",
                subtitle: "统一的本机 AI CLI / IDE 工具与 Skills、MCP、Rules、Hooks、Plugin 治理工作台"
            ) {
                Text(store.health?.version ?? "0.1.0")
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
            }
        }
    }

    private var engineConnected: Bool {
        if case .connected = store.engineStatus { return true }
        return false
    }

    private var engineStatusLabel: String {
        switch store.engineStatus {
        case .idle: return "未启动"
        case .starting: return "启动中…"
        case .connected(let port, _): return "已连接 127.0.0.1:\(port)（Bearer Token 鉴权）"
        case .failed(let err): return "连接失败：\(err)"
        }
    }
}

// MARK: - Reusable Orca-Style Settings Card Components

struct SettingsCardGroup<Content: View>: View {
    let title: String
    @ViewBuilder var content: () -> Content

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(title)
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(.secondary)
                .padding(.leading, 2)

            VStack(spacing: 0) {
                content()
            }
            .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 12))
            .overlay(
                RoundedRectangle(cornerRadius: 12)
                    .stroke(Color.primary.opacity(0.09), lineWidth: 1)
            )
        }
    }
}

struct SettingsItemRow<Trailing: View>: View {
    let icon: String
    let title: String
    let subtitle: String
    var monoSubtitle: Bool = false
    @ViewBuilder var trailing: () -> Trailing

    var body: some View {
        HStack(alignment: .center, spacing: 14) {
            Image(systemName: icon)
                .font(.system(size: 15, weight: .medium))
                .foregroundStyle(.secondary)
                .frame(width: 34, height: 34)
                .background(Color.primary.opacity(0.055), in: RoundedRectangle(cornerRadius: 8))
                .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.07), lineWidth: 1))

            VStack(alignment: .leading, spacing: 3) {
                Text(title)
                    .font(.system(size: 13.5, weight: .semibold))
                    .foregroundStyle(.primary)
                Text(subtitle)
                    .font(monoSubtitle ? .system(size: 12, design: .monospaced) : .system(size: 12.5))
                    .foregroundStyle(.secondary)
                    .lineLimit(2)
                    .textSelection(.enabled)
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            trailing()
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 13)
    }
}

// MARK: - Tool Registry Settings Cards (Orca-Style)

struct ToolRegistrySettingsCards: View {
    @Bindable var store: AppStore
    var onSaved: (() -> Void)? = nil

    @State private var mode: String = "official"
    @State private var customRegistry: String = ""
    @State private var fallbackToOfficial: Bool = true
    @State private var saving: Bool = false
    @State private var initialized: Bool = false

    private var officialURL: String {
        store.toolSettings?.officialNpmRegistry ?? "https://registry.npmjs.org/"
    }

    private var systemURL: String {
        store.toolSettings?.systemNpmRegistry ?? "未检测到"
    }

    private var previewEffectiveURL: String {
        switch mode {
        case "custom":
            let trimmed = customRegistry.trimmingCharacters(in: .whitespacesAndNewlines)
            return trimmed.isEmpty ? "请填写有效的 http(s) 镜像源地址" : trimmed
        case "system":
            return store.toolSettings?.systemNpmRegistry ?? officialURL
        default:
            return officialURL
        }
    }

    private var hasUnsavedChanges: Bool {
        guard let current = store.toolSettings else { return true }
        return current.npmRegistryMode != mode
            || (current.customNpmRegistry ?? "") != customRegistry.trimmingCharacters(in: .whitespacesAndNewlines)
            || current.fallbackToOfficial != fallbackToOfficial
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 22) {
            SettingsCardGroup(title: "npm 安装与更新源") {
                SettingsItemRow(
                    icon: "shippingbox",
                    title: "更新源策略",
                    subtitle: "仅作用于 Skill King 执行的 CLI 安装、更新与重装，不会篡改你的全局 ~/.npmrc"
                ) {
                    Picker("", selection: $mode) {
                        Text("npm 官方源（推荐）").tag("official")
                        Text("跟随系统 npm 配置").tag("system")
                        Text("自定义镜像源").tag("custom")
                    }
                    .labelsHidden()
                    .frame(width: 190)
                }

                if mode == "custom" {
                    Divider().opacity(0.45)
                    SettingsItemRow(
                        icon: "link",
                        title: "自定义镜像地址",
                        subtitle: "填写私有或国内 npm Registry 地址"
                    ) {
                        HStack(spacing: 8) {
                            TextField("https://registry.npmmirror.com/", text: $customRegistry)
                                .textFieldStyle(.roundedBorder)
                                .font(.system(size: 12, design: .monospaced))
                                .frame(width: 240)
                            Button("淘宝镜像") {
                                customRegistry = "https://registry.npmmirror.com/"
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.small)
                        }
                    }
                }

                Divider().opacity(0.45)

                SettingsItemRow(
                    icon: "arrow.uturn.backward.circle",
                    title: "失败自动回退官方源强制重装",
                    subtitle: "当使用镜像安装失败或 --version 健康校验异常（如缺原生二进制依赖）时，自动切回 npm 官方源重试"
                ) {
                    Toggle("", isOn: $fallbackToOfficial)
                        .labelsHidden()
                        .toggleStyle(.switch)
                        .disabled(mode == "official")
                }
            }

            SettingsCardGroup(title: "环境诊断与生效预览") {
                SettingsItemRow(
                    icon: "checkmark.circle",
                    title: "当前生效的 npm 源",
                    subtitle: previewEffectiveURL,
                    monoSubtitle: true
                ) {
                    StatusTag(
                        text: mode == "official" ? "官方源" : (mode == "system" ? "系统源" : "自定义"),
                        color: mode == "official" ? .green : .orange
                    )
                }

                Divider().opacity(0.45)

                SettingsItemRow(
                    icon: "terminal",
                    title: "本机 ~/.npmrc 当前配置",
                    subtitle: systemURL,
                    monoSubtitle: true
                ) {
                    Button("重新检测") {
                        Task {
                            await store.loadToolSettings()
                            syncFromStore(force: false)
                        }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                }
            }

            HStack {
                Text("推荐保持「npm 官方源」以彻底避免国内镜像同步滞后导致的平台二进制依赖缺失（如 @openai/codex-darwin-arm64）。")
                    .font(.system(size: 12))
                    .foregroundStyle(.secondary)
                Spacer()
                Button(saving ? "保存中…" : "保存设置") {
                    Task {
                        saving = true
                        let ok = await store.saveToolSettings(
                            mode: mode,
                            customRegistry: customRegistry.trimmingCharacters(in: .whitespacesAndNewlines),
                            fallbackToOfficial: fallbackToOfficial
                        )
                        saving = false
                        if ok {
                            onSaved?()
                        }
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(
                    saving
                    || !hasUnsavedChanges
                    || (mode == "custom" && customRegistry.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                )
            }
            .padding(.top, 2)
        }
        .onAppear {
            syncFromStore(force: true)
            Task {
                await store.loadToolSettings()
                if !initialized {
                    syncFromStore(force: true)
                }
            }
        }
        .onChange(of: store.toolSettings) { _, newValue in
            if !initialized, newValue != nil {
                syncFromStore(force: true)
            }
        }
    }

    private func syncFromStore(force: Bool) {
        guard let settings = store.toolSettings else { return }
        if force || !initialized {
            mode = settings.npmRegistryMode
            customRegistry = settings.customNpmRegistry ?? ""
            fallbackToOfficial = settings.fallbackToOfficial
            initialized = true
        }
    }
}

// Fallback macOS Settings Scene (keeps SwiftUI Settings scene valid)
struct SettingsView: View {
    @Bindable var store: AppStore

    var body: some View {
        HStack(spacing: 0) {
            SettingsSidebarView(store: store)
                .frame(width: 220)
                .background(Color.primary.opacity(0.02))
            Divider()
            SettingsDetailCanvasView(store: store)
        }
        .frame(width: 860, height: 560)
    }
}
