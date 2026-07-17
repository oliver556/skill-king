import type { components } from "@/api/generated";

export type ApplicationLogEntry = components["schemas"]["ApplicationLogEntry"];
export type ApplicationLogListResponse = components["schemas"]["ApplicationLogListResponse"];
export type ToolOperation = components["schemas"]["ToolOperation"];

export interface ToolOperationListResponse {
  operations: ToolOperation[];
}
