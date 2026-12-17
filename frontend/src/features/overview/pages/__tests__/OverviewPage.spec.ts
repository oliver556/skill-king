// TC-005: 首页全资产真实聚合统计渲染
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { defineComponent, shallowRef } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import type { SkillScanModel } from "@/features/assets/skills/types";
import type { PluginOperationListResponse, SkillOperationListResponse, ToolOperationListResponse } from "@/features/logs/types";
import type { ToolListResponse, ToolSnapshot } from "@/features/tools/types";
import { render } from "@/test/render";
import type { OverviewResponse } from "../../api";
import OverviewPage from "../OverviewPage.vue";

const mocks = vi.hoisted(() => ({
  getOverview: vi.fn<() => Promise<OverviewResponse>>(),
  scanSkills: vi.fn<() => Promise<unknown>>(),
  scanTools: vi.fn<() => Promise<unknown>>(),
  scanPlugins: vi.fn<() => Promise<unknown>>(),
  pluginsData: undefined as ReturnType<typeof shallowRef<{ plugins: Array<{ id: string; updateState?: string }> } | undefined>> | undefined,
  toolsData: undefined as ReturnType<typeof shallowRef<ToolListResponse | undefined>> | undefined,
  skillsData: undefined as ReturnType<typeof shallowRef<SkillScanModel | undefined>> | undefined,
  skillOpsData: undefined as ReturnType<typeof shallowRef<SkillOperationListResponse | undefined>> | undefined,
  toolOpsData: undefined as ReturnType<typeof shallowRef<ToolOperationListResponse | undefined>> | undefined,
  pluginOpsData: undefined as ReturnType<typeof shallowRef<PluginOperationListResponse | undefined>> | undefined,
}));

vi.mock("../../api", () => ({
  getOverview: mocks.getOverview,
}));

vi.mock("@/features/plugins/queries", () => ({
  usePluginsQuery: () => ({ data: mocks.pluginsData! }),
  useScanPluginsMutation: () => ({ mutateAsync: mocks.scanPlugins, isPending: shallowRef(false) }),
}));

vi.mock("@/features/tools/queries", () => ({
  useToolsQuery: () => ({ data: mocks.toolsData! }),
  useScanToolsMutation: () => ({ mutateAsync: mocks.scanTools, isPending: shallowRef(false) }),
}));

vi.mock("@/features/assets/skills/queries", () => ({
  useSkillsQuery: () => ({ data: mocks.skillsData! }),
  useScanSkillsMutation: () => ({ mutateAsync: mocks.scanSkills, isPending: shallowRef(false) }),
}));

vi.mock("@/features/logs/queries", () => ({
  useSkillOperationsQuery: () => ({ data: mocks.skillOpsData! }),
  useToolOperationsQuery: () => ({ data: mocks.toolOpsData! }),
  usePluginOperationsQuery: () => ({ data: mocks.pluginOpsData! }),
}));

function makeTool(overrides: Partial<ToolSnapshot> & { id: ToolSnapshot["definition"]["id"]; name: string }): ToolSnapshot {
  const { id, name, ...rest } = overrides;
  return {
    definition: {
      id,
      name,
      kind: "cli",
      managementMode: "full",
      description: `${name} CLI`,
      officialDocs: "https://example.com/docs",
    },
    detectedAt: "2026-07-17T08:00:00Z",
    installState: "installed",
    healthState: "healthy",
    updateState: "up_to_date",
    installChannel: "npm",
    installScope: "user",
    assetCounts: { skills: 0, mcpServers: 0, slashCommands: 0, plugins: 0 },
    diagnostics: [],
    ...rest,
  };
}

async function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: "/:pathMatch(.*)*", component: defineComponent({ template: "<div />" }) }],
  });
  await router.push("/");
  await router.isReady();
  return render(OverviewPage, {
    global: { plugins: [createLocalePlugin(), router, [VueQueryPlugin, { queryClient }]] },
  });
}

describe("OverviewPage", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.scanSkills.mockReset().mockResolvedValue({});
    mocks.scanTools.mockReset().mockResolvedValue({});
    mocks.scanPlugins.mockReset().mockResolvedValue({});
    mocks.getOverview.mockReset().mockResolvedValue({
      summary: {
        skills: { total: 8, inUse: 6, needsReview: 2 },
        slashCommands: { total: 5, inUse: 3, needsReview: 2 },
        mcpServers: { total: 4, inUse: 3, needsReview: 1 },
        harnessRoots: 2,
        plugins: { total: 3, inUse: 2, needsReview: 1 },
        rules: { total: 6, inUse: 5, needsReview: 2 },
        hooks: { total: 7, inUse: 6, needsReview: 1 },
      },
      queues: [
        { kind: "skill", label: "Skills need review", count: 2, route: "/assets?kind=skills&state=review", description: "Skills" },
        { kind: "slash_command", label: "Slash commands drifted", count: 2, route: "/assets?kind=slash-commands", description: "Commands" },
        { kind: "mcp", label: "MCP server issues", count: 1, route: "/assets?kind=mcp", description: "MCP" },
        { kind: "hook", label: "Hooks need cleanup", count: 1, route: "/hooks", description: "Hooks" },
        { kind: "rule", label: "Rules need sync", count: 2, route: "/rules", description: "Rules" },
        { kind: "plugin", label: "Plugins need attention", count: 1, route: "/plugins", description: "Plugins" },
        { kind: "tool", label: "AI tools updatable", count: 1, route: "/tools", description: "Tools" },
      ],
      harnesses: [
        { id: "codex", label: "Codex CLI", enabled: true, detected: true },
        { id: "claude_code", label: "Claude Code", enabled: true, detected: true },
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
    });
    mocks.pluginsData = shallowRef({
      plugins: [
        { id: "p-1", updateState: "update_available" },
        { id: "p-2", updateState: "up_to_date" },
      ],
    });
    mocks.toolsData = shallowRef<ToolListResponse>({
      tools: [
        makeTool({ id: "codex", name: "Codex CLI", currentVersion: "1.0.0", latestVersion: "1.2.0", updateState: "available" }),
        makeTool({ id: "claude_code", name: "Claude Code", currentVersion: "2.0.0", latestVersion: "2.0.0", updateState: "up_to_date" }),
        makeTool({ id: "gemini_cli", name: "Gemini CLI", installState: "not_installed", healthState: "healthy", updateState: "unknown" }),
      ],
      summary: { detected: 2, updatesAvailable: 1, notInstalled: 1 },
    });
    mocks.skillsData = shallowRef<SkillScanModel>({
      snapshotId: "snap-1",
      scannedAt: "2026-07-17T08:00:00Z",
      sourceGroups: [
        {
          source: { id: "shared", kind: "canonical", name: "Shared" },
          skills: [
            {
              id: "skill-12345678",
              name: "finesse-ui",
              description: "UI craft",
              workflowState: "in_use",
              managementState: "managed",
              availabilityState: "direct",
              sourceId: "shared",
              contentHash: "sha256:1",
              bindings: [],
            },
          ],
        },
      ],
      diagnostics: [],
    });
    mocks.skillOpsData = shallowRef<SkillOperationListResponse>({
      operations: [
        {
          id: "op-skill-1",
          planId: "plan-1",
          skillId: "skill-12345678",
          kind: "adopt",
          status: "succeeded",
          rolledBack: false,
          startedAt: "2026-07-17T10:00:00Z",
          events: [],
        },
        {
          id: "op-plugin-legacy",
          planId: "plan-2",
          pluginId: "superpowers",
          kind: "update",
          status: "failed",
          rolledBack: false,
          startedAt: "2026-07-17T09:00:00Z",
          events: [],
        },
      ],
    });
    mocks.toolOpsData = shallowRef<ToolOperationListResponse>({
      operations: [
        {
          id: "tool-op-1",
          planId: "tplan-1",
          toolId: "codex",
          action: "update",
          status: "succeeded",
          startedAt: "2026-07-17T11:00:00Z",
          beforeSnapshot: makeTool({ id: "codex", name: "Codex CLI", currentVersion: "1.0.0" }),
          compensationAttempted: false,
          compensationSucceeded: false,
          events: [],
        },
      ],
    });
    mocks.pluginOpsData = shallowRef<PluginOperationListResponse>({
      operations: [
        {
          id: "pop-1",
          pluginId: "market-plugin",
          action: "install",
          status: "succeeded",
          startedAt: "2026-07-17T12:00:00Z",
        },
      ],
    });
  });

  it("renders real aggregated metrics, all pending queues, quick actions, local service status, recent ops, and tools", async () => {
    await renderPage();

    expect(await screen.findByRole("link", { name: "Review pending (2)" })).toBeInTheDocument();

    // Real aggregated metric cards
    const summaryRegion = screen.getByRole("region", { name: "Catalog summary" });
    expect(within(summaryRegion).getByText("In use · 8 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("2 pending")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Active · 3 total · 1 attention")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Healthy · 4 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("1 issues")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Synced · 5 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("2 drifted")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Active · 6 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("2 targets to sync")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Healthy · 7 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("1 anomalies")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Detected · 3 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("4")).toBeInTheDocument();

    // Pending items from all aggregated queues
    expect(screen.getByText("7 to review")).toBeInTheDocument();
    expect(screen.getByText("Pending Skills")).toBeInTheDocument();
    expect(screen.getByText("MCP server issues")).toBeInTheDocument();
    expect(screen.getByText("Slash Commands drifted")).toBeInTheDocument();
    expect(screen.getByText("Hooks need cleanup")).toBeInTheDocument();
    expect(screen.getByText("Rules targets need sync")).toBeInTheDocument();
    expect(screen.getByText("AI tools updatable")).toBeInTheDocument();
    expect(screen.getByText("Plugins need attention")).toBeInTheDocument();

    // Quick Actions section with real routes
    const quickRegion = screen.getByRole("region", { name: "Quick actions" });
    expect(within(quickRegion).getByRole("button", { name: /Scan local/ })).toBeInTheDocument();
    expect(within(quickRegion).getByRole("link", { name: /Manage AI tools/ })).toHaveAttribute("href", "/tools");
    expect(within(quickRegion).getByRole("link", { name: /Explore Marketplace/ })).toHaveAttribute("href", "/marketplace?kind=skills");
    expect(within(quickRegion).getByRole("link", { name: /View MCP/ })).toHaveAttribute("href", "/assets?kind=mcp");
    expect(within(quickRegion).getByRole("link", { name: /Slash Commands/ })).toHaveAttribute("href", "/assets?kind=slash-commands");
    expect(within(quickRegion).getByRole("link", { name: /View Rules/ })).toHaveAttribute("href", "/rules");
    expect(within(quickRegion).getByRole("link", { name: /View Hooks/ })).toHaveAttribute("href", "/hooks");

    // Local Service Status card (no forbidden CPU/GPU/VRAM/Latency items)
    const serviceRegion = screen.getByRole("region", { name: "Local service status" });
    expect(within(serviceRegion).getAllByText("Running").length).toBeGreaterThanOrEqual(1);
    expect(within(serviceRegion).getByText("0.5.0")).toBeInTheDocument();
    expect(within(serviceRegion).getByText("http://127.0.0.1:16888")).toBeInTheDocument();
    expect(within(serviceRegion).getByText("Healthy")).toBeInTheDocument();
    expect(serviceRegion.textContent).not.toMatch(/CPU|GPU|VRAM|Latency|Ping/i);

    // Recent operations (ordered newest-first, including plugin operations)
    const recentHeading = screen.getByRole("heading", { name: "Recent operations" });
    const recentSection = recentHeading.closest("section")!;
    const recentLinks = within(recentSection)
      .getAllByRole("link")
      .filter((el) => el.textContent && !el.textContent.includes("View all"));
    expect(recentLinks).toHaveLength(4);
    expect(recentLinks[0]).toHaveTextContent("Install · market-plugin");
    expect(recentLinks[0]).toHaveTextContent("Plugin");
    expect(recentLinks[1]).toHaveTextContent("Update · Codex CLI");
    expect(recentLinks[2]).toHaveTextContent("Adopt Skill · finesse-ui");
    expect(recentLinks[3]).toHaveTextContent("Update · superpowers");

    // Local AI tools section
    expect(screen.getByText("Codex CLI")).toBeInTheDocument();
    expect(screen.getByText("v1.0.0 → v1.2.0")).toBeInTheDocument();
    expect(screen.getByText("Claude Code")).toBeInTheDocument();
    expect(screen.getByText("v2.0.0")).toBeInTheDocument();
    expect(screen.getByText("Gemini CLI")).toBeInTheDocument();
    expect(screen.getByText("Version not detected")).toBeInTheDocument();
    expect(screen.getByText("Not installed")).toBeInTheDocument();
  });

  it("triggers local scans and refreshes overview when Scan local is clicked", async () => {
    await renderPage();
    await screen.findByRole("region", { name: "Quick actions" });

    const quickRegion = screen.getByRole("region", { name: "Quick actions" });
    const scanButton = within(quickRegion).getByRole("button", { name: /Scan local/ });
    await fireEvent.click(scanButton);

    await waitFor(() => {
      expect(mocks.scanSkills).toHaveBeenCalledTimes(1);
      expect(mocks.scanTools).toHaveBeenCalledTimes(1);
      expect(mocks.scanPlugins).toHaveBeenCalledTimes(1);
      expect(mocks.getOverview.mock.calls.length).toBeGreaterThanOrEqual(2);
    });
  });

  it("shows degraded inventory state when a backend module fails gracefully", async () => {
    mocks.getOverview.mockResolvedValueOnce({
      summary: {
        skills: { total: 2, inUse: 2, needsReview: 0 },
        slashCommands: { total: 1, inUse: 1, needsReview: 0 },
        mcpServers: { total: 0, inUse: 0, needsReview: 0 },
        harnessRoots: 1,
        plugins: { total: 1, inUse: 1, needsReview: 0 },
        rules: { total: 2, inUse: 2, needsReview: 0 },
        hooks: { total: 1, inUse: 1, needsReview: 0 },
      },
      queues: [],
      harnesses: [],
      serviceStatus: {
        running: true,
        version: "0.5.0",
        address: "http://127.0.0.1:16888",
        port: 16888,
        recentScanAt: "2026-07-17T14:32:00Z",
        inventoryHealthy: false,
        degradedModules: ["mcp", "rules"],
      },
    });

    await renderPage();

    const serviceRegion = await screen.findByRole("region", { name: "Local service status" });
    expect(await within(serviceRegion).findByText("Degraded (mcp, rules)")).toBeInTheDocument();
  });

  it("renders all-clear and empty states when no pending items or operations exist", async () => {
    mocks.getOverview.mockResolvedValueOnce({
      summary: {
        skills: { total: 3, inUse: 3, needsReview: 0 },
        slashCommands: { total: 0, inUse: 0, needsReview: 0 },
        mcpServers: { total: 0, inUse: 0, needsReview: 0 },
        harnessRoots: 0,
        plugins: { total: 0, inUse: 0, needsReview: 0 },
        rules: { total: 0, inUse: 0, needsReview: 0 },
        hooks: { total: 0, inUse: 0, needsReview: 0 },
      },
      queues: [],
      harnesses: [],
      serviceStatus: {
        running: true,
        version: "0.5.0",
        inventoryHealthy: true,
        degradedModules: [],
      },
    });
    mocks.pluginsData!.value = { plugins: [] };
    mocks.toolsData!.value = { tools: [], summary: { detected: 0, updatesAvailable: 0, notInstalled: 0 } };
    mocks.skillOpsData!.value = { operations: [] };
    mocks.toolOpsData!.value = { operations: [] };
    mocks.pluginOpsData!.value = { operations: [] };

    await renderPage();

    expect(await screen.findByText("All clear")).toBeInTheDocument();
    expect(screen.getByText("No pending local differences. All capabilities are in sync.")).toBeInTheDocument();
    expect(screen.getByText("No operation records yet")).toBeInTheDocument();
    expect(screen.getByText("No AI tools detected")).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /Review pending/ })).not.toBeInTheDocument();
  });

  it("caps recent operations to the latest 4 records", async () => {
    mocks.skillOpsData!.value = {
      operations: [1, 2, 3, 4, 5].map((n) => ({
        id: `op-${n}`,
        planId: `plan-${n}`,
        skillId: `sid-${n}`,
        kind: "bind",
        status: "succeeded",
        rolledBack: false,
        startedAt: `2026-07-17T0${n}:00:00Z`,
        events: [],
      })),
    };
    mocks.toolOpsData!.value = { operations: [] };
    mocks.pluginOpsData!.value = {
      operations: [
        {
          id: "pop-newest",
          pluginId: "fresh-plugin",
          action: "update",
          status: "failed",
          startedAt: "2026-07-17T06:00:00Z",
        },
      ],
    };

    await renderPage();

    expect(await screen.findByText("Update · fresh-plugin")).toBeInTheDocument();
    expect(screen.getByText("Enable binding · Skill (sid-5)")).toBeInTheDocument();
    expect(screen.getByText("Enable binding · Skill (sid-3)")).toBeInTheDocument();
    expect(screen.queryByText("Enable binding · Skill (sid-2)")).not.toBeInTheDocument();
    expect(screen.queryByText("Enable binding · Skill (sid-1)")).not.toBeInTheDocument();
  });

  it("supports zh-CN localized copy", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    await renderPage();

    expect(await screen.findByRole("heading", { level: 1, name: "首页" })).toBeInTheDocument();
    expect(screen.getByText("待处理中心")).toBeInTheDocument();
    expect(screen.getByText("快捷操作")).toBeInTheDocument();
    expect(screen.getByText("最近操作")).toBeInTheDocument();
    expect(screen.getByText("本机 AI 工具")).toBeInTheDocument();
    expect(screen.getByText("本地服务状态")).toBeInTheDocument();
  });
});
