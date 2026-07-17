import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "./locales";

const englishCommonCopy = {
  actions: {
    open: "Open",
    refresh: "Refresh",
    importFolder: "Import folder",
    runDiscovery: "Run discovery",
    reviewItems: "Review items",
  },
  nav: {
    primary: "Primary navigation",
    overview: "Overview",
    assets: "Assets",
    marketplace: "Marketplace",
    settings: "Settings",
  },
  state: {
    inUse: "In use",
    needsReview: "Needs review",
  },
  theme: {
    light: "Light",
    dark: "Dark",
  },
  language: {
    label: "Language",
    selected: "Selected",
    ariaLabel: (current: string) => `Language: ${current}`,
  },
} as const;

export type CommonCopy = CopyShape<typeof englishCommonCopy>;

export const commonCopy = {
  en: englishCommonCopy,
  "zh-CN": {
    actions: {
      open: "打开",
      refresh: "刷新",
      importFolder: "导入文件夹",
      runDiscovery: "开始发现",
      reviewItems: "查看待确认",
    },
    nav: {
      primary: "主导航",
      overview: "总览",
      assets: "资产",
      marketplace: "商城",
      settings: "设置",
    },
    state: {
      inUse: "使用中",
      needsReview: "待确认",
    },
    theme: {
      light: "明亮",
      dark: "暗黑",
    },
    language: {
      label: "语言",
      selected: "当前语言",
      ariaLabel: (current: string) => `语言：${current}`,
    },
  },
} satisfies LocalizedCopy<CommonCopy>;

export function useCommonCopy() {
  return useLocalizedCopy(commonCopy);
}
