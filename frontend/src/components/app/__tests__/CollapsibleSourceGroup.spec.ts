import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import CollapsibleSourceGroup from "../CollapsibleSourceGroup.vue";

describe("CollapsibleSourceGroup", () => {
  it("renders typed extension slots and owns the disclosure interaction", async () => {
    const toggle = vi.fn();
    const { container } = render(CollapsibleSourceGroup, {
      props: {
        contentId: "source-demo",
        collapsed: false,
        expandLabel: "Expand demo",
        collapseLabel: "Collapse demo",
        onToggle: toggle,
      },
      slots: {
        leading: "<span>Logo</span>",
        main: "<h2>Demo source</h2>",
        actions: "<span>3 items</span>",
        default: "<div>Rows</div>",
      },
    });

    expect(screen.getByText("Logo")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Demo source" })).toBeInTheDocument();
    expect(screen.getByText("3 items")).toBeInTheDocument();
    expect(screen.getByText("Rows")).toBeVisible();
    expect(container.querySelector("section")).toHaveClass("border-[var(--skill-group-line)]", "bg-[var(--skill-group)]");
    expect(container.querySelector("header")).toHaveClass("bg-[var(--skill-group-head)]");

    const disclosure = screen.getByRole("button", { name: "Collapse demo" });
    expect(disclosure).toHaveClass("absolute", "inset-0");
    await fireEvent.click(disclosure);
    expect(toggle).toHaveBeenCalledOnce();
  });

  it("uses contents mode without rendering an empty header", () => {
    const { container } = render(CollapsibleSourceGroup, {
      props: {
        contentId: "source-flat",
        collapsed: false,
        showHeader: false,
        expandLabel: "Expand",
        collapseLabel: "Collapse",
      },
      slots: { default: "<article>Flat row</article>" },
    });

    expect(container.querySelector("header")).not.toBeInTheDocument();
    expect(container.querySelector("section")).toHaveClass("contents");
    expect(screen.getByText("Flat row")).toBeVisible();
  });
});
