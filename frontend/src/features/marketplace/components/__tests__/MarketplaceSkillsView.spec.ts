import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { createMarketplaceInstallIntent, createMarketplaceInstallPlan, listMarketplaceSkills } from "../../api";
import type { MarketplaceSkillPageDto } from "../../types";
import MarketplaceSkillsView from "../MarketplaceSkillsView.vue";

vi.mock("../../api", () => ({
  createMarketplaceInstallIntent: vi.fn(),
  createMarketplaceInstallPlan: vi.fn(),
  getMarketplaceSkill: vi.fn(),
  listMarketplaceSkills: vi.fn(),
}));

const mutationMocks = vi.hoisted(() => ({ applyPlan: vi.fn() }));
const routerMocks = vi.hoisted(() => ({ push: vi.fn() }));
const intersectionMocks = vi.hoisted(() => ({
  callback: undefined as ((entries: Array<{ isIntersecting: boolean }>) => void) | undefined,
}));
vi.mock("@/features/assets/skills/mutations", () => ({
  useApplyPlanMutation: () => ({ isPending: { value: false }, mutateAsync: mutationMocks.applyPlan }),
}));
vi.mock("vue-router", () => ({ useRouter: () => routerMocks }));

const popularPage: MarketplaceSkillPageDto = {
  items: [{
    id: "skillssh:vuejs-ai/skills:vue-best-practices",
    name: "vue-best-practices",
    description: "Vue 3 project practices.",
    repository: "vuejs-ai/skills",
    repositoryUrl: "https://github.com/vuejs-ai/skills",
    skillId: "vue-best-practices",
    catalogUrl: "https://skills.sh/vuejs-ai/skills/vue-best-practices",
    catalogSource: "skills.sh",
    installs: 9800,
    trustLevel: "indexed",
    resolutionStatus: "unresolved",
    scanStatus: "not_scanned",
    installationStatus: "installable",
  }],
  hasMore: false,
  fetchedAt: "2026-07-17T08:00:00Z",
  cacheStatus: "fresh",
};

const nextSkill = {
  ...popularPage.items[0]!,
  id: "skillssh:mode-io/skills:mode-switch",
  name: "mode-switch",
  description: "Switch modes without losing task context.",
  repository: "mode-io/skills",
  repositoryUrl: "https://github.com/mode-io/skills",
  skillId: "mode-switch",
  catalogUrl: "https://skills.sh/mode-io/skills/mode-switch",
  installs: 8700,
};

function renderView() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  });
  return render(MarketplaceSkillsView, {
    global: { plugins: [createLocalePlugin(), [VueQueryPlugin, { queryClient }]] },
  });
}

function installIntersectionObserverMock() {
  class MockIntersectionObserver {
    constructor(callback: IntersectionObserverCallback) {
      intersectionMocks.callback = (entries) => callback(entries as IntersectionObserverEntry[], this as unknown as IntersectionObserver);
    }
    observe() {}
    unobserve() {}
    disconnect() {}
    takeRecords() { return []; }
    readonly root = null;
    readonly rootMargin = "240px";
    readonly thresholds = [0];
  }
  vi.stubGlobal("IntersectionObserver", MockIntersectionObserver);
}

afterEach(() => {
  vi.useRealTimers();
  vi.clearAllMocks();
  window.localStorage.clear();
  vi.unstubAllGlobals();
  intersectionMocks.callback = undefined;
});

describe("MarketplaceSkillsView", () => {
  it("shows loading, then popular skills from skills.sh", async () => {
    let resolvePage!: (page: MarketplaceSkillPageDto) => void;
    vi.mocked(listMarketplaceSkills).mockReturnValue(new Promise((resolve) => { resolvePage = resolve; }));

    renderView();
    expect(screen.getByRole("status", { name: "Loading Marketplace Skills" })).toBeInTheDocument();

    resolvePage(popularPage);
    expect(await screen.findByText("vue-best-practices")).toBeInTheDocument();
    expect(screen.getByText("Vue 3 project practices.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Install vue-best-practices" })).toBeInTheDocument();
    expect(screen.getByRole("combobox", { name: "Sort" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "List" })).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByRole("button", { name: "Cards" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.queryByText("Sort")).not.toBeInTheDocument();
    expect(screen.queryByText("List")).not.toBeInTheDocument();
    expect(screen.queryByText("Cards")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Load more Skills" })).not.toBeInTheDocument();
  });

  it("automatically appends and deduplicates the next page", async () => {
    installIntersectionObserverMock();
    vi.mocked(listMarketplaceSkills)
      .mockResolvedValueOnce({ ...popularPage, hasMore: true, nextOffset: 20 })
      .mockResolvedValueOnce({ ...popularPage, items: [popularPage.items[0]!, nextSkill] });

    renderView();
    expect(await screen.findByText("vue-best-practices")).toBeInTheDocument();
    await waitFor(() => expect(intersectionMocks.callback).toBeTypeOf("function"));
    intersectionMocks.callback?.([{ isIntersecting: true }]);

    expect(await screen.findByText("mode-switch")).toBeInTheDocument();
    expect(screen.getAllByText("vue-best-practices")).toHaveLength(1);
    expect(listMarketplaceSkills).toHaveBeenNthCalledWith(1, "", 0);
    expect(listMarketplaceSkills).toHaveBeenNthCalledWith(2, "", 20);
  });

  it("keeps loaded Skills when loading more fails and retries manually", async () => {
    vi.mocked(listMarketplaceSkills)
      .mockResolvedValueOnce({ ...popularPage, hasMore: true, nextOffset: 20 })
      .mockRejectedValueOnce(new Error("next page unavailable"))
      .mockResolvedValueOnce({ ...popularPage, items: [nextSkill] });

    renderView();
    expect(await screen.findByText("vue-best-practices")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Load more Skills" }));

    expect(await screen.findByText("Could not load more Skills.")).toBeInTheDocument();
    expect(screen.getByText("vue-best-practices")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Retry loading more" }));

    expect(await screen.findByText("mode-switch")).toBeInTheDocument();
    expect(listMarketplaceSkills).toHaveBeenLastCalledWith("", 20);
  });

  it("debounces remote search and renders an empty result", async () => {
    vi.useFakeTimers();
    vi.mocked(listMarketplaceSkills)
      .mockResolvedValueOnce(popularPage)
      .mockResolvedValueOnce({ ...popularPage, items: [], fetchedAt: "2026-07-17T08:01:00Z" });

    renderView();
    await vi.waitFor(() => expect(screen.getByText("vue-best-practices")).toBeInTheDocument());

    await fireEvent.update(screen.getByRole("textbox", { name: "Search Marketplace Skills" }), "router");
    expect(listMarketplaceSkills).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(299);
    expect(listMarketplaceSkills).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1);

    await vi.waitFor(() => expect(listMarketplaceSkills).toHaveBeenLastCalledWith("router", 0));
    await vi.waitFor(() => expect(screen.getByText("No Marketplace Skills found.")).toBeInTheDocument());
  });

  it("shows upstream failure and retries", async () => {
    vi.mocked(listMarketplaceSkills)
      .mockRejectedValueOnce(new Error("upstream unavailable"))
      .mockResolvedValueOnce(popularPage);

    renderView();
    expect(await screen.findByText("Marketplace Skills are unavailable.")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByText("vue-best-practices")).toBeInTheDocument();
    expect(listMarketplaceSkills).toHaveBeenCalledTimes(2);
  });

  it("identifies stale cached results and their fetch time", async () => {
    vi.mocked(listMarketplaceSkills).mockResolvedValue({ ...popularPage, cacheStatus: "stale" });

    renderView();
    expect(await screen.findByText(/Cached results from/)).toHaveTextContent("2026");
  });

  it("formats install counts with stable K/M units in every application locale", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    vi.mocked(listMarketplaceSkills).mockResolvedValue({
      ...popularPage,
      items: [{ ...popularPage.items[0]!, installs: 2_539_141 }],
    });

    renderView();

    expect(await screen.findByText("2.5M 次安装")).toBeInTheDocument();
  });

  it("installs directly into managed Skills without showing Harness or Plan UI", async () => {
    vi.mocked(listMarketplaceSkills).mockResolvedValue(popularPage);
    vi.mocked(createMarketplaceInstallIntent).mockResolvedValue({
      intent: {
        id: "intent-1",
        catalogSource: "skills.sh",
        catalogItemId: popularPage.items[0]!.id,
        repository: "vuejs-ai/skills",
        revision: "0123456789abcdef0123456789abcdef01234567",
        sourcePath: "skills/vue-best-practices",
        contentHash: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
        expiresAt: "2026-07-17T10:15:00Z",
      },
    });
    vi.mocked(createMarketplaceInstallPlan).mockResolvedValue({
      id: "plan-1", skillId: "local-vue", kind: "marketplace_install", status: "draft", snapshotId: "snapshot-1",
      planHash: "sha256:plan", sourcePath: "/data/plans/staged", targetPath: "/data/shared/skills/vue-best-practices",
      expectedContentHash: "canonical-hash", risks: [], conflicts: [], actions: [], canApply: true,
      createdAt: "2026-07-17T10:00:00Z", expiresAt: "2026-07-17T10:15:00Z",
    });
    mutationMocks.applyPlan.mockResolvedValue({ applied: true });

    renderView();
    await fireEvent.click(await screen.findByRole("button", { name: "Install vue-best-practices" }));

    await waitFor(() => {
      expect(createMarketplaceInstallIntent).toHaveBeenCalledWith(popularPage.items[0]!.id);
      expect(createMarketplaceInstallPlan).toHaveBeenCalledWith("intent-1", {});
      expect(mutationMocks.applyPlan).toHaveBeenCalledWith("plan-1");
      expect(routerMocks.push).toHaveBeenCalledWith({
        path: "/assets",
        query: { kind: "skills", state: "in-use", skillId: "local-vue" },
      });
    });
    expect(screen.queryByText("Install targets")).not.toBeInTheDocument();
    expect(screen.queryByText("Installation Plan")).not.toBeInTheDocument();
  });

  it("keeps install failures visible while restoring the install action", async () => {
    vi.mocked(listMarketplaceSkills).mockResolvedValue(popularPage);
    vi.mocked(createMarketplaceInstallIntent).mockRejectedValue(new Error("Invalid install Plan request"));

    renderView();
    const install = await screen.findByRole("button", { name: "Install vue-best-practices" });
    await fireEvent.click(install);

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Invalid install Plan request");
    expect(alert).toHaveClass("fixed");
    expect(install).toBeEnabled();
    expect(install).toHaveTextContent("Install");
  });
});
