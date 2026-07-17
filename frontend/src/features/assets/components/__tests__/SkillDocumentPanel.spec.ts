import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { SkillRecord } from "../../types";
import SkillDocumentPanel from "../SkillDocumentPanel.vue";

const skill = {
  id: "reviewer",
  name: "reviewer",
  description: "Review code.",
  sourceId: "canonical",
  sourceName: "Skill King",
  managementState: "managed",
  contentHash: "hash-current",
  badge: "Managed",
  badgeTone: "accent",
  harnesses: [],
  updatedRank: 1,
  document: { path: "/data/reviewer/SKILL.md", raw: "---\nname: reviewer\n---\nold\n", parsed: true },
} satisfies SkillRecord;

describe("SkillDocumentPanel", () => {
  it("edits and emits the complete managed SKILL.md document", async () => {
    const save = vi.fn();
    render(SkillDocumentPanel, {
      props: { skill, reading: false, editable: true, onSave: save },
    });

    await fireEvent.click(screen.getByRole("button", { name: "Edit SKILL.md" }));
    const editor = screen.getByRole("textbox", { name: "SKILL.md content" });
    await fireEvent.update(editor, "---\nname: reviewer\n---\nnew\n");
    await fireEvent.click(screen.getByRole("button", { name: "Save changes" }));

    expect(save).toHaveBeenCalledWith("---\nname: reviewer\n---\nnew\n");
  });

  it("does not expose editing for an unmanaged Skill", () => {
    render(SkillDocumentPanel, { props: { skill, reading: false, editable: false } });
    expect(screen.queryByRole("button", { name: "Edit SKILL.md" })).not.toBeInTheDocument();
  });
});
