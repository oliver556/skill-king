import { fireEvent, screen } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { PluginPlanDto, PluginRecord } from "../../types";
import PluginOperationDialog from "../PluginOperationDialog.vue";

const plugin = { id: "codex:community:demo", selector: "demo@community", mark: "DE", name: "demo", description: "Demo", marketplaceName: "community", sourceKind: "marketplace", sourcePath: "/market/demo", installedVersion: "1.0.0", contentHash: "sha256:demo", installationState: "installed", enabledState: "disabled", updateState: "current", healthState: "healthy", components: [], capabilities: { discover: true, remove: true, updateMode: "reinstall", enableDisable: true, hotReload: false, scope: "user" }, diagnostics: [], actions: ["view", "enable", "uninstall"] } satisfies PluginRecord;
const plan = { id: "plan-1", skillId: "", pluginId: plugin.id, kind: "plugin_enable", status: "draft", snapshotId: "sha256:demo", planHash: "sha256:demo", sourcePath: "/market/demo", targetPath: "demo@community", expectedContentHash: "sha256:demo", risks: ["A new Codex session may be required"], conflicts: [], actions: [{ id: "enabled", order: 0, kind: "set_plugin_enabled", description: "Set Plugin enabled in Codex configuration", sourcePath: "", targetPath: "demo@community", expectedContentHash: "" }], canApply: true, createdAt: "2026-07-19T00:00:00Z", expiresAt: "2026-07-19T00:15:00Z" } satisfies PluginPlanDto;

describe("PluginOperationDialog", () => {
  afterEach(() => window.localStorage.removeItem(LOCALE_STORAGE_KEY));

  it("reviews and applies a host lifecycle Plan", async () => {
    const apply = vi.fn();
    render(PluginOperationDialog, { props: { open: true, mode: "enable", plugin, plan, onApply: apply } });
    expect(await screen.findByRole("dialog", { name: "Enable demo Plugin" })).toBeInTheDocument();
    expect(screen.getByText("Set Plugin enabled in Codex configuration")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Enable Plugin" }));
    expect(apply).toHaveBeenCalledWith("plan-1");
  });

  it("explains the restart requirement and blocks retry while Codex is running", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    render(PluginOperationDialog, {
      props: {
        open: true,
        mode: "enable",
        plugin,
        plan,
        hostRunning: true,
        error: "Codex Desktop 仍在运行。请完全退出后重试。",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(await screen.findByText("操作前必须退出 Codex")).toBeInTheDocument();
    expect(screen.getByText("请先完全退出 Codex Desktop，再执行此操作。完成后，重新启动 Codex。")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Codex Desktop 仍在运行。请完全退出后重试。");
    expect(screen.getByRole("button", { name: "Codex 运行中，无法启用" })).toBeDisabled();
    expect(screen.queryByText(/operationId/)).not.toBeInTheDocument();
  });
});
