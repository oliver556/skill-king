import { fireEvent, screen } from "@testing-library/vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";

import ToolOperationDialog from "../ToolOperationDialog.vue";

class EventSourceMock {
  static instances: EventSourceMock[] = [];
  readonly listeners = new Map<string, Array<(event: MessageEvent) => void>>();
  close = vi.fn();

  constructor(readonly url: string) {
    EventSourceMock.instances.push(this);
  }

  addEventListener(type: string, listener: EventListener) {
    const listeners = this.listeners.get(type) ?? [];
    listeners.push(listener as (event: MessageEvent) => void);
    this.listeners.set(type, listeners);
  }

  emit(type: string, data: unknown) {
    for (const listener of this.listeners.get(type) ?? []) {
      listener(new MessageEvent(type, { data: JSON.stringify(data) }));
    }
  }
}

describe("ToolOperationDialog", () => {
  beforeEach(() => {
    EventSourceMock.instances = [];
    vi.stubGlobal("EventSource", EventSourceMock);
    Object.assign(navigator, { clipboard: { writeText: vi.fn().mockResolvedValue(undefined) } });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("shows only live output and destroys it when closed", async () => {
    const view = render(ToolOperationDialog, {
      props: {
        open: true,
        operationId: "op-1",
        toolName: "Claude Code",
        action: "update",
      },
    });

    expect(EventSourceMock.instances[0]?.url).toBe("/api/tool-operations/op-1/stream");
    EventSourceMock.instances[0]?.emit("operation", { type: "output", stream: "stdout", data: "Downloading...\n", occurredAt: "2026-07-17T00:00:00Z" });
    EventSourceMock.instances[0]?.emit("operation", { type: "output", stream: "stderr", data: "warning\n", occurredAt: "2026-07-17T00:00:01Z" });
    EventSourceMock.instances[0]?.emit("operation", { type: "status", status: "succeeded", occurredAt: "2026-07-17T00:00:02Z" });

    expect(await screen.findByText(/Downloading/)).toBeInTheDocument();
    expect(screen.getByText(/warning/)).toHaveClass("text-[var(--warning)]");
    expect(screen.getByText("Succeeded")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "Close live output" }));
    expect(EventSourceMock.instances[0]?.close).toHaveBeenCalledOnce();

    await view.rerender({ open: true, operationId: "op-2", toolName: "Codex CLI", action: "repair" });
    expect(screen.queryByText(/Downloading/)).not.toBeInTheDocument();
    expect(EventSourceMock.instances[1]?.url).toBe("/api/tool-operations/op-2/stream");
  });
});
