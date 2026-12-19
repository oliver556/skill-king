import type { components } from "@/api/generated";

export type ApplicationLogEntry = components["schemas"]["ApplicationLogEntry"];
export type ApplicationLogListResponse = components["schemas"]["ApplicationLogListResponse"];
export type ToolOperation = components["schemas"]["ToolOperation"];
export type SkillOperation = components["schemas"]["Operation"];
export type SkillOperationListResponse = components["schemas"]["OperationListResponse"];
export type OperationEvent = components["schemas"]["OperationEvent"];
export type SkillPlan = components["schemas"]["SkillPlan"];
export type SkillPlanApplyResponse = components["schemas"]["SkillPlanApplyResponse"];

export interface PluginOperationRecord {
  id: string;
  planId?: string;
  pluginId?: string;
  kind?: string;
  action?: string;
  status: string;
  rolledBack?: boolean;
  backupPath?: string;
  canRollback?: boolean;
  startedAt?: string;
  completedAt?: string;
  failure?: components["schemas"]["ErrorResponse"];
  events?: OperationEvent[];
}

export interface PluginOperationListResponse {
  operations: PluginOperationRecord[];
}

export interface ToolOperationListResponse {
  operations: ToolOperation[];
}

export interface OperationDetailEvent {
  id: string;
  kind: string;
  message: string;
  occurredAt: string;
  succeeded?: boolean;
  path?: string;
}

export interface OperationDetailModel {
  id: string;
  entityType: "skill" | "plugin" | "mcp" | "tool";
  targetName: string;
  actionLabel: string;
  status: string;
  planId?: string;
  startedAt?: string;
  completedAt?: string;
  rolledBack?: boolean;
  backupPath?: string;
  canRollback?: boolean;
  compensationAttempted?: boolean;
  compensationSucceeded?: boolean;
  failureMessage?: string;
  failureDetail?: string;
  events: OperationDetailEvent[];
}
