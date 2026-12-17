import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { deleteMCPServer, fixMCPServer, listMCPServers, upsertMCPServer } from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("MCP API", () => {
  it("lists MCP servers from /api/mcp/servers", async () => {
    const payload = {
      servers: [],
      summary: { total: 0, healthy: 0, issues: 0 },
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(payload), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listMCPServers()).resolves.toEqual(payload);
    expect(fetchMock).toHaveBeenCalledWith("/api/mcp/servers");
  });

  it("upserts an MCP server with POST payload", async () => {
    const request = {
      name: "codegraph",
      transport: "stdio" as const,
      command: "codegraph",
      args: ["serve", "--mcp"],
      url: "",
      env: { LOG_LEVEL: "info" },
      targets: { codex: true, claude: true },
    };
    const response = { servers: [], summary: { total: 1, healthy: 1, issues: 0 } };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(upsertMCPServer(request)).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/mcp/servers", {
      method: "POST",
      body: JSON.stringify(request),
    });
  });

  it("fixes a broken MCP server path with URL-encoded id", async () => {
    const response = { servers: [], summary: { total: 1, healthy: 1, issues: 0 } };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(fixMCPServer("scope/my mcp", "codex")).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/mcp/servers/scope%2Fmy%20mcp/fix", {
      method: "POST",
      body: JSON.stringify({ harness: "codex" }),
    });
  });

  it("deletes an MCP server with default backup and skipBackup=true", async () => {
    const response = { servers: [], summary: { total: 0, healthy: 0, issues: 0 } };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(deleteMCPServer("srv/1")).resolves.toEqual(response);
    await expect(deleteMCPServer("srv/1", true)).resolves.toEqual(response);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/mcp/servers/srv%2F1", { method: "DELETE" });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/mcp/servers/srv%2F1?backup=false", { method: "DELETE" });
  });

  it("throws ApiError when backend returns structured error", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({ error: { code: "MCP_NOT_FOUND", message: "Server missing", detail: "id=ghost" } }),
        { status: 404 },
      ),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(deleteMCPServer("ghost")).rejects.toMatchObject({
      name: "ApiError",
      status: 404,
      code: "MCP_NOT_FOUND",
      message: "Server missing: id=ghost",
    } satisfies Partial<ApiError>);
  });
});
