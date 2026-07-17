import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";

import { pluginCopy } from "../../i18n";
import { buildPluginMocks } from "../../pluginMocks";
import PluginOperationDialog from "../PluginOperationDialog.vue";

describe("PluginOperationDialog", () => {
  it("uses the shared dialog shell for package installation review", async () => {
    const confirm = vi.fn();
    const plugin = buildPluginMocks(pluginCopy.en).find((item) => item.id === "visualize")!;

    render(PluginOperationDialog, {
      props: { open: true, mode: "install", plugin, onConfirm: confirm },
    });

    const dialog = await screen.findByRole("dialog", { name: "Install visualize Plugin?" });
    expect(dialog.querySelector('[data-slot="app-dialog-header"]')).toBeInTheDocument();
    expect(dialog.querySelector('[data-slot="app-dialog-content"]')).toHaveAttribute("tabindex", "0");
    expect(dialog.querySelector('[data-slot="app-dialog-footer"]')).toBeInTheDocument();
    expect(screen.getByText("Managed component ownership", { exact: true })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Approve permissions and install" }));
    expect(confirm).toHaveBeenCalledWith("install", plugin);
  });
});
