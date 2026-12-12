import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { PluginRecord } from "../../types";
import PluginDetailContent from "../PluginDetailContent.vue";

const plugin = {
  id: "codex:community:demo", selector: "demo@community", mark: "DE", name: "demo", description: "Demo plugin",
  marketplaceName: "community", sourceKind: "marketplace", sourcePath: "/market/demo", runtimePath: "/codex/cache/demo/1.0.0",
  installedVersion: "1.0.0", availableVersion: "1.1.0", contentHash: "sha256:demo",
  installationState: "installed", enabledState: "disabled", updateState: "update_available", healthState: "healthy",
  components: [], capabilities: { discover: true, remove: true, updateMode: "reinstall", enableDisable: true, hotReload: false, scope: "user" },
  diagnostics: [], actions: ["view", "enable", "update", "uninstall"],
} satisfies PluginRecord;

describe("PluginDetailContent", () => {
  it("uses a compact full-width detail header", () => {
    const { container } = render(PluginDetailContent, { props: { plugin, operations: [] } });
    const header = container.querySelector('[data-slot="plugin-detail-header"]');
    const description = container.querySelector('[data-slot="plugin-detail-description"]');

    expect(header).toHaveClass("grid", "grid-cols-[minmax(0,1fr)_auto]");
    expect(description).toHaveClass("col-span-full", "line-clamp-2");
  });

  it("removes list indentation and keeps registration step content compact", () => {
    const { container } = render(PluginDetailContent, { props: { plugin, operations: [] } });
    const list = container.querySelector('[data-slot="plugin-registration-steps"]');
    const step = container.querySelector('[data-slot="plugin-registration-step"]');

    expect(list).toHaveClass("list-none", "p-0");
    expect(step).toHaveClass("grid-cols-[minmax(250px,320px)_minmax(0,1fr)]", "items-center");
  });

  it("shows Codex-owned registration chain without Skill King package ownership", async () => {
    const operation = vi.fn();
    render(PluginDetailContent, { props: { plugin, operations: [], onOperation: operation } });
    expect(await screen.findByText("Marketplace package")).toBeInTheDocument();
    expect(screen.getByText("Codex installed copy")).toBeInTheDocument();
    expect(screen.getByText("Codex configuration")).toBeInTheDocument();
    expect(screen.queryByText(/Skill King managed package/i)).not.toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Enable" }));
    expect(operation).toHaveBeenCalledWith("enable", plugin);
  });

  it("shows operation failure detail and action events", async () => {
    render(PluginDetailContent, {
      props: {
        plugin,
        operations: [{
          id: "operation-1",
          planId: "plan-1",
          skillId: "",
          pluginId: plugin.id,
          kind: "plugin_update",
          status: "failed",
          rolledBack: false,
          startedAt: "2026-07-21T00:00:00Z",
          completedAt: "2026-07-21T00:00:01Z",
          failure: { error: { code: "plugin_apply_failed", message: "Plugin operation failed", detail: "config.toml is read-only" } },
          events: [{ id: "event-1", operationId: "operation-1", kind: "action_failed", message: "Restore current enabled state: config.toml is read-only", succeeded: false, occurredAt: "2026-07-21T00:00:01Z", path: "demo@community" }],
        }],
      },
      global: {
        stubs: {
          Tabs: { template: "<div><slot /></div>" },
          TabsList: { template: "<div><slot /></div>" },
          TabsTrigger: { template: "<button><slot /></button>" },
          TabsContent: { template: "<div><slot /></div>" },
        },
      },
    });

    expect(screen.getByText("config.toml is read-only")).toBeInTheDocument();
    expect(screen.getByText("Restore current enabled state: config.toml is read-only")).toBeInTheDocument();
  });
});
