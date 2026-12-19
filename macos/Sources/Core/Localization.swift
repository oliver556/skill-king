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

    public static func mcpAdoptGuidance(locale: AppLocale) -> String {
        t(
            "跨端同步前，请先选定主源并采纳到统一库存",
            "Choose a primary source and adopt into the canonical store before syncing across harnesses.",
            locale: locale
        )
    }

    public static func containsCJK(_ text: String) -> Bool {
        text.unicodeScalars.contains { scalar in
            (0x4E00...0x9FFF).contains(scalar.value)
                || (0x3400...0x4DBF).contains(scalar.value)
        }
    }

    public static func mcpErrorMessage(code: String?, detail: String? = nil, locale: AppLocale) -> String? {
        guard let code = code?.trimmingCharacters(in: .whitespacesAndNewlines), !code.isEmpty else {
            return nil
        }
        switch code {
        case "mcp_not_adopted", "mcp_not_managed":
            return t(
                "该 MCP 尚未采纳入统一主库存，跨端同步前请先选定主源并完成采纳。",
                "This MCP server must be adopted into the canonical store before syncing across harnesses.",
                locale: locale
            )
        case "mcp_external_readonly", "external_readonly":
            return t(
                "该 MCP 由外部宿主或插件只读托管，禁止修改、跨端同步或删除。",
                "This MCP server is managed by an external readonly host and cannot be modified, synced, or deleted.",
                locale: locale
            )
        case "mcp_adopt_conflict":
            return t(
                "该 MCP 在多个客户端存在不同定义，请先选定主源客户端后再采纳。",
                "This MCP server has conflicting definitions across harnesses. Select a primary source harness first.",
                locale: locale
            )
        case "backup_required":
            return t(
                "写入前必须自动备份受影响配置文件，禁止跳过备份。",
                "Automatic backup is mandatory before writing and cannot be skipped.",
                locale: locale
            )
        case "secret_in_use":
            if let detail = detail?.trimmingCharacters(in: .whitespacesAndNewlines), !detail.isEmpty {
                return t(
                    "该 Secret 仍被受管 MCP 引用（\(detail)），请先移除相关引用后再删除。",
                    "This secret is still referenced by managed MCP servers (\(detail)) and cannot be deleted.",
                    locale: locale
                )
            }
            return t(
                "该 Secret 仍被受管 MCP 引用，请先移除相关引用后再删除。",
                "This secret is still referenced by managed MCP servers and cannot be deleted.",
                locale: locale
            )
        case "secret_vault_insecure_permissions":
            return t(
                "本地 Secret 保险库文件权限不安全，请修复为 0600 后重试。",
                "Local Secret Vault file permissions are insecure. Fix permissions to 0600 and retry.",
                locale: locale
            )
        case "missing_secret", "missing_secret_ref":
            return t(
                "配置中引用的 Secret 尚未录入本地保险库，请先在 Secret 保险库中创建后再重试。",
                "One or more referenced secrets do not exist in the local Secret Vault. Add them first and retry.",
                locale: locale
            )
        case "opencode_jsonc_migration_required":
            return t(
                "检测到 OpenCode 使用带注释的 opencode.jsonc，请先迁移为标准 opencode.json 后再同步。",
                "OpenCode uses commented opencode.jsonc. Migrate it to standard opencode.json before syncing.",
                locale: locale
            )
        case "plan_expired":
            return t(
                "变更计划已超过 15 分钟有效期，请重新扫描并生成新计划。",
                "This change plan has expired (15-minute TTL). Rescan and generate a fresh plan.",
                locale: locale
            )
        case "plan_conflict":
            return t(
                "变更计划存在阻断冲突或已失效，请重新扫描后再试。",
                "This change plan has blocking conflicts or is no longer pending. Rescan and try again.",
                locale: locale
            )
        case "stale_content":
            return t(
                "目标配置文件在计划生成后已被外部修改，请重新扫描并生成新计划。",
                "Target configuration files changed externally since this plan was created. Rescan and regenerate the plan.",
                locale: locale
            )
        case "operation_locked":
            return t(
                "当前有其他变更任务正在执行，请稍后再试。",
                "Another operation is currently holding the apply lock. Please try again shortly.",
                locale: locale
            )
        case "not_found":
            return t(
                "未找到对应的 MCP 服务器或资源，请刷新列表后重试。",
                "The requested MCP server or resource was not found. Refresh the list and try again.",
                locale: locale
            )
        case "service_unavailable":
            return t(
                "本地 MCP 服务暂不可用，请检查核心引擎状态后重试。",
                "The local MCP service is currently unavailable. Check core engine status and try again.",
                locale: locale
            )
        case "invalid_request", "invalid_json":
            return t(
                "请求参数不合法，请检查表单内容后重试。",
                "The request is invalid. Please check your input and try again.",
                locale: locale
            )
        case "apply_failed", "mcp_apply_failed":
            return t(
                "执行 MCP 变更计划失败，请重试。",
                "Failed to apply the MCP change plan. Please try again.",
                locale: locale
            )
        case "mcp_probe_failed":
            return t(
                "MCP 协议探测失败，请检查服务配置后重试。",
                "MCP protocol probe failed. Check server configuration and retry.",
                locale: locale
            )
        case "mcp_list_failed":
            return t("加载 MCP 服务器列表失败。", "Failed to load MCP servers.", locale: locale)
        case "mcp_scan_failed":
            return t("扫描 MCP 配置失败。", "Failed to scan MCP configurations.", locale: locale)
        case "mcp_adopt_plan_failed":
            return t("生成 MCP 采纳计划失败。", "Failed to generate MCP adopt plan.", locale: locale)
        case "mcp_bind_plan_failed":
            return t("生成 MCP 绑定计划失败。", "Failed to generate MCP bind plan.", locale: locale)
        case "mcp_unbind_plan_failed":
            return t("生成 MCP 解绑计划失败。", "Failed to generate MCP unbind plan.", locale: locale)
        case "mcp_sync_plan_failed":
            return t("生成 MCP 漂移同步计划失败。", "Failed to generate MCP sync plan.", locale: locale)
        case "mcp_fix_plan_failed":
            return t("生成 MCP 路径修复计划失败。", "Failed to generate MCP fix plan.", locale: locale)
        case "mcp_delete_plan_failed":
            return t("生成 MCP 删除计划失败。", "Failed to generate MCP delete plan.", locale: locale)
        case "mcp_upsert_plan_failed":
            return t("生成 MCP 配置保存计划失败。", "Failed to generate MCP save plan.", locale: locale)
        default:
            return nil
        }
    }
}
