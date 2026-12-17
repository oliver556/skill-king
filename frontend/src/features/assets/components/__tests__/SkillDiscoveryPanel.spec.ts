import { screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import type { SkillRecord } from "../../types";
import SkillDiscoveryPanel from "../SkillDiscoveryPanel.vue";

const skill: SkillRecord = {
  id: "candidate",
  name: "candidate",
  description: "Candidate Skill.",
  sourceId: "external",
  sourceName: "External",
  badge: "Candidate",
  badgeTone: "warning",
  managementState: "candidate",
  contentHash: "sha256:candidate",
  harnesses: ["codex", "cursor", "opencode"],
  bindings: [
    { harness: "codex", scope: "user", availabilityState: "direct", bindingState: "disabled", targetPath: "/home/test/.agents/skills/candidate" },
    { harness: "claude_code", scope: "user", availabilityState: "none", bindingState: "disabled", targetPath: "/home/test/.claude/skills/candidate" },
    { harness: "cursor", scope: "user", availabilityState: "indirect", bindingState: "disabled", targetPath: "/home/test/.cursor/skills/candidate" },
    { harness: "opencode", scope: "user", availabilityState: "indirect", bindingState: "deferred", targetPath: "/home/test/.config/opencode/skills/candidate" },
    { harness: "openclaw", scope: "user", availabilityState: "none", bindingState: "deferred", targetPath: "" },
  ],
  discoveryObservations: [
    { id: "opencode", physicalLocationId: "shared", harness: "opencode", scope: "user", relation: "compatible" },
    { id: "codex", physicalLocationId: "agents", harness: "codex", scope: "user", relation: "direct" },
    { id: "cursor", physicalLocationId: "shared", harness: "cursor", scope: "user", relation: "compatible" },
  ],
  updatedRank: 1,
};

describe("SkillDiscoveryPanel", () => {
  it("shows every Harness in the fixed product order with an explicit state", () => {
    const { container } = render(SkillDiscoveryPanel, { props: { skill } });

    const rows = [...container.querySelectorAll<HTMLElement>("[data-harness]")];
    expect(rows.map((row) => row.dataset.harness)).toEqual([
      "codex",
      "claude_code",
      "cursor",
      "opencode",
      "openclaw",
      "antigravity",
    ]);
    expect(rows.map((row) => row.textContent)).toEqual([
      expect.stringContaining("Official discovery path"),
      expect.stringContaining("Not detected"),
      expect.stringContaining("Compatible discovery path"),
      expect.stringContaining("Compatible discovery path"),
      expect.stringContaining("Not supported in this version"),
      expect.stringContaining("Not detected"),
    ]);
    expect(screen.getByText("3/6 discovered")).toBeInTheDocument();
  });
});
