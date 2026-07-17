import { computed, onBeforeUnmount, shallowRef, watch, type MaybeRefOrGetter } from "vue";
import { toValue } from "vue";

import type { ToolOperationStatus, ToolOperationStreamEvent } from "../types";

export interface ToolOutputChunk {
  id: number;
  stream: "stdout" | "stderr";
  data: string;
}

export function useToolOperationStream(
  operationId: MaybeRefOrGetter<string | null>,
  enabled: MaybeRefOrGetter<boolean>,
  initialStatus: MaybeRefOrGetter<ToolOperationStatus>,
) {
  const chunks = shallowRef<ToolOutputChunk[]>([]);
  const status = shallowRef<ToolOperationStatus>(toValue(initialStatus));
  let source: EventSource | null = null;
  let chunkId = 0;

  function disconnect(clear = true) {
    source?.close();
    source = null;
    if (clear) {
      chunks.value = [];
      chunkId = 0;
    }
  }

  function connect(id: string) {
    disconnect();
    status.value = toValue(initialStatus);
    source = new EventSource(`/api/tool-operations/${encodeURIComponent(id)}/stream`);
    source.addEventListener("operation", (rawEvent) => {
      const event = JSON.parse((rawEvent as MessageEvent<string>).data) as ToolOperationStreamEvent;
      if (event.type === "status" && event.status) {
        status.value = event.status;
      }
      if (event.type === "output" && event.stream && event.data) {
        chunks.value = [...chunks.value, { id: ++chunkId, stream: event.stream, data: event.data }];
      }
    });
  }

  watch(
    () => [toValue(operationId), toValue(enabled)] as const,
    ([id, isEnabled]) => {
      if (id && isEnabled) connect(id);
      else disconnect();
    },
    { immediate: true },
  );

  onBeforeUnmount(() => disconnect());

  return {
    chunks,
    output: computed(() => chunks.value.map((chunk) => chunk.data).join("")),
    status,
    disconnect,
  };
}
