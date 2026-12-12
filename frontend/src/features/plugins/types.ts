import type { components, paths } from "@/api/generated";

type PluginListOperation = NonNullable<paths["/plugins"]["get"]>;
type PluginDetailOperation = NonNullable<paths["/plugins/{pluginId}"]["get"]>;
type PluginPlanOperation = NonNullable<paths["/plugins/{pluginId}/plans/{pluginAction}"]["post"]>;
type ApplyPlanOperation = NonNullable<paths["/plans/{planId}/apply"]["post"]>;
type PluginOperationsOperation = NonNullable<paths["/plugin-operations"]["get"]>;

export type PluginDto = components["schemas"]["Plugin"];
export type PluginSnapshotDto = PluginListOperation["responses"][200]["content"]["application/json"];
export type PluginDetailDto = PluginDetailOperation["responses"][200]["content"]["application/json"];
export type PluginPlanDto = PluginPlanOperation["responses"][201]["content"]["application/json"];
export type PluginPlanApplyDto = ApplyPlanOperation["responses"][200]["content"]["application/json"];
export type PluginOperationListDto = PluginOperationsOperation["responses"][200]["content"]["application/json"];
export type PluginCapabilities = components["schemas"]["PluginCapabilities"];
export type PluginDiagnostic = components["schemas"]["PluginDiagnostic"];
export type PluginInstallationState = components["schemas"]["PluginInstallationState"];
export type PluginEnabledState = components["schemas"]["PluginEnabledState"];
export type PluginUpdateState = components["schemas"]["PluginUpdateState"];
export type PluginHealthState = components["schemas"]["PluginHealthState"];
export type PluginSourceKind = components["schemas"]["PluginSourceKind"];
export type PluginPlanAction = components["schemas"]["SkillPlanAction"];
export type PluginOperationRecord = components["schemas"]["Operation"];

export type PluginAction = "view" | "enable" | "disable" | "update" | "uninstall";
export type PluginOperation = Exclude<PluginAction, "view">;
export type PluginComponentType = "skill" | "mcp" | "app";

export interface PluginComponentRecord {
  id: string;
  name: string;
  type: PluginComponentType;
  detail: string;
  relativePath: string;
  contentHash: string;
}

export interface PluginRecord {
  id: string;
  selector: string;
  mark: string;
  name: string;
  description: string;
  marketplaceName: string;
  sourceKind: PluginSourceKind;
  sourcePath: string;
  runtimePath?: string;
  installedVersion?: string;
  availableVersion?: string;
  contentHash?: string;
  installationState: PluginInstallationState;
  enabledState: PluginEnabledState;
  updateState: PluginUpdateState;
  healthState: PluginHealthState;
  components: readonly PluginComponentRecord[];
  capabilities: PluginCapabilities;
  diagnostics: readonly PluginDiagnostic[];
  actions: readonly PluginAction[];
}

export interface PluginSnapshotModel {
  plugins: readonly PluginRecord[];
  summary: PluginSnapshotDto["summary"];
  scannedAt: string;
  diagnostics: readonly PluginDiagnostic[];
}
