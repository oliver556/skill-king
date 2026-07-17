import { beforeEach, describe, expect, it, vi } from "vitest";

import { getToolOperation, listApplicationLogs, listToolOperations } from "../api";

describe("log api", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("loads persistent application and operation logs", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(JSON.stringify({ entries: [] }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ operations: [] }), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ id: "op-1" }), { status: 200 }));

    await listApplicationLogs(200);
    await listToolOperations();
    await getToolOperation("op-1");

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/logs/application?limit=200");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/tool-operations");
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/tool-operations/op-1");
  });
});
