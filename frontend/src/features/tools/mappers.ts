import type { ToolRowView, ToolSnapshot } from "./types";

export function mapToolRow(tool: ToolSnapshot): ToolRowView {
  const id = tool.definition.id;
  let primaryAction: ToolRowView["primaryAction"] = "manage";
  if (tool.definition.managementMode === "full") {
    if (tool.installState === "not_installed") primaryAction = "install";
    else if (tool.healthState === "path_invalid" || tool.healthState === "version_unreadable") primaryAction = "repair";
    else if (tool.updateState === "available") primaryAction = "update";
  }
  const statusLabel = tool.activeOperation?.status
    ?? (tool.installState === "not_installed" ? "not_installed" : tool.updateState === "available" ? "available" : tool.healthState);
  return { ...tool, mark: id === "codex" ? "CX" : id === "claude_code" ? "CL" : "CU", primaryAction, statusLabel };
}
