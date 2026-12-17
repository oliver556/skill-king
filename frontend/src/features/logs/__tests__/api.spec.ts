import { beforeEach, describe, expect, it, vi } from "vitest";

import {
  applyRollbackPlan,
  createRollbackPlan,
  getSkillOperation,
  getToolOperation,
  listApplicationLogs,
  listToolOperations,
} from "../api";

describe("log api", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("loads persistent application and operation logs", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(JSON.stringify({ entries: [] }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ operations: [] }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ id: "op-1" }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ id: "skill-op-1" }), { status: 200 }));

    await listApplicationLogs(200);
    await listToolOperations();
    await getToolOperation("op-1");
    await getSkillOperation("skill-op-1");

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/logs/application?limit=200");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/tool-operations");
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/tool-operations/op-1");
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/operations/skill-op-1");
  });

  it("creates and applies manual rollback plans", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(JSON.stringify({ id: "plan-rb-1", kind: "rollback", canApply: true }), { status: 201 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ operationId: "op-rb-1", planId: "plan-rb-1", applied: true, rolledBack: false }), { status: 200 }));

    await createRollbackPlan("skill-op/1");
    await applyRollbackPlan("plan-rb/1");

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/operations/skill-op%2F1/plans/rollback", { method: "POST" });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/plans/plan-rb%2F1/apply", { method: "POST" });
  });
});
