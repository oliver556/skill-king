// @vitest-environment node

import type { ConfigEnv, UserConfig } from "vite";
import { afterEach, describe, expect, it } from "vitest";

import config from "./vite.config";

const originalTarget = process.env.VITE_API_TARGET;

async function resolvedConfig(): Promise<UserConfig> {
  if (typeof config !== "function") return config;
  return config({ command: "serve", mode: "test" } as ConfigEnv);
}

describe("Vite development API proxy", () => {
  afterEach(() => {
    if (originalTarget === undefined) delete process.env.VITE_API_TARGET;
    else process.env.VITE_API_TARGET = originalTarget;
  });

  it("forwards /api requests to the default local skill-king server", async () => {
    const resolved = await resolvedConfig();
    expect(resolved.server?.strictPort).toBe(true);
    expect(resolved.server?.proxy?.["/api"]).toMatchObject({
      target: "http://127.0.0.1:8001",
      changeOrigin: true,
    });
  });

  it("allows a different local backend when the default port is occupied", async () => {
    process.env.VITE_API_TARGET = "http://127.0.0.1:9123";
    const resolved = await resolvedConfig();
    expect(resolved.server?.proxy?.["/api"]).toMatchObject({
      target: "http://127.0.0.1:9123",
      changeOrigin: true,
    });
  });
});
