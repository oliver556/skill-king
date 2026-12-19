import Foundation

public enum AppLocale: String, CaseIterable, Identifiable, Sendable {
    case zh = "zh-CN"
    case en = "en"

    public var id: String { rawValue }
    public var shortLabel: String { self == .zh ? "中文" : "EN" }
    public var fullLabel: String { self == .zh ? "简体中文" : "English" }
}

public enum L10n {
    public static func t(_ zh: String, _ en: String, locale: AppLocale) -> String {
        locale == .zh ? zh : en
    }

    public static func managementState(_ raw: String?, locale: AppLocale) -> String {
        switch raw {
        case "managed": return t("已接管", "Managed", locale: locale)
        case "candidate": return t("待确认接管", "Needs Review", locale: locale)
        case "plugin_component": return t("来自 Plugin", "From Plugin", locale: locale)
        default: return raw ?? "-"
        }
    }

    public static func upstreamState(_ raw: String?, locale: AppLocale) -> String {
        switch raw {
        case "tracked": return t("正在跟踪上游", "Tracking Upstream", locale: locale)
        case "detached": return t("已脱离上游", "Detached", locale: locale)
        default: return t("未跟踪上游", "Untracked", locale: locale)
        }
    }

    public static func customizationState(_ raw: String?, locale: AppLocale) -> String {
        switch raw {
        case "clean": return t("没有本地修改", "No Local Changes", locale: locale)
        case "modified": return t("有本地修改", "Locally Modified", locale: locale)
        default: return t("没有本地修改", "No Local Changes", locale: locale)
        }
    }

    public static func mcpHarnessLabel(_ id: String) -> String {
        switch id.lowercased() {
        case "codex": return "Codex"
        case "antigravity": return "Antigravity"
        case "claude", "claude_code": return "Claude"
        case "cursor": return "Cursor"
        case "opencode": return "OpenCode"
        case "gemini", "gemini_cli": return "Gemini"
        case "canonical": return "Canonical"
        default: return id
        }
    }

    public static func mcpManagementState(_ raw: String?, locale: AppLocale) -> String {
        switch raw {
        case "managed": return t("已纳管", "Managed", locale: locale)
        case "observed": return t("待采纳", "Observed", locale: locale)
        case "drifted": return t("存在漂移", "Drifted", locale: locale)
        case "disabled": return t("已停用", "Disabled", locale: locale)
        case "external_readonly": return t("外部只读", "External Readonly", locale: locale)
        default: return raw ?? t("待采纳", "Observed", locale: locale)
        }
    }

    public static func mcpOwnershipClass(_ raw: String?, locale: AppLocale) -> String {
        switch raw {
        case "portable": return t("独立可跨端", "Portable", locale: locale)
        case "plugin_component": return t("插件附带", "Plugin Component", locale: locale)
        case "builtin_runtime": return t("内置运行时", "Built-in Runtime", locale: locale)
        case "external_ephemeral": return t("外部动态宿主", "External Ephemeral", locale: locale)
        default: return raw ?? "-"
        }
    }

    public static func mcpBindingState(_ raw: String, locale: AppLocale) -> String {
        switch raw {
        case "synced": return t("已同步", "Synced", locale: locale)
        case "drifted": return t("已漂移", "Drifted", locale: locale)
        case "unmanaged": return t("宿主观察态", "Unmanaged", locale: locale)
        case "disabled": return t("未启用", "Disabled", locale: locale)
        case "broken_path": return t("路径失效", "Broken Path", locale: locale)
        case "readonly_external": return t("外部只读", "External Readonly", locale: locale)
        default: return raw
        }
    }

    public static func mcpPlanKind(_ raw: String, locale: AppLocale) -> String {
        switch raw {
        case "mcp_adopt": return t("采纳 MCP 到主库存", "Adopt MCP Server", locale: locale)
        case "mcp_upsert": return t("写入 MCP 配置", "Save MCP Server", locale: locale)
        case "mcp_bind": return t("启用 MCP 到客户端", "Enable MCP on Harness", locale: locale)
        case "mcp_unbind": return t("从客户端停用 MCP", "Disable MCP on Harness", locale: locale)
        case "mcp_sync": return t("同步跨端漂移", "Sync MCP Drift", locale: locale)
        case "mcp_fix": return t("修复 MCP 断链路径", "Fix Broken MCP Path", locale: locale)
        case "mcp_delete": return t("删除 MCP 服务器", "Delete MCP Server", locale: locale)
        default: return raw
        }
    }

    public static func mcpProbeStatus(_ raw: String, locale: AppLocale) -> String {
        switch raw {
        case "ok": return t("连通正常", "Reachable", locale: locale)
        case "timeout": return t("连接超时", "Timeout", locale: locale)
        case "auth_error": return t("认证失败", "Auth Error", locale: locale)
        case "spawn_error": return t("启动失败", "Spawn Error", locale: locale)
        case "protocol_error": return t("协议错误", "Protocol Error", locale: locale)
        case "config_error": return t("配置缺失", "Config Error", locale: locale)
        case "unsupported": return t("不支持探测", "Unsupported", locale: locale)
        default: return raw
        }
    }
}
