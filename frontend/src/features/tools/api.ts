import { fetchJson } from "@/api/client";

import type { ToolAction, ToolActionAccepted, ToolId, ToolListResponse, ToolOperation, ToolSnapshot } from "./types";

export function listTools(): Promise<ToolListResponse> {
  return fetchJson("/tools");
}

export function getTool(id: ToolId): Promise<ToolSnapshot> {
  return fetchJson(`/tools/${encodeURIComponent(id)}`);
}

export function scanTools(refreshVersions = true): Promise<ToolListResponse> {
  return fetchJson("/tools/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ refreshVersions }),
  });
}

export function startToolAction(id: ToolId, action: ToolAction, idempotencyKey: string, version = "stable", channel = "auto"): Promise<ToolActionAccepted> {
  return fetchJson(`/tools/${encodeURIComponent(id)}/actions/${action}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": idempotencyKey },
    body: JSON.stringify({ version, channel }),
  });
}

export function getToolOperation(id: string): Promise<ToolOperation> {
  return fetchJson(`/tool-operations/${encodeURIComponent(id)}`);
}
