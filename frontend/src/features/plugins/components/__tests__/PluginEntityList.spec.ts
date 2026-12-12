import { fireEvent, screen, waitFor } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { PluginRecord } from "../../types";
import PluginEntityList from "../PluginEntityList.vue";

function record(overrides: Partial<PluginRecord> = {}): PluginRecord {
  return {
    id: "codex:community:demo", selector: "demo@community", mark: "DE", name: "demo", description: "Demo plugin",
    marketplaceName: "community", sourceKind: "marketplace", sourcePath: "/tmp/demo", runtimePath: "/codex/cache/demo",
    installedVersion: "1.0.0", availableVersion: "1.0.0", contentHash: "sha256:demo",
    installationState: "installed", enabledState: "enabled", updateState: "current", healthState: "healthy",
    components: [], capabilities: { discover: true, remove: true, updateMode: "reinstall", enableDisable: true, hotReload: false, scope: "user" },
    diagnostics: [], actions: ["view", "disable", "uninstall"], ...overrides,
  };
}

function renderList(plugins: readonly PluginRecord[], onOperation = vi.fn()) {
  return render(PluginEntityList, { props: { plugins, loading: false, error: false, onOperation }, global: { stubs: { RouterLink: { props: ["to"], template: '<a :href="to"><slot /></a>' }, Select: { props: ["modelValue", "options"], emits: ["update:modelValue"], template: '<select :aria-label="$attrs[\'aria-label\']" :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option></select>' } } } });
}

describe("PluginEntityList", () => {
  it("shows lifecycle state and toggles an installed Plugin", async () => {
    const operation = vi.fn();
    const plugin = record();
    renderList([plugin], operation);
    expect(screen.getAllByText("Installed").length).toBeGreaterThan(0);
    expect(screen.getByText("Enabled")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Disable" }));
    expect(operation).toHaveBeenCalledWith("disable", plugin);
  });

  it("places not-enabled Plugins last and gives them a distinct warning surface", () => {
    renderList([
      record({ id: "disabled", name: "disabled-plugin", enabledState: "disabled", actions: ["view", "enable", "uninstall"] }),
      record({ id: "enabled", name: "enabled-plugin", enabledState: "enabled" }),
    ]);

    const rows = screen.getAllByRole("article");
    expect(rows.map((row) => row.textContent)).toEqual([
      expect.stringContaining("enabled-plugin"),
      expect.stringContaining("disabled-plugin"),
    ]);
    const disabledRow = screen.getByText("disabled-plugin").closest("article");
    expect(disabledRow).toHaveAttribute("data-enabled-state", "disabled");
    expect(disabledRow).toHaveClass("border-l-[var(--warning)]", "bg-[var(--warning-soft)]");
    expect(screen.getByText("Not enabled")).toBeInTheDocument();
  });

  it("uses the shared full-header disclosure component", () => {
    const { container } = renderList([record()]);
    const group = container.querySelector('[data-slot="collapsible-source-group"]');
    expect(group).toBeInTheDocument();
    const disclosure = screen.getByRole("button", { name: "Collapse community" });
    expect(disclosure).toHaveClass("absolute", "inset-0");
    expect(disclosure).not.toHaveTextContent("Collapse");
  });

  it("groups installed Plugins by Marketplace and supports search", async () => {
    renderList([
      record({ id: "codex:openai-bundled:browser", name: "browser", marketplaceName: "openai-bundled", sourceKind: "bundled" }),
      record({ id: "codex:community:demo", name: "demo" }),
    ]);
    expect(screen.getByRole("heading", { name: "openai-bundled" })).toBeInTheDocument();
    expect(screen.queryByRole("combobox", { name: "Installation state" })).not.toBeInTheDocument();
    await fireEvent.update(screen.getByRole("searchbox", { name: "Search Plugins" }), "community");
    expect(screen.getByRole("link", { name: "demo" })).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByRole("link", { name: "browser" })).not.toBeInTheDocument());
  });

  it("shows a discovery diagnostic before empty state", () => {
    render(PluginEntityList, { props: { plugins: [], diagnostic: "inventory unavailable", loading: false, error: false } });
    expect(screen.getByRole("alert")).toHaveTextContent("inventory unavailable");
  });
});
