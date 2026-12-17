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
}
