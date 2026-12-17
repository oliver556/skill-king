import { afterEach, describe, expect, it, vi } from "vitest";

import { getToolSettings, listTools, scanTools, startToolAction, updateToolSettings } from "../api";

afterEach(() => vi.unstubAllGlobals());

describe("Tool API", () => {
  it("loads tools", async () => {
    const response = { tools: [], summary: { detected: 0, updatesAvailable: 0, notInstalled: 0 } };
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue(response) });
    vi.stubGlobal("fetch", fetchMock);
    await expect(listTools()).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/tools");
  });

  it("scans with version refresh", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue({ tools: [], summary: {} }) });
    vi.stubGlobal("fetch", fetchMock);
    await scanTools(true);
    expect(fetchMock).toHaveBeenCalledWith("/api/tools/scan", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshVersions: true }),
    });
  });

  it("starts one-click actions with idempotency", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 202, json: vi.fn().mockResolvedValue({ operationId: "op-1" }) });
    vi.stubGlobal("fetch", fetchMock);
    await startToolAction("codex", "update", "request-1");
    expect(fetchMock).toHaveBeenCalledWith("/api/tools/codex/actions/update", {
      method: "POST",
      headers: { "Content-Type": "application/json", "Idempotency-Key": "request-1" },
      body: JSON.stringify({ version: "stable", channel: "auto" }),
    });
  });

  it("supports forceOfficialRegistry and tool settings endpoints", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue({ npmRegistryMode: "official" }) });
    vi.stubGlobal("fetch", fetchMock);
    await startToolAction("codex", "repair", "request-2", "stable", "auto", true);
    expect(fetchMock).toHaveBeenCalledWith("/api/tools/codex/actions/repair", {
      method: "POST",
      headers: { "Content-Type": "application/json", "Idempotency-Key": "request-2" },
      body: JSON.stringify({ version: "stable", channel: "auto", forceOfficialRegistry: true }),
    });
    await getToolSettings();
    expect(fetchMock).toHaveBeenCalledWith("/api/tools/settings");
    await updateToolSettings({ npmRegistryMode: "custom", customNpmRegistry: "https://registry.npmmirror.com/", fallbackToOfficial: true });
    expect(fetchMock).toHaveBeenCalledWith("/api/tools/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ npmRegistryMode: "custom", customNpmRegistry: "https://registry.npmmirror.com/", fallbackToOfficial: true }),
    });
  });
});
