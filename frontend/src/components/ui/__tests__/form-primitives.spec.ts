import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { Badge } from "../badge";
import { Button } from "../button";
import { Checkbox } from "../checkbox";
import { Input } from "../input";
import { Select } from "../select";
import { Skeleton } from "../skeleton";

describe("UI form primitives", () => {
  it("grounds the primary gradient on the panel background", () => {
    render(Button, {
      props: { variant: "primary" },
      slots: { default: "Import folder" },
    });

    expect(screen.getByRole("button", { name: "Import folder" })).toHaveClass("bg-[var(--panel)]");
  });

  it("disables a loading button without replacing its label", () => {
    render(Button, {
      props: { loading: true },
      slots: { default: "Save changes" },
    });

    const button = screen.getByRole("button", { name: "Save changes" });
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute("aria-busy", "true");
  });

  it("emits input model updates", async () => {
    const update = vi.fn();
    render(Input, {
      props: {
        modelValue: "before",
        "onUpdate:modelValue": update,
      },
      attrs: { "aria-label": "Folder path" },
    });

    await fireEvent.update(screen.getByRole("textbox", { name: "Folder path" }), "after");
    expect(update).toHaveBeenCalledWith("after");
  });

  it("renders the selected option through the shared select", () => {
    render(Select, {
      props: {
        modelValue: "updated",
        options: [
          { value: "name", label: "Name" },
          { value: "updated", label: "Recently updated" },
        ],
      },
      attrs: { "aria-label": "Sort" },
    });

    expect(screen.getByRole("combobox", { name: "Sort" })).toHaveTextContent("Recently updated");
  });

  it("emits checkbox model updates", async () => {
    const update = vi.fn();
    render(Checkbox, {
      props: {
        modelValue: false,
        "onUpdate:modelValue": update,
      },
      attrs: { "aria-label": "Enable Codex" },
    });

    await fireEvent.click(screen.getByRole("checkbox", { name: "Enable Codex" }));
    expect(update).toHaveBeenCalledWith(true);
  });

  it("exposes semantic badge and hidden skeleton markup", () => {
    const { container } = render({
      components: { Badge, Skeleton },
      template: '<div><Badge variant="success">Verified</Badge><Skeleton class="h-4 w-24" /></div>',
    });

    expect(screen.getByText("Verified")).toHaveAttribute("data-variant", "success");
    expect(container.querySelector('[data-slot="skeleton"]')).toHaveAttribute("aria-hidden", "true");
  });
});
