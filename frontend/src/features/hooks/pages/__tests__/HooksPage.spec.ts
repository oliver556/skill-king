import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { CleanHooksResponse, HookItem, HooksListResponse } from "../../api";
import HooksPage from "../HooksPage.vue";

const apiMocks = vi.hoisted(() => ({
  listHooks: vi.fn<() => Promise<HooksListResponse>>(),
  cleanHooks: vi.fn<(ids?: string[], backup?: boolean) => Promise<CleanHooksResponse>>(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    listHooks: apiMocks.listHooks,
    cleanHooks: apiMocks.cleanHooks,
  };
});

const zombieHook: HookItem = {
  id: "claude-zombie-1",
  harness: "claude",
  harnessLabel: "Claude Code",
  group: "PreToolUse",
  source: "用户配置",
  configPath: "/Users/test/.claude/settings.json",
  scriptPath: "/missing/guard.sh",
  events: ["PreToolUse", "PostToolUse"],
  command: "bash /missing/guard.sh",
  status: "zombie",
  reason: "目标脚本不存在：/missing/guard.sh",
  removable: true,
};

const healthyHook: HookItem = {
  id: "cursor-healthy-1",
  harness: "cursor",
  harnessLabel: "Cursor",
  group: "SessionStart",
  source: "插件",
  configPath: "/Users/test/.cursor/hooks.json",
  events: ["SessionStart"],
  command: "node /opt/plugin/hook.mjs",
  status: "healthy",
  removable: false,
};

const disabledHook: HookItem = {
  id: "gemini-disabled-1",
  harness: "gemini",
  harnessLabel: "Gemini CLI",
  group: "Stop",
  source: "用户配置",
  configPath: "/Users/test/.gemini/settings.json",
  events: ["Stop"],
  command: "echo stopped",
  status: "disabled",
  removable: true,
};

const listFixture: HooksListResponse = {
  items: [zombieHook, healthyHook, disabledHook],
  summary: { total: 3, healthy: 1, zombie: 1, disabled: 1 },
};

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(HooksPage, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  });
}

describe("HooksPage", () => {
  beforeEach(() => {
    apiMocks.listHooks.mockReset().mockResolvedValue(listFixture);
    apiMocks.cleanHooks.mockReset().mockResolvedValue({
      cleanedIds: ["claude-zombie-1"],
      snapshot: { items: [healthyHook, disabledHook], summary: { total: 2, healthy: 1, zombie: 0, disabled: 1 } },
    });
  });

  it("renders empty state when no hooks are discovered", async () => {
    apiMocks.listHooks.mockResolvedValueOnce({
      items: [],
      summary: { total: 0, healthy: 0, zombie: 0, disabled: 0 },
    });

    renderPage();
    expect(await screen.findByText("没有匹配的 Hook 记录")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /一键清理僵尸 Hook/ })).not.toBeInTheDocument();
  });

  it("renders health statuses, plugin badge, events, and filters by zombie/healthy", async () => {
    renderPage();

    expect(await screen.findByText("Claude Code · PreToolUse")).toBeInTheDocument();
    expect(screen.getByText("Cursor · SessionStart")).toBeInTheDocument();
    expect(screen.getByText("Gemini CLI · Stop")).toBeInTheDocument();
    expect(screen.getByText("目标脚本不存在：/missing/guard.sh")).toBeInTheDocument();
    expect(screen.getByText("随插件托管")).toBeInTheDocument();
    expect(screen.getByText("1 个健康")).toBeInTheDocument();
    expect(screen.getByText("⚠ 1 个僵尸 Hook")).toBeInTheDocument();
    expect(screen.getByText("1 个已禁用")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "僵尸 Hook (1)" }));
    expect(screen.getByText("Claude Code · PreToolUse")).toBeInTheDocument();
    expect(screen.queryByText("Cursor · SessionStart")).not.toBeInTheDocument();
    expect(screen.queryByText("Gemini CLI · Stop")).not.toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "正常 / 插件 (2)" }));
    expect(screen.queryByText("Claude Code · PreToolUse")).not.toBeInTheDocument();
    expect(screen.getByText("Cursor · SessionStart")).toBeInTheDocument();
    expect(screen.getByText("Gemini CLI · Stop")).toBeInTheDocument();
  });

  it("cleans a single removable hook with backup confirmation", async () => {
    renderPage();
    await screen.findByText("Claude Code · PreToolUse");

    await fireEvent.click(screen.getByRole("button", { name: "清理僵尸 Hook" }));
    const dialog = await screen.findByRole("dialog", { name: "确认移除 Hook" });
    expect(within(dialog).getByText("/Users/test/.claude/settings.json")).toBeInTheDocument();

    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并清理" }));

    await waitFor(() => {
      expect(apiMocks.cleanHooks).toHaveBeenCalledWith(["claude-zombie-1"], true);
    });
    expect(await screen.findByText("已备份并清理 1 处 Hook 配置")).toBeInTheDocument();
    expect(apiMocks.listHooks).toHaveBeenCalledTimes(2);
  });

  it("cleans all zombie hooks directly without backup", async () => {
    apiMocks.cleanHooks.mockResolvedValueOnce({
      cleanedIds: ["claude-zombie-1", "claude-zombie-2"],
      snapshot: { items: [healthyHook], summary: { total: 1, healthy: 1, zombie: 0, disabled: 0 } },
    });

    renderPage();
    await screen.findByText("Claude Code · PreToolUse");

    await fireEvent.click(screen.getByRole("button", { name: "一键清理僵尸 Hook (1)" }));
    const dialog = await screen.findByRole("dialog", { name: "一键清理全部僵尸 Hook" });
    await fireEvent.click(within(dialog).getByRole("button", { name: "直接清理" }));

    await waitFor(() => {
      expect(apiMocks.cleanHooks).toHaveBeenCalledWith([], false);
    });
    expect(await screen.findByText("已直接清理 2 处 Hook 配置")).toBeInTheDocument();
  });

  it("displays an error alert when cleaning hooks fails", async () => {
    apiMocks.cleanHooks.mockRejectedValueOnce(new Error("settings.json 写入失败"));

    renderPage();
    await screen.findByText("Claude Code · PreToolUse");

    await fireEvent.click(screen.getByRole("button", { name: "清理僵尸 Hook" }));
    const dialog = await screen.findByRole("dialog", { name: "确认移除 Hook" });
    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并清理" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("settings.json 写入失败");
  });
});
