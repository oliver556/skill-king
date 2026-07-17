import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "@/i18n";

const englishOverviewCopy = {
  eyebrow: "Control plane",
  title: "One place to review, install, and sync local capabilities.",
  description: "A denser overview puts pending work, harness coverage, and marketplace routes in the first viewport.",
  stats: {
    summaryAria: "Catalog summary",
    skillNote: "Mock shell, scanner not connected",
    slashNote: "Prompt commands start after Skill",
    mcpNote: "Config work starts later",
    pluginNote: "3 packages, 2 need attention",
    toolLabel: "AI tools",
    toolNote: "3 detected, 2 available to install",
    harnessLabel: "Harness roots",
    harnessNote: "Codex, Claude, Cursor",
  },
  actionRoutes: {
    title: "Routes that need action",
    meta: "mock data",
    skillsTitle: "Skills need review",
    skillsCopy: "Skill scanner starts in step 5. This page is ready for the real API.",
    mcpTitle: "MCP servers need review",
    mcpCopy: "MCP is staged after Slash command.",
    slashTitle: "Slash command needs review",
    slashCopy: "Reusable prompt commands reuse the asset workflow.",
    pluginTitle: "Plugin permissions need review",
    pluginCopy: "browser requests new local interaction permissions.",
  },
  review: {
    skillsCopy: "Empty until scanner lands.",
    mcpCopy: "No config detected yet.",
    slashTitle: "Slash",
    slashCopy: "No commands imported yet.",
  },
} as const;

export type OverviewCopy = CopyShape<typeof englishOverviewCopy>;

export const overviewCopy = {
  en: englishOverviewCopy,
  "zh-CN": {
    eyebrow: "控制台",
    title: "一个地方完成本地能力的确认、安装和同步。",
    description: "总览首屏集中展示待处理事项、Harness 覆盖和商城入口。",
    stats: {
      summaryAria: "目录汇总",
      skillNote: "Mock 框架，扫描器未接入",
      slashNote: "Prompt 命令在 Skill 之后开始",
      mcpNote: "配置工作后续开始",
      pluginNote: "3 个 Package，2 个需要处理",
      toolLabel: "AI 工具",
      toolNote: "3 个已检测，2 个可安装",
      harnessLabel: "Harness 根目录",
      harnessNote: "Codex、Claude、Cursor",
    },
    actionRoutes: {
      title: "需要处理的入口",
      meta: "mock 数据",
      skillsTitle: "Skill 待确认",
      skillsCopy: "Skill 扫描器从第 5 步开始。页面已准备接真实 API。",
      mcpTitle: "MCP 服务器待确认",
      mcpCopy: "MCP 排在 Slash command 之后。",
      slashTitle: "Slash command 待确认",
      slashCopy: "可复用 Prompt 命令复用资产工作流。",
      pluginTitle: "Plugin 权限待确认",
      pluginCopy: "browser 请求新的本地交互权限。",
    },
    review: {
      skillsCopy: "扫描器落地前为空。",
      mcpCopy: "尚未检测到配置。",
      slashTitle: "Slash",
      slashCopy: "尚未导入命令。",
    },
  },
} satisfies LocalizedCopy<OverviewCopy>;

export function useOverviewCopy() {
  return useLocalizedCopy(overviewCopy);
}
