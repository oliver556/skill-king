import type { PluginAction, PluginComponentRecord, PluginDto, PluginRecord, PluginSnapshotDto, PluginSnapshotModel } from "./types";

function componentType(kind: string): PluginComponentRecord["type"] {
  if (kind === "mcp") return "mcp";
  if (kind === "app") return "app";
  return "skill";
}

function pluginActions(dto: PluginDto): PluginAction[] {
  const actions: PluginAction[] = ["view"];
  if (dto.installationState !== "installed") return actions;
  if (dto.capabilities.enableDisable) {
    if (dto.enabledState === "enabled") actions.push("disable");
    if (dto.enabledState === "disabled") actions.push("enable");
  }
  if (dto.updateState === "update_available" && dto.capabilities.updateMode === "reinstall" && dto.capabilities.remove) actions.push("update");
  if (dto.capabilities.remove) actions.push("uninstall");
  return actions;
}

export function mapPluginSummary(dto: PluginDto): PluginRecord {
  return {
    id: dto.id,
    selector: dto.selector,
    mark: dto.name.slice(0, 2).toUpperCase(),
    name: dto.name,
    description: dto.description,
    marketplaceName: dto.marketplaceName,
    sourceKind: dto.sourceKind,
    sourcePath: dto.sourcePath,
    runtimePath: dto.runtimePath,
    installedVersion: dto.installedVersion,
    availableVersion: dto.availableVersion,
    contentHash: dto.contentHash,
    installationState: dto.installationState,
    enabledState: dto.enabledState,
    updateState: dto.updateState,
    healthState: dto.healthState,
    components: dto.components.map((component) => ({ id: component.id, name: component.name, type: componentType(component.kind), detail: component.relativePath, relativePath: component.relativePath, contentHash: component.contentHash })),
    capabilities: { ...dto.capabilities },
    diagnostics: dto.diagnostics.map((diagnostic) => ({ ...diagnostic })),
    actions: pluginActions(dto),
  };
}

export function mapPluginSnapshot(dto: PluginSnapshotDto): PluginSnapshotModel {
  if (!Array.isArray(dto?.plugins) || !Array.isArray(dto.diagnostics)) throw new Error("Plugin API response is incompatible with this frontend.");
  return { plugins: dto.plugins.map(mapPluginSummary), summary: { ...dto.summary }, scannedAt: dto.scannedAt, diagnostics: dto.diagnostics.map((diagnostic) => ({ ...diagnostic })) };
}
