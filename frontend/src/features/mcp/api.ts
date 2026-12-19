import { fetchJson } from "@/api/client";
import type { components } from "@/api/generated";

export const MCP_HARNESS_IDS = [
  "codex",
  "antigravity",
  "claude",
  "cursor",
  "opencode",
  "gemini",
] as const;

export type MCPHarnessKind = components["schemas"]["MCPHarnessKind"];
export type MCPManagementState = components["schemas"]["MCPManagementState"];
export type MCPOwnershipClass = components["schemas"]["MCPOwnershipClass"];
export type MCPHarnessBindingState = components["schemas"]["MCPHarnessBindingState"];
export type MCPTransport = components["schemas"]["MCPTransport"];
export type MCPHealthStatus = components["schemas"]["MCPHealthStatus"];
export type MCPIssue = components["schemas"]["MCPIssue"];
export type MCPRedactionSummary = components["schemas"]["MCPRedactionSummary"];
export type MCPVariantSnapshot = components["schemas"]["MCPVariantSnapshot"];
export type MCPServerItem = components["schemas"]["MCPServerItem"];
export type MCPSummary = components["schemas"]["MCPSummary"];
export type MCPListResponse = components["schemas"]["MCPListResponse"];
export type MCPFileDiff = components["schemas"]["MCPFileDiff"];
export type MCPPlanContext = components["schemas"]["MCPPlanContext"];
export type UpsertMCPServerRequest = components["schemas"]["UpsertMCPServerRequest"];
export type MCPAdoptPlanRequest = components["schemas"]["MCPAdoptPlanRequest"];
export type MCPBindPlanRequest = components["schemas"]["MCPBindPlanRequest"];
export type MCPUnbindPlanRequest = components["schemas"]["MCPUnbindPlanRequest"];
export type MCPSyncPlanRequest = components["schemas"]["MCPSyncPlanRequest"];
export type MCPDeletePlanRequest = components["schemas"]["MCPDeletePlanRequest"];
export type FixMCPServerRequest = components["schemas"]["FixMCPServerRequest"];
export type SkillPlan = components["schemas"]["SkillPlan"];
export type SkillPlanConflict = components["schemas"]["SkillPlanConflict"];
export type SkillPlanKind = components["schemas"]["SkillPlanKind"];
export type SkillPlanApplyResponse = components["schemas"]["SkillPlanApplyResponse"];

function postJson<TResponse, TBody = undefined>(path: string, body?: TBody): Promise<TResponse> {
  if (body === undefined) {
    return fetchJson<TResponse>(path, { method: "POST" });
  }
  return fetchJson<TResponse>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export function listMCPServers(): Promise<MCPListResponse> {
  return fetchJson<MCPListResponse>("/mcp/servers");
}

export function scanMCPServers(): Promise<MCPListResponse> {
  return postJson<MCPListResponse>("/mcp/servers/scan");
}

export function getMCPServer(id: string): Promise<MCPServerItem> {
  return fetchJson<MCPServerItem>(`/mcp/servers/${encodeURIComponent(id)}`);
}

export function createMCPUpsertPlan(payload: UpsertMCPServerRequest): Promise<SkillPlan> {
  return postJson<SkillPlan, UpsertMCPServerRequest>("/mcp/plans/upsert", payload);
}

export function createMCPAdoptPlan(
  id: string,
  payload: MCPAdoptPlanRequest = {},
): Promise<SkillPlan> {
  return postJson<SkillPlan, MCPAdoptPlanRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/adopt`,
    payload,
  );
}

export function createMCPBindPlan(
  id: string,
  payload: MCPBindPlanRequest,
): Promise<SkillPlan> {
  return postJson<SkillPlan, MCPBindPlanRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/bind`,
    payload,
  );
}

export function createMCPUnbindPlan(
  id: string,
  payload: MCPUnbindPlanRequest,
): Promise<SkillPlan> {
  return postJson<SkillPlan, MCPUnbindPlanRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/unbind`,
    payload,
  );
}

export function createMCPSyncPlan(
  id: string,
  payload: MCPSyncPlanRequest,
): Promise<SkillPlan> {
  return postJson<SkillPlan, MCPSyncPlanRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/sync`,
    payload,
  );
}

export function createMCPFixPlan(
  id: string,
  payload: FixMCPServerRequest = {},
): Promise<SkillPlan> {
  return postJson<SkillPlan, FixMCPServerRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/fix`,
    payload,
  );
}

export function createMCPDeletePlan(
  id: string,
  payload: MCPDeletePlanRequest = { scope: "all" },
): Promise<SkillPlan> {
  return postJson<SkillPlan, MCPDeletePlanRequest>(
    `/mcp/servers/${encodeURIComponent(id)}/plans/delete`,
    payload,
  );
}

export function applyMCPPlan(planId: string): Promise<SkillPlanApplyResponse> {
  return postJson<SkillPlanApplyResponse>(`/plans/${encodeURIComponent(planId)}/apply`);
}
