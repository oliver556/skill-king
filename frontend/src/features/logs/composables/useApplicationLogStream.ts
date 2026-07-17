import { onBeforeUnmount, shallowRef, watch, type MaybeRefOrGetter } from "vue";
import { toValue } from "vue";

import type { ApplicationLogEntry } from "../types";

export function useApplicationLogStream(enabled: MaybeRefOrGetter<boolean>) {
  const liveEntries = shallowRef<ApplicationLogEntry[]>([]);
  let source: EventSource | null = null;

  function disconnect() {
    source?.close();
    source = null;
  }

  function connect() {
    disconnect();
    source = new EventSource("/api/logs/application/stream");
    source.addEventListener("application-log", (rawEvent) => {
      const entry = JSON.parse((rawEvent as MessageEvent<string>).data) as ApplicationLogEntry;
      liveEntries.value = [...liveEntries.value.slice(-499), entry];
    });
  }

  watch(() => toValue(enabled), (isEnabled) => {
    if (isEnabled) connect();
    else disconnect();
  }, { immediate: true });

  onBeforeUnmount(disconnect);

  return { liveEntries, disconnect };
}
