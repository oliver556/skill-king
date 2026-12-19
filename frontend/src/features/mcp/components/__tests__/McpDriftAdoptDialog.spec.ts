import { fireEvent, screen, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";

import type { MCPServerItem } from "../../api";
import McpDriftAdoptDialog from "../McpDriftAdoptDialog.vue";

const driftedServer: MCPServerItem = {
  id: "context7",
  name: "context7",
  transport: "stdio",
  command: "npx",
  args: ["-y", "@upstash/context7-mcp@1.0"],
  sourceType: "local_tool",
  sourceLabel: "Local tool",
  managementState: "drifted",
  ownershipClass: "portable",
  bindings: { codex: true, antigravity: false, claude: true, cursor: false, opencode: false, gemini: false },
  harnessStates: {
    codex: "synced",
    antigravity: "disabled",
    claude: "drifted",
    cursor: "disabled",
    opencode: "disabled",
    gemini: "disabled",
  },
  variants: {
    codex: {
      harness: "codex",
      configPath: "/Users/test/.codex/config.toml",
      transport: "stdio",
      command: "npx",
      args: ["-y", "@upstash/context7-mcp@1.0"],
      bindingState: "synced",
      fingerprint: "sha256:aaaaaaaa11111111",
    },
    claude: {
      harness: "claude",
      configPath: "/Users/test/.claude.json",
      transport: "stdio",
      command: "npx",
      args: ["-y", "@upstash/context7-mcp@2.0", "--api-key", "••••••••"],
      bindingState: "drifted",
      fingerprint: "sha256:bbbbbbbb22222222",
      diffSummary: "args differ from canonical",
    },
  },
  health: "drift",
  healthNote: "Multi-harness drift detected",
  issues: [],
};

describe("McpDriftAdoptDialog", () => {
  beforeEach(() => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
  });

  it("lets user pick canonical source and align others in adopt mode", async () => {
    const { emitted } = render(McpDriftAdoptDialog, {
      props: {
        open: true,
        mode: "adopt",
        server: { ...driftedServer, managementState: "observed" },
        initialBindTargets: ["gemini"],
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "采纳 MCP 至统一主库存 · context7" });
    expect(within(dialog).getByText(/Gemini CLI/)).toBeInTheDocument();
    expect(within(dialog).getByText(/--api-key ••••••••/)).toBeInTheDocument();

    // Select Codex as canonical source
    await fireEvent.click(within(dialog).getByRole("button", { name: "Codex" }));

    // Toggle align other harnesses checkbox
    const checkbox = within(dialog).getByRole("checkbox");
    await fireEvent.click(checkbox);

    await fireEvent.click(within(dialog).getByRole("button", { name: "生成 Diff 预览" }));

    expect(emitted().submitAdopt).toEqual([
      [
        {
          sourceHarness: "codex",
          alignOtherHarnesses: true,
          bindTargets: ["gemini"],
        },
      ],
    ]);
  });

  it("supports push_canonical and pull_harness directions in sync mode", async () => {
    const { emitted } = render(McpDriftAdoptDialog, {
      props: {
        open: true,
        mode: "sync",
        server: driftedServer,
        initialSourceHarness: "claude",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "解决跨端漂移冲突 · context7" });

    // Default push_canonical targets drifted claude
    await fireEvent.click(within(dialog).getByRole("button", { name: "生成 Diff 预览" }));
    expect(emitted().submitSync?.[0]).toEqual([
      {
        direction: "push_canonical",
        targetHarnesses: ["claude"],
      },
    ]);

    // Switch to pull_harness from claude
    await fireEvent.click(within(dialog).getByRole("button", { name: "从客户端反向拉取更新主库存" }));
    await fireEvent.click(within(dialog).getByRole("button", { name: "生成 Diff 预览" }));

    expect(emitted().submitSync?.[1]).toEqual([
      {
        direction: "pull_harness",
        sourceHarness: "claude",
        targetHarnesses: undefined,
      },
    ]);
  });

  it("defensively forces adopt mode and shows guidance for unadopted drifted MCP", async () => {
    const unadoptedDrifted: MCPServerItem = {
      ...driftedServer,
      adopted: false,
      managementState: "drifted",
      harnessStates: { codex: "unmanaged", claude: "unmanaged" },
    };
    const { emitted } = render(McpDriftAdoptDialog, {
      props: {
        open: true,
        mode: "sync",
        server: unadoptedDrifted,
        guidance: "跨端同步前，请先选定主源并采纳到统一库存",
        initialBindTargets: ["gemini"],
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "采纳 MCP 至统一主库存 · context7" });
    expect(within(dialog).getByText("跨端同步前，请先选定主源并采纳到统一库存")).toBeInTheDocument();
    expect(within(dialog).queryByText("推送主库存覆盖漂移端")).not.toBeInTheDocument();

    await fireEvent.click(within(dialog).getByRole("button", { name: "生成 Diff 预览" }));
    expect(emitted().submitAdopt).toHaveLength(1);
    expect(emitted().submitSync).toBeUndefined();
  });
});
