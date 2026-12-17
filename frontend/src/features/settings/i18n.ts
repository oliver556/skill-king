import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "@/i18n";

const englishSettingsCopy = {
  eyebrow: "Settings",
  title: "Settings",
  description: "Paths, CLI update sources, storage, and safety policies.",
  backToApp: "Back to app",
  searchPlaceholder: "Search settings",
  refresh: "Refresh",
  saved: "Settings saved",
  diagnosticsGroup: "Environment & active source",
  safetyGroup: "Safety & updates",
  groups: {
    preferences: "Preferences",
    toolsAndAssets: "AI Tools & Assets",
    system: "System",
  },
  sections: {
    general: "General",
    toolSources: "Tool update sources",
    storage: "Storage & backups",
    about: "About",
  },
  localStorage: "Local storage",
  sharedStoreTitle: "skill-king shared store",
  sharedStoreCopy: "Canonical assets will live here.",
  pluginPackagesTitle: "Plugin packages",
  pluginPackagesCopy: "Versioned Plugin Packages are stored separately from independent assets.",
  pluginOwnershipTitle: "Plugin installations and ownership",
  pluginOwnershipCopy: "Installation manifests, component ownership, and target projections.",
  updatesTitle: "Updates",
  updatesCopy: "Only show version hints. Updates still go through GitHub Release, npm wrapper, or Homebrew tap.",
  manual: "Manual",
} as const;

export type SettingsCopy = CopyShape<typeof englishSettingsCopy>;

export const settingsCopy = {
  en: englishSettingsCopy,
  "zh-CN": {
    eyebrow: "设置",
    title: "设置",
    description: "管理本机路径、CLI 更新源、存储备份与安全策略。",
    backToApp: "返回应用",
    searchPlaceholder: "搜索设置",
    refresh: "刷新",
    saved: "设置已保存",
    diagnosticsGroup: "环境诊断与生效预览",
    safetyGroup: "安全与更新策略",
    groups: {
      preferences: "偏好设置",
      toolsAndAssets: "AI 工具与资产",
      system: "系统",
    },
    sections: {
      general: "通用",
      toolSources: "工具更新源",
      storage: "存储与备份",
      about: "关于",
    },
    localStorage: "本地存储",
    sharedStoreTitle: "skill-king 共享库存",
    sharedStoreCopy: "标准资产后续存放在这里。",
    pluginPackagesTitle: "Plugin packages",
    pluginPackagesCopy: "版本化 Plugin Package 与独立资产分开存储。",
    pluginOwnershipTitle: "Plugin 安装与所有权",
    pluginOwnershipCopy: "安装 manifest、组件所有权与目标投影记录。",
    updatesTitle: "更新",
    updatesCopy: "只显示版本提示。更新仍走 GitHub Release、npm wrapper 或 Homebrew tap。",
    manual: "手动",
  },
} satisfies LocalizedCopy<SettingsCopy>;

export function useSettingsCopy() {
  return useLocalizedCopy(settingsCopy);
}
