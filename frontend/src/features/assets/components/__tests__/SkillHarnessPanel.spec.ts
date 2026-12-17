import { fireEvent, screen, within } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { SkillRecord } from "../../types";
import SkillHarnessPanel from "../SkillHarnessPanel.vue";

const clients = {
  codex: true,
  claude_code: true,
  cursor: true,
  opencode: true,
  openclaw: false,
  antigravity: true,
} as const;

const skill: SkillRecord = {
  id: "managed-skill",
  name: "managed-skill",
  description: "Managed Skill.",
  sourceId: "shared",
  sourceName: "Shared",
  badge: "Managed",
  badgeTone: "accent",
  managementState: "managed",
  contentHash: "sha256:managed",
  harnesses: ["codex"],
  bindings: [
    {
      harness: "codex",
      scope: "repo",
      availabilityState: "direct",
      bindingState: "direct_enabled",
      targetPath: "/repo/.agents/skills/managed-skill",
    },
    {
      harness: "claude_code",
      scope: "user",
      availabilityState: "indirect",
      bindingState: "disabled",
      targetPath: "/home/test/.claude/skills/managed-skill",
    },
    {
      harness: "cursor",
      scope: "user",
      availabilityState: "direct",
      bindingState: "deferred",
      targetPath: "/home/test/.cursor/skills/managed-skill",
    },
  ],
  updatedRank: 1,
};

function getHarnessRow(name: string): HTMLElement {
  const row = screen.getByText(name).closest<HTMLElement>("[data-state]");
  if (!row) throw new Error(`Harness row not found: ${name}`);
  return row;
}

describe("SkillHarnessPanel binding requests", () => {
  afterEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
  });

  it("keeps a managed direct binding enabled and green", () => {
    render(SkillHarnessPanel, { props: { skill, clients } });

    const codex = getHarnessRow("Codex");
    expect(codex).toHaveAttribute("data-state", "enabled");
    expect(within(codex).getByLabelText("Codex · Enabled")).toHaveAttribute("data-state", "enabled");
    expect(screen.getByLabelText("Claude Code · Detected, ready to enable")).toHaveAttribute("data-state", "available");
    expect(screen.getByLabelText("OpenCode · Unavailable")).toHaveAttribute("data-state", "unavailable");
    expect(within(codex).queryByText("Enabled")).not.toBeInTheDocument();
    expect(within(codex).queryByText("direct_enabled")).not.toBeInTheDocument();
    expect(within(codex).getByTestId("client-state-indicator")).toHaveAttribute("data-state", "enabled");
    expect(screen.getByText("1/6 enabled")).toBeInTheDocument();
  });

  it("requests unbind for a directly enabled row", async () => {
    const request = vi.fn();
    render(SkillHarnessPanel, { props: { skill, clients, onBindingRequest: request } });

    await fireEvent.click(screen.getByRole("button", { name: "Disable Codex (repo)" }));

    expect(request).toHaveBeenCalledWith({ kind: "unbind", harness: "codex", scope: "repo" });
  });

  it("requests bind for an available disabled row", async () => {
    const request = vi.fn();
    render(SkillHarnessPanel, { props: { skill, clients, onBindingRequest: request } });

    const row = getHarnessRow("Claude Code");
    await fireEvent.click(within(row).getByRole("button", { name: "Enable Claude Code (user)" }));

    expect(request).toHaveBeenCalledWith({ kind: "bind", harness: "claude_code", scope: "user" });
  });

  it("does not offer bind for a disabled legacy REPO row", () => {
    render(SkillHarnessPanel, {
      props: {
        skill: {
          ...skill,
          bindings: [{ ...skill.bindings![0]!, bindingState: "disabled", availabilityState: "none" }],
        },
        clients,
      },
    });

    expect(screen.queryByRole("button", { name: "Enable Codex (repo)" })).not.toBeInTheDocument();
  });

  it("defaults a missing binding scope to user", async () => {
    const request = vi.fn();
    const skillWithoutScope = {
      ...skill,
      bindings: [{ ...skill.bindings![1]!, scope: undefined }],
    } as unknown as SkillRecord;
    render(SkillHarnessPanel, { props: { skill: skillWithoutScope, clients, onBindingRequest: request } });

    const row = getHarnessRow("Claude Code");
    await fireEvent.click(within(row).getByRole("button", { name: "Enable Claude Code (user)" }));

    expect(request).toHaveBeenCalledWith({ kind: "bind", harness: "claude_code", scope: "user" });
  });

  it("offers enable from client presence even when the Skill is absent from the Harness directory", () => {
    const skillWithoutTarget: SkillRecord = {
      ...skill,
      harnesses: [],
      bindings: [{
        harness: "codex",
        scope: "user",
        availabilityState: "none",
        bindingState: "disabled",
        targetPath: "/home/test/.agents/skills/managed-skill",
      }],
    };
    render(SkillHarnessPanel, { props: { skill: skillWithoutTarget, clients } });

    const row = getHarnessRow("Codex");
    expect(within(row).queryByText("Not detected")).not.toBeInTheDocument();
    expect(within(row).queryByText("disabled")).not.toBeInTheDocument();
    expect(within(row).getByRole("button", { name: "Enable Codex (user)" })).toBeInTheDocument();
    expect(within(row).getByTestId("client-state-indicator")).toHaveAttribute("data-state", "available");
  });

  it("renders USER bind and legacy REPO unbind actions for the same Harness", () => {
    const multiScopeSkill: SkillRecord = {
      ...skill,
      bindings: [
        skill.bindings![0]!,
        {
          harness: "codex",
          scope: "user",
          availabilityState: "none",
          bindingState: "disabled",
          targetPath: "/home/test/.agents/skills/managed-skill",
        },
      ],
    };

    render(SkillHarnessPanel, { props: { skill: multiScopeSkill, clients } });

    expect(screen.getAllByText("Codex")).toHaveLength(2);
    const repoAction = screen.getByRole("button", { name: "Disable Codex (repo)" });
    const repoRow = repoAction.closest<HTMLElement>("[data-state]")!;
    const userRow = screen.getAllByText("Codex")[1]!.closest<HTMLElement>("[data-state]")!;
    expect(repoRow).toHaveAttribute("data-state", "enabled");
    expect(within(repoRow).queryByText("direct_enabled")).not.toBeInTheDocument();
    expect(userRow).toHaveAttribute("data-state", "available");
    expect(within(userRow).queryByText("disabled")).not.toBeInTheDocument();
    expect(within(userRow).getByRole("button", { name: "Enable Codex (user)" })).toBeInTheDocument();
    expect(within(userRow).queryByText("Enabled")).not.toBeInTheDocument();
    expect(within(userRow).getByLabelText("Codex · Detected, ready to enable")).toBeInTheDocument();
    expect(screen.getByText("1/6 enabled")).toBeInTheDocument();
  });

  it("shows loading only on the requested Harness action", () => {
    render(SkillHarnessPanel, {
      props: {
        skill,
        clients,
        pendingRequest: { kind: "bind", harness: "claude_code", scope: "user" },
      },
    });

    expect(screen.getByRole("button", { name: "Enable Claude Code (user)" })).toHaveAttribute("aria-busy", "true");
    expect(screen.getByRole("button", { name: "Disable Codex (repo)" })).not.toHaveAttribute("aria-busy");
    expect(screen.getByRole("button", { name: "Disable Codex (repo)" })).toBeDisabled();
  });

  it("counts two enabled scopes for one Harness as one enabled Harness", () => {
    render(SkillHarnessPanel, {
      props: {
        clients,
        skill: {
          ...skill,
          bindings: [
            skill.bindings![0]!,
            { ...skill.bindings![0]!, scope: "user", targetPath: "/home/test/.agents/skills/managed-skill" },
          ],
        },
      },
    });

    expect(screen.getByText("1/6 enabled")).toBeInTheDocument();
    expect(screen.getAllByText("Codex").map((name) => name.closest("[data-state]")?.getAttribute("data-state"))).toEqual(["enabled", "enabled"]);
  });

  it("localizes the marker's accessible state text", async () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
    render(SkillHarnessPanel, { props: { skill, clients }, global: { plugins: [createLocalePlugin()] } });

    const marker = screen.getByLabelText("Codex · 已启用");
    await fireEvent.mouseEnter(marker);
    expect(screen.getByRole("tooltip")).toHaveTextContent("Codex · 已启用");
    expect(marker.closest("[data-state]")).toHaveAttribute("data-state", "enabled");
    expect(screen.getByLabelText("OpenCode · 不可用")).toHaveAttribute("data-state", "unavailable");
  });

  it("does not expose an action for deferred or Plugin-provided rows", () => {
    render(SkillHarnessPanel, {
      props: { skill: { ...skill, managementState: "plugin_component" }, clients },
    });

    expect(screen.queryByRole("button", { name: /^Enable/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Disable/ })).not.toBeInTheDocument();
  });

  it("shows no action for installed clients whose Harness support is deferred", () => {
    render(SkillHarnessPanel, { props: { skill, clients } });

    const row = getHarnessRow("OpenCode");
    expect(within(row).queryByRole("button")).not.toBeInTheDocument();
    expect(within(row).queryByText("Detected, ready to enable")).not.toBeInTheDocument();
    expect(within(row).queryByText("deferred")).not.toBeInTheDocument();
  });
});
