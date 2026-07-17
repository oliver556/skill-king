import { afterEach, describe, expect, it, vi } from "vitest";

import { getSkill, listSkills, scanSkills } from "../api";

const scanResponse = {
  snapshotId: "snapshot-1",
  scannedAt: "2026-07-15T08:00:00Z",
  sourceGroups: [],
  diagnostics: [],
};

function mockResponse(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: vi.fn().mockResolvedValue(body),
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Skill API", () => {
  it.each(["managed", "review"] as const)("lists the %s view", async (view) => {
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(scanResponse));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listSkills(view)).resolves.toEqual(scanResponse);

    expect(fetchMock).toHaveBeenCalledWith(`/api/skills?view=${view}`);
  });

  it("loads an encoded Skill ID", async () => {
    const detail = { id: "plugin/sites", name: "sites" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(detail));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getSkill("plugin/sites")).resolves.toEqual(detail);

    expect(fetchMock).toHaveBeenCalledWith("/api/skills/plugin%2Fsites");
  });

  it("posts an empty request when scanning user Skills", async () => {
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(scanResponse));
    vi.stubGlobal("fetch", fetchMock);

    await scanSkills();

    expect(fetchMock).toHaveBeenCalledWith("/api/skills/scan", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
    });
  });

  it("surfaces fetchJson HTTP errors", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(mockResponse({ error: "failed" }, 503)));

    await expect(listSkills("managed")).rejects.toThrow("Request failed: 503");
  });
});
