import { afterEach, describe, expect, it, vi } from "vitest";

import { createMarketplaceInstallIntent, createMarketplaceInstallPlan, getMarketplaceSkill, listMarketplaceSkills } from "../api";
import { marketplaceDetailQueryKey, marketplacePageQueryKey } from "../queries";

const page = {
  items: [],
  hasMore: false,
  fetchedAt: "2026-07-17T05:00:00Z",
  cacheStatus: "fresh" as const,
};

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("marketplace API", () => {
  it("loads popular Skills when the submitted query is empty", async () => {
    const fetchMock = vi.fn().mockImplementation(() => Promise.resolve(new Response(JSON.stringify(page), { status: 200 })));
    vi.stubGlobal("fetch", fetchMock);

    await listMarketplaceSkills("");

    expect(fetchMock).toHaveBeenCalledWith("/api/marketplace/skills/popular?limit=20&offset=0");
  });

  it("searches with encoded submitted text", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(page), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await listMarketplaceSkills("vue router");

    expect(fetchMock).toHaveBeenCalledWith("/api/marketplace/skills/search?q=vue%20router&limit=20&offset=0");
  });

  it("requests the next popular and search offsets", async () => {
    const fetchMock = vi.fn().mockImplementation(() => Promise.resolve(new Response(JSON.stringify(page), { status: 200 })));
    vi.stubGlobal("fetch", fetchMock);

    await listMarketplaceSkills("", 20);
    await listMarketplaceSkills("vue router", 40);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/marketplace/skills/popular?limit=20&offset=20");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/marketplace/skills/search?q=vue%20router&limit=20&offset=40");
  });

  it("loads detail with an encoded namespaced item ID", async () => {
    const detail = { item: { id: "item" }, resolved: {}, fetchedAt: "2026-07-17T05:00:00Z", cacheStatus: "fresh" };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(detail), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await getMarketplaceSkill("skillssh:mode-io/skills:mode-switch");

    expect(fetchMock).toHaveBeenCalledWith("/api/marketplace/skills/items/skillssh%3Amode-io%2Fskills%3Amode-switch");
  });

  it("creates encoded install intents and Plans", async () => {
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify({ intent: { id: "intent/id" } }), { status: 201 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ id: "plan-1" }), { status: 201 }));
    vi.stubGlobal("fetch", fetchMock);

    await createMarketplaceInstallIntent("skillssh:acme/skills:reviewer");
    await createMarketplaceInstallPlan("intent/id", {});

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/marketplace/skills/items/skillssh%3Aacme%2Fskills%3Areviewer/install-intents", { method: "POST" });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/marketplace/skill-install-intents/intent%2Fid/plans", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({}),
    });
  });
});

describe("marketplace query keys", () => {
  it("separates popular, search, and detail records", () => {
    expect(marketplacePageQueryKey("")).toEqual(["marketplace", "skills", "page", "popular"]);
    expect(marketplacePageQueryKey("Vue Router")).toEqual(["marketplace", "skills", "page", "search", "vue router"]);
    expect(marketplaceDetailQueryKey("item-1")).toEqual(["marketplace", "skills", "detail", "item-1"]);
  });
});
