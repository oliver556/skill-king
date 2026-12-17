import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { screen, within } from "@testing-library/vue";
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
}));

vi.mock("@/features/tools/queries", () => ({
  useToolsQuery: () => ({ data: mocks.toolsData! }),
}));

vi.mock("@/features/assets/skills/queries", () => ({
  useSkillsQuery: () => ({ data: mocks.skillsData! }),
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
    mocks.getOverview.mockReset().mockResolvedValue({
      summary: {
        skills: { total: 8, inUse: 6, needsReview: 2 },
        slashCommands: { total: 3, inUse: 3, needsReview: 0 },
        mcpServers: { total: 4, inUse: 4, needsReview: 0 },
        harnessRoots: 3,
      },
      queues: [],
      harnesses: [],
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

  it("renders metric cards, pending items, recent operations, and local AI tools", async () => {
    await renderPage();

    expect(await screen.findByRole("link", { name: "Review pending (2)" })).toBeInTheDocument();

    // 4 Metric cards
    const summaryRegion = screen.getByRole("region", { name: "Catalog summary" });
    expect(within(summaryRegion).getByText("In use · 8 total")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("2 pending")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Installed · 1 updatable")).toBeInTheDocument();
    expect(within(summaryRegion).getByText("Detected · 3 total")).toBeInTheDocument();
    // Total operations = 2 skillOps + 1 toolOp + 1 pluginOp = 4
    expect(within(summaryRegion).getByText("4")).toBeInTheDocument();

    // Pending items
    expect(screen.getByText("3 to review")).toBeInTheDocument();
    expect(screen.getByText("Pending Skills")).toBeInTheDocument();
    expect(screen.getByText("2 locally discovered Skills waiting to be adopted")).toBeInTheDocument();
    expect(screen.getByText("AI tools updatable")).toBeInTheDocument();
    expect(screen.getByText("1 local AI tools have newer versions available")).toBeInTheDocument();
    expect(screen.getByText("Plugins updatable")).toBeInTheDocument();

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

  it("renders all-clear and empty states when no pending items or operations exist", async () => {
    mocks.getOverview.mockResolvedValueOnce({
      summary: {
        skills: { total: 3, inUse: 3, needsReview: 0 },
        slashCommands: { total: 0, inUse: 0, needsReview: 0 },
        mcpServers: { total: 0, inUse: 0, needsReview: 0 },
        harnessRoots: 0,
      },
      queues: [],
      harnesses: [],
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

    expect(await screen.findByRole("heading", { level: 1, name: "总览" })).toBeInTheDocument();
    expect(screen.getByText("待处理事项")).toBeInTheDocument();
    expect(screen.getByText("最近操作日志")).toBeInTheDocument();
    expect(screen.getByText("本机 AI 工具")).toBeInTheDocument();
  });
});
