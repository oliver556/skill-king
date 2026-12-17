import type { components } from "@/api/generated";

export type ApplicationLogEntry = components["schemas"]["ApplicationLogEntry"];
export type ApplicationLogListResponse = components["schemas"]["ApplicationLogListResponse"];
export type ToolOperation = components["schemas"]["ToolOperation"];
export type SkillOperation = components["schemas"]["Operation"];
export type SkillOperationListResponse = components["schemas"]["OperationListResponse"];

export interface PluginOperationRecord {
  id: string;
  pluginId?: string;
  action?: string;
  status: string;
  startedAt?: string;
}

export interface PluginOperationListResponse {
  operations: PluginOperationRecord[];
}

export interface ToolOperationListResponse {
  operations: ToolOperation[];
}
