import type { ToolRowView, ToolSnapshot } from "./types";

export const PRIMARY_TOOL_IDS = new Set([
  "codex",
  "claude_code",
  "cursor",
  "antigravity",
  "opencode",
  "openclaw",
]);

const TOOL_MARKS: Record<string, string> = {
  codex: "CX",
  claude_code: "CL",
  cursor: "CU",
  antigravity: "AG",
  opencode: "OC",
  openclaw: "OW",
  gemini_cli: "GM",
  qwen_code: "QW",
  windsurf: "WS",
  vscode: "VS",
  trae: "TR",
  kiro: "KR",
};

export function desktopDownloadUrl(id: string, fallbackDocs: string): string {
  switch (id) {
    case "cursor": return "https://cursor.com/downloads";
    case "antigravity": return "https://antigravity.google/download";
    case "windsurf": return "https://windsurf.com/download";
    case "vscode": return "https://code.visualstudio.com/download";
    case "trae": return "https://www.trae.ai/download";
    case "kiro": return "https://kiro.dev/downloads/";
    default: return fallbackDocs;
  }
}

export function isToolUnhealthy(tool: Pick<ToolSnapshot, "healthState">): boolean {
  return tool.healthState === "path_invalid"
    || tool.healthState === "version_unreadable"
    || tool.healthState === "detection_failed";
}

export function mapToolRow(tool: ToolSnapshot): ToolRowView {
  const id = tool.definition.id;
  let primaryAction: ToolRowView["primaryAction"] = "manage";
  if (tool.definition.managementMode === "full") {
    if (tool.installState === "not_installed") primaryAction = "install";
    else if (isToolUnhealthy(tool)) primaryAction = "repair";
    else if (tool.updateState === "available") primaryAction = "update";
  }
  const statusLabel = tool.activeOperation?.status
    ?? (tool.installState === "not_installed"
      ? "not_installed"
      : isToolUnhealthy(tool)
        ? tool.healthState
        : tool.updateState === "available"
          ? "available"
          : tool.healthState);
  const mark = TOOL_MARKS[id] ?? id.slice(0, 2).toUpperCase();
  return { ...tool, mark, primaryAction, statusLabel };
}
