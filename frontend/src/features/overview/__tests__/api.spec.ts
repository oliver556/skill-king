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
        plugins: { total: 3, inUse: 2, needsReview: 1 },
        rules: { total: 5, inUse: 4, needsReview: 1 },
        hooks: { total: 6, inUse: 5, needsReview: 1 },
      },
      queues: [
        { kind: "skill", label: "Skills", count: 2, route: "/assets?kind=skills&state=review" },
        { kind: "mcp", label: "MCP", count: 1, route: "/assets?kind=mcp" },
        { kind: "hook", label: "Hooks", count: 1, route: "/hooks" },
      ],
      harnesses: [
        { id: "codex", label: "Codex", enabled: true, detected: true },
      ],
      serviceStatus: {
        running: true,
        version: "0.5.0",
        address: "http://127.0.0.1:16888",
        port: 16888,
        recentScanAt: "2026-07-17T14:32:00Z",
        inventoryHealthy: true,
        degradedModules: [],
      },
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getOverview()).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/overview");
  });
});
