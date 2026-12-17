import Foundation

public enum SettingsSection: String, CaseIterable, Identifiable, Hashable, Sendable {
    case general
    case shortcuts
    case toolSources
    case storage
    case engine
    case about

    public var id: String { rawValue }

    public var groupTitle: String {
        switch self {
        case .general, .shortcuts: return "偏好设置"
        case .toolSources, .storage: return "AI 工具与资产"
        case .engine, .about: return "系统"
        }
    }

    public var title: String {
        switch self {
        case .general: return "通用"
        case .shortcuts: return "快捷键"
        case .toolSources: return "工具更新源"
        case .storage: return "存储与备份"
        case .engine: return "Go Core 引擎"
        case .about: return "关于"
        }
    }

    public var symbol: String {
        switch self {
        case .general: return "house"
        case .shortcuts: return "keyboard"
        case .toolSources: return "shippingbox"
        case .storage: return "externaldrive"
        case .engine: return "cpu"
        case .about: return "info.circle"
        }
    }

    public var searchKeywords: String {
        switch self {
        case .general: return "通用 语言 中文 english locale language 更新策略"
        case .shortcuts: return "快捷键 命令面板 扫描 设置 shortcut keyboard"
        case .toolSources: return "更新源 镜像 npm registry npmmirror 官方源 回退 codex claude cli"
        case .storage: return "存储 路径 共享库存 plugin 备份 directory path backup"
        case .engine: return "go core sidecar 引擎 端口 重启 status port"
        case .about: return "关于 版本 skill king about version"
        }
    }

    public static let preferenceItems: [SettingsSection] = [.general, .shortcuts]
    public static let assetItems: [SettingsSection] = [.toolSources, .storage]
    public static let systemItems: [SettingsSection] = [.engine, .about]
}
