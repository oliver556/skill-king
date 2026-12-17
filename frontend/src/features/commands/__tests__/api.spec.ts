import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { deleteCommand, listCommands, saveCommand } from "../api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Commands API", () => {
  it("lists commands from /api/commands", async () => {
    const payload = {
      items: [],
      summary: { total: 0, synced: 0, drifted: 0 },
    };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(payload), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(listCommands()).resolves.toEqual(payload);
    expect(fetchMock).toHaveBeenCalledWith("/api/commands");
  });

  it("saves a command with POST /api/commands", async () => {
    const body = {
      name: "review-pr",
      body: "# Review PR\nCheck edge cases.",
      targets: { codex: true, claude: true, cursor: false },
    };
    const response = { items: [], summary: { total: 1, synced: 1, drifted: 0 } };
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(saveCommand(body)).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/commands", {
      method: "POST",
      body: JSON.stringify(body),
    });
  });

  it("deletes a command with encoded name and optional backup=false query", async () => {
    const response = { items: [], summary: { total: 0, synced: 0, drifted: 0 } };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(response), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(deleteCommand("team/pr review")).resolves.toEqual(response);
    await expect(deleteCommand("team/pr review", true)).resolves.toEqual(response);

    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/commands/team%2Fpr%20review", { method: "DELETE" });
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/commands/team%2Fpr%20review?backup=false", { method: "DELETE" });
  });

  it("throws ApiError on failed command API request", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({ error: { code: "INVALID_NAME", message: "Invalid command name" } }),
        { status: 400 },
      ),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(saveCommand({ name: "../bad", body: "x", targets: {} })).rejects.toMatchObject({
      name: "ApiError",
      status: 400,
      code: "INVALID_NAME",
      message: "Invalid command name",
    } satisfies Partial<ApiError>);
  });
});
