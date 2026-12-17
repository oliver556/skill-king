import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { RuleItem, RulesSnapshot, RuleTargetStatus, TargetDiffPreview } from "../../api";
import RulesPage from "../RulesPage.vue";

const apiMocks = vi.hoisted(() => ({
  getRulesSnapshot: vi.fn<() => Promise<RulesSnapshot>>(),
  saveRule: vi.fn(),
  deleteRule: vi.fn(),
  reorderRules: vi.fn(),
  setTargetRuleOrder: vi.fn(),
  adoptRuleBlocks: vi.fn(),
  previewRuleDiff: vi.fn<(targetId: string) => Promise<TargetDiffPreview>>(),
  syncRules: vi.fn<(targetIds?: string[]) => Promise<{ syncedTargets: string[]; backupDir: string }>>(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    getRulesSnapshot: apiMocks.getRulesSnapshot,
    saveRule: apiMocks.saveRule,
    deleteRule: apiMocks.deleteRule,
    reorderRules: apiMocks.reorderRules,
    setTargetRuleOrder: apiMocks.setTargetRuleOrder,
    adoptRuleBlocks: apiMocks.adoptRuleBlocks,
    previewRuleDiff: apiMocks.previewRuleDiff,
    syncRules: apiMocks.syncRules,
  };
});

const baseRule1: RuleItem = {
  id: "rule-base-1",
  scope: "base",
  order: 1,
  title: "全局沟通规范",
  summary: "默认简体中文",
  body: "# 沟通规范\n- 使用 **简体中文** 回复\n- 附带 `关键路径`",
  targets: { codex: true, antigravity: true, claude: true, cursor: false, opencode: false },
};

const baseRule2: RuleItem = {
  id: "rule-base-2",
  scope: "base",
  order: 2,
  title: "长规则块",
  summary: "多行规则",
  body: "L1\nL2\nL3\nL4\nL5\nL6\nL7",
  targets: { codex: true, antigravity: false, claude: false, cursor: false, opencode: false },
};

const harnessRule: RuleItem = {
  id: "rule-codex-1",
  scope: "harness",
  harness: "codex",
  order: 1,
  title: "Codex 专属提示",
  summary: "Codex only",
  body: "Prefer rg for search",
  targets: { codex: true, antigravity: false, claude: false, cursor: false, opencode: false },
};

const codexTarget: RuleTargetStatus = {
  id: "codex",
  label: "Codex",
  path: "/Users/test/.codex/AGENTS.md",
  exists: true,
  status: "drift",
  needsSync: true,
  customOrder: true,
  effectiveOrder: ["rule-base-1", "rule-codex-1"],
  note: "存在未同步差异",
  activeRuleCount: 2,
  discoveredBlocks: [
    {
      id: "blk-1",
      title: "本地安全约定",
      status: "conflict",
      localText: "禁止硬编码密钥\n提交前运行测试",
      baseText: "禁止硬编码任何凭据",
    },
  ],
};

const claudeTarget: RuleTargetStatus = {
  id: "claude",
  label: "Claude Code",
  path: "/Users/test/.claude/CLAUDE.md",
  exists: true,
  status: "synced",
  needsSync: false,
  note: "",
  activeRuleCount: 1,
  discoveredBlocks: [],
};

const snapshotFixture: RulesSnapshot = {
  rules: [baseRule1, baseRule2, harnessRule],
  targets: [codexTarget, claudeTarget],
};

const diffFixture: TargetDiffPreview = {
  targetId: "codex",
  label: "Codex",
  path: "/Users/test/.codex/AGENTS.md",
  status: "drift",
  backupPath: "/Users/test/.skill-king/backups/codex",
  activeRuleCount: 2,
  lines: [
    { type: "meta", text: "@@ -1,2 +1,3 @@" },
    { type: "ctx", text: "# Existing" },
    { type: "del", text: "old rule" },
    { type: "add", text: "new rule" },
  ],
};

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(RulesPage, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  });
}

describe("RulesPage", () => {
  beforeEach(() => {
    apiMocks.getRulesSnapshot.mockReset().mockResolvedValue(snapshotFixture);
    apiMocks.saveRule.mockReset().mockResolvedValue(baseRule1);
    apiMocks.deleteRule.mockReset().mockResolvedValue({ ok: true });
    apiMocks.reorderRules.mockReset().mockResolvedValue(snapshotFixture);
    apiMocks.setTargetRuleOrder.mockReset().mockResolvedValue(snapshotFixture);
    apiMocks.adoptRuleBlocks.mockReset().mockResolvedValue(snapshotFixture);
    apiMocks.previewRuleDiff.mockReset().mockResolvedValue(diffFixture);
    apiMocks.syncRules.mockReset().mockResolvedValue({ syncedTargets: ["codex"], backupDir: "/tmp/bak" });
  });

  it("renders base and harness tabs, switches view modes, and toggles long rule expansion", async () => {
    renderPage();

    expect(await screen.findByText("全局沟通规范")).toBeInTheDocument();
    expect(screen.getByText("长规则块")).toBeInTheDocument();
    expect(screen.queryByText("Codex 专属提示")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "同步到全部工具 (1)" })).toBeInTheDocument();

    const firstCard = screen.getByText("全局沟通规范").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "源码" }));
    expect(within(firstCard).getByText("# 沟通规范")).toBeInTheDocument();

    await fireEvent.click(within(firstCard).getByRole("button", { name: "对照" }));
    expect(within(firstCard).getByText("Markdown 源码")).toBeInTheDocument();
    expect(within(firstCard).getByText("渲染预览")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "展开全部（共 7 行）↓" }));
    expect(screen.getByRole("button", { name: "收起内容 ↑" })).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "工具专属" }));
    expect(screen.getByText("Codex 专属提示")).toBeInTheDocument();
    expect(screen.queryByText("全局沟通规范")).not.toBeInTheDocument();
  });

  it("creates, reorders, toggles target, and deletes rules", async () => {
    renderPage();
    await screen.findByText("全局沟通规范");

    // Create new rule
    await fireEvent.click(screen.getByRole("button", { name: "+ 新建规则块" }));
    const editor = await screen.findByRole("dialog", { name: "新建规则块" });
    await fireEvent.update(within(editor).getByPlaceholderText("例如：防御性编程底线"), "  测试纪律  ");
    await fireEvent.update(within(editor).getByPlaceholderText("输入规则内容…"), "  Always run tests  ");
    await fireEvent.click(within(editor).getByRole("button", { name: "保存规则块" }));

    await waitFor(() => {
      expect(apiMocks.saveRule).toHaveBeenCalledWith({
        id: undefined,
        scope: "base",
        harness: "",
        title: "测试纪律",
        body: "Always run tests",
        targets: { codex: true, antigravity: true, claude: true, cursor: true, opencode: true },
      });
    });
    expect(await screen.findByText("已保存规则「测试纪律」")).toBeInTheDocument();

    // Move first rule down
    const firstCard = screen.getByText("全局沟通规范").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "↓" }));
    await waitFor(() => {
      expect(apiMocks.reorderRules).toHaveBeenCalledWith("base", ["rule-base-2", "rule-base-1"]);
    });

    // Toggle cursor target inline
    await fireEvent.click(within(firstCard).getByRole("button", { name: "cursor" }));
    await waitFor(() => {
      expect(apiMocks.saveRule).toHaveBeenCalledWith({
        ...baseRule1,
        targets: { ...baseRule1.targets, cursor: true },
      });
    });

    // Delete rule with confirmation
    await fireEvent.click(within(firstCard).getByRole("button", { name: "删除" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "确认删除规则「全局沟通规范」？" });
    await fireEvent.click(within(deleteDialog).getByRole("button", { name: "确认删除" }));

    await waitFor(() => {
      expect(apiMocks.deleteRule).toHaveBeenCalledWith("rule-base-1");
    });
    expect(await screen.findByText("已删除规则「全局沟通规范」")).toBeInTheDocument();
  });

  it("previews target diff and syncs single target as well as all targets", async () => {
    renderPage();
    await screen.findByText("全局沟通规范");

    await fireEvent.click(screen.getByRole("button", { name: /各端生效状态/ }));
    expect(await screen.findByText("/Users/test/.codex/AGENTS.md")).toBeInTheDocument();
    expect(screen.getByText("待同步")).toBeInTheDocument();
    expect(screen.getByText("已同步")).toBeInTheDocument();

    const previewButtons = screen.getAllByRole("button", { name: "预览 Diff" });
    await fireEvent.click(previewButtons[0]!);

    await waitFor(() => {
      expect(apiMocks.previewRuleDiff).toHaveBeenCalledWith("codex");
    });

    const diffDialog = await screen.findByRole("dialog", { name: "文件写入 Diff 预览 · Codex" });
    expect(within(diffDialog).getByText("old rule")).toBeInTheDocument();
    expect(within(diffDialog).getByText("new rule")).toBeInTheDocument();

    await fireEvent.click(within(diffDialog).getByRole("button", { name: "备份并同步此文件" }));
    await waitFor(() => {
      expect(apiMocks.syncRules).toHaveBeenCalledWith(["codex"]);
    });
    expect(await screen.findByText("已备份并同步 1 个客户端规则文件")).toBeInTheDocument();

    // Sync all tools from header
    apiMocks.syncRules.mockResolvedValueOnce({ syncedTargets: ["codex", "claude"], backupDir: "/tmp/bak2" });
    await fireEvent.click(screen.getByRole("button", { name: "同步到全部工具 (1)" }));
    await waitFor(() => {
      expect(apiMocks.syncRules).toHaveBeenCalledWith([]);
    });
    expect(await screen.findByText("已备份并同步 2 个客户端规则文件")).toBeInTheDocument();
  });

  it("supports reverse-adopt merge workbench and per-target rule ordering", async () => {
    renderPage();
    await screen.findByText("全局沟通规范");
    await fireEvent.click(screen.getByRole("button", { name: /各端生效状态/ }));

    // Reverse adopt
    await fireEvent.click(screen.getByRole("button", { name: "反向收编 (1)" }));
    const adoptDialog = await screen.findByRole("dialog", { name: "三栏对比与反向收编 · Codex" });
    await fireEvent.click(within(adoptDialog).getByRole("button", { name: "收录到通用基线" }));
    await fireEvent.click(within(adoptDialog).getByRole("button", { name: "确认收编（已选 1 段）" }));

    await waitFor(() => {
      expect(apiMocks.adoptRuleBlocks).toHaveBeenCalledWith(
        "codex",
        [
          {
            blockId: "blk-1",
            title: "本地安全约定",
            choice: "base",
            mergedText: "禁止硬编码密钥\n提交前运行测试",
          },
        ],
        false,
      );
    });
    expect(await screen.findByText("已将 1 段规则收编至规则库（本地文件未被改动）")).toBeInTheDocument();

    // Per-target effective order
    await fireEvent.click(screen.getByRole("button", { name: "编排顺序 (2) · 已自定义" }));
    const orderDialog = await screen.findByRole("dialog", { name: "编排生效顺序 · Codex" });
    const downButtons = within(orderDialog).getAllByRole("button", { name: "↓" });
    await fireEvent.click(downButtons[0]!);
    await fireEvent.click(within(orderDialog).getByRole("button", { name: "保存顺序" }));

    await waitFor(() => {
      expect(apiMocks.setTargetRuleOrder).toHaveBeenCalledWith("codex", ["rule-codex-1", "rule-base-1", "rule-base-2"]);
    });
    expect(await screen.findByText("已保存 Codex 生效顺序")).toBeInTheDocument();
  });

  it("displays error alerts when rule mutations or diff preview fail", async () => {
    renderPage();
    await screen.findByText("全局沟通规范");

    // 1. Save rule failure
    apiMocks.saveRule.mockRejectedValueOnce(new Error("规则保存失败"));
    await fireEvent.click(screen.getByRole("button", { name: "+ 新建规则块" }));
    const editor = await screen.findByRole("dialog", { name: "新建规则块" });
    await fireEvent.update(within(editor).getByPlaceholderText("例如：防御性编程底线"), "测试规则");
    await fireEvent.click(within(editor).getByRole("button", { name: "保存规则块" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("规则保存失败");
    await fireEvent.click(within(editor).getByRole("button", { name: "取消" }));

    // 2. Inline target toggle failure
    apiMocks.saveRule.mockRejectedValueOnce(new Error("切换客户端失败"));
    const firstCard = screen.getByText("全局沟通规范").closest("article")!;
    await fireEvent.click(within(firstCard).getByRole("button", { name: "cursor" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("切换客户端失败");

    // 3. Reorder failure
    apiMocks.reorderRules.mockRejectedValueOnce(new Error("排序保存失败"));
    await fireEvent.click(within(firstCard).getByRole("button", { name: "↓" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("排序保存失败");

    // 4. Delete failure
    apiMocks.deleteRule.mockRejectedValueOnce(new Error("删除规则失败"));
    await fireEvent.click(within(firstCard).getByRole("button", { name: "删除" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "确认删除规则「全局沟通规范」？" });
    await fireEvent.click(within(deleteDialog).getByRole("button", { name: "确认删除" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("删除规则失败");

    // 5. Sync all failure
    apiMocks.syncRules.mockRejectedValueOnce(new Error("规则同步失败"));
    await fireEvent.click(screen.getByRole("button", { name: "同步到全部工具 (1)" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("规则同步失败");

    // 6. Diff preview failure
    await fireEvent.click(screen.getByRole("button", { name: /各端生效状态/ }));
    apiMocks.previewRuleDiff.mockRejectedValueOnce(new Error("Diff 加载失败"));
    await fireEvent.click(screen.getAllByRole("button", { name: "预览 Diff" })[0]!);
    expect(await screen.findByRole("alert")).toHaveTextContent("Diff 加载失败");

    // 7. Reverse adopt failure
    apiMocks.adoptRuleBlocks.mockRejectedValueOnce(new Error("反向收编失败"));
    await fireEvent.click(screen.getByRole("button", { name: "反向收编 (1)" }));
    const adoptDialog = await screen.findByRole("dialog", { name: "三栏对比与反向收编 · Codex" });
    await fireEvent.click(within(adoptDialog).getByRole("button", { name: "收录到通用基线" }));
    await fireEvent.click(within(adoptDialog).getByRole("button", { name: "确认收编（已选 1 段）" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("反向收编失败");
    await fireEvent.click(within(adoptDialog).getByRole("button", { name: "取消" }));

    // 8. Target order save failure
    apiMocks.setTargetRuleOrder.mockRejectedValueOnce(new Error("生效顺序保存失败"));
    await fireEvent.click(screen.getByRole("button", { name: "编排顺序 (2) · 已自定义" }));
    const orderDialog = await screen.findByRole("dialog", { name: "编排生效顺序 · Codex" });
    await fireEvent.click(within(orderDialog).getByRole("button", { name: "保存顺序" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("生效顺序保存失败");
  });
});
