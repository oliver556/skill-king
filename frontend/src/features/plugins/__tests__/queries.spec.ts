import { afterEach, describe, expect, it, vi } from "vitest";

import { applyPluginPlan, createPluginPlan, listPlugins } from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Plugin API", () => {
  it("loads installed Plugins", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({ plugins: [] }), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await listPlugins();

    expect(fetchMock).toHaveBeenCalledWith("/api/plugins");
  });

  it("creates an enable Plan with encoded identity and reviewed hash", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({ id: "plan-1" }), { status: 201 }));
    vi.stubGlobal("fetch", fetchMock);

    await createPluginPlan("codex:community:demo/plugin", "enable", "sha256:reviewed");

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/plugins/codex%3Acommunity%3Ademo%2Fplugin/plans/enable",
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ expectedContentHash: "sha256:reviewed" }),
      },
    );
  });

  it("applies a reviewed Plugin Plan", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({ applied: true }), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await applyPluginPlan("plan/1");

    expect(fetchMock).toHaveBeenCalledWith("/api/plans/plan%2F1/apply", { method: "POST" });
  });
});
