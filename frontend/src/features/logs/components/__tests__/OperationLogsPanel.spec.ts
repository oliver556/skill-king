import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { shallowRef, toValue, type MaybeRefOrGetter } from "vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import type { SkillScanModel } from "@/features/assets/skills/types";
import type { ToolSnapshot } from "@/features/tools/types";
import { render } from "@/test/render";
import type {
  PluginOperationListResponse,
  SkillOperationListResponse,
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
  requestedDetailId: undefined as MaybeRefOrGetter<string | null> | undefined,
}));

vi.mock("../../queries", () => ({
  useToolOperationsQuery: () => ({ data: mocks.toolOpsData!, isPending: mocks.toolOpsPending! }),
  useSkillOperationsQuery: () => ({ data: mocks.skillOpsData!, isPending: mocks.skillOpsPending! }),
  usePluginOperationsQuery: () => ({ data: mocks.pluginOpsData! }),
  useToolOperationDetailQuery: (id: MaybeRefOrGetter<string | null>) => {
    mocks.requestedDetailId = id;
    return { data: mocks.detailData! };
  },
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

function renderPanel() {
  return render(OperationLogsPanel, {
    global: { plugins: [createLocalePlugin()] },
  });
}

describe("OperationLogsPanel", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.toolOpsPending = shallowRef(false);
    mocks.skillOpsPending = shallowRef(false);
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
      operations: [
        {
          id: "skill-op-1",
          planId: "plan-s1",
          skillId: "skill-uuid-01",
          kind: "adopt",
          status: "succeeded",
          rolledBack: false,
          startedAt: "2026-07-17T10:00:00Z",
          events: [],
        },
      ],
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

  it("aggregates Tool, Plugin, and Skill operations sorted newest-first with resolved names", () => {
    const { container } = renderPanel();

    const articles = Array.from(container.querySelectorAll("article"));
    expect(articles).toHaveLength(3);
    expect(articles[0]).toHaveTextContent("Codex CLI");
    expect(articles[0]).toHaveTextContent("npm");
    expect(articles[0]).toHaveTextContent("AI tools");
    expect(articles[0]).toHaveTextContent("Succeeded");
    expect(within(articles[0]!).getByRole("button", { name: "View details" })).toBeInTheDocument();

    expect(articles[1]).toHaveTextContent("superpowers@local");
    expect(articles[1]).toHaveTextContent("Plugin");
    expect(articles[1]).toHaveTextContent("Failed");
    expect(within(articles[1]!).queryByRole("button", { name: "View details" })).not.toBeInTheDocument();

    expect(articles[2]).toHaveTextContent("pindou-redraw");
    expect(articles[2]).toHaveTextContent("Skill");
    expect(articles[2]).toHaveTextContent("Adopt Skill");
    expect(articles[2]).toHaveTextContent("Succeeded");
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

    // Filter by type -> Plugin
    await chooseOption(selects[0]!, "Plugin");
    expect(screen.getByText("superpowers@local")).toBeInTheDocument();
    expect(screen.queryByText("Codex CLI")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();

    // Reset type -> All types, then filter by action -> Update
    await chooseOption(selects[0]!, "All types");
    await chooseOption(selects[1]!, "Update");
    expect(screen.getByText("Codex CLI")).toBeInTheDocument();
    expect(screen.queryByText("superpowers@local")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();

    // Reset action -> All actions, then filter by status -> Failed
    await chooseOption(selects[1]!, "All actions");
    await chooseOption(selects[2]!, "Failed");
    expect(screen.getByText("superpowers@local")).toBeInTheDocument();
    expect(screen.queryByText("Codex CLI")).not.toBeInTheDocument();
    expect(screen.queryByText("pindou-redraw")).not.toBeInTheDocument();
  });

  it("opens tool operation details dialog with fetched operation timeline", async () => {
    renderPanel();

    await fireEvent.click(screen.getByRole("button", { name: "View details" }));

    await waitFor(() => expect(toValue(mocks.requestedDetailId!)).toBe("tool-op-42"));
    const dialog = await screen.findByRole("dialog", { name: "Operation details" });
    expect(within(dialog).getByText("Updated @openai/codex to 1.2.0")).toBeInTheDocument();
    expect(within(dialog).getByText("tool-op-42")).toBeInTheDocument();
  });
});
