import { describe, expect, it } from "vitest";

import { mapPluginSummary } from "../mappers";
import type { PluginDto } from "../types";

function pluginDto(overrides: Partial<PluginDto> = {}): PluginDto {
  return {
    id: "codex:community:demo",
    selector: "demo@community",
    name: "demo",
    description: "Demo plugin",
    marketplaceName: "community",
    sourceKind: "marketplace",
    sourcePath: "/tmp/community/demo",
    installedVersion: "1.0.0",
    availableVersion: "1.0.0",
    contentHash: "sha256:demo",
    installationState: "installed",
    enabledState: "enabled",
    updateState: "current",
    healthState: "healthy",
    components: [],
    capabilities: { discover: true, remove: true, updateMode: "reinstall", enableDisable: true, hotReload: false, scope: "user" },
    diagnostics: [],
    ...overrides,
  };
}

describe("mapPluginSummary", () => {
  it("offers disable and uninstall for an enabled Plugin", () => {
    const model = mapPluginSummary(pluginDto());
    expect(model.actions).toEqual(["view", "disable", "uninstall"]);
  });

  it("offers enable, update, and uninstall for a disabled outdated Plugin", () => {
    const model = mapPluginSummary(pluginDto({ enabledState: "disabled", updateState: "update_available", availableVersion: "1.1.0" }));
    expect(model.actions).toEqual(["view", "enable", "update", "uninstall"]);
  });

  it("does not invent manual update for an auto-managed Plugin", () => {
    const model = mapPluginSummary(pluginDto({ sourceKind: "bundled", updateState: "auto_managed" }));
    expect(model.actions).toEqual(["view", "disable", "uninstall"]);
  });
});
