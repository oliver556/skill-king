import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "@/i18n";

const englishSettingsCopy = {
  eyebrow: "Settings",
  title: "Settings",
  description: "Paths, harness switches, version hints, and Doctor entry.",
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
    description: "路径、Harness 开关、版本提示、Doctor 入口。",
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
