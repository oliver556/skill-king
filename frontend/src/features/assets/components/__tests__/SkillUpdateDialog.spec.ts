import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin } from "@/i18n";
import type { SkillPlanDto } from "../../skills/plans";
import SkillUpdateDialog from "../SkillUpdateDialog.vue";

const plan = {
  id: "plan-update",
  skillId: "reviewer",
  kind: "update",
  status: "draft",
  snapshotId: "snapshot-1",
  planHash: "sha256:plan",
  sourcePath: "/plans/update",
  targetPath: "/skills/reviewer",
  expectedContentHash: "sha256:local",
  risks: [],
  conflicts: [],
  actions: [],
  canApply: true,
  createdAt: "2026-07-17T00:00:00Z",
  expiresAt: "2026-07-17T00:15:00Z",
  targetRevision: "0123456789abcdef",
  fileChanges: [{ path: "SKILL.md", kind: "modified" }],
} satisfies SkillPlanDto;

describe("SkillUpdateDialog", () => {
  it("shows changed files and emits an apply decision", async () => {
    const apply = vi.fn();
    render(SkillUpdateDialog, {
      props: { plan, onApply: apply },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(await screen.findByRole("dialog", { name: "Review Skill update" })).toBeInTheDocument();
    expect(screen.getByText("SKILL.md")).toBeInTheDocument();
    expect(screen.getByText("SKILL.md").closest("ul")).toHaveClass("m-0", "list-none", "p-0");
    expect(screen.getByText("0123456789ab")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "Apply update" }));
    expect(apply).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Keep local and detach" })).not.toBeInTheDocument();
  });

  it("blocks conflicted merge and offers accepting upstream", async () => {
    const acceptUpstream = vi.fn();
    render(SkillUpdateDialog, {
      props: {
        plan: { ...plan, canApply: false, conflicts: [{ code: "update_conflict", message: "conflict", path: "/skills/reviewer/SKILL.md" }] },
        onAcceptUpstream: acceptUpstream,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(await screen.findByText("Conflicts detected")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Apply update" })).toBeDisabled();
    await fireEvent.click(screen.getByRole("button", { name: "Accept upstream" }));
    expect(acceptUpstream).toHaveBeenCalledOnce();
  });

  it("shows an unchanged result as up to date and disables applying", async () => {
    render(SkillUpdateDialog, {
      props: {
        plan: {
          ...plan,
          canApply: false,
          expectedContentHash: "sha256:current",
          resultContentHash: "sha256:current",
          fileChanges: [],
        },
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(await screen.findAllByText("Up to date")).toHaveLength(2);
    expect(screen.getByText("No upstream file changes were found.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Up to date" })).toBeDisabled();
    expect(screen.queryByRole("button", { name: "Apply update" })).not.toBeInTheDocument();
  });

  it.each([
    ["restore_upstream", "Restore latest upstream", "Restore upstream version"],
    ["reconnect_upstream", "Reconnect upstream", "Reconnect and overwrite local"],
    ["keep_local_detach", "Detach upstream", "Detach upstream"],
  ] as const)("reviews %s as a distinct lifecycle decision", async (strategy, title, action) => {
    render(SkillUpdateDialog, {
      props: {
        plan: {
          ...plan,
          updateStrategy: strategy,
          fileChanges: strategy === "keep_local_detach" ? [] : plan.fileChanges,
        },
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(await screen.findByRole("dialog", { name: title })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: action })).toBeEnabled();
    if (strategy !== "keep_local_detach") {
      expect(screen.getByText("Local content will be replaced after confirmation.")).toBeInTheDocument();
    }
  });

  it("offers restoring upstream when an up-to-date check finds local changes", async () => {
    const restoreUpstream = vi.fn();
    render(SkillUpdateDialog, {
      props: {
        plan: {
          ...plan,
          canApply: false,
          expectedContentHash: "sha256:local",
          resultContentHash: "sha256:local",
          incomingContentHash: "sha256:upstream",
          fileChanges: [],
        },
        onRestoreUpstream: restoreUpstream,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Restore latest upstream" }));
    expect(restoreUpstream).toHaveBeenCalledOnce();
  });
});
