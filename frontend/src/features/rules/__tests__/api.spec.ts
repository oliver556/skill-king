import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import {
  adoptRuleBlocks,
  deleteRule,
  getRulesSnapshot,
  previewRuleDiff,
  reorderRules,
  saveRule,
  setTargetRuleOrder,
  syncRules,
} from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Rules API", () => {
  it("loads snapshot, saves, deletes, and reorders rules", async () => {
    const snapshot = { rules: [], targets: [] };
    const savedRule = { id: "r-1", scope: "base", title: "Rule 1", summary: "", body: "Body", targets: {} };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(snapshot), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(savedRule), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ ok: true }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(snapshot), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getRulesSnapshot()).resolves.toEqual(snapshot);
    await expect(saveRule({ scope: "base", title: "Rule 1", body: "Body" })).resolves.toEqual(savedRule);
    await expect(deleteRule("rule/1")).resolves.toEqual({ ok: true });
    await expect(reorderRules("base", ["r-2", "r-1"])).resolves.toEqual(snapshot);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/rules");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/rules", {
      method: "POST",
      body: JSON.stringify({ scope: "base", title: "Rule 1", body: "Body" }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/rules/rule%2F1", { method: "DELETE" });
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/rules/reorder", {
      method: "POST",
      body: JSON.stringify({ scope: "base", ids: ["r-2", "r-1"] }),
    });
  });

  it("handles target order, reverse adopt, diff preview, and sync endpoints", async () => {
    const snapshot = { rules: [], targets: [] };
    const diff = {
      targetId: "codex",
      label: "Codex",
      path: "/Users/test/.codex/AGENTS.md",
      status: "drift",
      backupPath: "/tmp/bak",
      activeRuleCount: 1,
      lines: [{ type: "add", text: "+ rule" }],
    };
    const syncRes = { syncedTargets: ["codex"], backupDir: "/tmp/bak" };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(snapshot), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(snapshot), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(diff), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(syncRes), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(syncRes), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(setTargetRuleOrder("claude code", ["r-1"])).resolves.toEqual(snapshot);
    await expect(
      adoptRuleBlocks("codex", [{ blockId: "b-1", title: "T", choice: "base", mergedText: "line" }], true),
    ).resolves.toEqual(snapshot);
    await expect(previewRuleDiff("codex")).resolves.toEqual(diff);
    await expect(syncRules()).resolves.toEqual(syncRes);
    await expect(syncRules(["codex"])).resolves.toEqual(syncRes);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/rules/targets/claude%20code/order", {
      method: "POST",
      body: JSON.stringify({ ids: ["r-1"] }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/rules/targets/codex/adopt", {
      method: "POST",
      body: JSON.stringify({
        decisions: [{ blockId: "b-1", title: "T", choice: "base", mergedText: "line" }],
        skipBackup: true,
      }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/rules/targets/codex/diff");
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/rules/sync", {
      method: "POST",
      body: JSON.stringify({ targetIds: [] }),
    });
    expect(fetchMock).toHaveBeenNthCalledWith(5, "/api/rules/sync", {
      method: "POST",
      body: JSON.stringify({ targetIds: ["codex"] }),
    });
  });

  it("throws ApiError when rules API returns an error", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ error: { code: "SYNC_FAILED", message: "Write denied" } }), { status: 500 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(syncRules(["codex"])).rejects.toMatchObject({
      name: "ApiError",
      status: 500,
      code: "SYNC_FAILED",
      message: "Write denied",
    } satisfies Partial<ApiError>);
  });
});
