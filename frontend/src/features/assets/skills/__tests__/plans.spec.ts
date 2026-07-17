import { afterEach, describe, expect, it, vi } from "vitest";

import {
  applyPlan,
  createAdoptPlan,
  createBindPlan,
  createCopyPlan,
  createEditPlan,
  createUnbindPlan,
  createUpdatePlan,
  getOperation,
  getPlan,
  listOperations,
} from "../plans";

function mockResponse(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: vi.fn().mockResolvedValue(body),
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Plan and audit API", () => {
  it("posts an adopt Plan request to an encoded Skill ID", async () => {
    const plan = { id: "plan-1", kind: "adopt" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(plan, 201));
    vi.stubGlobal("fetch", fetchMock);
    const request = { expectedContentHash: "sha256:reviewed" };

    await expect(createAdoptPlan("candidate/sites", request)).resolves.toEqual(plan);

    expect(fetchMock).toHaveBeenCalledWith("/api/skills/candidate%2Fsites/plans/adopt", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    });
  });

  it("posts a USER bind Plan request to an encoded Skill ID", async () => {
    const kind = "bind";
    const plan = { id: `plan-${kind}`, kind };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(plan, 201));
    vi.stubGlobal("fetch", fetchMock);
    const request = {
      harness: "codex" as const,
      scope: "user" as const,
      expectedContentHash: "sha256:reviewed",
    };

    await expect(createBindPlan("managed/sites", request)).resolves.toEqual(plan);

    expect(fetchMock).toHaveBeenCalledWith(`/api/skills/managed%2Fsites/plans/${kind}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    });
  });

  it("posts a legacy REPO unbind Plan request without project context", async () => {
    const plan = { id: "plan-unbind", kind: "unbind" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(plan, 201));
    vi.stubGlobal("fetch", fetchMock);
    const request = {
      harness: "codex" as const,
      scope: "repo" as const,
      expectedContentHash: "sha256:reviewed",
    };

    await expect(createUnbindPlan("managed/sites", request)).resolves.toEqual(plan);

    expect(fetchMock).toHaveBeenCalledWith("/api/skills/managed%2Fsites/plans/unbind", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    });
  });

  it.each([
    ["copy", createCopyPlan, { expectedContentHash: "hash" }],
    ["edit", createEditPlan, { expectedContentHash: "hash", documentRaw: "---\nname: skill\n---\n" }],
    ["update", createUpdatePlan, { expectedContentHash: "hash", strategy: "merge" as const }],
  ] as const)("posts a %s lifecycle Plan request", async (kind, createPlan, request) => {
    const plan = { id: `plan-${kind}`, kind };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(plan, 201));
    vi.stubGlobal("fetch", fetchMock);

    const invoke = createPlan as unknown as (skillId: string, body: Record<string, string>) => Promise<unknown>;
    await expect(invoke("managed/skill", request)).resolves.toEqual(plan);

    expect(fetchMock).toHaveBeenCalledWith(`/api/skills/managed%2Fskill/plans/${kind}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    });
  });

  it("loads an encoded Plan ID", async () => {
    const plan = { id: "plan/review" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(plan));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getPlan("plan/review")).resolves.toEqual(plan);

    expect(fetchMock).toHaveBeenCalledWith("/api/plans/plan%2Freview");
  });

  it("applies an encoded Plan ID with an empty POST", async () => {
    const result = { operationId: "operation-1", applied: true };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(result));
    vi.stubGlobal("fetch", fetchMock);

    await expect(applyPlan("plan/review")).resolves.toEqual(result);

    expect(fetchMock).toHaveBeenCalledWith("/api/plans/plan%2Freview/apply", {
      method: "POST",
    });
  });

  it("lists Operations without a query string by default", async () => {
    const result = { operations: [] };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(result));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listOperations()).resolves.toEqual(result);

    expect(fetchMock).toHaveBeenCalledWith("/api/operations");
  });

  it("serializes Operation filters", async () => {
    const result = { operations: [], nextCursor: "next/page" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(result));
    vi.stubGlobal("fetch", fetchMock);

    await expect(
      listOperations({
        planId: "plan/review",
        skillId: "managed/sites",
        status: "failed",
        limit: 25,
        cursor: "next/page",
      }),
    ).resolves.toEqual(result);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/operations?planId=plan%2Freview&skillId=managed%2Fsites&status=failed&limit=25&cursor=next%2Fpage",
    );
  });

  it("loads an encoded Operation ID", async () => {
    const operation = { id: "operation/apply" };
    const fetchMock = vi.fn().mockResolvedValue(mockResponse(operation));
    vi.stubGlobal("fetch", fetchMock);

    await expect(getOperation("operation/apply")).resolves.toEqual(operation);

    expect(fetchMock).toHaveBeenCalledWith("/api/operations/operation%2Fapply");
  });

  it("surfaces fetchJson HTTP errors", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(mockResponse({ error: "failed" }, 409)));

    await expect(applyPlan("plan-1")).rejects.toThrow("Request failed: 409");
  });
});
