import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import type { MCPListResponse, MCPServerItem } from "../../api";
import McpWorkspace from "../McpWorkspace.vue";

const apiMocks = vi.hoisted(() => ({
  listMCPServers: vi.fn<() => Promise<MCPListResponse>>(),
  upsertMCPServer: vi.fn(),
  fixMCPServer: vi.fn(),
  deleteMCPServer: vi.fn(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    listMCPServers: apiMocks.listMCPServers,
    upsertMCPServer: apiMocks.upsertMCPServer,
    fixMCPServer: apiMocks.fixMCPServer,
    deleteMCPServer: apiMocks.deleteMCPServer,
  };
});

const healthyServer: MCPServerItem = {
  id: "codegraph",
  name: "codegraph",
  transport: "stdio",
  command: "/usr/local/bin/codegraph",
  args: ["serve", "--mcp"],
  sourceType: "local_tool",
  sourceLabel: "本地工具",
  sourceDetail: "已安装在 /usr/local/bin",
  configPaths: { codex: "/Users/test/.codex/config.toml" },
  maskedEnv: { API_TOKEN: "sk-***" },
  bindings: { codex: true, claude: true, cursor: false, antigravity: false, opencode: false },
  health: "healthy",
  healthNote: "ok",
  issues: [],
};

const brokenServer: MCPServerItem = {
  id: "legacy-mcp",
  name: "legacy-mcp",
  transport: "stdio",
  command: "/old/path/legacy",
  args: [],
  sourceType: "npx_cache",
  sourceLabel: "npx 缓存",
  configPaths: { claude: "/Users/test/.claude.json" },
  bindings: { codex: false, claude: true, cursor: false, antigravity: false, opencode: false },
  health: "broken_path",
  healthNote: "Executable not found",
  issues: [
    {
      harness: "claude",
      configPath: "/Users/test/.claude.json",
      reason: "找不到可执行文件 /old/path/legacy",
      currentCommand: "/old/path/legacy",
      suggestedCommand: "/opt/homebrew/bin/legacy",
    },
  ],
};

const listFixture: MCPListResponse = {
  servers: [healthyServer, brokenServer],
  summary: { total: 2, healthy: 1, issues: 1 },
};

function renderWorkspace() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(McpWorkspace, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  });
}

describe("McpWorkspace", () => {
  beforeEach(() => {
    apiMocks.listMCPServers.mockReset().mockResolvedValue(listFixture);
    apiMocks.upsertMCPServer.mockReset().mockResolvedValue(listFixture);
    apiMocks.fixMCPServer.mockReset().mockResolvedValue(listFixture);
    apiMocks.deleteMCPServer.mockReset().mockResolvedValue(listFixture);
  });

  it("shows loading state then renders servers, badges, and filters by health", async () => {
    let resolveList!: (value: MCPListResponse) => void;
    apiMocks.listMCPServers.mockImplementationOnce(
      () => new Promise<MCPListResponse>((resolve) => { resolveList = resolve; }),
    );

    renderWorkspace();
    expect(screen.getByText("正在扫描各客户端 MCP 配置…")).toBeInTheDocument();

    resolveList(listFixture);
    expect(await screen.findByText("codegraph")).toBeInTheDocument();
    expect(screen.getByText("legacy-mcp")).toBeInTheDocument();
    expect(screen.getByText("1 个健康")).toBeInTheDocument();
    expect(screen.getByText("⚠ 1 个需修复")).toBeInTheDocument();
    expect(screen.getByText("ENV 已脱敏")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "健康" }));
    expect(screen.getByText("codegraph")).toBeInTheDocument();
    expect(screen.queryByText("legacy-mcp")).not.toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "需修复" }));
    expect(screen.queryByText("codegraph")).not.toBeInTheDocument();
    expect(screen.getByText("legacy-mcp")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "全部 (2)" }));
    expect(screen.getByText("codegraph")).toBeInTheDocument();
    expect(screen.getByText("legacy-mcp")).toBeInTheDocument();
  });

  it("renders empty state when no MCP servers exist", async () => {
    apiMocks.listMCPServers.mockResolvedValueOnce({
      servers: [],
      summary: { total: 0, healthy: 0, issues: 0 },
    });

    renderWorkspace();
    expect(await screen.findByText("暂无匹配的 MCP 服务器")).toBeInTheDocument();
  });

  it("opens fix diff modal for broken server and applies fix", async () => {
    renderWorkspace();
    await screen.findByText("legacy-mcp");

    await fireEvent.click(screen.getByRole("button", { name: "一键修复 Diff…" }));

    const dialog = await screen.findByRole("dialog", { name: "MCP 失效路径修复 Diff · legacy-mcp" });
    expect(within(dialog).getAllByText("/Users/test/.claude.json").length).toBeGreaterThanOrEqual(1);
    expect(within(dialog).getByText('- "command": "/old/path/legacy"')).toBeInTheDocument();
    expect(within(dialog).getByText('+ "command": "/opt/homebrew/bin/legacy"')).toBeInTheDocument();

    await fireEvent.click(within(dialog).getByRole("button", { name: "备份并修复配置" }));

    await waitFor(() => {
      expect(apiMocks.fixMCPServer).toHaveBeenCalledWith("legacy-mcp", "claude");
    });
    expect(await screen.findByText("已备份并修复 legacy-mcp 的失效路径")).toBeInTheDocument();
    expect(apiMocks.listMCPServers).toHaveBeenCalledTimes(2);
  });

  it("opens config details modal for healthy server without fix button", async () => {
    renderWorkspace();
    await screen.findByText("codegraph");

    await fireEvent.click(screen.getByRole("button", { name: "查看配置" }));

    const dialog = await screen.findByRole("dialog", { name: "MCP 配置详情 · codegraph" });
    expect(within(dialog).getByText("transport: stdio")).toBeInTheDocument();
    expect(within(dialog).getByText(/\/usr\/local\/bin\/codegraph serve --mcp/)).toBeInTheDocument();
    expect(within(dialog).getByText("/Users/test/.codex/config.toml")).toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "备份并修复配置" })).not.toBeInTheDocument();
  });

  it("deletes an MCP server both with backup and directly without backup", async () => {
    renderWorkspace();
    await screen.findByText("codegraph");

    const deleteButtons = screen.getAllByRole("button", { name: "删除" });
    await fireEvent.click(deleteButtons[0]!);
    const dialog1 = await screen.findByRole("dialog", { name: "确认删除 MCP「codegraph」？" });
    await fireEvent.click(within(dialog1).getByRole("button", { name: "备份并删除" }));

    await waitFor(() => {
      expect(apiMocks.deleteMCPServer).toHaveBeenCalledWith("codegraph", false);
    });
    expect(await screen.findByText("已备份并删除 MCP「codegraph」")).toBeInTheDocument();

    await fireEvent.click(screen.getAllByRole("button", { name: "删除" })[1]!);
    const dialog2 = await screen.findByRole("dialog", { name: "确认删除 MCP「legacy-mcp」？" });
    await fireEvent.click(within(dialog2).getByRole("button", { name: "直接删除（不备份）" }));

    await waitFor(() => {
      expect(apiMocks.deleteMCPServer).toHaveBeenCalledWith("legacy-mcp", true);
    });
    expect(await screen.findByText("已直接删除 MCP「legacy-mcp」")).toBeInTheDocument();
  });

  it("creates a new MCP server and splits command arguments by whitespace", async () => {
    renderWorkspace();
    await screen.findByText("codegraph");

    await fireEvent.click(screen.getByRole("button", { name: "+ 新增 MCP" }));
    const dialog = await screen.findByRole("dialog", { name: "新增 MCP 服务器" });

    // Empty name should not trigger API call
    await fireEvent.click(within(dialog).getByRole("button", { name: "写入配置" }));
    expect(apiMocks.upsertMCPServer).not.toHaveBeenCalled();

    const inputs = within(dialog).getAllByRole("textbox");
    await fireEvent.update(inputs[0]!, "  my-mcp  ");
    await fireEvent.update(inputs[1]!, "  npx  ");
    await fireEvent.update(inputs[2]!, "  -y   @acme/mcp-server  ");

    await fireEvent.click(within(dialog).getByRole("button", { name: "写入配置" }));

    await waitFor(() => {
      expect(apiMocks.upsertMCPServer).toHaveBeenCalledWith({
        name: "my-mcp",
        transport: "stdio",
        command: "npx",
        args: ["-y", "@acme/mcp-server"],
        url: "",
        env: {},
        targets: { codex: true, antigravity: true, claude: true, cursor: true, opencode: true },
      });
    });
    expect(await screen.findByText("已写入 MCP 配置并自动备份原文件")).toBeInTheDocument();
  });

  it("displays error alerts when create, fix, or delete mutations fail", async () => {
    renderWorkspace();
    await screen.findByText("codegraph");

    // 1. Create failure shows alert inside dialog without losing form
    apiMocks.upsertMCPServer.mockRejectedValueOnce(new Error("写入权限不足"));
    await fireEvent.click(screen.getByRole("button", { name: "+ 新增 MCP" }));
    const createDialog = await screen.findByRole("dialog", { name: "新增 MCP 服务器" });
    await fireEvent.update(within(createDialog).getAllByRole("textbox")[0]!, "broken-mcp");
    await fireEvent.click(within(createDialog).getByRole("button", { name: "写入配置" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("写入权限不足");
    await fireEvent.click(within(createDialog).getByRole("button", { name: "取消" }));

    // 2. Fix failure closes dialog and shows page-level error alert
    apiMocks.fixMCPServer.mockRejectedValueOnce(new Error("自动修复失败"));
    await fireEvent.click(screen.getByRole("button", { name: "一键修复 Diff…" }));
    const fixDialog = await screen.findByRole("dialog", { name: "MCP 失效路径修复 Diff · legacy-mcp" });
    await fireEvent.click(within(fixDialog).getByRole("button", { name: "备份并修复配置" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("自动修复失败");

    // 3. Delete failure closes confirm dialog and shows page-level error alert
    apiMocks.deleteMCPServer.mockRejectedValueOnce(new Error("删除配置文件被锁定"));
    await fireEvent.click(screen.getAllByRole("button", { name: "删除" })[0]!);
    const deleteDialog = await screen.findByRole("dialog", { name: "确认删除 MCP「codegraph」？" });
    await fireEvent.click(within(deleteDialog).getByRole("button", { name: "备份并删除" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("删除配置文件被锁定");
  });
});
