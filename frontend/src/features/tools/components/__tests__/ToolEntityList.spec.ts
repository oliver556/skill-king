import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";

import ToolEntityList from "../ToolEntityList.vue";

describe("ToolEntityList", () => {
  it("renders real data and emits the primary action", async () => {
    const action = vi.fn();
    render(ToolEntityList, {
      props: {
        tools: [{
          definition: { id: "codex", name: "Codex CLI", kind: "cli", managementMode: "full", description: "Agent", officialDocs: "https://example.com" },
          detectedAt: "2026-07-17T00:00:00Z", installState: "installed", healthState: "healthy", updateState: "available",
          currentVersion: "1.0.0", latestVersion: "2.0.0", executablePath: "/usr/local/bin/codex", installChannel: "npm", installScope: "user",
          assetCounts: { skills: 3, mcpServers: 1, slashCommands: 0, plugins: 0 }, diagnostics: [], mark: "CX", primaryAction: "update", statusLabel: "available",
        }],
        onAction: action,
      },
    });
    expect(screen.getByText("1.0.0")).toBeInTheDocument();
    expect(screen.getByText("npm")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Manage" })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Update" }));
    expect(action).toHaveBeenCalledWith("update", expect.objectContaining({ definition: expect.objectContaining({ id: "codex" }) }));
  });
});
