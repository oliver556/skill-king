import { describe, expect, it } from "vitest";

import { ApiError } from "@/api/client";

import { mcpCopy } from "../i18n";
import { formatMcpError, isServerAdopted, isUnadoptedDrifted } from "../utils";
import type { MCPServerItem } from "../api";

describe("MCP error localization and adoption helpers", () => {
  const codes = [
    "mcp_not_adopted",
    "mcp_not_managed",
    "mcp_external_readonly",
    "external_readonly",
    "mcp_adopt_conflict",
    "backup_required",
    "secret_in_use",
    "missing_secret",
    "missing_secret_ref",
    "opencode_jsonc_migration_required",
    "plan_expired",
    "plan_conflict",
    "stale_content",
  ] as const;

  it("localizes known MCP error codes into Chinese without leaking raw backend English", () => {
    for (const code of codes) {
      const err = new ApiError(
        "MCP server must be adopted into canonical registry before binding",
        409,
        code,
        "raw english detail",
      );
      const formatted = formatMcpError(err, "默认中文回退", mcpCopy["zh-CN"]);
      expect(formatted).not.toContain("MCP server must be adopted");
      expect(formatted).toMatch(/[\u4e00-\u9fff]/);
    }
  });

  it("localizes known MCP error codes into natural English", () => {
    for (const code of codes) {
      const err = new ApiError("raw error", 409, code, "");
      const formatted = formatMcpError(err, "Default English fallback", mcpCopy.en);
      expect(formatted).not.toBe("raw error");
      expect(formatted).not.toMatch(/[\u4e00-\u9fff]/);
    }
  });

  it("falls back to localized Chinese message when unknown backend error is raw English", () => {
    const err = new ApiError("some raw backend english error", 500, "unknown_code", "");
    expect(formatMcpError(err, "操作失败，请重试", mcpCopy["zh-CN"])).toBe("操作失败，请重试");
  });

  it("distinguishes unadopted drifted servers from adopted drifted servers", () => {
    const base: MCPServerItem = {
      id: "rea",
      name: "rea",
      transport: "stdio",
      sourceType: "global_cli",
      sourceLabel: "npx",
      managementState: "drifted",
      ownershipClass: "portable",
      bindings: { codex: true, antigravity: true },
      harnessStates: { codex: "unmanaged", antigravity: "unmanaged" },
      health: "drift",
      healthNote: "drift",
      issues: [],
    };

    expect(isServerAdopted({ ...base, adopted: false })).toBe(false);
    expect(isUnadoptedDrifted({ ...base, adopted: false })).toBe(true);
    expect(isServerAdopted(base)).toBe(false);
    expect(isUnadoptedDrifted(base)).toBe(true);

    const adoptedDrifted: MCPServerItem = {
      ...base,
      adopted: true,
      harnessStates: { codex: "synced", antigravity: "drifted" },
    };
    expect(isServerAdopted(adoptedDrifted)).toBe(true);
    expect(isUnadoptedDrifted(adoptedDrifted)).toBe(false);
  });
});
