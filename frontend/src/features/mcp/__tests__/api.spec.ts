import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import {
  applyMCPPlan,
  createMCPAdoptPlan,
  createMCPBindPlan,
  createMCPDeletePlan,
  createMCPFixPlan,
  createMCPSyncPlan,
  createMCPUnbindPlan,
  createMCPUpsertPlan,
  deleteMcpSecret,
  getMCPServer,
  listMCPServers,
  listMcpSecrets,
  probeMcpServer,
  scanMCPServers,
  upsertMcpSecret,
  type DeleteMCPSecretResponse,
  type MCPListResponse,
  type MCPProbeResult,
  type MCPSecretListResponse,
  type MCPSecretMeta,
  type MCPServerItem,
  type SkillPlan,
  type SkillPlanApplyResponse,
} from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

const emptyListResponse: MCPListResponse = {
  servers: [],
  summary: { total: 0, healthy: 0, issues: 0, managed: 0, observed: 0, drifted: 0, readonly: 0 },
};

const planFixture: SkillPlan = {
  id: "plan-mcp-1",
  mcpServerId: "rea",
  kind: "mcp_bind",
  status: "draft",
  snapshotId: "snap-1",
  planHash: "sha256:plan",
  sourcePath: "/data/shared/mcp/mcp_registry.json",
  targetPath: "/Users/test/.codex/config.toml",
  expectedContentHash: "sha256:before",
  risks: [],
  conflicts: [],
  actions: [],
  canApply: true,
  createdAt: "2026-12-19T08:00:00Z",
  expiresAt: "2099-12-19T08:15:00Z",
  mcp: {
    serverId: "rea",
    affectedHarnesses: ["codex"],
    fileDiffs: [],
  },
};

describe("MCP API", () => {
  it("lists and scans MCP servers across 6 harnesses", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(emptyListResponse), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(emptyListResponse), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listMCPServers()).resolves.toEqual(emptyListResponse);
    await expect(scanMCPServers()).resolves.toEqual(emptyListResponse);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/mcp/servers");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/mcp/servers/scan", { method: "POST" });
  });

  it("fetches single MCP server detail with URL-encoded id", async () => {
    const detail: MCPServerItem = {
      id: "scope/my mcp",
      name: "scope/my mcp",
      transport: "stdio",
      command: "npx",
      args: ["-y", "demo"],
      sourceType: "local_tool",
      sourceLabel: "Local tool",
      managementState: "managed",
      ownershipClass: "portable",
      bindings: { codex: true, antigravity: false, claude: false, cursor: false, opencode: false, gemini: true },
      harnessStates: { codex: "synced", antigravity: "disabled", claude: "disabled", cursor: "disabled", opencode: "disabled", gemini: "synced" },
      health: "healthy",
      healthNote: "ok",
      issues: [],
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(detail), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getMCPServer("scope/my mcp")).resolves.toEqual(detail);
    expect(fetchMock).toHaveBeenCalledWith("/api/mcp/servers/scope%2Fmy%20mcp");
  });

  it("creates MCP upsert, adopt, bind, unbind, sync, fix, and delete plans", async () => {
    const fetchMock = vi.fn().mockImplementation(() =>
      Promise.resolve(new Response(JSON.stringify(planFixture), { status: 201 })),
    );
    vi.stubGlobal("fetch", fetchMock);

    const upsertReq = {
      name: "codegraph",
      transport: "stdio" as const,
      command: "codegraph",
      args: ["serve", "--mcp"],
      url: "",
      env: { LOG_LEVEL: "info" },
      targets: { codex: true, gemini: true },
    };
    await expect(createMCPUpsertPlan(upsertReq)).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/mcp/plans/upsert", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(upsertReq),
    });

    await expect(
      createMCPAdoptPlan("rea", { sourceHarness: "codex", alignOtherHarnesses: true, bindTargets: ["gemini"] }),
    ).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/mcp/servers/rea/plans/adopt", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ sourceHarness: "codex", alignOtherHarnesses: true, bindTargets: ["gemini"] }),
    });

    await expect(createMCPBindPlan("rea", { harnesses: ["claude", "gemini"] })).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/mcp/servers/rea/plans/bind", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ harnesses: ["claude", "gemini"] }),
    });

    await expect(createMCPUnbindPlan("rea", { harnesses: ["codex"] })).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/mcp/servers/rea/plans/unbind", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ harnesses: ["codex"] }),
    });

    await expect(
      createMCPSyncPlan("rea", { direction: "pull_harness", sourceHarness: "cursor", targetHarnesses: ["codex"] }),
    ).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(5, "/api/mcp/servers/rea/plans/sync", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ direction: "pull_harness", sourceHarness: "cursor", targetHarnesses: ["codex"] }),
    });

    await expect(createMCPFixPlan("legacy/srv", { harness: "claude" })).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(6, "/api/mcp/servers/legacy%2Fsrv/plans/fix", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ harness: "claude" }),
    });

    await expect(createMCPDeletePlan("legacy/srv", { scope: "all" })).resolves.toEqual(planFixture);
    expect(fetchMock).toHaveBeenNthCalledWith(7, "/api/mcp/servers/legacy%2Fsrv/plans/delete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ scope: "all" }),
    });
  });

  it("applies MCP plans via unified /api/plans/{planId}/apply without skipBackup", async () => {
    const applyResponse: SkillPlanApplyResponse = {
      operationId: "op-mcp-42",
      planId: "plan-mcp-1",
      applied: true,
      rolledBack: false,
      completedAt: "2026-12-19T08:01:00Z",
      mcpSnapshot: emptyListResponse,
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(applyResponse), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(applyMCPPlan("plan-mcp-1")).resolves.toEqual(applyResponse);
    expect(fetchMock).toHaveBeenCalledWith("/api/plans/plan-mcp-1/apply", { method: "POST" });
  });

  it("throws structured ApiError for readonly or conflict responses", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          error: {
            code: "mcp_external_readonly",
            message: "MCP server is managed by an external readonly host",
            detail: "Dimo-superagent-mcp",
          },
        }),
        { status: 409 },
      ),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(createMCPBindPlan("Dimo-superagent-mcp", { harnesses: ["codex"] })).rejects.toMatchObject({
      name: "ApiError",
      status: 409,
      code: "mcp_external_readonly",
      message: "MCP server is managed by an external readonly host: Dimo-superagent-mcp",
    } satisfies Partial<ApiError>);
  });

  it("probes an MCP server via POST /api/mcp/servers/{id}/probe", async () => {
    const probeResult: MCPProbeResult = {
      serverId: "codegraph",
      ok: true,
      reachable: true,
      status: "ok",
      latencyMs: 120,
      protocolVersion: "2025-03-26",
      serverName: "codegraph-mcp",
      serverVersion: "1.2.0",
      toolCount: 12,
      tools: [{ name: "codegraph_search", description: "Search symbols" }],
      probedAt: "2026-12-19T09:00:00Z",
    };
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(probeResult), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(probeResult), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(probeMcpServer("codegraph")).resolves.toEqual(probeResult);
    await expect(probeMcpServer("scope/srv", { harness: "codex", timeoutMs: 8000 })).resolves.toEqual(probeResult);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/mcp/servers/codegraph/probe", { method: "POST" });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/mcp/servers/scope%2Fsrv/probe", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ harness: "codex", timeoutMs: 8000 }),
    });
  });

  it("lists, upserts, and deletes MCP secrets and surfaces 409 secret_in_use", async () => {
    const listResp: MCPSecretListResponse = {
      vaultPath: "/data/secrets/mcp_secrets.json",
      permissionsOk: true,
      secrets: [
        {
          name: "GITHUB_TOKEN",
          description: "GitHub PAT",
          referencedBy: ["github"],
          updatedAt: "2026-12-19T08:30:00Z",
        },
      ],
    };
    const savedMeta: MCPSecretMeta = {
      name: "OPENAI_API_KEY",
      description: "OpenAI key",
      referencedBy: [],
      updatedAt: "2026-12-19T09:05:00Z",
    };
    const deleteResp: DeleteMCPSecretResponse = { deleted: true, name: "OPENAI_API_KEY" };

    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(listResp), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(savedMeta), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(deleteResp), { status: 200 }))
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            error: {
              code: "secret_in_use",
              message: "Secret is still referenced by managed MCP servers",
              detail: "github",
            },
          }),
          { status: 409 },
        ),
      );
    vi.stubGlobal("fetch", fetchMock);

    await expect(listMcpSecrets()).resolves.toEqual(listResp);
    await expect(upsertMcpSecret("OPENAI_API_KEY", "sk-live-secret", "OpenAI key")).resolves.toEqual(savedMeta);
    await expect(deleteMcpSecret("OPENAI_API_KEY")).resolves.toEqual(deleteResp);
    await expect(deleteMcpSecret("GITHUB_TOKEN")).rejects.toMatchObject({
      name: "ApiError",
      status: 409,
      code: "secret_in_use",
    } satisfies Partial<ApiError>);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/mcp/secrets");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/mcp/secrets/OPENAI_API_KEY", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ value: "sk-live-secret", description: "OpenAI key" }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/mcp/secrets/OPENAI_API_KEY", {
      method: "DELETE",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/mcp/secrets/GITHUB_TOKEN", {
      method: "DELETE",
    });
  });
});
