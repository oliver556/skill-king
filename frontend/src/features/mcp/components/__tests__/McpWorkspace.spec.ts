import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";

import type {
  DeleteMCPSecretResponse,
  MCPListResponse,
  MCPProbeResult,
  MCPSecretListResponse,
  MCPSecretMeta,
  MCPServerItem,
  SkillPlan,
  SkillPlanApplyResponse,
} from "../../api";
import McpWorkspace from "../McpWorkspace.vue";

const apiMocks = vi.hoisted(() => ({
  listMCPServers: vi.fn<() => Promise<MCPListResponse>>(),
  scanMCPServers: vi.fn<() => Promise<MCPListResponse>>(),
  getMCPServer: vi.fn<(id: string) => Promise<MCPServerItem>>(),
  createMCPUpsertPlan: vi.fn(),
  createMCPAdoptPlan: vi.fn(),
  createMCPBindPlan: vi.fn(),
  createMCPUnbindPlan: vi.fn(),
  createMCPSyncPlan: vi.fn(),
  createMCPFixPlan: vi.fn(),
  createMCPDeletePlan: vi.fn(),
  applyMCPPlan: vi.fn<(planId: string) => Promise<SkillPlanApplyResponse>>(),
  probeMcpServer: vi.fn<(id: string) => Promise<MCPProbeResult>>(),
  listMcpSecrets: vi.fn<() => Promise<MCPSecretListResponse>>(),
  upsertMcpSecret: vi.fn<(name: string, value: string, description?: string) => Promise<MCPSecretMeta>>(),
  deleteMcpSecret: vi.fn<(name: string) => Promise<DeleteMCPSecretResponse>>(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    listMCPServers: apiMocks.listMCPServers,
    scanMCPServers: apiMocks.scanMCPServers,
    getMCPServer: apiMocks.getMCPServer,
    createMCPUpsertPlan: apiMocks.createMCPUpsertPlan,
    createMCPAdoptPlan: apiMocks.createMCPAdoptPlan,
    createMCPBindPlan: apiMocks.createMCPBindPlan,
    createMCPUnbindPlan: apiMocks.createMCPUnbindPlan,
    createMCPSyncPlan: apiMocks.createMCPSyncPlan,
    createMCPFixPlan: apiMocks.createMCPFixPlan,
    createMCPDeletePlan: apiMocks.createMCPDeletePlan,
    applyMCPPlan: apiMocks.applyMCPPlan,
    probeMcpServer: apiMocks.probeMcpServer,
    listMcpSecrets: apiMocks.listMcpSecrets,
    upsertMcpSecret: apiMocks.upsertMcpSecret,
    deleteMcpSecret: apiMocks.deleteMcpSecret,
  };
});

const managedServer: MCPServerItem = {
  id: "codegraph",
  name: "codegraph",
  transport: "stdio",
  command: "/usr/local/bin/codegraph",
  args: ["serve", "--mcp"],
  sourceType: "local_tool",
  sourceLabel: "本地工具",
  sourceDetail: "已安装在 /usr/local/bin",
  managementState: "managed",
  ownershipClass: "portable",
  configPaths: {
    codex: "/Users/test/.codex/config.toml",
    claude: "/Users/test/.claude.json",
  },
  maskedEnv: { API_TOKEN: "••••••••" },
  redactionSummary: { envCount: 1, argCount: 0, headerCount: 0, urlRedacted: false },
  bindings: { codex: true, antigravity: false, claude: true, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "synced",
    antigravity: "disabled",
    claude: "synced",
    cursor: "disabled",
    opencode: "disabled",
    gemini: "disabled",
  },
  health: "healthy",
  healthNote: "ok",
  issues: [],
};

const observedServer: MCPServerItem = {
  id: "rea",
  name: "rea",
  transport: "stdio",
  command: "npx",
  args: ["-y", "reverse-engineer-anything-mcp"],
  sourceType: "npx_cache",
  sourceLabel: "npx",
  managementState: "observed",
  ownershipClass: "portable",
  configPaths: { antigravity: "/Users/test/.gemini/config/mcp_config.json" },
  bindings: { codex: false, antigravity: true, claude: false, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "disabled",
    antigravity: "unmanaged",
    claude: "disabled",
    cursor: "disabled",
    opencode: "disabled",
    gemini: "disabled",
  },
  variants: {
    antigravity: {
      harness: "antigravity",
      configPath: "/Users/test/.gemini/config/mcp_config.json",
      transport: "stdio",
      command: "npx",
      args: ["-y", "reverse-engineer-anything-mcp"],
      bindingState: "unmanaged",
      fingerprint: "sha256:rea111",
    },
  },
  health: "healthy",
  healthNote: "ok",
  issues: [],
};

const driftedServer: MCPServerItem = {
  id: "context7",
  name: "context7",
  transport: "stdio",
  command: "npx",
  args: ["-y", "@upstash/context7-mcp@1.0"],
  sourceType: "local_tool",
  sourceLabel: "本地工具",
  managementState: "drifted",
  ownershipClass: "portable",
  bindings: { codex: true, antigravity: false, claude: true, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "synced",
    antigravity: "disabled",
    claude: "drifted",
    cursor: "disabled",
    opencode: "disabled",
    gemini: "disabled",
  },
  variants: {
    codex: {
      harness: "codex",
      configPath: "/Users/test/.codex/config.toml",
      transport: "stdio",
      command: "npx",
      args: ["-y", "@upstash/context7-mcp@1.0"],
      bindingState: "synced",
      fingerprint: "sha256:c7a",
    },
    claude: {
      harness: "claude",
      configPath: "/Users/test/.claude.json",
      transport: "stdio",
      command: "npx",
      args: ["-y", "@upstash/context7-mcp@2.0"],
      bindingState: "drifted",
      fingerprint: "sha256:c7b",
      diffSummary: "args differ",
    },
  },
  health: "drift",
  healthNote: "Multi-harness drift",
  issues: [],
};

const brokenServer: MCPServerItem = {
  id: "legacy-mcp",
  name: "legacy-mcp",
  transport: "stdio",
  command: "/old/path/legacy",
  args: [],
  sourceType: "npx_cache",
  sourceLabel: "npx 缓存",
  managementState: "managed",
  ownershipClass: "portable",
  configPaths: { claude: "/Users/test/.claude.json" },
  bindings: { codex: false, antigravity: false, claude: true, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "disabled",
    antigravity: "disabled",
    claude: "broken_path",
    cursor: "disabled",
    opencode: "disabled",
    gemini: "disabled",
  },
  health: "broken_path",
  healthNote: "Executable not found",
  issues: [
    {
      harness: "claude",
      configPath: "/Users/test/.claude.json",
      reason: "找不到可执行文件 /old/path/legacy",
      currentCommand: "/old/path/legacy",
      suggestedCommand: "/opt/homebrew/bin/legacy",
    },
  ],
};

const readonlyServer: MCPServerItem = {
  id: "Dimo-superagent-mcp",
  name: "Dimo-superagent-mcp",
  transport: "stdio",
  command: "/Applications/Dimo.app/Contents/MacOS/dimo-mcp",
  args: ["--parent-pid", "12345", "--server-token", "••••••••"],
  sourceType: "external_app",
  sourceLabel: "Dimo.app",
  managementState: "external_readonly",
  ownershipClass: "external_ephemeral",
  readonlyReason: "包含动态父进程参数 (--parent-pid)，生命周期由外部宿主进程接管，禁止跨端同步",
  redactionSummary: { envCount: 0, argCount: 1, headerCount: 0, urlRedacted: false },
  bindings: { codex: true, antigravity: false, claude: false, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "readonly_external",
    antigravity: "readonly_external",
    claude: "readonly_external",
    cursor: "readonly_external",
    opencode: "readonly_external",
    gemini: "readonly_external",
  },
  health: "healthy",
  healthNote: "ok",
  issues: [],
};

const listFixture: MCPListResponse = {
  servers: [managedServer, observedServer, driftedServer, brokenServer, readonlyServer],
  summary: { total: 5, healthy: 3, issues: 2, managed: 2, observed: 1, drifted: 1, readonly: 1 },
};

function makePlan(kind: SkillPlan["kind"], serverId: string, overrides: Partial<SkillPlan> = {}): SkillPlan {
  return {
    id: `plan-${kind}-${serverId}`,
    mcpServerId: serverId,
    kind,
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
      serverId,
      affectedHarnesses: ["codex"],
      fileDiffs: [
        {
          harness: "codex",
          path: "/Users/test/.codex/config.toml",
          kind: "modified",
          unifiedDiff: `@@ -1,1 +1,2 @@\n+[mcp_servers.${serverId}]`,
        },
      ],
    },
    ...overrides,
  };
}

function makeApplyResponse(planId: string): SkillPlanApplyResponse {
  return {
    operationId: "op-mcp-99",
    planId,
    applied: true,
    rolledBack: false,
    completedAt: "2026-12-19T08:02:00Z",
    mcpSnapshot: listFixture,
  };
}

function renderWorkspace(locale: "zh-CN" | "en" = "zh-CN") {
  window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(McpWorkspace, {
    global: { plugins: [[VueQueryPlugin, { queryClient }], createLocalePlugin()] },
  });
}

describe("McpWorkspace", () => {
  beforeEach(() => {
    apiMocks.listMCPServers.mockReset().mockResolvedValue(listFixture);
    apiMocks.scanMCPServers.mockReset().mockResolvedValue(listFixture);
    apiMocks.getMCPServer.mockReset().mockImplementation(async (id) => {
      const found = listFixture.servers.find((s) => s.id === id);
      if (!found) throw new Error("not found");
      return found;
    });
    apiMocks.createMCPUpsertPlan.mockReset().mockResolvedValue(makePlan("mcp_upsert", "my-mcp"));
    apiMocks.createMCPAdoptPlan.mockReset().mockResolvedValue(makePlan("mcp_adopt", "rea"));
    apiMocks.createMCPBindPlan.mockReset().mockResolvedValue(makePlan("mcp_bind", "codegraph"));
    apiMocks.createMCPUnbindPlan.mockReset().mockResolvedValue(makePlan("mcp_unbind", "codegraph"));
    apiMocks.createMCPSyncPlan.mockReset().mockResolvedValue(makePlan("mcp_sync", "context7"));
    apiMocks.createMCPFixPlan.mockReset().mockResolvedValue(makePlan("mcp_fix", "legacy-mcp"));
    apiMocks.createMCPDeletePlan.mockReset().mockResolvedValue(makePlan("mcp_delete", "codegraph"));
    apiMocks.applyMCPPlan.mockReset().mockImplementation(async (planId) => makeApplyResponse(planId));
    apiMocks.probeMcpServer.mockReset().mockResolvedValue({
      serverId: "codegraph",
      ok: true,
      reachable: true,
      status: "ok",
      latencyMs: 120,
      protocolVersion: "2025-03-26",
      serverName: "codegraph-mcp",
      serverVersion: "1.4.0",
      toolCount: 229,
      tools: [
        { name: "codegraph_search", description: "Search AST symbols across repo" },
        { name: "codegraph_trace", description: "Trace call paths between functions" },
      ],
      toolsTruncated: true,
      probedAt: "2026-12-19T09:10:00Z",
    });
    apiMocks.listMcpSecrets.mockReset().mockResolvedValue({
      vaultPath: "/data/secrets/mcp_secrets.json",
      permissionsOk: true,
      secrets: [
        {
          name: "GITHUB_TOKEN",
          description: "GitHub PAT",
          referencedBy: ["codegraph"],
          updatedAt: "2026-12-19T08:30:00Z",
        },
      ],
    });
    apiMocks.upsertMcpSecret.mockReset().mockResolvedValue({
      name: "GITHUB_TOKEN",
      referencedBy: ["codegraph"],
      updatedAt: "2026-12-19T09:15:00Z",
    });
    apiMocks.deleteMcpSecret.mockReset().mockResolvedValue({ deleted: true, name: "GITHUB_TOKEN" });
  });

  it("renders loading state, 6 harnesses including Gemini CLI, filters by 5 states, and rescans", async () => {
    let resolveList!: (value: MCPListResponse) => void;
    apiMocks.listMCPServers.mockImplementationOnce(
      () => new Promise<MCPListResponse>((resolve) => { resolveList = resolve; }),
    );

    renderWorkspace("zh-CN");
    expect(screen.getByText("正在扫描 6 端客户端 MCP 配置…")).toBeInTheDocument();

    resolveList(listFixture);
    expect(await screen.findByText("codegraph")).toBeInTheDocument();
    expect(screen.getByText("rea")).toBeInTheDocument();
    expect(screen.getByText("context7")).toBeInTheDocument();
    expect(screen.getByText("legacy-mcp")).toBeInTheDocument();
    expect(screen.getByText("Dimo-superagent-mcp")).toBeInTheDocument();
    expect(screen.getAllByText("Gemini CLI").length).toBeGreaterThanOrEqual(5);
    expect(screen.getByText(/--server-token ••••••••/)).toBeInTheDocument();
    expect(screen.getByText("已脱敏（参数 1）")).toBeInTheDocument();

    // Filter: observed
    await fireEvent.click(screen.getByRole("button", { name: "待采纳 (1)" }));
    expect(screen.getByText("rea")).toBeInTheDocument();
    expect(screen.queryByText("codegraph")).not.toBeInTheDocument();

    // Filter: drifted
    await fireEvent.click(screen.getByRole("button", { name: "漂移冲突 (1)" }));
    expect(screen.getByText("context7")).toBeInTheDocument();
    expect(screen.queryByText("rea")).not.toBeInTheDocument();

    // Filter: issues
    await fireEvent.click(screen.getByRole("button", { name: "需修复 (1)" }));
    expect(screen.getByText("legacy-mcp")).toBeInTheDocument();
    expect(screen.queryByText("context7")).not.toBeInTheDocument();

    // Filter: external_readonly
    await fireEvent.click(screen.getByRole("button", { name: "外部只读 (1)" }));
    expect(screen.getByText("Dimo-superagent-mcp")).toBeInTheDocument();
    expect(screen.queryByText("legacy-mcp")).not.toBeInTheDocument();

    // Back to all + manual rescan
    await fireEvent.click(screen.getByRole("button", { name: "全部 (5)" }));
    await fireEvent.click(screen.getByRole("button", { name: "重新扫描 6 端" }));
    await waitFor(() => {
      expect(apiMocks.scanMCPServers).toHaveBeenCalledTimes(1);
    });
    expect(await screen.findByText("已完成 6 端重新扫描（共发现 5 个 MCP 服务器）。")).toBeInTheDocument();
  });

  it("triggers bind and unbind Plan Diff previews when clicking harness capsules and applies", async () => {
    renderWorkspace("zh-CN");
    const row = (await screen.findByText("codegraph")).closest("article")!;

    // Click synced Codex capsule -> unbind Plan
    await fireEvent.click(within(row).getByRole("button", { name: /Codex：已启用/ }));
    await waitFor(() => {
      expect(apiMocks.createMCPUnbindPlan).toHaveBeenCalledWith("codegraph", { harnesses: ["codex"] });
    });

    const unbindDialog = await screen.findByRole("dialog", { name: "停用 MCP 绑定预览 · codegraph" });
    await fireEvent.click(within(unbindDialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_unbind-codegraph");
    });
    expect(await screen.findByText(/已从所选客户端停用 MCP「codegraph」/)).toBeInTheDocument();

    // Click disabled Gemini CLI capsule -> bind Plan
    await fireEvent.click(within(row).getByRole("button", { name: /Gemini CLI：未启用/ }));
    await waitFor(() => {
      expect(apiMocks.createMCPBindPlan).toHaveBeenCalledWith("codegraph", { harnesses: ["gemini"] });
    });

    const bindDialog = await screen.findByRole("dialog", { name: "启用 MCP 绑定预览 · codegraph" });
    await fireEvent.click(within(bindDialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_bind-codegraph");
    });
  });

  it("opens guided adopt chooser when clicking disabled capsule on observed MCP and submits adopt+bind", async () => {
    renderWorkspace("zh-CN");
    const reaRow = (await screen.findByText("rea")).closest("article")!;

    // Click disabled Codex capsule on observed rea -> opens guided adopt chooser (never bind!)
    await fireEvent.click(within(reaRow).getByRole("button", { name: /Codex：未启用/ }));
    expect(apiMocks.createMCPBindPlan).not.toHaveBeenCalled();

    const adoptChooser = await screen.findByRole("dialog", { name: "采纳 MCP 至统一主库存 · rea" });
    expect(within(adoptChooser).getByText("跨端同步前，请先选定主源并采纳到统一库存")).toBeInTheDocument();
    expect(within(adoptChooser).queryByText("推送主库存覆盖漂移端")).not.toBeInTheDocument();

    await fireEvent.click(within(adoptChooser).getByRole("button", { name: "生成 Diff 预览" }));
    await waitFor(() => {
      expect(apiMocks.createMCPAdoptPlan).toHaveBeenCalledWith("rea", {
        sourceHarness: "antigravity",
        alignOtherHarnesses: false,
        bindTargets: ["codex"],
      });
    });

    const dialog = await screen.findByRole("dialog", { name: "采纳 MCP 变更预览 · rea" });
    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_adopt-rea");
    });
  });

  it("treats unadopted drifted MCP as adopt-with-source-chooser on both button and capsules (never sync/bind)", async () => {
    const unadoptedDrifted: MCPServerItem = {
      id: "rea-drift",
      name: "rea-drift",
      transport: "stdio",
      command: "npx",
      args: ["-y", "rea-mcp@1.0"],
      sourceType: "global_cli",
      sourceLabel: "按需运行 · npx",
      adopted: false,
      managementState: "drifted",
      ownershipClass: "portable",
      bindings: { codex: true, antigravity: true, claude: false, cursor: false, opencode: false, gemini: false },
      harnessStates: {
        codex: "unmanaged",
        antigravity: "unmanaged",
        claude: "disabled",
        cursor: "disabled",
        opencode: "disabled",
        gemini: "disabled",
      },
      variants: {
        codex: {
          harness: "codex",
          configPath: "/Users/test/.codex/config.toml",
          transport: "stdio",
          command: "npx",
          args: ["-y", "rea-mcp@1.0"],
          bindingState: "unmanaged",
          fingerprint: "sha256:codex111",
        },
        antigravity: {
          harness: "antigravity",
          configPath: "/Users/test/.gemini/config/mcp_config.json",
          transport: "stdio",
          command: "npx",
          args: ["-y", "rea-mcp@2.0"],
          bindingState: "unmanaged",
          fingerprint: "sha256:agy222",
          diffSummary: "差异字段：args",
        },
      },
      health: "drift",
      healthNote: "多端同名配置存在差异，采纳时请显式选择主源",
      issues: [],
    };
    apiMocks.listMCPServers.mockResolvedValue({
      servers: [unadoptedDrifted],
      summary: { total: 1, healthy: 0, issues: 1, managed: 0, observed: 0, drifted: 1, readonly: 0 },
    });
    apiMocks.createMCPAdoptPlan.mockResolvedValue(makePlan("mcp_adopt", "rea-drift"));

    renderWorkspace("zh-CN");
    const row = (await screen.findByText("rea-drift")).closest("article")!;

    // Row button must say "选主源并采纳", NOT "解决漂移"
    const chooseBtn = within(row).getByRole("button", { name: "选主源并采纳" });
    expect(within(row).queryByRole("button", { name: "解决漂移" })).not.toBeInTheDocument();

    // Clicking button opens adopt mode (no push_canonical), submitting calls plans/adopt
    await fireEvent.click(chooseBtn);
    const chooser = await screen.findByRole("dialog", { name: "采纳 MCP 至统一主库存 · rea-drift" });
    expect(within(chooser).queryByText("推送主库存覆盖漂移端")).not.toBeInTheDocument();
    await fireEvent.click(within(chooser).getByRole("button", { name: "Antigravity" }));
    await fireEvent.click(within(chooser).getByRole("button", { name: "生成 Diff 预览" }));
    await waitFor(() => {
      expect(apiMocks.createMCPAdoptPlan).toHaveBeenCalledWith("rea-drift", {
        sourceHarness: "antigravity",
        alignOtherHarnesses: false,
      });
    });
    expect(apiMocks.createMCPSyncPlan).not.toHaveBeenCalled();

    // Close preview dialog and click disabled Gemini CLI capsule -> opens guided adopt chooser, never bind!
    const previewDialog = await screen.findByRole("dialog", { name: "采纳 MCP 变更预览 · rea-drift" });
    await fireEvent.click(within(previewDialog).getByRole("button", { name: "取消" }));

    await fireEvent.click(within(row).getByRole("button", { name: /Gemini CLI：未启用/ }));
    expect(apiMocks.createMCPBindPlan).not.toHaveBeenCalled();
    const guidedChooser = await screen.findByRole("dialog", { name: "采纳 MCP 至统一主库存 · rea-drift" });
    expect(within(guidedChooser).getByText("跨端同步前，请先选定主源并采纳到统一库存")).toBeInTheDocument();
    expect(within(guidedChooser).getByText(/Gemini CLI/)).toBeInTheDocument();
  });

  it("opens drift/source chooser on drifted server and creates sync Plan then applies", async () => {
    renderWorkspace("zh-CN");
    const driftRow = (await screen.findByText("context7")).closest("article")!;

    await fireEvent.click(within(driftRow).getByRole("button", { name: "解决漂移" }));
    const driftDialog = await screen.findByRole("dialog", { name: "解决跨端漂移冲突 · context7" });

    await fireEvent.click(within(driftDialog).getByRole("button", { name: "生成 Diff 预览" }));
    await waitFor(() => {
      expect(apiMocks.createMCPSyncPlan).toHaveBeenCalledWith("context7", {
        direction: "push_canonical",
        targetHarnesses: ["claude"],
      });
    });

    const planDialog = await screen.findByRole("dialog", { name: "MCP 漂移对齐预览 · context7" });
    await fireEvent.click(within(planDialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_sync-context7");
    });
  });

  it("locks external_readonly servers from all write actions and capsules", async () => {
    renderWorkspace("zh-CN");
    const readonlyRow = (await screen.findByText("Dimo-superagent-mcp")).closest("article")!;

    // All 6 capsules must be disabled
    for (const harnessName of ["Codex", "Antigravity", "Claude", "Cursor", "OpenCode", "Gemini CLI"]) {
      const btn = within(readonlyRow).getByRole("button", { name: new RegExp(`${harnessName}：只读锁定`) });
      expect(btn).toBeDisabled();
    }

    // No Edit / Delete / Adopt buttons on row
    expect(within(readonlyRow).queryByRole("button", { name: "编辑" })).not.toBeInTheDocument();
    expect(within(readonlyRow).queryByRole("button", { name: "删除" })).not.toBeInTheDocument();
    expect(within(readonlyRow).queryByRole("button", { name: "一键采纳" })).not.toBeInTheDocument();

    // Detail dialog shows readonly reason and no write actions
    await fireEvent.click(within(readonlyRow).getByRole("button", { name: "查看详情" }));
    const detailDialog = await screen.findByRole("dialog", { name: "MCP 配置详情 · Dimo-superagent-mcp" });
    expect(within(detailDialog).getByText(/包含动态父进程参数/)).toBeInTheDocument();
    expect(within(detailDialog).queryByRole("button", { name: "删除 MCP" })).not.toBeInTheDocument();
    expect(within(detailDialog).queryByRole("button", { name: "编辑" })).not.toBeInTheDocument();
  });

  it("blocks Apply on OpenCode .jsonc conflict and surfaces ApiError alerts", async () => {
    apiMocks.createMCPBindPlan.mockResolvedValueOnce(
      makePlan("mcp_bind", "codegraph", {
        canApply: false,
        conflicts: [
          {
            code: "opencode_jsonc_migration_required",
            message: "OpenCode uses opencode.jsonc",
            path: "/Users/test/.config/opencode/opencode.jsonc",
          },
        ],
      }),
    );

    renderWorkspace("zh-CN");
    const row = (await screen.findByText("codegraph")).closest("article")!;
    await fireEvent.click(within(row).getByRole("button", { name: /OpenCode：未启用/ }));

    const planDialog = await screen.findByRole("dialog", { name: "启用 MCP 绑定预览 · codegraph" });
    const alert = within(planDialog).getByRole("alert");
    expect(alert).toHaveTextContent("opencode_jsonc_migration_required");
    expect(alert).toHaveTextContent(/opencode\.json/);
    expect(within(planDialog).getByRole("button", { name: "备份并确认执行" })).toBeDisabled();
    expect(apiMocks.applyMCPPlan).not.toHaveBeenCalled();

    // Close and test apply failure alert
    await fireEvent.click(within(planDialog).getByRole("button", { name: "取消" }));

    apiMocks.createMCPBindPlan.mockResolvedValueOnce(makePlan("mcp_bind", "codegraph"));
    apiMocks.applyMCPPlan.mockRejectedValueOnce(new ApiError("Host file changed concurrently", 409, "stale_content", ""));

    await fireEvent.click(within(row).getByRole("button", { name: /Gemini CLI：未启用/ }));
    const retryDialog = await screen.findByRole("dialog", { name: "启用 MCP 绑定预览 · codegraph" });
    await fireEvent.click(within(retryDialog).getByRole("button", { name: "备份并确认执行" }));

    expect(await within(retryDialog).findByRole("alert")).toHaveTextContent(
      "目标配置文件在计划生成后已被外部修改，请重新扫描并生成新计划。",
    );
  });

  it("routes create, fix, and delete flows through Plan Diff preview without skipBackup", async () => {
    renderWorkspace("zh-CN");
    await screen.findByText("codegraph");

    // 1. Create MCP -> Upsert Plan -> Apply
    await fireEvent.click(screen.getByRole("button", { name: "+ 新增 MCP" }));
    const createDialog = await screen.findByRole("dialog", { name: "新增 MCP 服务器" });
    const textboxes = within(createDialog).getAllByRole("textbox");
    await fireEvent.update(textboxes[0]!, "my-mcp");
    await fireEvent.update(textboxes[1]!, "npx");
    await fireEvent.update(textboxes[2]!, "-y @acme/mcp");
    await fireEvent.click(within(createDialog).getByRole("button", { name: "预览变更 Diff" }));

    await waitFor(() => {
      expect(apiMocks.createMCPUpsertPlan).toHaveBeenCalledWith(
        expect.objectContaining({
          name: "my-mcp",
          transport: "stdio",
          command: "npx",
          args: ["-y", "@acme/mcp"],
          targets: expect.objectContaining({ codex: true, gemini: true }),
        }),
      );
    });
    const upsertPlanDialog = await screen.findByRole("dialog", { name: "保存 MCP 配置预览 · my-mcp" });
    await fireEvent.click(within(upsertPlanDialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_upsert-my-mcp");
    });
    expect(await screen.findByText(/已备份并保存 MCP「my-mcp」/)).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });

    // 2. Fix broken path -> Fix Plan -> Apply
    const legacyRow = screen.getByText("legacy-mcp").closest("article")!;
    await fireEvent.click(within(legacyRow).getByRole("button", { name: "修复路径" }));
    await waitFor(() => {
      expect(apiMocks.createMCPFixPlan).toHaveBeenCalledWith("legacy-mcp", { harness: "claude" });
    });
    const fixDialog = await screen.findByRole("dialog", { name: "MCP 失效路径修复预览 · legacy-mcp" });
    await fireEvent.click(within(fixDialog).getByRole("button", { name: "备份并确认执行" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_fix-legacy-mcp");
    });
    expect(await screen.findByText(/已备份并修复 MCP「legacy-mcp」/)).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });

    // 3. Delete -> Delete Plan (mandatory backup) -> Apply
    const codegraphRow = screen.getByText("codegraph").closest("article")!;
    await fireEvent.click(within(codegraphRow).getByRole("button", { name: "删除" }));
    await waitFor(() => {
      expect(apiMocks.createMCPDeletePlan).toHaveBeenCalledWith("codegraph", { scope: "all" });
    });
    const deleteDialog = await screen.findByRole("dialog", { name: "删除 MCP 变更预览 · codegraph" });
    expect(within(deleteDialog).queryByText(/不备份/)).not.toBeInTheDocument();
    await fireEvent.click(within(deleteDialog).getByRole("button", { name: "备份并确认删除" }));
    await waitFor(() => {
      expect(apiMocks.applyMCPPlan).toHaveBeenCalledWith("plan-mcp_delete-codegraph");
    });
  });

  it("renders English localization cleanly with no raw i18n keys", async () => {
    renderWorkspace("en");
    await screen.findByText("codegraph");
    expect(screen.getByRole("heading", { name: "MCP Servers" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Secret Vault" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Rescan 6 harnesses" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "All (5)" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "External readonly (1)" })).toBeInTheDocument();
  });

  it("probes an MCP server, displays latency and searchable tool list, and shows alert on failure", async () => {
    renderWorkspace("zh-CN");
    const row = (await screen.findByText("codegraph")).closest("article")!;

    await fireEvent.click(within(row).getByRole("button", { name: "测试连接" }));
    await waitFor(() => {
      expect(apiMocks.probeMcpServer).toHaveBeenCalledWith("codegraph", undefined);
    });

    expect(await within(row).findByText("连通正常")).toBeInTheDocument();
    expect(within(row).getByText("120ms")).toBeInTheDocument();
    expect(within(row).getByText("229 个工具")).toBeInTheDocument();
    expect(within(row).getByText("协议版本 2025-03-26")).toBeInTheDocument();
    expect(within(row).getByText("服务端: codegraph-mcp v1.4.0")).toBeInTheDocument();

    // Expand and search tools
    await fireEvent.click(within(row).getByRole("button", { name: "展开 229 个工具" }));
    expect(within(row).getByText("codegraph_search")).toBeInTheDocument();
    expect(within(row).getByText("codegraph_trace")).toBeInTheDocument();

    const searchInput = within(row).getByPlaceholderText("搜索工具名称或描述…");
    await fireEvent.update(searchInput, "trace");
    expect(within(row).queryByText("codegraph_search")).not.toBeInTheDocument();
    expect(within(row).getByText("codegraph_trace")).toBeInTheDocument();

    // Probe failure shows alert with redacted error and stderr
    apiMocks.probeMcpServer.mockResolvedValueOnce({
      serverId: "rea",
      ok: false,
      reachable: false,
      status: "auth_error",
      latencyMs: 85,
      toolCount: 0,
      tools: [],
      errorMessage: "HTTP 401 Unauthorized (token ••••••••)",
      stderrSnippet: "auth failed with bearer ••••••••",
      probedAt: "2026-12-19T09:12:00Z",
    });

    const reaRow = screen.getByText("rea").closest("article")!;
    await fireEvent.click(within(reaRow).getByRole("button", { name: "测试连接" }));

    const alert = await within(reaRow).findByRole("alert");
    expect(alert).toHaveTextContent("认证异常");
    expect(alert).toHaveTextContent("HTTP 401 Unauthorized (token ••••••••)");
    expect(alert).toHaveTextContent("auth failed with bearer ••••••••");
  });

  it("opens Secret Vault from header and quick-inserts ${secret:KEY} in upsert dialog", async () => {
    renderWorkspace("zh-CN");
    await screen.findByText("codegraph");

    // 1. Open Secret Vault from workspace header
    await fireEvent.click(screen.getByRole("button", { name: "Secret 保险库" }));
    const vaultDialog = await screen.findByRole("dialog", { name: "MCP Secret 保险库 (0600)" });
    expect(await within(vaultDialog).findByText("GITHUB_TOKEN")).toBeInTheDocument();
    await fireEvent.click(within(vaultDialog).getAllByRole("button", { name: "关闭" })[0]!);
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });

    // 2. Open Add MCP dialog and quick-insert GITHUB_TOKEN placeholder into Env
    await fireEvent.click(screen.getByRole("button", { name: "+ 新增 MCP" }));
    const createDialog = await screen.findByRole("dialog", { name: "新增 MCP 服务器" });
    const insertBtn = await within(createDialog).findByRole("button", { name: "+ ${secret:GITHUB_TOKEN}" });
    await fireEvent.click(insertBtn);

    const textboxes = within(createDialog).getAllByRole("textbox");
    await fireEvent.update(textboxes[0]!, "github-mcp");
    await fireEvent.update(textboxes[1]!, "npx");
    await fireEvent.click(within(createDialog).getByRole("button", { name: "预览变更 Diff" }));

    await waitFor(() => {
      expect(apiMocks.createMCPUpsertPlan).toHaveBeenCalledWith(
        expect.objectContaining({
          name: "github-mcp",
          env: { GITHUB_TOKEN: "${secret:GITHUB_TOKEN}" },
        }),
      );
    });
  });
});
