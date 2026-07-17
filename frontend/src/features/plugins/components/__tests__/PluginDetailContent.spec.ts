import { fireEvent, screen, within } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin } from "@/i18n";

import { pluginCopy } from "../../i18n";
import { buildPluginMocks } from "../../pluginMocks";
import PluginDetailContent from "../PluginDetailContent.vue";

describe("PluginDetailContent", () => {
  it("renders six independent high-fidelity management views", async () => {
    const plugin = buildPluginMocks(pluginCopy.en).find((item) => item.id === "sites")!;

    render(PluginDetailContent, {
      props: { plugin },
      global: {
        plugins: [createLocalePlugin()],
        stubs: {
          RouterLink: { props: ["to"], template: '<a :href="to"><slot /></a>' },
        },
      },
    });

    expect(screen.getByRole("heading", { name: "Package information" })).toBeVisible();

    async function selectTab(name: string) {
      const tab = screen.getByRole("tab", { name });
      await fireEvent.mouseDown(tab, { button: 0, ctrlKey: false });
    }

    await selectTab("Components");
    expect(screen.getByRole("heading", { name: "Managed components" })).toBeVisible();
    expect(screen.getByText("Lifecycle owner: sites Plugin")).toBeVisible();
    const componentTable = screen.getByTestId("plugin-component-table");
    expect(componentTable.className).toContain("min-[680px]:grid-cols-2");
    expect(componentTable.className).toContain("min-[1180px]:grid-cols-[minmax(260px,1.35fr)_minmax(190px,.8fr)_minmax(190px,.8fr)_minmax(176px,auto)]");
    expect(within(componentTable).getByText("skills/sites-building")).toBeVisible();

    await selectTab("Target tools");
    expect(screen.getByRole("heading", { name: "Target tools and scope" })).toBeVisible();
    expect(screen.getByText("skp_sites_codex_user")).toBeVisible();

    await selectTab("Configuration and permissions");
    expect(screen.getByRole("heading", { name: "Installation configuration" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Declared permissions" })).toBeVisible();

    await selectTab("Versions");
    expect(screen.getByRole("heading", { name: "Version history" })).toBeVisible();
    expect(screen.getAllByText("0.1.31", { exact: true }).some((node) => node.offsetParent !== null || node.isConnected)).toBe(true);

    await selectTab("Operations");
    expect(screen.getByRole("heading", { name: "Operation history" })).toBeVisible();
    expect(screen.getAllByText("op_01J2SITES127").length).toBeGreaterThan(0);
  });
});
