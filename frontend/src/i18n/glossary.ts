import { useLocalizedCopy, type CopyShape, type LocalizedCopy } from "./locales";

const englishGlossary = {
  product: "skill-king",
  skill: "Skill",
  skills: "Skills",
  slashCommand: "Slash command",
  slashCommands: "Slash commands",
  mcp: "MCP",
  mcpServer: "MCP server",
  mcpServers: "MCP servers",
  rules: "Global rules",
  hooks: "Hooks",
  cli: "CLI",
  plugin: "Plugin",
  plugins: "Plugins",
  aiTools: "AI tools",
  harness: "Harness",
  prompt: "Prompt",
  openApi: "OpenAPI",
} as const;

export type GlossaryCopy = CopyShape<typeof englishGlossary>;

export const glossaryCopy = {
  en: englishGlossary,
  "zh-CN": {
    product: "skill-king",
    skill: "Skill",
    skills: "Skill",
    slashCommand: "Slash command",
    slashCommands: "Slash command",
    mcp: "MCP",
    mcpServer: "MCP 服务器",
    mcpServers: "MCP 服务器",
    rules: "全局规则",
    hooks: "Hooks",
    cli: "CLI",
    plugin: "Plugin",
    plugins: "Plugins",
    aiTools: "AI 工具",
    harness: "Harness",
    prompt: "Prompt",
    openApi: "OpenAPI",
  },
} satisfies LocalizedCopy<GlossaryCopy>;

export function useGlossary() {
  return useLocalizedCopy(glossaryCopy);
}
