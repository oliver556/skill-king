import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { cleanHooks, listHooks } from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Hooks API", () => {
  it("lists hooks from /api/hooks", async () => {
    const payload = {
      items: [],
      summary: { total: 0, healthy: 0, zombie: 0, disabled: 0 },
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(payload), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listHooks()).resolves.toEqual(payload);
    expect(fetchMock).toHaveBeenCalledWith("/api/hooks");
  });

  it("cleans hooks with default arguments and explicit ids/backup flags", async () => {
    const response = {
      cleanedIds: ["h-1"],
      backupDir: "/tmp/backup",
      snapshot: { items: [], summary: { total: 0, healthy: 0, zombie: 0, disabled: 0 } },
    };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(cleanHooks()).resolves.toEqual(response);
    await expect(cleanHooks(["h-1", "h-2"], true)).resolves.toEqual(response);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/hooks/clean", {
      method: "POST",
      body: JSON.stringify({ ids: [], backup: false }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/hooks/clean", {
      method: "POST",
      body: JSON.stringify({ ids: ["h-1", "h-2"], backup: true }),
    });
  });

  it("throws ApiError on failed cleanHooks response", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ error: { code: "HOOK_LOCKED", message: "Config file locked" } }), { status: 409 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(cleanHooks(["h-1"], true)).rejects.toMatchObject({
      name: "ApiError",
      status: 409,
      code: "HOOK_LOCKED",
      message: "Config file locked",
    } satisfies Partial<ApiError>);
  });
});
