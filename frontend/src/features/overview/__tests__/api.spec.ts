import { afterEach, describe, expect, it, vi } from "vitest";

import { getOverview, type OverviewResponse } from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Overview API", () => {
  it("loads overview summary from /api/overview", async () => {
    const response: OverviewResponse = {
      summary: {
        skills: { total: 5, inUse: 3, needsReview: 2 },
        slashCommands: { total: 2, inUse: 2, needsReview: 0 },
        mcpServers: { total: 4, inUse: 3, needsReview: 1 },
        harnessRoots: 4,
      },
      queues: [
        { kind: "skill", label: "Skills", count: 2, route: "/assets?kind=skills&state=review" },
      ],
      harnesses: [
        { id: "codex", label: "Codex", enabled: true, detected: true },
      ],
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getOverview()).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/overview");
  });
});
