import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { shallowRef, toValue, type MaybeRefOrGetter } from "vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import type { SkillScanModel } from "@/features/assets/skills/types";
import type { ToolSnapshot } from "@/features/tools/types";
import { render } from "@/test/render";
import type {
  PluginOperationListResponse,
  SkillOperation,
  SkillOperationListResponse,
  SkillPlan,
  SkillPlanApplyResponse,
  ToolOperation,
  ToolOperationListResponse,
} from "../../types";
import OperationLogsPanel from "../OperationLogsPanel.vue";

const mocks = vi.hoisted(() => ({
  toolOpsData: undefined as ReturnType<typeof shallowRef<ToolOperationListResponse | undefined>> | undefined,
  toolOpsPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  skillOpsData: undefined as ReturnType<typeof shallowRef<SkillOperationListResponse | undefined>> | undefined,
  skillOpsPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  pluginOpsData: undefined as ReturnType<typeof shallowRef<PluginOperationListResponse | undefined>> | undefined,
  skillsData: undefined as ReturnType<typeof shallowRef<SkillScanModel | undefined>> | undefined,
  detailData: undefined as ReturnType<typeof shallowRef<ToolOperation | undefined>> | undefined,
  skillDetailData: undefined as ReturnType<typeof shallowRef<SkillOperation | undefined>> | undefined,
  requestedDetailId: undefined as MaybeRefOrGetter<string | null> | undefined,
  requestedSkillDetailId: undefined as MaybeRefOrGetter<string | null> | undefined,
  createRollbackPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  applyRollbackPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  createRollbackPlan: vi.fn<(operationId: string) => Promise<SkillPlan>>(),
  applyRollbackPlan: vi.fn<(planId: string) => Promise<SkillPlanApplyResponse>>(),
}));

vi.mock("../../queries", () => ({
  useToolOperationsQuery: () => ({ data: mocks.toolOpsData!, isPending: mocks.toolOpsPending! }),
  useSkillOperationsQuery: () => ({ data: mocks.skillOpsData!, isPending: mocks.skillOpsPending! }),
  usePluginOperationsQuery: () => ({ data: mocks.pluginOpsData! }),
  useToolOperationDetailQuery: (id: MaybeRefOrGetter<string | null>) => {
    mocks.requestedDetailId = id;
    return { data: mocks.detailData! };
  },
  useSkillOperationDetailQuery: (id: MaybeRefOrGetter<string | null>) => {
    mocks.requestedSkillDetailId = id;
    return { data: mocks.skillDetailData! };
  },
  useCreateRollbackPlanMutation: () => ({
    isPending: mocks.createRollbackPending!,
    mutateAsync: mocks.createRollbackPlan,
  }),
  useApplyRollbackPlanMutation: () => ({
    isPending: mocks.applyRollbackPending!,
    mutateAsync: mocks.applyRollbackPlan,
  }),
}));

vi.mock("@/features/assets/skills/queries", () => ({
  useSkillsQuery: () => ({ data: mocks.skillsData! }),
}));

const codexSnapshot: ToolSnapshot = {
  definition: {
    id: "codex",
    name: "Codex CLI",
    kind: "cli",
    managementMode: "full",
    description: "Codex",
    officialDocs: "https://openai.com/docs",
  },
  detectedAt: "2026-07-17T08:00:00Z",
  installState: "installed",
  healthState: "healthy",
  updateState: "up_to_date",
  installChannel: "npm",
  installScope: "user",
  assetCounts: { skills: 0, mcpServers: 0, slashCommands: 0, plugins: 0 },
  diagnostics: [],
};

const toolOperation: ToolOperation = {
  id: "tool-op-42",
  planId: "plan-tool-42",
  toolId: "codex",
  action: "update",
  status: "succeeded",
  startedAt: "2026-07-17T12:00:00Z",
  completedAt: "2026-07-17T12:00:15Z",
  beforeSnapshot: codexSnapshot,
  compensationAttempted: false,
  compensationSucceeded: false,
  events: [
    {
      kind: "apply",
      message: "Updated @openai/codex to 1.2.0",
      occurredAt: "2026-07-17T12:00:10Z",
    },
  ],
};

const skillOperation: SkillOperation = {
  id: "skill-op-1",
  planId: "plan-s1",
  skillId: "skill-uuid-01",
  kind: "adopt",
  status: "succeeded",
  rolledBack: false,
  backupPath: "/data/backups/skill-op-1",
  canRollback: true,
  startedAt: "2026-07-17T10:00:00Z",
  completedAt: "2026-07-17T10:00:05Z",
  events: [
    {
      id: "evt-1",
      operationId: "skill-op-1",
      kind: "backup",
      message: "affected paths backed up",
      succeeded: true,
      occurredAt: "2026-07-17T10:00:02Z",
      path: "/data/manifests/assets.json",
    },
  ],
};

const rollbackPlanFixture: SkillPlan = {
  id: "plan-rb-1",
  skillId: "skill-uuid-01",
  rollbackOperationId: "skill-op-1",
  kind: "rollback",
  status: "draft",
  snapshotId: "snap-1",
  planHash: "sha256:plan",
  sourcePath: "/data/backups/skill-op-1",
  targetPath: "/data/shared/skills/pindou-redraw",
  expectedContentHash: "sha256:current",
  risks: ["Restoring backup from operation skill-op-1 (adopt) will revert 1 affected path(s)."],
  conflicts: [],
  actions: [
    {
      id: "rollback-0",
      order: 0,
      kind: "restore_backup",
      description: "Restore pindou-redraw from backup snapshot",
      sourcePath: "/data/backups/skill-op-1/snapshots/000000",
      targetPath: "/data/shared/skills/pindou-redraw",
      expectedContentHash: "sha256:current",
    },
  ],
  canApply: true,
  createdAt: "2026-07-17T13:00:00Z",
  expiresAt: "2026-07-17T13:15:00Z",
};

function renderPanel() {
  return render(OperationLogsPanel, {
    global: { plugins: [createLocalePlugin()] },
  });
}

describe("OperationLogsPanel", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.createRollbackPlan.mockReset();
    mocks.applyRollbackPlan.mockReset();
    mocks.toolOpsPending = shallowRef(false);
    mocks.skillOpsPending = shallowRef(false);
    mocks.createRollbackPending = shallowRef(false);
    mocks.applyRollbackPending = shallowRef(false);
    mocks.skillsData = shallowRef<SkillScanModel>({
      snapshotId: "snap-1",
      scannedAt: "2026-07-17T08:00:00Z",
      sourceGroups: [
        {
          source: { id: "shared", kind: "canonical", name: "Shared" },
          skills: [
            {
              id: "skill-uuid-01",
              name: "pindou-redraw",
              description: "Beads redraw",
              workflowState: "in_use",
              managementState: "managed",
              availabilityState: "direct",
              sourceId: "shared",
              contentHash: "sha256:a",
              bindings: [],
            },
          ],
        },
      ],
      diagnostics: [],
    });
    mocks.toolOpsData = shallowRef<ToolOperationListResponse>({ operations: [toolOperation] });
    mocks.skillOpsData = shallowRef<SkillOperationListResponse>({
      operations: [skillOperation],
    });
    mocks.pluginOpsData = shallowRef<PluginOperationListResponse>({
      operations: [
        {
          id: "plugin-op-9",
          pluginId: "superpowers@local",
          action: "install",
          status: "failed",
          startedAt: "2026-07-17T11:00:00Z",
        },
      ],
    });
    mocks.detailData = shallowRef<ToolOperation | undefined>(toolOperation);
    mocks.skillDetailData = shallowRef<SkillOperation | undefined>(skillOperation);
  });

  it("shows loading indicator while both primary queries are pending and empty state when no logs exist", () => {
    mocks.toolOpsPending!.value = true;
    mocks.skillOpsPending!.value = true;
    mocks.toolOpsData!.value = undefined;
    mocks.skillOpsData!.value = undefined;
    mocks.pluginOpsData!.value = undefined;

    const view = renderPanel();
    expect(screen.getByText("...")).toBeInTheDocument();
    view.unmount();

    mocks.toolOpsPending!.value = false;
    mocks.skillOpsPending!.value = false;
    mocks.toolOpsData!.value = { operations: [] };
    mocks.skillOpsData!.value = { operations: [] };
    mocks.pluginOpsData!.value = { operations: [] };

    renderPanel();
    expect(screen.getByText("No logs")).toBeInTheDocument();
  });

  it("aggregates Tool, Plugin, and Skill operations sorted newest-first with resolved names and rollback entry", () => {
    const { container } = renderPanel();

    const articles = Array.from(container.querySelectorAll("article"));
    expect(articles).toHaveLength(3);
    expect(articles[0]).toHaveTextContent("Codex CLI");
    expect(articles[0]).toHaveTextContent("npm");
    expect(articles[0]).toHaveTextContent("AI tools");
    expect(articles[0]).toHaveTextContent("Succeeded");
    expect(within(articles[0]!).getByRole("button", { name: "View details" })).toBeInTheDocument();
    expect(within(articles[0]!).queryByRole("button", { name: "Rollback" })).not.toBeInTheDocument();

    expect(articles[1]).toHaveTextContent("superpowers@local");
    expect(articles[1]).toHaveTextContent("Plugin");
    expect(articles[1]).toHaveTextContent("Failed");
    expect(within(articles[1]!).getByRole("button", { name: "View details" })).toBeInTheDocument();
    expect(within(articles[1]!).queryByRole("button", { name: "Rollback" })).not.toBeInTheDocument();

    expect(articles[2]).toHaveTextContent("pindou-redraw");
    expect(articles[2]).toHaveTextContent("Skill");
    expect(articles[2]).toHaveTextContent("Adopt Skill");
    expect(articles[2]).toHaveTextContent("Succeeded");
    expect(within(articles[2]!).getByRole("button", { name: "View details" })).toBeInTheDocument();
    expect(within(articles[2]!).getByRole("button", { name: "Rollback" })).toBeInTheDocument();
  });

  it("filters aggregated operations by search query across target, ID, and type", async () => {
    renderPanel();

    const searchInput = screen.getByRole("textbox", { name: "Search Skill, Plugin, tool, or operation ID" });
    await fireEvent.update(searchInput, "pindou");
    expect(screen.getByText("pindou-redraw")).toBeInTheDocument();
    expect(screen.queryByText("Codex CLI")).not.toBeInTheDocument();
    expect(screen.queryByText("superpowers@local")).not.toBeInTheDocument();

    await fireEvent.update(searchInput, "plugin-op-9");
    expect(screen.getByText("superpowers@local")).toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();

    await fireEvent.update(searchInput, "does-not-exist");
    expect(screen.getByText("No logs")).toBeInTheDocument();
  });

  it("filters by entity type, action category, and result status selectors", async () => {
    renderPanel();
    const selects = screen.getAllByRole("combobox");
    expect(selects).toHaveLength(3);

    async function chooseOption(combobox: HTMLElement, optionName: string) {
      combobox.focus();
      await fireEvent.keyDown(combobox, { key: "Enter" });
      const option = await screen.findByRole("option", { name: optionName });
      await fireEvent.click(option);
    }

    await chooseOption(selects[0]!, "Plugin");
    expect(screen.getByText("superpowers@local")).toBeInTheDocument();
    expect(screen.queryByText("Codex CLI")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();

    await chooseOption(selects[0]!, "All types");
    await chooseOption(selects[1]!, "Update");
    expect(screen.getByText("Codex CLI")).toBeInTheDocument();
    expect(screen.queryByText("superpowers@local")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();

    await chooseOption(selects[1]!, "All actions");
    await chooseOption(selects[2]!, "Failed");
    expect(screen.getByText("superpowers@local")).toBeInTheDocument();
    expect(screen.queryByText("Codex CLI")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();
  });

  it("opens operation details for Tool and Skill operations including backup path and events", async () => {
    const { container } = renderPanel();
    const articles = Array.from(container.querySelectorAll("article"));

    await fireEvent.click(within(articles[0]!).getByRole("button", { name: "View details" }));
    await waitFor(() => expect(toValue(mocks.requestedDetailId!)).toBe("tool-op-42"));
    let dialog = await screen.findByRole("dialog", { name: "Operation details" });
    expect(within(dialog).getByText("Updated @openai/codex to 1.2.0")).toBeInTheDocument();
    expect(within(dialog).getByText("tool-op-42")).toBeInTheDocument();

    await fireEvent.click(within(dialog).getAllByRole("button", { name: "Close" })[0]!);

    await fireEvent.click(within(articles[2]!).getByRole("button", { name: "View details" }));
    await waitFor(() => expect(toValue(mocks.requestedSkillDetailId!)).toBe("skill-op-1"));
    dialog = await screen.findByRole("dialog", { name: "Operation details" });
    expect(within(dialog).getByText("affected paths backed up")).toBeInTheDocument();
    expect(within(dialog).getByText("/data/backups/skill-op-1")).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Rollback" })).toBeInTheDocument();
  });

  it("previews rollback plan and executes manual rollback after user confirmation", async () => {
    mocks.createRollbackPlan.mockResolvedValueOnce(rollbackPlanFixture);
    mocks.applyRollbackPlan.mockResolvedValueOnce({
      operationId: "op-rollback-99",
      planId: "plan-rb-1",
      applied: true,
      rolledBack: false,
      completedAt: "2026-07-17T13:01:00Z",
    });

    const { container } = renderPanel();
    const skillArticle = Array.from(container.querySelectorAll("article"))[2]!;

    await fireEvent.click(within(skillArticle).getByRole("button", { name: "Rollback" }));
    expect(mocks.createRollbackPlan).toHaveBeenCalledWith("skill-op-1");

    const dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    expect(within(dialog).getByText("/data/shared/skills/pindou-redraw")).toBeInTheDocument();
    const confirmBtn = within(dialog).getByRole("button", { name: "Confirm rollback" });
    expect(confirmBtn).toBeEnabled();

    await fireEvent.click(confirmBtn);
    await waitFor(() => expect(mocks.applyRollbackPlan).toHaveBeenCalledWith("plan-rb-1"));
    expect(await screen.findByRole("status")).toHaveTextContent("op-rollback-99");
  });

  it("blocks confirmation on conflicted rollback plan and displays error when apply fails", async () => {
    mocks.createRollbackPlan.mockResolvedValueOnce({
      ...rollbackPlanFixture,
      canApply: false,
      conflicts: [
        {
          code: "external_modification",
          message: "Target path was modified externally",
          path: "/data/shared/skills/pindou-redraw",
        },
      ],
    });

    const { container } = renderPanel();
    const skillArticle = Array.from(container.querySelectorAll("article"))[2]!;

    await fireEvent.click(within(skillArticle).getByRole("button", { name: "Rollback" }));
    let dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    expect(within(dialog).getByText("Target path was modified externally")).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Confirm rollback" })).toBeDisabled();

    await fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));

    mocks.createRollbackPlan.mockResolvedValueOnce(rollbackPlanFixture);
    mocks.applyRollbackPlan.mockRejectedValueOnce(new Error("Plan application failed: backup missing"));

    await fireEvent.click(within(skillArticle).getByRole("button", { name: "Rollback" }));
    dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    await fireEvent.click(within(dialog).getByRole("button", { name: "Confirm rollback" }));

    expect(await within(dialog).findByRole("alert")).toHaveTextContent("Plan application failed: backup missing");
  });
});
