import { fetchJson } from "@/api/client";

import type {
  ToolAction,
  ToolActionAccepted,
  ToolId,
  ToolListResponse,
  ToolOperation,
  ToolSettingsResponse,
  ToolSettingsUpdateRequest,
  ToolSnapshot,
} from "./types";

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

export function getToolSettings(): Promise<ToolSettingsResponse> {
  return fetchJson("/tools/settings");
}

export function updateToolSettings(payload: ToolSettingsUpdateRequest): Promise<ToolSettingsResponse> {
  return fetchJson("/tools/settings", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
}

export function startToolAction(
  id: ToolId,
  action: ToolAction,
  idempotencyKey: string,
  version = "stable",
  channel = "auto",
  forceOfficialRegistry = false,
): Promise<ToolActionAccepted> {
  const payload = forceOfficialRegistry
    ? { version, channel, forceOfficialRegistry: true }
    : { version, channel };
  return fetchJson(`/tools/${encodeURIComponent(id)}/actions/${action}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": idempotencyKey },
    body: JSON.stringify(payload),
  });
}

export function getToolOperation(id: string): Promise<ToolOperation> {
  return fetchJson(`/tool-operations/${encodeURIComponent(id)}`);
}
