import { screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import type { SkillRecord } from "../../types";
import SkillLocationsPanel from "../SkillLocationsPanel.vue";

const skill: SkillRecord = {
  id: "reviewer",
  name: "reviewer",
  description: "Reviews code changes.",
  sourceId: "shared",
  sourceName: "Shared store",
  sourceKind: "canonical",
  managementState: "managed",
  contentHash: "sha256:reviewer",
  badge: "Managed",
  badgeTone: "accent",
  harnesses: ["codex"],
  bindings: [{
    harness: "codex",
    scope: "user",
    availabilityState: "direct",
    bindingState: "direct_enabled",
    targetPath: "/home/test/.agents/skills/reviewer",
  }],
  provenance: { kind: "github", sourcePath: "skills/reviewer" },
  document: {
    path: "/srv/skills/reviewer/SKILL.md",
    raw: "# reviewer",
    parsed: true,
  },
  physicalLocations: [
    {
      id: "physical-1",
      path: "/mnt/skills/reviewer",
      realPath: "/srv/skills/reviewer",
      entryType: "symlink",
      contentHash: "sha256:reviewer",
    },
    {
      id: "physical-duplicate",
      path: "/mnt/skills/reviewer",
      realPath: "/srv/skills/reviewer",
      entryType: "symlink",
      contentHash: "sha256:reviewer",
    },
    {
      id: "physical-2",
      path: "/home/test/.claude/skills/reviewer",
      realPath: "/srv/skills/reviewer",
      entryType: "symlink",
      contentHash: "sha256:reviewer",
    },
  ],
  discoveryObservations: [],
  updatedRank: 1,
};

describe("SkillLocationsPanel", () => {
  it("separates the Skill King managed path from discovered Harness paths", () => {
    render(SkillLocationsPanel, { props: { skill } });

    expect(screen.getByText("Skill King managed location")).toBeInTheDocument();
    expect(screen.queryByText("Discovered Harness locations")).not.toBeInTheDocument();
    expect(screen.queryByText(/Shows the copy managed by Skill King/)).not.toBeInTheDocument();
    expect(screen.getByText("/srv/skills/reviewer")).toBeInTheDocument();
    expect(screen.getAllByText("/mnt/skills/reviewer")).toHaveLength(1);
    expect(screen.getByText("/home/test/.claude/skills/reviewer")).toBeInTheDocument();
    expect(screen.queryByText("/home/test/.agents/skills/reviewer")).not.toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Copy path" })).toHaveLength(3);
    expect(screen.queryByRole("button", { name: "Open folder" })).not.toBeInTheDocument();
    expect(screen.queryByText("skills/reviewer")).not.toBeInTheDocument();
  });

  it("renders an empty location set without inventing a source location", () => {
    render(SkillLocationsPanel, {
      props: { skill: { ...skill, bindings: [], physicalLocations: [] } },
    });

    expect(screen.getByText("No discovered Harness locations")).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Copy path" })).toHaveLength(1);
    expect(screen.queryByText("skills/reviewer")).not.toBeInTheDocument();
  });

  it("shows candidate discovery paths immediately and hides the symlink target", () => {
    render(SkillLocationsPanel, {
      props: { skill: { ...skill, managementState: "candidate" } },
    });

    expect(screen.queryByText("/srv/skills/reviewer")).not.toBeInTheDocument();
    expect(screen.getByText("/mnt/skills/reviewer")).toBeInTheDocument();
    expect(screen.getByText("/home/test/.claude/skills/reviewer")).toBeInTheDocument();
    expect(screen.queryByText("Skill King managed location")).not.toBeInTheDocument();
    expect(screen.getByText("2 discovered locations")).toBeInTheDocument();
    expect(screen.queryByText(/0 managed/)).not.toBeInTheDocument();
  });
});
