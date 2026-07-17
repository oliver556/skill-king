import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import AppDialog from "../AppDialog.vue";

describe("AppDialog", () => {
  it("renders an accessible three-region dialog shell", async () => {
    render(AppDialog, {
      props: {
        open: true,
        title: "Skill details",
        description: "Managed by Skill King",
        closeLabel: "Close details",
        size: "md",
      },
      slots: {
        default: "Scrollable detail content",
        footer: "Dialog actions",
      },
    });

    const dialog = await screen.findByRole("dialog", { name: "Skill details" });
    expect(dialog).toHaveAttribute("aria-describedby");
    expect(dialog).toHaveClass("w-[min(620px,calc(100vw-32px))]");
    expect(dialog.querySelector('[data-slot="app-dialog-header"]')).toBeInTheDocument();
    expect(dialog.querySelector('[data-slot="app-dialog-content"]')).toHaveClass("overflow-y-auto");
    expect(dialog.querySelector('[data-slot="app-dialog-footer"]')).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Close details" })).toBeInTheDocument();
  });

  it("requests close from the close button", async () => {
    const update = vi.fn();
    render(AppDialog, {
      props: {
        open: true,
        title: "Import Skill",
        "onUpdate:open": update,
      },
    });

    await fireEvent.click(await screen.findByRole("button", { name: "Close" }));
    expect(update).toHaveBeenCalledWith(false);
  });

  it("requests close when Escape is pressed", async () => {
    const update = vi.fn();
    render(AppDialog, {
      props: {
        open: true,
        title: "Marketplace Skill",
        "onUpdate:open": update,
      },
    });

    await fireEvent.keyDown(await screen.findByRole("dialog"), { key: "Escape" });
    expect(update).toHaveBeenCalledWith(false);
  });
});
