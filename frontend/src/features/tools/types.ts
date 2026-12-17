import type { components } from "@/api/generated";

export type ToolSnapshot = components["schemas"]["ToolSnapshot"];
export type ToolListResponse = components["schemas"]["ToolListResponse"];
export type ToolAction = components["schemas"]["ToolAction"];
export type ToolId = components["schemas"]["ToolId"];
export type ToolOperation = components["schemas"]["ToolOperation"];
export type ToolActionAccepted = components["schemas"]["ToolActionAccepted"];
export type ToolOperationStatus = components["schemas"]["ToolOperationStatus"];
export type ToolOperationStreamEvent = components["schemas"]["ToolOperationStreamEvent"];
export type ToolRegistryMode = components["schemas"]["ToolRegistryMode"];
export type ToolSettingsResponse = components["schemas"]["ToolSettingsResponse"];
export type ToolSettingsUpdateRequest = components["schemas"]["ToolSettingsUpdateRequest"];

export interface ToolRowView extends ToolSnapshot {
  mark: string;
  primaryAction: ToolAction | "manage";
  statusLabel: string;
}
