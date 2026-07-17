export const toolDetectedAt = "2026-07-17T00:00:00Z";

function tool(overrides: Record<string, unknown>) {
  return {
    definition: {
      id: "codex",
      name: "Codex CLI",
      kind: "cli",
      managementMode: "full",
      description: "OpenAI local coding agent.",
      officialDocs: "https://github.com/openai/codex",
    },
    detectedAt: toolDetectedAt,
    installState: "installed",
    healthState: "healthy",
    updateState: "up_to_date",
    currentVersion: "0.144.5",
    latestVersion: "0.144.5",
    executablePath: "/usr/local/bin/codex",
    resolvedExecutablePath: "/usr/local/lib/codex.js",
    installChannel: "npm",
    installScope: "user",
    assetCounts: { skills: 1, mcpServers: 0, slashCommands: 0, plugins: 0 },
    diagnostics: [],
    ...overrides,
  };
}

export const toolsFixture = {
  tools: [
    tool({}),
    tool({
      definition: {
        id: "claude_code",
        name: "Claude Code CLI",
        kind: "cli",
        managementMode: "full",
        description: "Anthropic local coding agent.",
        officialDocs: "https://code.claude.com/docs/en/setup",
      },
      updateState: "available",
      currentVersion: "2.1.153",
      latestVersion: "2.1.204",
      executablePath: "/opt/homebrew/bin/claude",
      resolvedExecutablePath: "/opt/homebrew/Caskroom/claude-code/2.1.153/claude",
      installChannel: "homebrew",
      assetCounts: { skills: 0, mcpServers: 0, slashCommands: 0, plugins: 0 },
    }),
    tool({
      definition: {
        id: "cursor",
        name: "Cursor",
        kind: "desktop_app",
        managementMode: "detect_only",
        description: "Cursor desktop application.",
        officialDocs: "https://cursor.com",
      },
      updateState: "unknown",
      currentVersion: "3.11.19",
      latestVersion: undefined,
      executablePath: "/usr/local/bin/cursor",
      resolvedExecutablePath: "/Applications/Cursor.app/Contents/Resources/app/bin/code",
      installChannel: "unknown",
    }),
  ],
  summary: { detected: 3, updatesAvailable: 1, notInstalled: 0 },
};
