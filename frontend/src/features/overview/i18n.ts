import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "@/i18n";

const englishOverviewCopy = {
  eyebrow: "Control plane",
  title: "Overview",
  description: "Local capability control plane — review, install, and sync Skills, Plugins, and local AI tools.",
  actions: {
    exploreMarketplace: "Explore Marketplace",
    reviewPending: (count: number) => `Review pending (${count})`,
    manageAll: "Manage all",
    viewAll: "View all",
    goHandle: "Review",
    viewUpdates: "View updates",
    checkUpdates: "Check updates",
  },
  stats: {
    summaryAria: "Catalog summary",
    skillsLabel: "Skills",
    skillsPending: (n: number) => `${n} pending`,
    skillsSynced: "Synced",
    skillsFoot: (total: number) => `In use · ${total} total`,
    pluginsLabel: "Plugin",
    pluginsUpdatable: (n: number) => `${n} updatable`,
    pluginsInstalled: "Installed",
    pluginsFoot: (updatable: number) => `Installed · ${updatable} updatable`,
    toolsLabel: "AI tools",
    toolsDetected: "Detected",
    toolsFoot: (total: number) => `Detected · ${total} total`,
    logsLabel: "Operation logs",
    logsBadge: "Audited",
    logsFoot: "Skill / Plugin / AI tools unified audit",
  },
  todo: {
    title: "Pending items",
    badgeCount: (n: number) => `${n} to review`,
    allClearBadge: "All clear",
    allClearText: "No pending local differences. All capabilities are in sync.",
    skillsTitle: "Pending Skills",
    skillsDesc: (n: number) => `${n} locally discovered Skills waiting to be adopted`,
    toolsTitle: "AI tools updatable",
    toolsDesc: (n: number) => `${n} local AI tools have newer versions available`,
    pluginsTitle: "Plugins updatable",
    pluginsDesc: (n: number) => `${n} installed Plugins have upstream updates available`,
  },
  recentLogs: {
    title: "Recent operations",
    empty: "No operation records yet",
  },
  localTools: {
    title: "Local AI tools",
    updatable: "Updatable",
    installed: "Installed",
    notInstalled: "Not installed",
    noVersion: "Version not detected",
  },
} as const;

export type OverviewCopy = CopyShape<typeof englishOverviewCopy>;

export const overviewCopy = {
  en: englishOverviewCopy,
  "zh-CN": {
    eyebrow: "控制台",
    title: "总览",
    description: "本地能力控制面 · 统一确认、安装与同步 Skill、Plugin 与本机 AI 工具",
    actions: {
      exploreMarketplace: "探索发现商城",
      reviewPending: (count: number) => `处理待确认 (${count})`,
      manageAll: "管理全部",
      viewAll: "查看全部",
      goHandle: "前往处理",
      viewUpdates: "查看更新",
      checkUpdates: "检查更新",
    },
    stats: {
      summaryAria: "目录汇总",
      skillsLabel: "Skills",
      skillsPending: (n: number) => `${n} 待确认`,
      skillsSynced: "已同步",
      skillsFoot: (total: number) => `使用中 · 共 ${total} 项`,
      pluginsLabel: "Plugin",
      pluginsUpdatable: (n: number) => `${n} 可更新`,
      pluginsInstalled: "已安装",
      pluginsFoot: (updatable: number) => `已安装 · ${updatable} 个可更新`,
      toolsLabel: "AI 工具",
      toolsDetected: "已检测",
      toolsFoot: (total: number) => `已检测 · 共 ${total} 个工具`,
      logsLabel: "操作日志",
      logsBadge: "可追踪",
      logsFoot: "Skill / Plugin / AI 工具统一审计",
    },
    todo: {
      title: "待处理事项",
      badgeCount: (n: number) => `${n} 类待办`,
      allClearBadge: "一切就绪",
      allClearText: "当前无待处理差异，所有本地能力均已同步。",
      skillsTitle: "待确认 Skill",
      skillsDesc: (n: number) => `${n} 个本地发现的 Skill 等待接管到共享库`,
      toolsTitle: "AI 工具可更新",
      toolsDesc: (n: number) => `${n} 个本机工具检测到新版本`,
      pluginsTitle: "Plugin 可更新",
      pluginsDesc: (n: number) => `${n} 个已安装 Plugin 有可用上游更新`,
    },
    recentLogs: {
      title: "最近操作日志",
      empty: "暂无操作记录",
    },
    localTools: {
      title: "本机 AI 工具",
      updatable: "可更新",
      installed: "已安装",
      notInstalled: "未安装",
      noVersion: "未检测到版本",
    },
  },
} satisfies LocalizedCopy<OverviewCopy>;

export function useOverviewCopy() {
  return useLocalizedCopy(overviewCopy);
}
