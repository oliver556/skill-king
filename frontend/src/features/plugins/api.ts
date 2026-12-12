import { fetchJson } from "@/api/client";

import type {
  PluginDetailDto,
  PluginOperationListDto,
  PluginOperation,
  PluginPlanApplyDto,
  PluginPlanDto,
  PluginSnapshotDto,
} from "./types";

export function listPlugins(): Promise<PluginSnapshotDto> {
  return fetchJson("/plugins");
}

export function scanPlugins(): Promise<PluginSnapshotDto> {
  return fetchJson("/plugins/scan", { method: "POST" });
}

export function getPlugin(id: string): Promise<PluginDetailDto> {
  return fetchJson(`/plugins/${encodeURIComponent(id)}`);
}

export function createPluginPlan(
  id: string,
  action: PluginOperation,
  expectedContentHash: string,
): Promise<PluginPlanDto> {
  return fetchJson(`/plugins/${encodeURIComponent(id)}/plans/${action}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ expectedContentHash }),
  });
}

export function applyPluginPlan(planId: string): Promise<PluginPlanApplyDto> {
  return fetchJson(`/plans/${encodeURIComponent(planId)}/apply`, { method: "POST" });
}

export function listPluginOperations(): Promise<PluginOperationListDto> {
  return fetchJson("/plugin-operations");
}
