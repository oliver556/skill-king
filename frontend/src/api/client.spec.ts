import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError, fetchJson } from "./client";

afterEach(() => vi.unstubAllGlobals());

describe("fetchJson", () => {
  it("surfaces API message and detail", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: false,
      status: 500,
      json: vi.fn().mockResolvedValue({
        error: {
          code: "plugin_apply_failed",
          message: "Plugin operation failed",
          detail: "config.toml is read-only",
        },
      }),
    }));

    await expect(fetchJson("/plans/plan-1/apply")).rejects.toThrow(
      "Plugin operation failed: config.toml is read-only",
    );
  });

  it("preserves the API error code for feature-specific guidance", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: false,
      status: 409,
      json: vi.fn().mockResolvedValue({
        error: {
          code: "plugin_host_running",
          message: "Quit Codex Desktop before changing Plugins",
          detail: "operationId=plugin-1",
        },
      }),
    }));

    const error = await fetchJson("/plans/plan-1/apply").catch((reason: unknown) => reason);

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({
      code: "plugin_host_running",
      status: 409,
      detail: "operationId=plugin-1",
    });
  });

  it("falls back to HTTP status for a non-JSON error", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: false,
      status: 502,
      json: vi.fn().mockRejectedValue(new Error("invalid JSON")),
    }));

    await expect(fetchJson("/plugins")).rejects.toThrow("Request failed: 502");
  });
});
