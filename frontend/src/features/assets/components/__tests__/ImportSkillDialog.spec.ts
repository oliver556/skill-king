import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import ImportSkillDialog from "../ImportSkillDialog.vue";

describe("ImportSkillDialog", () => {
  it("moves from path entry to preview and emits the final action", async () => {
    const close = vi.fn();
    const preview = vi.fn();
    render(ImportSkillDialog, {
      props: { open: true, onClose: close, onPreview: preview },
    });

    const dialog = await screen.findByRole("dialog", { name: "Import folder" });
    expect(dialog.querySelector('[data-slot="app-dialog-content"]')).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Folder path" })).toHaveValue("~/.skilldock/skills");
    await fireEvent.click(screen.getByRole("button", { name: "Preview import" }));
    expect(screen.getByText("2 Skills found")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Add to review" }));

    expect(preview).toHaveBeenCalledWith("Import preview started");
    expect(close).toHaveBeenCalled();
  });
});
