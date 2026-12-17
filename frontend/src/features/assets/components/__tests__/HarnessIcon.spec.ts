import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import HarnessIcon from "../HarnessIcon.vue";

describe("HarnessIcon", () => {
  it.each([
    ["codex", "codex-logo.svg"],
    ["claude_code", "claude-code-logo.svg"],
    ["cursor", "cursor-logo.svg"],
    ["opencode", "opencode-logo.svg"],
    ["openclaw", "openclaw-logo.svg"],
    ["antigravity", "antigravity-logo.svg"],
  ] as const)("maps %s to its SVG asset", (harness, filename) => {
    render(HarnessIcon, {
      props: { harness, state: "external", label: harness, stateLabel: "Externally available" },
    });

    expect(screen.getByLabelText(`${harness} · Externally available`)).toHaveAttribute("data-logo", filename);
  });

  it("shows a localized status tooltip on hover and keyboard focus", async () => {
    render(HarnessIcon, {
      props: { harness: "codex", state: "external", label: "Codex", stateLabel: "Externally available" },
    });

    const icon = screen.getByLabelText("Codex · Externally available");
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();

    await fireEvent.mouseEnter(icon);
    expect(screen.getByRole("tooltip")).toHaveTextContent("Codex · Externally available");

    await fireEvent.mouseLeave(icon);
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();

    await fireEvent.focus(icon);
    expect(screen.getByRole("tooltip")).toHaveTextContent("Codex · Externally available");
  });

  it("renders as a frameless standalone logo", () => {
    render(HarnessIcon, {
      props: { harness: "codex", state: "enabled", label: "Codex", stateLabel: "Enabled", size: "md" },
    });

    const icon = screen.getByLabelText("Codex · Enabled");
    expect(icon).toHaveClass("size-9");
    expect(icon).not.toHaveClass("border");
    expect(icon.className).not.toContain("bg-[");
  });

  it("optically scales the tall OpenCode logo", () => {
    render(HarnessIcon, {
      props: { harness: "opencode", state: "external", label: "OpenCode", stateLabel: "Externally available", size: "md" },
    });

    const image = screen.getByLabelText("OpenCode · Externally available").querySelector("img");
    expect(image).toHaveClass("size-[84%]");
    expect(image).not.toHaveClass("size-full");
  });
});
