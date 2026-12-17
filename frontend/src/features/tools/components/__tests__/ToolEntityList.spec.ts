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

  it("shows Reinstall button for up-to-date managed CLIs and emits repair", async () => {
    const action = vi.fn();
    render(ToolEntityList, {
      props: {
        tools: [{
          definition: { id: "codex", name: "Codex CLI", kind: "cli", managementMode: "full", description: "Agent", officialDocs: "https://example.com" },
          detectedAt: "2026-07-17T00:00:00Z", installState: "installed", healthState: "healthy", updateState: "up_to_date",
          currentVersion: "0.178.0", latestVersion: "0.178.0", executablePath: "/Users/test/.nvm/versions/node/v24.15.0/bin/codex",
          alternatePaths: ["/Users/test/.nvm/versions/node/v22.18.0/bin/codex"], installChannel: "npm", installScope: "user",
          assetCounts: { skills: 3, mcpServers: 0, slashCommands: 0, plugins: 0 }, diagnostics: [], mark: "CX", primaryAction: "manage", statusLabel: "healthy",
        }],
        onAction: action,
      },
    });
    expect(screen.getByText("Multi-path")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Reinstall" }));
    expect(action).toHaveBeenCalledWith("repair", expect.objectContaining({ definition: expect.objectContaining({ id: "codex" }) }));
  });

  it("folds secondary tools under More tools until expanded", async () => {
    render(ToolEntityList, {
      props: {
        tools: [],
        moreTools: [{
          definition: { id: "windsurf", name: "Windsurf", kind: "desktop_app", managementMode: "detect_only", description: "IDE", officialDocs: "https://windsurf.com" },
          detectedAt: "2026-07-17T00:00:00Z", installState: "not_installed", healthState: "healthy", updateState: "unknown",
          installChannel: "unknown", installScope: "unknown",
          assetCounts: { skills: 0, mcpServers: 0, slashCommands: 0, plugins: 0 }, diagnostics: [], mark: "WS", primaryAction: "manage", statusLabel: "not_installed",
        }],
      },
    });
    expect(screen.queryByText("Windsurf")).not.toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: /More tools/i }));
    expect(screen.getByText("Windsurf")).toBeInTheDocument();
  });
});
