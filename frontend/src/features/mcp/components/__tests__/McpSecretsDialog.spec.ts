import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen, waitFor, within } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";

import type { DeleteMCPSecretResponse, MCPSecretListResponse, MCPSecretMeta } from "../../api";
import McpSecretsDialog from "../McpSecretsDialog.vue";

const secretMocks = vi.hoisted(() => ({
  listMcpSecrets: vi.fn<() => Promise<MCPSecretListResponse>>(),
  upsertMcpSecret: vi.fn<(name: string, value: string, description?: string) => Promise<MCPSecretMeta>>(),
  deleteMcpSecret: vi.fn<(name: string) => Promise<DeleteMCPSecretResponse>>(),
}));

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../api")>();
  return {
    ...actual,
    listMcpSecrets: secretMocks.listMcpSecrets,
    upsertMcpSecret: secretMocks.upsertMcpSecret,
    deleteMcpSecret: secretMocks.deleteMcpSecret,
  };
});

const secretsListFixture: MCPSecretListResponse = {
  vaultPath: "/Users/test/.local/share/skill-king/secrets/mcp_secrets.json",
  permissionsOk: true,
  secrets: [
    {
      name: "GITHUB_TOKEN",
      description: "GitHub MCP token",
      referencedBy: ["github", "codegraph"],
      updatedAt: "2026-12-19T08:30:00Z",
    },
    {
      name: "UNUSED_KEY",
      description: "Temporary token",
      referencedBy: [],
      updatedAt: "2026-12-19T08:40:00Z",
    },
  ],
};

function renderDialog() {
  window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(McpSecretsDialog, {
    props: { open: true },
    global: { plugins: [[VueQueryPlugin, { queryClient }], createLocalePlugin()] },
  });
}

describe("McpSecretsDialog", () => {
  beforeEach(() => {
    secretMocks.listMcpSecrets.mockReset().mockResolvedValue(secretsListFixture);
    secretMocks.upsertMcpSecret.mockReset().mockImplementation(async (name, _value, description) => ({
      name,
      description,
      referencedBy: [],
      updatedAt: "2026-12-19T09:00:00Z",
    }));
    secretMocks.deleteMcpSecret.mockReset().mockImplementation(async (name) => ({
      deleted: true,
      name,
    }));
  });

  it("displays vault metadata and secret references without plaintext values", async () => {
    renderDialog();

    const dialog = await screen.findByRole("dialog", { name: "MCP Secret 保险库 (0600)" });
    expect(await within(dialog).findByText("GITHUB_TOKEN")).toBeInTheDocument();
    expect(within(dialog).getByText("0600 权限校验正常")).toBeInTheDocument();
    expect(within(dialog).getByText("/Users/test/.local/share/skill-king/secrets/mcp_secrets.json")).toBeInTheDocument();
    expect(within(dialog).getByText("${secret:GITHUB_TOKEN}")).toBeInTheDocument();
    expect(within(dialog).getByText("github")).toBeInTheDocument();
    expect(within(dialog).getByText("codegraph")).toBeInTheDocument();
    expect(within(dialog).getByText("暂无引用")).toBeInTheDocument();
    expect(within(dialog).getByText(/永不在界面或 API 中展示明文/)).toBeInTheDocument();
  });

  it("creates and updates a secret and clears the password input after save", async () => {
    renderDialog();

    const dialog = await screen.findByRole("dialog", { name: "MCP Secret 保险库 (0600)" });
    await within(dialog).findByText("GITHUB_TOKEN");

    const nameInput = within(dialog).getByPlaceholderText("例如：GITHUB_TOKEN") as HTMLInputElement;
    const valueInput = within(dialog).getByPlaceholderText("粘贴密钥值（提交保存后输入框自动清空）") as HTMLInputElement;
    const descInput = within(dialog).getByPlaceholderText("例如：GitHub MCP 访问令牌") as HTMLInputElement;

    expect(valueInput.type).toBe("password");

    await fireEvent.update(nameInput, "OPENAI_API_KEY");
    await fireEvent.update(valueInput, "sk-super-secret-value");
    await fireEvent.update(descInput, "OpenAI key");

    await fireEvent.click(within(dialog).getByRole("button", { name: "保存 Secret" }));

    await waitFor(() => {
      expect(secretMocks.upsertMcpSecret).toHaveBeenCalledWith(
        "OPENAI_API_KEY",
        "sk-super-secret-value",
        "OpenAI key",
      );
    });
    expect(await within(dialog).findByRole("status")).toHaveTextContent("OPENAI_API_KEY");
    expect(valueInput.value).toBe("");
    expect(dialog.textContent).not.toContain("sk-super-secret-value");

    // Rotate existing secret
    const githubRow = within(dialog).getByText("GITHUB_TOKEN").closest("li")!;
    await fireEvent.click(within(githubRow).getByRole("button", { name: "更新值" }));
    expect(nameInput).toBeDisabled();
    expect(nameInput.value).toBe("GITHUB_TOKEN");

    await fireEvent.update(valueInput, "ghp_rotated_value");
    await fireEvent.click(within(dialog).getByRole("button", { name: "更新 Secret" }));

    await waitFor(() => {
      expect(secretMocks.upsertMcpSecret).toHaveBeenCalledWith(
        "GITHUB_TOKEN",
        "ghp_rotated_value",
        "GitHub MCP token",
      );
      expect(valueInput.value).toBe("");
    });
  });

  it("deletes unreferenced secrets and blocks 409 secret_in_use with referencing MCPs", async () => {
    renderDialog();

    const dialog = await screen.findByRole("dialog", { name: "MCP Secret 保险库 (0600)" });
    await within(dialog).findByText("UNUSED_KEY");

    // 1. Delete unreferenced secret succeeds
    const unusedRow = within(dialog).getByText("UNUSED_KEY").closest("li")!;
    await fireEvent.click(within(unusedRow).getByRole("button", { name: "删除" }));
    await waitFor(() => {
      expect(secretMocks.deleteMcpSecret).toHaveBeenCalledWith("UNUSED_KEY");
    });
    expect(await within(dialog).findByRole("status")).toHaveTextContent("UNUSED_KEY");

    // 2. Delete referenced secret returns 409 secret_in_use -> alert lists referencing MCPs
    secretMocks.deleteMcpSecret.mockRejectedValueOnce(
      new ApiError("Secret is still in use", 409, "secret_in_use", "github, codegraph"),
    );
    const githubRow = within(dialog).getByText("GITHUB_TOKEN").closest("li")!;
    await fireEvent.click(within(githubRow).getByRole("button", { name: "删除" }));

    const alert = await within(dialog).findByRole("alert");
    expect(alert).toHaveTextContent("无法删除「GITHUB_TOKEN」");
    expect(alert).toHaveTextContent("github");
    expect(alert).toHaveTextContent("codegraph");
  });
});
