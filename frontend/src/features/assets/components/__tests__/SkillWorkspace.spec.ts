import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { nextTick, shallowRef, toValue, type MaybeRefOrGetter } from "vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { SkillPlanDto } from "../../skills/plans";
import type { SkillDetailModel, SkillListView, SkillScanModel } from "../../skills/types";
import SkillWorkspace from "../SkillWorkspace.vue";

const mocks = vi.hoisted(() => ({
  managedData: undefined as ReturnType<typeof shallowRef<SkillScanModel | undefined>> | undefined,
  reviewData: undefined as ReturnType<typeof shallowRef<SkillScanModel | undefined>> | undefined,
  listPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  listIsError: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  listError: undefined as ReturnType<typeof shallowRef<Error | null>> | undefined,
  detailData: undefined as ReturnType<typeof shallowRef<SkillDetailModel | undefined>> | undefined,
  detailPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  detailIsError: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  detailError: undefined as ReturnType<typeof shallowRef<Error | null>> | undefined,
  scanPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  scanMutateAsync: vi.fn(),
  adoptPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  bindPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  unbindPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  copyPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  editPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  deletePending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  updatePending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  updateSourcePending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  applyPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  adoptMutateAsync: vi.fn(),
  bindMutateAsync: vi.fn(),
  unbindMutateAsync: vi.fn(),
  copyMutateAsync: vi.fn(),
  editMutateAsync: vi.fn(),
  deleteMutateAsync: vi.fn(),
  updateMutateAsync: vi.fn(),
  updateSourceMutateAsync: vi.fn(),
  applyMutateAsync: vi.fn(),
  listViews: [] as SkillListView[],
  detailId: undefined as MaybeRefOrGetter<string | null | undefined> | undefined,
  clientsData: undefined as ReturnType<typeof shallowRef> | undefined,
}));

vi.mock("@/features/clients/queries", () => ({
  useClientsQuery: () => ({ data: mocks.clientsData! }),
}));

vi.mock("../../skills/mutations", () => ({
  useCreateAdoptPlanMutation: () => ({ isPending: mocks.adoptPending!, mutateAsync: mocks.adoptMutateAsync }),
  useCreateBindPlanMutation: () => ({ isPending: mocks.bindPending!, mutateAsync: mocks.bindMutateAsync }),
  useCreateUnbindPlanMutation: () => ({ isPending: mocks.unbindPending!, mutateAsync: mocks.unbindMutateAsync }),
  useCreateCopyPlanMutation: () => ({ isPending: mocks.copyPending!, mutateAsync: mocks.copyMutateAsync }),
  useCreateEditPlanMutation: () => ({ isPending: mocks.editPending!, mutateAsync: mocks.editMutateAsync }),
  useCreateDeletePlanMutation: () => ({ isPending: mocks.deletePending!, mutateAsync: mocks.deleteMutateAsync }),
  useCreateUpdatePlanMutation: () => ({ isPending: mocks.updatePending!, mutateAsync: mocks.updateMutateAsync }),
  useUpdateSkillSourceMutation: () => ({ isPending: mocks.updateSourcePending!, mutateAsync: mocks.updateSourceMutateAsync }),
  useApplyPlanMutation: () => ({ isPending: mocks.applyPending!, mutateAsync: mocks.applyMutateAsync }),
}));

vi.mock("../../skills/queries", () => ({
  useSkillsQuery: (view: MaybeRefOrGetter<SkillListView>) => {
    const resolvedView = toValue(view);
    mocks.listViews.push(resolvedView);
    return {
      data: resolvedView === "managed" ? mocks.managedData! : mocks.reviewData!,
      isPending: mocks.listPending!,
      isError: mocks.listIsError!,
      error: mocks.listError!,
    };
  },
  useSkillDetailQuery: (id: MaybeRefOrGetter<string | null | undefined>) => {
    mocks.detailId = id;
    return {
      data: mocks.detailData!,
      isPending: mocks.detailPending!,
      isError: mocks.detailIsError!,
      error: mocks.detailError!,
    };
  },
  useScanSkillsMutation: () => ({
    isPending: mocks.scanPending!,
    mutateAsync: mocks.scanMutateAsync,
  }),
}));

vi.mock("vue-router", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

const scan: SkillScanModel = {
  snapshotId: "snapshot-1",
  scannedAt: "2026-07-15T08:00:00Z",
  sourceGroups: [
    {
      source: { id: "shared", kind: "canonical", name: "Shared" },
      skills: [
        {
          id: "real-skill",
          name: "real-skill",
          description: "From API",
          workflowState: "in_use",
          managementState: "managed",
          availabilityState: "direct",
          sourceId: "shared",
          contentHash: "sha256:real",
          provenance: { kind: "local_unknown", sourcePath: "/srv/skills/real-skill" },
          bindings: [
            {
              harness: "codex",
              scope: "user",
              bindingState: "direct_enabled",
              availabilityState: "direct",
              targetPath: "/home/test/.agents/skills/real-skill",
              observationIds: [],
            },
          ],
        },
      ],
    },
  ],
  diagnostics: [],
};

const detail: SkillDetailModel = {
  ...scan.sourceGroups[0]!.skills[0]!,
  source: scan.sourceGroups[0]!.source,
  document: { path: "/srv/skills/real-skill/SKILL.md", raw: "# Real document", parsed: true },
  physicalLocations: [],
  discoveryObservations: [],
  diagnostics: [],
};

const plan: SkillPlanDto = {
  id: "plan-1",
  skillId: "real-skill",
  kind: "adopt",
  status: "draft",
  snapshotId: "snapshot-1",
  planHash: "sha256:plan",
  sourcePath: "/home/test/.agents/skills/real-skill",
  targetPath: "/srv/skills/real-skill",
  expectedContentHash: "sha256:real",
  risks: [],
  conflicts: [],
  actions: [],
  canApply: true,
  createdAt: "2026-07-15T08:00:00Z",
  expiresAt: "2026-07-15T08:15:00Z",
};

describe("SkillWorkspace queries", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.managedData = shallowRef(scan);
    mocks.reviewData = shallowRef(scan);
    mocks.clientsData = shallowRef({
      clients: [
        { id: "codex", name: "Codex", installed: true, detectedAt: "2026-07-17T00:00:00Z", installations: [] },
      ],
    });
    mocks.listViews = [];
    mocks.listPending = shallowRef(false);
    mocks.listIsError = shallowRef(false);
    mocks.listError = shallowRef<Error | null>(null);
    mocks.detailData = shallowRef<SkillDetailModel>();
    mocks.detailPending = shallowRef(true);
    mocks.detailIsError = shallowRef(false);
    mocks.detailError = shallowRef<Error | null>(null);
    mocks.scanPending = shallowRef(false);
    mocks.adoptPending = shallowRef(false);
    mocks.bindPending = shallowRef(false);
    mocks.unbindPending = shallowRef(false);
    mocks.copyPending = shallowRef(false);
    mocks.editPending = shallowRef(false);
    mocks.deletePending = shallowRef(false);
    mocks.updatePending = shallowRef(false);
    mocks.updateSourcePending = shallowRef(false);
    mocks.applyPending = shallowRef(false);
    mocks.scanMutateAsync.mockReset();
    mocks.adoptMutateAsync.mockReset();
    mocks.bindMutateAsync.mockReset();
    mocks.unbindMutateAsync.mockReset();
    mocks.copyMutateAsync.mockReset();
    mocks.editMutateAsync.mockReset();
    mocks.deleteMutateAsync.mockReset();
    mocks.updateMutateAsync.mockReset();
    mocks.updateSourceMutateAsync.mockReset();
    mocks.applyMutateAsync.mockReset();
  });

  it("opens an exact managed Skill requested by route", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;

    render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false, requestedSkillId: "real-skill" },
    });

    await waitFor(() => expect(toValue(mocks.detailId!)).toBe("real-skill"));
    expect(await screen.findByRole("heading", { level: 2, name: "real-skill" })).toBeInTheDocument();
    expect(screen.getByText("Real document")).toBeInTheDocument();
  });

  it("opens an exact review candidate requested by route", async () => {
    mocks.managedData!.value = { ...scan, sourceGroups: [] };
    mocks.detailData!.value = { ...detail, managementState: "candidate", workflowState: "needs_review" };
    mocks.detailPending!.value = false;

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false, requestedSkillId: "real-skill" },
    });

    await waitFor(() => expect(toValue(mocks.detailId!)).toBe("real-skill"));
    expect(await screen.findByRole("heading", { level: 2, name: "real-skill" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Adopt Skill" })).toBeInTheDocument();
  });

  it("maps workspace state to the real list query view", async () => {
    const { rerender } = render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false },
    });

    expect(mocks.listViews).toEqual(["managed", "review"]);
    expect(screen.getByText("real-skill")).toBeInTheDocument();
    expect(screen.queryByText("finesse-ui")).not.toBeInTheDocument();

    await rerender({ state: "review", importRequested: false });
    expect(screen.getByText("real-skill")).toBeInTheDocument();
  });

  it("shows both real inventory counts regardless of active state", () => {
    const reviewSkill = {
      ...scan.sourceGroups[0]!.skills[0]!,
      id: "review-skill",
      name: "review-skill",
      workflowState: "needs_review" as const,
      managementState: "candidate" as const,
    };
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{ ...scan.sourceGroups[0]!, skills: [reviewSkill, { ...reviewSkill, id: "review-skill-2", name: "review-skill-2" }] }],
    };

    render(SkillWorkspace, { props: { state: "review", importRequested: false } });

    expect(screen.getByRole("button", { name: "In use 1" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Needs review 2" })).toBeInTheDocument();
  });

  it("uses all-state labels and an icon-only delete action in the bulk toolbar", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");

    render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false },
      global: { plugins: [createLocalePlugin()] },
    });

    await fireEvent.click(screen.getByRole("checkbox", { name: "选择 real-skill" }));

    const toolbar = screen.getByRole("toolbar", { name: "已选择 1 个" });
    expect(within(toolbar).getByRole("button", { name: "全部启用" })).toBeInTheDocument();
    expect(within(toolbar).getByRole("button", { name: "全部停用" })).toBeInTheDocument();
    const deleteButton = within(toolbar).getByRole("button", { name: "删除所选" });
    expect(deleteButton.querySelector("svg")).toBeInTheDocument();
    expect(deleteButton).not.toHaveTextContent(/移除|删除/);
  });

  it("does not render a fake folder action for a source without a real opener", () => {
    render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false },
    });

    expect(screen.queryByRole("button", { name: "Open folder" })).not.toBeInTheDocument();
  });

  it("sorts source groups and Skills alphabetically by default", () => {
		const baseSkill = {
			...scan.sourceGroups[0]!.skills[0]!,
			managementState: "candidate" as const,
			workflowState: "needs_review" as const,
		};
		mocks.reviewData!.value = {
			...scan,
			sourceGroups: [
				{
					source: {
						id: "zeta",
						kind: "external",
						name: "Zeta source",
						repositoryUrl: "https://github.com/example/zeta",
						repositoryLabel: "Zeta source",
					},
					skills: [
						{ ...baseSkill, id: "zulu", name: "zulu", sourceId: "zeta" },
						{ ...baseSkill, id: "alpha", name: "alpha", sourceId: "zeta" },
					],
				},
				{
					source: {
						id: "alpha-source",
						kind: "external",
						name: "Alpha source",
						repositoryUrl: "https://github.com/example/alpha",
						repositoryLabel: "Alpha source",
					},
					skills: [{ ...baseSkill, id: "beta", name: "beta", sourceId: "alpha-source" }],
				},
			],
		};

		render(SkillWorkspace, { props: { state: "review", importRequested: false } });

		const sourceNames = screen.getAllByRole("heading", { level: 2 })
			.map((heading) => heading.textContent?.trim())
			.filter((name) => name === "Alpha source" || name === "Zeta source");
		expect(sourceNames).toEqual(["Alpha source", "Zeta source"]);
		const skillNames = screen.getAllByRole("heading", { level: 3 })
			.map((heading) => heading.textContent)
			.filter((name) => name === "alpha" || name === "beta" || name === "zulu");
		expect(skillNames).toEqual(["beta", "alpha", "zulu"]);
	});

  it("shows every discovered candidate in the needs-review count", () => {
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{
          ...scan.sourceGroups[0]!.skills[0]!,
          workflowState: "needs_review",
          managementState: "candidate",
        }],
      }],
    };

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
    });

    expect(screen.getByText("1 waiting for review")).toBeInTheDocument();
  });

  it("shows the existing skeleton only while the detail query is pending", async () => {
    const { container } = render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false },
    });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    expect(toValue(mocks.detailId!)).toBe("real-skill");
    await waitFor(() => {
      expect(container.querySelector('[data-slot="skill-detail-skeleton"]')).toBeInTheDocument();
    });

    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    await nextTick();

    expect(await screen.findByRole("heading", { level: 2, name: "real-skill" })).toBeInTheDocument();
    expect(container.querySelector('[data-slot="skill-detail-skeleton"]')).not.toBeInTheDocument();
    expect(screen.getByText("Real document")).toBeInTheDocument();
  });

  it("shows detail query failures through the existing toast", async () => {
    render(SkillWorkspace, {
      props: { state: "in-use", importRequested: false },
    });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    mocks.detailPending!.value = false;
    mocks.detailIsError!.value = true;
    mocks.detailError!.value = new Error("Skill detail unavailable");
    await nextTick();

    await waitFor(() => {
      expect(screen.getByText("Skill detail unavailable").closest("[data-tone]"))
        .toHaveAttribute("data-tone", "error");
    });
  });

  it("shows list loading instead of the empty state while the query is pending", () => {
    mocks.reviewData!.value = undefined;
    mocks.listPending!.value = true;

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
    });

    expect(screen.getByRole("status")).toHaveTextContent("Loading local Skills");
    expect(screen.queryByText("No Skills need review")).not.toBeInTheDocument();
  });

  it("shows the list error instead of the empty state when the query fails", () => {
    mocks.reviewData!.value = undefined;
    mocks.listIsError!.value = true;
    mocks.listError!.value = new Error("Network unavailable");

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
    });

    expect(screen.getByRole("alert")).toHaveTextContent("Could not load local Skills");
    expect(screen.getByRole("alert")).toHaveTextContent("Network unavailable");
    expect(screen.queryByText("No Skills need review")).not.toBeInTheDocument();
  });

  it("runs discovery through the scan mutation", async () => {
    mocks.reviewData!.value = { ...scan, sourceGroups: [] };
    mocks.scanMutateAsync.mockResolvedValue(scan);

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
    });

    await fireEvent.click(screen.getByRole("button", { name: "Run discovery" }));

    expect(mocks.scanMutateAsync).toHaveBeenCalledOnce();
    expect(screen.getByRole("status")).toHaveTextContent("Discovery started");
  });

  it("shows scan failures through the existing toast feedback", async () => {
    mocks.reviewData!.value = { ...scan, sourceGroups: [] };
    mocks.scanMutateAsync.mockRejectedValue(new Error("Discovery failed"));

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
    });

    await fireEvent.click(screen.getByRole("button", { name: "Run discovery" }));

    await waitFor(() => {
      expect(screen.getByRole("alert")).toHaveTextContent("Discovery failed");
    });
  });

  it("adopts a local-unknown candidate without asking for source input", async () => {
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{
          ...scan.sourceGroups[0]!.skills[0]!,
          managementState: "candidate",
          workflowState: "needs_review",
        }],
      }],
    };
    mocks.detailData!.value = {
      ...detail,
      managementState: "candidate",
      workflowState: "needs_review",
    };
    mocks.detailPending!.value = false;
    mocks.adoptMutateAsync.mockResolvedValue(plan);
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "review", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Adopt Skill" }));

    expect(mocks.adoptMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real" },
    });
    await waitFor(() => {
      expect(mocks.applyMutateAsync).toHaveBeenCalledWith({ planId: "plan-1", skipBackup: true });
      expect(screen.queryByRole("dialog", { name: "Review adopt Plan" })).not.toBeInTheDocument();
      expect(screen.getByRole("status")).toHaveTextContent("Adopted real-skill");
    });
  });

  it("adopts a candidate with authoritative repository evidence directly", async () => {
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{ ...scan.sourceGroups[0]!.skills[0]!, managementState: "candidate", workflowState: "needs_review" }],
      }],
    };
    mocks.detailData!.value = {
      ...detail,
      managementState: "candidate",
      workflowState: "needs_review",
      provenance: {
        kind: "github",
        repositoryId: "github:obra/superpowers",
        repositoryLabel: "obra/superpowers",
        repositoryUrl: "https://github.com/obra/superpowers",
        revision: "main",
        sourcePath: "skills/real-skill",
      },
    };
    mocks.detailPending!.value = false;
    mocks.adoptMutateAsync.mockResolvedValue(plan);
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "review", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Adopt Skill" }));

    expect(mocks.adoptMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real" },
    });
  });

  it("shows a localized message when direct adoption cannot reach the backend", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{ ...scan.sourceGroups[0]!.skills[0]!, managementState: "candidate" }],
      }],
    };
    mocks.detailData!.value = { ...detail, managementState: "candidate" };
    mocks.detailPending!.value = false;
    mocks.adoptMutateAsync.mockResolvedValue(plan);
    mocks.applyMutateAsync.mockRejectedValue(new TypeError("Failed to fetch"));

    render(SkillWorkspace, {
      props: { state: "review", importRequested: false },
      global: { plugins: [createLocalePlugin()] },
    });

    await fireEvent.click(screen.getByRole("button", { name: "打开 real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "采纳 Skill" }));

    await waitFor(() => {
      expect(screen.getByText("无法采纳 Skill")).toBeInTheDocument();
    });
    expect(screen.queryByText("Failed to fetch")).not.toBeInTheDocument();
  });

  it("creates and applies an unbind Plan while keeping Skill details open", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    mocks.unbindMutateAsync.mockResolvedValue({ ...plan, kind: "unbind" });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Disable Codex (user)" }));

    expect(mocks.unbindMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: {
        harness: "codex",
        scope: "user",
        expectedContentHash: "sha256:real",
      },
    });
    await waitFor(() => {
      expect(mocks.applyMutateAsync).toHaveBeenCalledWith("plan-1");
      expect(screen.getByRole("heading", { level: 2, name: "real-skill" })).toBeInTheDocument();
      expect(screen.queryByRole("dialog", { name: "Review unbind Plan" })).not.toBeInTheDocument();
    });
  });

  it("creates and applies a bind Plan while keeping Skill details open", async () => {
		mocks.clientsData!.value = {
			clients: [
				{ id: "claude_code", name: "Claude Code", installed: true, detectedAt: "2026-07-17T00:00:00Z", installations: [] },
			],
		};
    mocks.detailData!.value = {
      ...detail,
      bindings: [{
        ...detail.bindings[0]!,
        harness: "claude_code",
        bindingState: "disabled",
        availabilityState: "indirect",
      }],
    };
    mocks.detailPending!.value = false;
    mocks.bindMutateAsync.mockResolvedValue({ ...plan, kind: "bind" });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Enable Claude Code (user)" }));

    expect(mocks.bindMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: {
        harness: "claude_code",
        scope: "user",
        expectedContentHash: "sha256:real",
      },
    });
    await waitFor(() => {
      expect(mocks.applyMutateAsync).toHaveBeenCalledWith("plan-1");
      expect(screen.getByRole("heading", { level: 2, name: "real-skill" })).toBeInTheDocument();
      expect(screen.queryByRole("dialog", { name: "Review bind Plan" })).not.toBeInTheDocument();
    });
  });

  it("creates and applies an edit Plan for a managed Skill", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    mocks.editMutateAsync.mockResolvedValue({ ...plan, kind: "edit", id: "plan-edit" });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Edit SKILL.md" }));
    await fireEvent.update(screen.getByRole("textbox", { name: "SKILL.md content" }), "---\nname: real-skill\n---\nupdated\n");
    await fireEvent.click(screen.getByRole("button", { name: "Save changes" }));

    expect(mocks.editMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real", documentRaw: "---\nname: real-skill\n---\nupdated\n" },
    });
    await waitFor(() => expect(mocks.applyMutateAsync).toHaveBeenCalledWith("plan-edit"));
  });

  it("confirms and applies deletion for a managed Skill", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    mocks.deleteMutateAsync.mockResolvedValue({ ...plan, kind: "delete", id: "plan-delete" });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Delete Skill" }));
    await fireEvent.click(within(screen.getByRole("alertdialog", { name: "Delete real-skill?" })).getByRole("button", { name: "直接删除（不备份）" }));

    await waitFor(() => expect(mocks.deleteMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real" },
    }));
    await waitFor(() => expect(mocks.applyMutateAsync).toHaveBeenCalledWith({ planId: "plan-delete", skipBackup: true }));
    expect(screen.queryByRole("heading", { level: 2, name: "real-skill" })).not.toBeInTheDocument();
  });

  it("copies a Plugin Component as an independent Skill", async () => {
    mocks.detailData!.value = { ...detail, managementState: "plugin_component" };
    mocks.detailPending!.value = false;
    mocks.copyMutateAsync.mockResolvedValue({ ...plan, kind: "copy", id: "plan-copy" });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Copy as independent Skill" }));

    expect(mocks.copyMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real" },
    });
    await waitFor(() => expect(mocks.applyMutateAsync).toHaveBeenCalledWith("plan-copy"));
  });

  it("reviews and applies a tracked upstream update", async () => {
    mocks.detailData!.value = { ...detail, upstreamState: "tracked", customizationState: "modified" };
    mocks.detailPending!.value = false;
    mocks.updateMutateAsync.mockResolvedValue({
      ...plan,
      kind: "update",
      id: "plan-update",
      targetRevision: "revision-2",
      fileChanges: [{ path: "SKILL.md", kind: "modified" }],
    });
    mocks.applyMutateAsync.mockResolvedValue({ applied: true });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Check updates" }));

    expect(mocks.updateMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real", strategy: "merge" },
    });
    await fireEvent.click(await screen.findByRole("button", { name: "Apply update" }));
    await waitFor(() => expect(mocks.applyMutateAsync).toHaveBeenCalledWith("plan-update"));
  });

  it.each([
    ["tracked", "modified", "Restore latest upstream", "restore_upstream"],
    ["tracked", "clean", "Detach upstream", "keep_local_detach"],
    ["detached", "modified", "Reconnect and restore latest upstream", "reconnect_upstream"],
  ] as const)("creates the %s/%s lifecycle Plan from detail", async (upstreamState, customizationState, button, strategy) => {
    mocks.detailData!.value = { ...detail, upstreamState, customizationState, provenance: { kind: "github", repositoryUrl: "https://github.com/acme/skills" } };
    mocks.detailPending!.value = false;
    mocks.updateMutateAsync.mockResolvedValue({
      ...plan,
      kind: "update",
      id: `plan-${strategy}`,
      updateStrategy: strategy,
      resultContentHash: strategy === "keep_local_detach" ? "sha256:real" : "sha256:upstream",
      incomingContentHash: strategy === "keep_local_detach" ? undefined : "sha256:upstream",
      targetRevision: strategy === "keep_local_detach" ? undefined : "revision-latest",
    });

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: button }));

    expect(mocks.updateMutateAsync).toHaveBeenCalledWith({
      skillId: "real-skill",
      request: { expectedContentHash: "sha256:real", strategy },
    });
  });

  it("shows a user-facing adoption error instead of a backend error", async () => {
    mocks.reviewData!.value = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{ ...scan.sourceGroups[0]!.skills[0]!, managementState: "candidate" }],
      }],
    };
    mocks.detailData!.value = { ...detail, managementState: "candidate" };
    mocks.detailPending!.value = false;
    mocks.adoptMutateAsync.mockRejectedValue(new Error("Candidate changed since scan"));

    render(SkillWorkspace, { props: { state: "review", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Adopt Skill" }));

    await waitFor(() => {
      expect(screen.getByText("Could not adopt Skill").closest("[data-tone]"))
        .toHaveAttribute("data-tone", "error");
    });
    expect(screen.queryByRole("dialog", { name: /Review .* Plan/ })).not.toBeInTheDocument();
  });

  it("renders successful feedback as a success status", async () => {
    mocks.reviewData!.value = { ...scan, sourceGroups: [] };
    mocks.scanMutateAsync.mockResolvedValue(scan);
    render(SkillWorkspace, { props: { state: "review", importRequested: false } });

    await fireEvent.click(screen.getByRole("button", { name: "Run discovery" }));

    expect(screen.getByRole("status")).toHaveAttribute("data-tone", "success");
  });

  it("updates custom group and GitHub source attribution for a managed Skill", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    mocks.updateSourceMutateAsync.mockResolvedValue(detail);

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));

    const groupInput = await screen.findByPlaceholderText("输入分组名，例如：uking 套件 / 个人工作流");
    await fireEvent.update(groupInput, "个人工作流");
    await fireEvent.click(screen.getByRole("button", { name: "保存分组" }));

    await waitFor(() => {
      expect(mocks.updateSourceMutateAsync).toHaveBeenCalledWith({
        skillId: "real-skill",
        request: { mode: "group_only", customGroup: "个人工作流" },
      });
    });
    expect(screen.getByRole("status")).toHaveTextContent("已归入分组「个人工作流」");

    const repoInput = screen.getByPlaceholderText("粘贴 GitHub 仓库链接或 owner/repo（如 simple0926/app-logo-design）");
    await fireEvent.update(repoInput, "acme/skills");
    await fireEvent.click(screen.getByRole("button", { name: "绑定 GitHub" }));

    await waitFor(() => {
      expect(mocks.updateSourceMutateAsync).toHaveBeenCalledWith({
        skillId: "real-skill",
        request: { mode: "github", repositoryUrl: "acme/skills" },
      });
    });
    expect(screen.getByRole("status")).toHaveTextContent("已绑定 GitHub 来源");
  });

  it("shows error toast when updating Skill source attribution fails", async () => {
    mocks.detailData!.value = detail;
    mocks.detailPending!.value = false;
    mocks.updateSourceMutateAsync.mockRejectedValue(new Error("Invalid repository URL"));

    render(SkillWorkspace, { props: { state: "in-use", importRequested: false } });
    await fireEvent.click(screen.getByRole("button", { name: "Open real-skill" }));
    await fireEvent.click(await screen.findByRole("button", { name: "标记本地原创" }));

    await waitFor(() => {
      expect(mocks.updateSourceMutateAsync).toHaveBeenCalledWith({
        skillId: "real-skill",
        request: { mode: "local_custom" },
      });
      expect(screen.getByRole("alert")).toHaveTextContent("Invalid repository URL");
    });
  });
});
