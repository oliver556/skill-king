import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { listMarketplaceSkills } from "../../api";
import type { MarketplaceSkillPageDto } from "../../types";
import MarketplaceSkillsView from "../MarketplaceSkillsView.vue";

vi.mock("../../api", () => ({
  createMarketplaceInstallIntent: vi.fn(),
  createMarketplaceInstallPlan: vi.fn(),
  getMarketplaceSkill: vi.fn(),
  listMarketplaceSkills: vi.fn(),
}));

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

function renderView() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  });
  return render(MarketplaceSkillsView, {
    global: { plugins: [createLocalePlugin(), [VueQueryPlugin, { queryClient }]] },
  });
}

afterEach(() => {
  vi.useRealTimers();
  vi.clearAllMocks();
  window.localStorage.clear();
});

describe("MarketplaceSkillsView", () => {
  it("shows loading, then popular skills from skills.sh", async () => {
    let resolvePage!: (page: MarketplaceSkillPageDto) => void;
    vi.mocked(listMarketplaceSkills).mockReturnValue(new Promise((resolve) => { resolvePage = resolve; }));

    renderView();
    expect(screen.getByRole("status", { name: "Loading Marketplace Skills" })).toBeInTheDocument();

    resolvePage(popularPage);
    expect(await screen.findByText("vue-best-practices")).toBeInTheDocument();
    expect(screen.getByText("Indexed by skills.sh")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^install(?: skill)?$/i })).not.toBeInTheDocument();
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

    await vi.waitFor(() => expect(listMarketplaceSkills).toHaveBeenLastCalledWith("router"));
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
});
