// TC-023: 前端手动回滚 Plan 预览与确认弹窗
import { fireEvent, screen, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { SkillPlan } from "../../types";
import RollbackPlanDialog from "../RollbackPlanDialog.vue";

const readyPlan: SkillPlan = {
  id: "plan-rb-1",
  skillId: "skill-alpha",
  rollbackOperationId: "skill-op-1",
  kind: "rollback",
  status: "draft",
  snapshotId: "snap-1",
  planHash: "sha256:plan",
  sourcePath: "/data/backups/skill-op-1",
  targetPath: "/data/shared/skills/alpha",
  expectedContentHash: "sha256:current",
  resultContentHash: "sha256:backup",
  risks: [
    "Restoring backup from operation skill-op-1 (edit) will revert 2 affected path(s).",
    "Current filesystem state will be backed up before rollback is applied.",
  ],
  conflicts: [],
  actions: [
    {
      id: "rollback-0",
      order: 0,
      kind: "restore_backup",
      description: "Restore alpha from backup snapshot of operation skill-op-1",
      sourcePath: "/data/backups/skill-op-1/snapshots/000000",
      targetPath: "/data/shared/skills/alpha",
      expectedContentHash: "sha256:current-alpha",
    },
    {
      id: "rollback-1",
      order: 1,
      kind: "remove_created_path",
      description: "Remove extra created by operation skill-op-1",
      sourcePath: "/data/backups/skill-op-1/metadata.json",
      targetPath: "/data/shared/skills/extra",
      expectedContentHash: "sha256:current-extra",
    },
  ],
  canApply: true,
  createdAt: "2026-07-20T12:00:00Z",
  expiresAt: "2026-07-20T12:15:00Z",
};

describe("RollbackPlanDialog", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
  });

  it("renders backup source, affected paths, risks, and emits confirm when ready", async () => {
    const view = render(RollbackPlanDialog, {
      props: {
        open: true,
        operationId: "skill-op-1",
        plan: readyPlan,
        loading: false,
        applying: false,
        error: "",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    expect(within(dialog).getByText("Ready to restore")).toBeInTheDocument();
    expect(within(dialog).getByText("/data/backups/skill-op-1")).toBeInTheDocument();
    expect(within(dialog).getByText("/data/shared/skills/alpha")).toBeInTheDocument();
    expect(within(dialog).getByText("/data/shared/skills/extra")).toBeInTheDocument();
    expect(within(dialog).getByText(/Current filesystem state will be backed up/)).toBeInTheDocument();

    const confirmBtn = within(dialog).getByRole("button", { name: "Confirm rollback" });
    expect(confirmBtn).toBeEnabled();

    await fireEvent.click(confirmBtn);
    expect(view.emitted("confirm")).toEqual([["plan-rb-1"]]);
  });

  it("blocks confirmation and displays conflict details when external modifications exist", async () => {
    const conflictedPlan: SkillPlan = {
      ...readyPlan,
      canApply: false,
      conflicts: [
        {
          code: "external_modification",
          message: "Target path was modified after operation skill-op-1 completed (content changed externally)",
          path: "/data/shared/skills/alpha",
        },
      ],
    };

    render(RollbackPlanDialog, {
      props: {
        open: true,
        operationId: "skill-op-1",
        plan: conflictedPlan,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    expect(within(dialog).getByText("Blocked by external changes")).toBeInTheDocument();
    expect(within(dialog).getByText("External modification conflicts")).toBeInTheDocument();
    expect(within(dialog).getByText(/Target path was modified after operation skill-op-1/)).toBeInTheDocument();

    const confirmBtn = within(dialog).getByRole("button", { name: "Confirm rollback" });
    expect(confirmBtn).toBeDisabled();
  });

  it("shows error alert when rollback plan creation or execution fails", async () => {
    render(RollbackPlanDialog, {
      props: {
        open: true,
        operationId: "skill-op-1",
        plan: null,
        error: "Operation has no available backup for rollback",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "Confirm manual rollback" });
    expect(within(dialog).getByRole("alert")).toHaveTextContent("Operation has no available backup for rollback");
    expect(within(dialog).getByRole("button", { name: "Confirm rollback" })).toBeDisabled();
  });
});
