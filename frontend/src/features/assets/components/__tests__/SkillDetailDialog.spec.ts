import { fireEvent, screen, within } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import type { SkillRecord } from "../../types";
import SkillDetailDialog from "../SkillDetailDialog.vue";
import SkillDetailSkeleton from "../SkillDetailSkeleton.vue";

const skill: SkillRecord = {
  id: "finesse-ui",
  name: "finesse-ui",
  description: "High-craft UI guidance.",
  sourceId: "shared",
  sourceName: "Shared store",
  repositoryLabel: "openai/skill-king",
  repositoryUrl: "https://github.com/openai/skill-king",
  provenance: {
    kind: "github",
    sourcePath: "skills/finesse-ui",
    sourceUrl: "https://github.com/openai/skill-king/tree/main/skills/finesse-ui",
  },
  badge: "Managed",
  badgeTone: "accent",
  managementState: "managed",
  contentHash: "sha256:finesse-ui",
  version: "1.0.0",
  harnesses: ["codex"],
  availabilityState: "direct",
  bindings: [
    {
      harness: "codex",
      scope: "user",
      availabilityState: "direct",
      bindingState: "direct_enabled",
      targetPath: "/home/test/.agents/skills/finesse-ui",
    },
    {
      harness: "claude_code",
      scope: "user",
      availabilityState: "indirect",
      bindingState: "drifted",
      targetPath: "/home/test/.claude/skills/finesse-ui",
    },
    {
      harness: "opencode",
      scope: "user",
      availabilityState: "none",
      bindingState: "deferred",
      targetPath: "/home/test/.config/opencode/skills/finesse-ui",
    },
    {
      harness: "openclaw",
      scope: "user",
      availabilityState: "none",
      bindingState: "deferred",
      targetPath: "/home/test/.openclaw/skills/finesse-ui",
    },
  ],
  updatedRank: 1,
  document: {
    path: "/srv/skills/finesse-ui/SKILL.md",
    raw: "# Real SKILL.md\n\nAudit before editing.",
    parsed: true,
  },
  physicalLocations: [
    {
      id: "physical-1",
      path: "/mnt/skills/finesse-ui",
      realPath: "/srv/skills/finesse-ui",
      entryType: "symlink",
      contentHash: "sha256:finesse-ui",
    },
    {
      id: "physical-2",
      path: "/home/test/.claude/skills/finesse-ui",
      realPath: "/srv/skills/finesse-ui",
      entryType: "symlink",
      contentHash: "sha256:finesse-ui",
    },
  ],
  discoveryObservations: [
    { id: "observation-1", physicalLocationId: "physical-1", harness: "codex", scope: "user", relation: "direct" },
    { id: "observation-2", physicalLocationId: "physical-2", harness: "claude_code", scope: "user", relation: "direct" },
    { id: "observation-3", physicalLocationId: "physical-2", harness: "opencode", scope: "user", relation: "compatible" },
  ],
};

describe("Skill detail business components", () => {
  it("renders separate safe links for the repository and exact Skill source", async () => {
    render(SkillDetailDialog, { props: { phase: "detail", skill } });

    const repository = await screen.findByRole("link", { name: "View repository" });
    const exactSource = screen.getByRole("link", { name: "View exact source" });
    expect(repository).toHaveAttribute("href", skill.repositoryUrl);
    expect(exactSource).toHaveAttribute("href", skill.provenance?.sourceUrl);
    expect(repository).toHaveTextContent("openai/skill-king");
    expect(repository).not.toHaveTextContent("https://github.com");
    expect(exactSource).toHaveTextContent("View Skill source");
    expect(exactSource).not.toHaveTextContent("https://github.com");
    for (const link of [repository, exactSource]) {
      expect(link).toHaveAttribute("target", "_blank");
      expect(link).toHaveAttribute("rel", "noreferrer noopener");
    }
    const header = repository.closest<HTMLElement>('[data-slot="app-dialog-header"]')!;
    expect(within(header).queryByRole("button", { name: "Open folder" })).not.toBeInTheDocument();
    const source = header.querySelector('[data-slot="skill-detail-source"]')!;
    const description = header.querySelector('[data-slot="skill-detail-description"]')!;
    expect(source.compareDocumentPosition(description) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(description).toHaveClass("w-full");
    expect(description).not.toHaveClass("max-w-[76ch]");
    expect(within(description as HTMLElement).getByText("Description")).toBeInTheDocument();
  });

  it("localizes the detail status and section labels", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    render(SkillDetailDialog, {
      props: { phase: "detail", skill: { ...skill, managementState: "candidate", badge: "Candidate" } },
      global: { plugins: [createLocalePlugin()] },
    });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(screen.getByText("待确认")).toBeInTheDocument();
    expect(screen.getByText("简介")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "位置" })).toBeInTheDocument();
    expect(screen.queryByText("Candidate")).not.toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Locations" })).not.toBeInTheDocument();
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
  });

  it("hides the exact Skill link when provenance has no source URL", async () => {
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, provenance: { kind: "github" } },
      },
    });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(screen.getByRole("link", { name: "View repository" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "View exact source" })).not.toBeInTheDocument();
  });

  it("renders the business skeleton independently from base Skeleton blocks", () => {
    const { container } = render(SkillDetailSkeleton);

    expect(container.querySelector('[data-slot="skill-detail-skeleton"]')).toBeInTheDocument();
    expect(container.querySelectorAll('[data-slot="skeleton"]')).toHaveLength(59);
  });

  it("switches from loading to detail content", async () => {
    const { container, rerender } = render(SkillDetailDialog, {
      props: { phase: "loading", skill },
    });

    expect(await screen.findByRole("dialog", { name: "Reading SKILL.md" })).toBeInTheDocument();
    expect(container.ownerDocument.querySelector('[data-slot="skill-detail-skeleton"]')).toBeInTheDocument();

    await rerender({ phase: "detail", skill });
    expect(await screen.findByRole("dialog", { name: "finesse-ui" })).toBeInTheDocument();
    expect(screen.getByText(/Audit before editing\./)).toBeInTheDocument();
    expect(screen.getAllByText("OpenClaw")).toHaveLength(1);
    expect(screen.getAllByText("Claude Code")).toHaveLength(2);
    expect(screen.queryByText("Deferred")).not.toBeInTheDocument();
    expect(screen.getByText("Skill King managed location")).toBeInTheDocument();
    expect(screen.getByText("/srv/skills/finesse-ui")).toBeInTheDocument();
    expect(screen.getByText("/mnt/skills/finesse-ui")).toBeInTheDocument();
    expect(screen.queryByText("/home/test/.agents/skills/finesse-ui")).not.toBeInTheDocument();
    expect(container.ownerDocument.body.textContent).not.toContain("/Users/jamison");
    expect(screen.queryByRole("button", { name: /OpenCode/ })).not.toBeInTheDocument();
  });

  it("exposes deletion only for a managed Skill", async () => {
		const requestDelete = vi.fn();
    const { unmount } = render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill,
			onDeleteRequest: requestDelete,
      },
    });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(screen.queryByRole("button", { name: "Remove from skill-king" })).not.toBeInTheDocument();
		await fireEvent.click(screen.getByRole("button", { name: "Delete Skill" }));
		expect(requestDelete).toHaveBeenCalledOnce();

		unmount();
		render(SkillDetailDialog, {
			props: { phase: "detail", skill: { ...skill, managementState: "plugin_component" } },
		});
		expect(screen.queryByRole("button", { name: "Delete Skill" })).not.toBeInTheDocument();
  });

  it("submits an adopt intent only for a candidate Skill", async () => {
    const adopt = vi.fn();
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, managementState: "candidate", badge: "Candidate" },
        onAdopt: adopt,
      },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Adopt Skill" }));

    expect(adopt).toHaveBeenCalledOnce();
  });

  it("shows discovered Harness paths by default without exposing the symlink target", async () => {
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, managementState: "candidate", badge: "Candidate" },
      },
    });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(screen.getByText("3/6 discovered")).toBeInTheDocument();
    const harnesses = Array.from(
      document.querySelectorAll<HTMLElement>("[data-harness]"),
      (element) => element.dataset.harness,
    );
    expect(harnesses).toEqual(["codex", "claude_code", "cursor", "opencode", "openclaw", "antigravity"]);
    expect(screen.queryByText("/srv/skills/finesse-ui")).not.toBeInTheDocument();
    expect(screen.getByText("/mnt/skills/finesse-ui")).toBeInTheDocument();
    expect(screen.getByText("/home/test/.claude/skills/finesse-ui")).toBeInTheDocument();
    expect(screen.queryByText("Harness bindings")).not.toBeInTheDocument();
    expect(screen.queryByText("1/5 enabled")).not.toBeInTheDocument();
    expect(screen.queryByText("/home/test/.agents/skills/finesse-ui")).not.toBeInTheDocument();
  });

  it("keeps SKILL.md visible with internal scrolling and no collapse control", async () => {
    const { container } = render(SkillDetailDialog, { props: { phase: "detail", skill } });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(container.ownerDocument.querySelector('[data-slot="skill-detail-primary"]')).toHaveClass("h-[430px]");
    expect(screen.getByText(/Audit before editing\./)).toBeInTheDocument();
    expect(container.ownerDocument.querySelector('[data-slot="skill-document-scroll"]')).toHaveClass("overflow-y-auto");
    expect(screen.getByRole("button", { name: "Read SKILL.md full screen" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Collapse SKILL.md" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Expand SKILL.md" })).not.toBeInTheDocument();
  });

  it("uses the full dialog width in full-screen reading mode", async () => {
    const { container } = render(SkillDetailDialog, { props: { phase: "detail", skill } });

    await fireEvent.click(await screen.findByRole("button", { name: "Read SKILL.md full screen" }));

    const primary = container.ownerDocument.querySelector('[data-slot="skill-detail-primary"]');
    expect(primary).toHaveClass("block", "h-full");
    expect(primary).not.toHaveClass("grid-cols-[minmax(0,1fr)_350px]");
  });

  it("forwards a typed Harness binding request", async () => {
    const bindingRequest = vi.fn();
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill,
        onBindingRequest: bindingRequest,
      },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Disable Codex (user)" }));

    expect(bindingRequest).toHaveBeenCalledWith({
      kind: "unbind",
      harness: "codex",
      scope: "user",
    });
  });

  it("does not expose Plan actions for a Plugin component", async () => {
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, managementState: "plugin_component" },
      },
    });

    await screen.findByRole("dialog", { name: "finesse-ui" });
    expect(screen.queryByRole("button", { name: "Adopt Skill" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Disable/ })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Copy as independent Skill" })).toBeInTheDocument();
  });

  it("offers tracked lifecycle actions according to local customization", async () => {
    const checkUpdate = vi.fn();
    const restoreUpstream = vi.fn();
    const detachUpstream = vi.fn();
    const { rerender } = render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, upstreamState: "tracked", customizationState: "clean" },
        onCheckUpdate: checkUpdate,
        onRestoreUpstream: restoreUpstream,
        onDetachUpstream: detachUpstream,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Check updates" }));
    await fireEvent.click(screen.getByRole("button", { name: "Detach upstream" }));
    expect(checkUpdate).toHaveBeenCalledOnce();
    expect(detachUpstream).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Restore latest upstream" })).not.toBeInTheDocument();

    await rerender({
      phase: "detail",
      skill: { ...skill, upstreamState: "tracked", customizationState: "modified" },
    });
    await fireEvent.click(screen.getByRole("button", { name: "Restore latest upstream" }));
    expect(restoreUpstream).toHaveBeenCalledOnce();
  });

  it("offers reconnect only for detached Skills with a known repository", async () => {
    const reconnectUpstream = vi.fn();
    render(SkillDetailDialog, {
      props: {
        phase: "detail",
        skill: { ...skill, upstreamState: "detached", customizationState: "modified" },
        onReconnectUpstream: reconnectUpstream,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Reconnect and restore latest upstream" }));
    expect(reconnectUpstream).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Check updates" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Detach upstream" })).not.toBeInTheDocument();
  });
});
