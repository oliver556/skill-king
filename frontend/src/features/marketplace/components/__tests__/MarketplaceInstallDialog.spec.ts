import { fireEvent, screen, waitFor } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import MarketplaceInstallDialog from "../MarketplaceInstallDialog.vue";

const mocks = vi.hoisted(() => ({
  intentPending: { value: false },
  planPending: { value: false },
  applyPending: { value: false },
  createIntent: vi.fn(),
  createPlan: vi.fn(),
  applyPlan: vi.fn(),
}));

vi.mock("../../queries", () => ({
  useCreateMarketplaceInstallIntentMutation: () => ({ isPending: mocks.intentPending, mutateAsync: mocks.createIntent }),
  useCreateMarketplaceInstallPlanMutation: () => ({ isPending: mocks.planPending, mutateAsync: mocks.createPlan }),
}));

vi.mock("@/features/assets/skills/mutations", () => ({
  useApplyPlanMutation: () => ({ isPending: mocks.applyPending, mutateAsync: mocks.applyPlan }),
}));

const intent = {
  intent: {
    id: "intent-1",
    catalogSource: "skills.sh" as const,
    catalogItemId: "skillssh:acme/skills:reviewer",
    repository: "acme/skills",
    revision: "0123456789abcdef0123456789abcdef01234567",
    sourcePath: "skills/reviewer",
    contentHash: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
    expiresAt: "2026-07-17T10:15:00Z",
  },
  targets: [
    { harness: "codex" as const, scope: "user" as const, default: true },
    { harness: "claude_code" as const, scope: "user" as const, default: true },
  ],
};

const plan = {
  id: "plan-1",
  skillId: "local-reviewer",
  kind: "marketplace_install" as const,
  status: "draft" as const,
  snapshotId: "snapshot-1",
  planHash: "sha256:plan",
  sourcePath: "/data/plans/staged",
  targetPath: "/data/shared/skills/reviewer",
  expectedContentHash: "canonical-hash",
  risks: ["writes a new canonical Skill directory"],
  conflicts: [],
  actions: [{
    id: "action-1",
    order: 0,
    kind: "copy_directory",
    description: "Copy marketplace Skill into canonical inventory",
    sourcePath: "/data/plans/staged",
    targetPath: "/data/shared/skills/reviewer",
    expectedContentHash: "canonical-hash",
  }],
  canApply: true,
  createdAt: "2026-07-17T10:00:00Z",
  expiresAt: "2026-07-17T10:15:00Z",
};

describe("MarketplaceInstallDialog", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.createIntent.mockResolvedValue(intent);
    mocks.createPlan.mockResolvedValue(plan);
    mocks.applyPlan.mockResolvedValue({ applied: true });
  });

  it("reviews selected Harness targets before applying", async () => {
    const rendered = render(MarketplaceInstallDialog, {
      props: { open: true, itemId: intent.intent.catalogItemId },
    });

    expect(await screen.findByText(intent.intent.contentHash)).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Codex" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Claude Code" })).toBeChecked();

    await fireEvent.click(screen.getByRole("button", { name: "Review Plan" }));
    expect(mocks.createPlan).toHaveBeenCalledWith({
      intentId: "intent-1",
      request: { targets: [{ harness: "codex", scope: "user" }, { harness: "claude_code", scope: "user" }] },
    });
    expect(await screen.findByText("Copy marketplace Skill into canonical inventory")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "Apply installation" }));
    await waitFor(() => expect(mocks.applyPlan).toHaveBeenCalledWith("plan-1"));
    expect(rendered.emitted("installed")).toEqual([["local-reviewer"]]);
  });
});
