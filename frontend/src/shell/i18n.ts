import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "@/i18n";

const englishShellCopy = {
  brandSubtitle: "Local capability control",
  drawerSummary: {
    ariaLabel: "Mobile navigation summary",
    title: "Today",
    active: "active",
    review: "review",
    targets: "targets",
  },
  routeTitles: {
    overview: "Overview",
    assets: "Assets",
    localSkills: "Local Skill",
    slashCommands: "Slash command",
    mcp: "MCP server",
    marketplace: "Marketplace",
    tools: "AI tools",
    logs: "Logs",
    plugins: "Plugins",
    settings: "Settings",
  },
  openNavigation: "Open navigation",
  closeNavigation: "Close navigation",
  commandMenu: "Open command menu",
} as const;

export type ShellCopy = CopyShape<typeof englishShellCopy>;

export const shellCopy = {
  en: englishShellCopy,
  "zh-CN": {
    brandSubtitle: "本地能力控制台",
    drawerSummary: {
      ariaLabel: "移动端导航摘要",
      title: "今日",
      active: "使用中",
      review: "待确认",
      targets: "目标",
    },
    routeTitles: {
      overview: "总览",
      assets: "资产",
      localSkills: "本地 Skill",
      slashCommands: "Slash command",
      mcp: "MCP 服务器",
      marketplace: "商城",
      tools: "AI 工具",
      logs: "日志",
      plugins: "Plugins",
      settings: "设置",
    },
    openNavigation: "打开导航",
    closeNavigation: "关闭导航",
    commandMenu: "打开命令菜单",
  },
} satisfies LocalizedCopy<ShellCopy>;

export function useShellCopy() {
  return useLocalizedCopy(shellCopy);
}
