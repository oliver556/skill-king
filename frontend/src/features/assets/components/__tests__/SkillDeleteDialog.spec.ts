import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { SkillRecord } from "../../types";
import SkillDeleteDialog from "../SkillDeleteDialog.vue";

const skill = {
  id: "reviewer",
  name: "reviewer",
  managementState: "managed",
  contentHash: "sha256:reviewer",
  harnesses: ["codex", "claude_code"],
  bindings: [],
} as unknown as SkillRecord;

describe("SkillDeleteDialog", () => {
  it("describes owned deletion impact and confirms once", async () => {
    const confirm = vi.fn();
    render(SkillDeleteDialog, { props: { open: true, skill, onConfirm: confirm } });

    expect(await screen.findByRole("alertdialog", { name: "Delete reviewer?" })).toBeInTheDocument();
    expect(screen.getByText("2 managed Harness bindings will be removed.")).toBeInTheDocument();
    expect(screen.getByText("The original folder, Git repository, and upstream source will not be deleted.")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "直接删除（不备份）" }));
    expect(confirm).toHaveBeenCalledOnce();
    expect(confirm).toHaveBeenCalledWith(skill, { skipBackup: true });
  });
});
