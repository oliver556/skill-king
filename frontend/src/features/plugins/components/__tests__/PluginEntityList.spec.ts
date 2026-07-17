import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";

import { pluginCopy } from "../../i18n";
import { buildPluginMocks } from "../../pluginMocks";
import PluginEntityList from "../PluginEntityList.vue";

describe("PluginEntityList", () => {
  it("renders installed package ownership and emits the requested operation", async () => {
    const operation = vi.fn();
    const site = buildPluginMocks(pluginCopy.en).find((plugin) => plugin.id === "sites")!;

    render(PluginEntityList, {
      props: { plugins: [site], context: "installed", onOperation: operation },
      global: {
        stubs: {
          RouterLink: { props: ["to"], template: '<a :href="to"><slot /></a>' },
        },
      },
    });

    expect(screen.getByRole("link", { name: "sites" })).toHaveAttribute("href", "/plugins/sites");
    expect(screen.getByText("SKILL 2")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Check for updates" }));
    expect(operation).toHaveBeenCalledWith("update", site);
  });
});
