export type PluginStatus = "enabled" | "permission-review" | "update-available" | "component-conflict";
export type PluginView = "installed" | "review";
export type PluginOperation = "install" | "permissions" | "update" | "detach" | "repair";
export type PluginComponentType = "skill" | "mcp" | "app";
export type PluginPermissionKind = "read" | "write" | "interactive" | "network";

export interface PluginComponentRecord {
  id: string;
  name: string;
  type: PluginComponentType;
  detail: string;
  state: "enabled" | "connected" | "managed";
  relativePath?: string;
  contentHash?: string;
  effectiveSource?: string;
}

export interface PluginPermissionRecord {
  kind: PluginPermissionKind;
  title: string;
  description: string;
  isNew?: boolean;
}

export interface PluginTargetRecord {
  id: string;
  name: string;
  scope: string;
  detail: string;
  compatible: boolean;
  compatibility?: "installed" | "partial" | "incompatible";
}

export interface PluginInstallationRecord {
  id: string;
  harness: string;
  scope: string;
  enabled: boolean;
  targetPath: string;
  configProjection: string;
  ownershipManifest: string;
  lastSynced: string;
  health: "healthy" | "warning";
}

export interface PluginConfigRecord {
  id: string;
  label: string;
  description: string;
  value: string;
  action?: "change" | "check";
}

export interface PluginVersionRecord {
  version: string;
  releasedAt: string;
  status: "candidate" | "current" | "rollback";
  summary: string;
  checksum: string;
}

export interface PluginOperationEvent {
  title: string;
  detail: string;
}

export interface PluginOperationRecord {
  id: string;
  type: "update" | "scan" | "configure" | "enable" | "repair";
  title: string;
  source: "Web" | "CLI" | "Scheduled";
  time: string;
  duration: string;
  impact: string;
  status: "success" | "passed";
  rollback: boolean;
  events: readonly PluginOperationEvent[];
}

export interface PluginDetailRecord {
  installation: PluginInstallationRecord;
  configuration: readonly PluginConfigRecord[];
  versions: readonly PluginVersionRecord[];
  operations: readonly PluginOperationRecord[];
}

export interface PluginRecord {
  id: string;
  mark: string;
  name: string;
  description: string;
  source: string;
  sourceTier: "bundled" | "curated";
  version: string;
  nextVersion?: string;
  path: string;
  status: PluginStatus;
  installed: boolean;
  checksum: string;
  components: readonly PluginComponentRecord[];
  permissions: readonly PluginPermissionRecord[];
  targets: readonly PluginTargetRecord[];
  detailRecord?: PluginDetailRecord;
}
