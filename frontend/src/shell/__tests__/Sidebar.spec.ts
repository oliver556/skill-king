import { fireEvent, screen, within } from "@testing-library/vue";
import { defineComponent, shallowRef } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";
import Sidebar from "../Sidebar.vue";

const mocks = vi.hoisted(() => ({
  scanPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  scanMutateAsync: vi.fn(),
  skillData: undefined as ReturnType<typeof shallowRef> | undefined,
}));

vi.mock("@/features/assets/skills/queries", () => ({
  useSkillsQuery: () => ({ data: mocks.skillData! }),
  useScanSkillsMutation: () => ({
    isPending: mocks.scanPending!,
    mutateAsync: mocks.scanMutateAsync,
  }),
}));

async function renderSidebar() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: "/:pathMatch(.*)*", component: defineComponent({ template: "<div />" }) }],
  });
  await router.push("/assets?kind=skills&state=review");
  await router.isReady();
  return render(Sidebar, {
    global: { plugins: [createLocalePlugin(), router] },
  });
}

describe("Sidebar", () => {
  beforeEach(() => {
    mocks.scanPending = shallowRef(false);
    mocks.scanMutateAsync.mockReset();
    mocks.scanMutateAsync.mockResolvedValue(undefined);
    mocks.skillData = shallowRef({ sourceGroups: [] });
  });

  it("runs a real Skill filesystem scan", async () => {
    await renderSidebar();

    await fireEvent.click(screen.getByRole("button", { name: "Refresh" }));

    expect(mocks.scanMutateAsync).toHaveBeenCalledOnce();
    expect(mocks.scanMutateAsync).toHaveBeenCalledWith(undefined);
  });

  it("disables Refresh while a scan is running", async () => {
    mocks.scanPending!.value = true;
    await renderSidebar();

    expect(screen.getByRole("button", { name: "Refresh" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Refresh" })).toHaveAttribute("aria-busy", "true");
  });

  it("groups local assets and marketplace sources in the agreed order", async () => {
    await renderSidebar();

    const navigation = screen.getByRole("navigation", { name: "Primary navigation" });
    const assetGroup = screen.getByRole("button", { name: "Assets" }).parentElement!;
    const marketplaceGroup = screen.getByRole("button", { name: "Marketplace" }).parentElement!;

    expect(within(assetGroup).getAllByRole("link").map((link) => link.textContent?.trim())).toEqual([
      "Skill0",
      "Plugin",
      "Global rules",
      "MCP server",
      "Slash command",
      "Hooks",
      "AI tools",
    ]);
    expect(within(marketplaceGroup).getAllByRole("link").map((link) => link.textContent?.trim())).toEqual([
      "Skill",
      "MCP",
      "CLI",
    ]);
    expect(Array.from(navigation.children).map((item) => item.textContent?.replace(/\s+/g, "").trim())).toEqual([
      "Overview",
      "AssetsSkill0PluginGlobalrulesMCPserverSlashcommandHooksAItools",
      "MarketplaceSkillMCPCLI",
      "Logs",
    ]);
  });
});
