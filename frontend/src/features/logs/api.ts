import { fetchJson } from "@/api/client";

import type {
  ApplicationLogListResponse,
  PluginOperationListResponse,
  SkillOperationListResponse,
  ToolOperation,
  ToolOperationListResponse,
} from "./types";

export function listApplicationLogs(limit = 200): Promise<ApplicationLogListResponse> {
  return fetchJson(`/logs/application?limit=${limit}`);
}

export function listToolOperations(): Promise<ToolOperationListResponse> {
  return fetchJson("/tool-operations");
}

export function listSkillOperations(limit = 50): Promise<SkillOperationListResponse> {
  return fetchJson(`/operations?limit=${limit}`);
}

export function listPluginOperations(): Promise<PluginOperationListResponse> {
  return fetchJson("/plugin-operations");
}

export function getToolOperation(id: string): Promise<ToolOperation> {
  return fetchJson(`/tool-operations/${encodeURIComponent(id)}`);
}
