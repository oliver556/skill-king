import { fireEvent, screen, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";

import type { SkillPlan } from "../../api";
import McpPlanPreviewDialog from "../McpPlanPreviewDialog.vue";

function makePlan(overrides: Partial<SkillPlan> = {}): SkillPlan {
  return {
    id: "plan-mcp-100",
    mcpServerId: "rea",
    kind: "mcp_bind",
    status: "draft",
    snapshotId: "snap-1",
    planHash: "sha256:plan",
    sourcePath: "/data/shared/mcp/mcp_registry.json",
    targetPath: "/Users/test/.codex/config.toml",
    expectedContentHash: "sha256:before",
    risks: ["Codex IPC socket is active; restart Codex CLI to pick up config changes."],
    conflicts: [],
    actions: [
      {
        id: "act-1",
        order: 0,
        kind: "write_harness_config",
        description: "Project rea to Codex config.toml",
        sourcePath: "/data/shared/mcp/mcp_registry.json",
        targetPath: "/Users/test/.codex/config.toml",
        expectedContentHash: "sha256:before",
      },
    ],
    canApply: true,
    createdAt: "2026-12-19T08:00:00Z",
    expiresAt: "2099-12-19T08:15:00Z",
    mcp: {
      serverId: "rea",
      affectedHarnesses: ["codex"],
      fileDiffs: [
        {
          harness: "codex",
          path: "/Users/test/.codex/config.toml",
          kind: "modified",
          unifiedDiff: [
            "@@ -1,2 +1,5 @@",
            " [mcp_servers.rea]",
            '+command = "npx"',
            '+args = ["-y", "rea-mcp", "--token", "••••••••"]',
          ].join("\n"),
        },
      ],
    },
    ...overrides,
  };
}

describe("McpPlanPreviewDialog", () => {
  beforeEach(() => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
  });

  it("renders redacted file diffs, risks, and emits confirm on apply click", async () => {
    const plan = makePlan();
    const { emitted } = render(McpPlanPreviewDialog, {
      props: {
        open: true,
        plan,
        serverName: "rea",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "启用 MCP 绑定预览 · rea" });
    expect(within(dialog).getByText("可安全执行")).toBeInTheDocument();
    expect(within(dialog).getByText("/Users/test/.codex/config.toml")).toBeInTheDocument();
    expect(within(dialog).getByText('+args = ["-y", "rea-mcp", "--token", "••••••••"]')).toBeInTheDocument();
    expect(within(dialog).getByText(/Codex IPC socket is active/)).toBeInTheDocument();
    expect(within(dialog).getByText(/执行前强制自动备份所有受影响文件/)).toBeInTheDocument();

    const confirmBtn = within(dialog).getByRole("button", { name: "备份并确认执行" });
    expect(confirmBtn).toBeEnabled();
    await fireEvent.click(confirmBtn);
    expect(emitted().confirm).toEqual([["plan-mcp-100"]]);
  });

  it("blocks apply and renders OpenCode .jsonc migration alert with retry button", async () => {
    const blockedPlan = makePlan({
      canApply: false,
      conflicts: [
        {
          code: "opencode_jsonc_migration_required",
          message: "OpenCode uses commented opencode.jsonc",
          path: "/Users/test/.config/opencode/opencode.jsonc",
        },
      ],
    });

    const { emitted } = render(McpPlanPreviewDialog, {
      props: {
        open: true,
        plan: blockedPlan,
        serverName: "rea",
        canRetry: true,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText("存在阻断冲突")).toBeInTheDocument();
    const alert = within(dialog).getByRole("alert");
    expect(alert).toHaveTextContent("opencode_jsonc_migration_required");
    expect(alert).toHaveTextContent(/请先手动迁移为标准 opencode\.json/);
    expect(alert).toHaveTextContent("/Users/test/.config/opencode/opencode.jsonc");

    expect(within(dialog).getByRole("button", { name: "备份并确认执行" })).toBeDisabled();

    await fireEvent.click(within(dialog).getByRole("button", { name: "重新扫描并生成" }));
    expect(emitted().retry).toHaveLength(1);
  });

  it("blocks apply when plan is expired and shows alert for apply errors", async () => {
    const expiredPlan = makePlan({
      status: "expired",
      expiresAt: "2020-01-01T00:00:00Z",
    });

    render(McpPlanPreviewDialog, {
      props: {
        open: true,
        plan: expiredPlan,
        serverName: "rea",
        error: "Plan has expired",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getAllByText("计划已过期").length).toBeGreaterThanOrEqual(1);
    expect(within(dialog).getByRole("button", { name: "备份并确认执行" })).toBeDisabled();
    expect(within(dialog).getAllByRole("alert").some((el) => el.textContent?.includes("Plan has expired"))).toBe(true);
  });
});
