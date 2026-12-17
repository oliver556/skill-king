import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { CommandItem, CommandsListResponse } from "../../api";
import CommandsWorkspace from "../CommandsWorkspace.vue";

const apiMocks = vi.hoisted(() => ({
  listCommands: vi.fn<() => Promise<CommandsListResponse>>(),
  saveCommand: vi.fn(),
  deleteCommand: vi.fn(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    listCommands: apiMocks.listCommands,
    saveCommand: apiMocks.saveCommand,
    deleteCommand: apiMocks.deleteCommand,
  };
});

const syncedCommand: CommandItem = {
  name: "release-notes",
  slash: "/release-notes",
  description: "Generate release notes from git log",
  body: "Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6\nLine 7",
  targets: { codex: true, claude: true, cursor: false, opencode: false, antigravity: false },
  paths: { codex: "/Users/test/.codex/prompts/release-notes.md" },
  inSync: true,
};

const driftedCommand: CommandItem = {
  name: "xhs-title",
  slash: "/xhs-title",
  description: "Draft catchy titles",
  body: "# Title Prompt\nWrite 5 hooks",
  targets: { codex: true, claude: false, cursor: true, opencode: false, antigravity: false },
  paths: { codex: "/Users/test/.codex/prompts/xhs-title.md" },
  inSync: false,
};

const listFixture: CommandsListResponse = {
  items: [syncedCommand, driftedCommand],
  summary: { total: 2, synced: 1, drifted: 1 },
};

function renderWorkspace() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(CommandsWorkspace, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  });
}

describe("CommandsWorkspace", () => {
  beforeEach(() => {
    apiMocks.listCommands.mockReset().mockResolvedValue(listFixture);
    apiMocks.saveCommand.mockReset().mockResolvedValue(listFixture);
    apiMocks.deleteCommand.mockReset().mockResolvedValue(listFixture);
  });

  it("renders empty state when no commands are found", async () => {
    apiMocks.listCommands.mockResolvedValueOnce({
      items: [],
      summary: { total: 0, synced: 0, drifted: 0 },
    });

    renderWorkspace();
    expect(await screen.findByText("暂无自定义斜杠命令")).toBeInTheDocument();
  });

  it("renders command summary, supports search filtering and long body toggle", async () => {
    renderWorkspace();
    expect(await screen.findByText("/release-notes")).toBeInTheDocument();
    expect(screen.getByText("/xhs-title")).toBeInTheDocument();
    expect(screen.getByText("共 2 个命令")).toBeInTheDocument();
    expect(screen.getByText("1 个多端一致")).toBeInTheDocument();
    expect(screen.getByText("1 个存在多端差异")).toBeInTheDocument();

    const expandButton = screen.getByRole("button", { name: "展开全部（共 7 行）↓" });
    await fireEvent.click(expandButton);
    expect(screen.getByRole("button", { name: "收起内容 ↑" })).toBeInTheDocument();

    const searchInput = screen.getByPlaceholderText("搜索命令名或内容…");
    await fireEvent.update(searchInput, "hooks");
    expect(screen.queryByText("/release-notes")).not.toBeInTheDocument();
    expect(screen.getByText("/xhs-title")).toBeInTheDocument();
  });

  it("creates a new slash command with selected targets", async () => {
    renderWorkspace();
    await screen.findByText("/release-notes");

    await fireEvent.click(screen.getByRole("button", { name: "+ 新建斜杠命令" }));
    const dialog = await screen.findByRole("dialog", { name: "新建斜杠命令" });

    const saveButton = within(dialog).getByRole("button", { name: "备份并同步保存" });
    expect(saveButton).toBeDisabled();

    await fireEvent.update(within(dialog).getByPlaceholderText("例如：xhs-title"), "  daily-standup  ");
    await fireEvent.update(within(dialog).getByRole("textbox", { name: /Markdown 模板正文/ }), "# Standup\nSummarize progress");
    await fireEvent.click(within(dialog).getByRole("button", { name: "antigravity" }));

    expect(saveButton).toBeEnabled();
    await fireEvent.click(saveButton);

    await waitFor(() => {
      expect(apiMocks.saveCommand).toHaveBeenCalledWith({
        name: "daily-standup",
        body: "# Standup\nSummarize progress",
        targets: { codex: true, claude: true, cursor: true, opencode: true, antigravity: true },
      });
    });
    expect(await screen.findByText("已保存并同步命令 /daily-standup（修改前已自动备份）")).toBeInTheDocument();
  });

  it("edits an existing drifted command with locked name and toggles inline harness targets", async () => {
    renderWorkspace();
    await screen.findByText("/xhs-title");

    await fireEvent.click(screen.getByRole("button", { name: "统一同步" }));
    const dialog = await screen.findByRole("dialog", { name: "编辑命令 /xhs-title" });
    expect(within(dialog).getByPlaceholderText("例如：xhs-title")).toBeDisabled();

    await fireEvent.update(within(dialog).getByRole("textbox", { name: /Markdown 模板正文/ }), "# Updated Prompt");
    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并同步保存" }));

    await waitFor(() => {
      expect(apiMocks.saveCommand).toHaveBeenCalledWith({
        name: "xhs-title",
        body: "# Updated Prompt",
        targets: driftedCommand.targets,
      });
    });

    // Inline toggle on the first command card (enable cursor)
    const firstCard = screen.getByText("/release-notes").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "cursor" }));

    await waitFor(() => {
      expect(apiMocks.saveCommand).toHaveBeenCalledWith({
        name: "release-notes",
        body: syncedCommand.body,
        targets: { ...syncedCommand.targets, cursor: true },
      });
    });
    expect(await screen.findByText("已更新 /release-notes 在 cursor 的分发状态")).toBeInTheDocument();
  });

  it("deletes a command with backup and without backup", async () => {
    renderWorkspace();
    await screen.findByText("/release-notes");

    const firstCard = screen.getByText("/release-notes").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "删除" }));

    const dialog1 = await screen.findByRole("dialog", { name: "确认删除 /release-notes" });
    await fireEvent.click(within(dialog1).getByRole("button", { name: "备份并删除" }));

    await waitFor(() => {
      expect(apiMocks.deleteCommand).toHaveBeenCalledWith("release-notes", false);
    });
    expect(await screen.findByText("已备份并从所有客户端删除 /release-notes")).toBeInTheDocument();

    const secondCard = screen.getByText("/xhs-title").closest("article")!;
    await fireEvent.click(within(secondCard).getByRole("button", { name: "删除" }));

    const dialog2 = await screen.findByRole("dialog", { name: "确认删除 /xhs-title" });
    await fireEvent.click(within(dialog2).getByRole("button", { name: "直接删除（不备份）" }));

    await waitFor(() => {
      expect(apiMocks.deleteCommand).toHaveBeenCalledWith("xhs-title", true);
    });
    expect(await screen.findByText("已直接从所有客户端删除 /xhs-title")).toBeInTheDocument();
  });

  it("displays error alerts when save, target toggle, or delete fails", async () => {
    renderWorkspace();
    await screen.findByText("/release-notes");

    // 1. Editor save failure
    apiMocks.saveCommand.mockRejectedValueOnce(new Error("命令文件名非法"));
    await fireEvent.click(screen.getByRole("button", { name: "+ 新建斜杠命令" }));
    const dialog = await screen.findByRole("dialog", { name: "新建斜杠命令" });
    await fireEvent.update(within(dialog).getByPlaceholderText("例如：xhs-title"), "bad-cmd");
    await fireEvent.update(within(dialog).getByRole("textbox", { name: /Markdown 模板正文/ }), "# Body");
    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并同步保存" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("命令文件名非法");
    await fireEvent.click(within(dialog).getByRole("button", { name: "取消" }));

    // 2. Inline target toggle failure
    apiMocks.saveCommand.mockRejectedValueOnce(new Error("同步目标失败"));
    const firstCard = screen.getByText("/release-notes").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "cursor" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("同步目标失败");

    // 3. Delete failure
    apiMocks.deleteCommand.mockRejectedValueOnce(new Error("删除命令权限拒绝"));
    await fireEvent.click(within(firstCard).getByRole("button", { name: "删除" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "确认删除 /release-notes" });
    await fireEvent.click(within(deleteDialog).getByRole("button", { name: "备份并删除" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("删除命令权限拒绝");
  });
});
