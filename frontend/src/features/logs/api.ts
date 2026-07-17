import { fetchJson } from "@/api/client";

import type { ApplicationLogListResponse, ToolOperation, ToolOperationListResponse } from "./types";

export function listApplicationLogs(limit = 200): Promise<ApplicationLogListResponse> {
  return fetchJson(`/logs/application?limit=${limit}`);
}

export function listToolOperations(): Promise<ToolOperationListResponse> {
  return fetchJson("/tool-operations");
}

export function getToolOperation(id: string): Promise<ToolOperation> {
  return fetchJson(`/tool-operations/${encodeURIComponent(id)}`);
}
