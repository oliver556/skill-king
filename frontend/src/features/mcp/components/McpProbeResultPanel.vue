<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Clock,
  Search,
  ShieldAlert,
  Wrench,
} from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import type { MCPProbeResult, MCPProbeStatus } from "../api";
import { useMcpCopy } from "../i18n";

const props = withDefaults(defineProps<{
  result: MCPProbeResult | null;
  error?: string;
  defaultExpanded?: boolean;
}>(), {
  error: "",
  defaultExpanded: false,
});

const copy = useMcpCopy();
const expanded = shallowRef(props.defaultExpanded);
const toolSearch = shallowRef("");

watch(
  () => props.result?.probedAt,
  () => {
    toolSearch.value = "";
    if (props.defaultExpanded) {
      expanded.value = true;
    }
  },
);

function statusBadgeVariant(status: MCPProbeStatus): "success" | "warning" | "destructive" {
  if (status === "ok") return "success";
  if (status === "auth_error" || status === "unsupported") return "warning";
  return "destructive";
}

const serverInfoText = computed(() => {
  const res = props.result;
  if (!res) return "";
  if (res.serverName && res.serverVersion) return `${res.serverName} v${res.serverVersion}`;
  return res.serverName || res.serverVersion || "";
});

const filteredTools = computed(() => {
  const tools = props.result?.tools ?? [];
  const needle = toolSearch.value.trim().toLocaleLowerCase();
  if (!needle) return tools;
  return tools.filter((tool) =>
    `${tool.name} ${tool.description ?? ""}`.toLocaleLowerCase().includes(needle),
  );
});
</script>

<template>
  <div v-if="result || error" class="grid min-w-0 gap-2">
    <!-- Request-level failure before getting a structured MCPProbeResult -->
    <div
      v-if="error && !result"
      role="alert"
      class="flex items-start gap-2 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
    >
      <ShieldAlert class="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
      <span class="min-w-0 break-words">{{ error }}</span>
    </div>

    <!-- Structured Probe Result -->
    <template v-else-if="result">
      <!-- Success / Reachable Summary -->
      <div
        v-if="result.ok"
        class="grid min-w-0 gap-2 rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)]/50 px-3 py-2 text-xs"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-1.5">
            <Badge :variant="statusBadgeVariant(result.status)">
              <CheckCircle2 class="size-3" aria-hidden="true" />
              {{ copy.probe.status[result.status] }}
            </Badge>
            <Badge variant="default">
              <Clock class="size-3" aria-hidden="true" />
              {{ copy.probe.latency(result.latencyMs) }}
            </Badge>
            <Badge variant="default">
              <Wrench class="size-3" aria-hidden="true" />
              {{ copy.probe.toolCount(result.toolCount) }}
            </Badge>
            <Badge v-if="result.protocolVersion" variant="default">
              {{ copy.probe.protocolLabel }} {{ result.protocolVersion }}
            </Badge>
            <Badge v-if="serverInfoText" variant="default">
              {{ copy.probe.serverLabel }}: {{ serverInfoText }}
            </Badge>
          </div>

          <Button
            v-if="result.tools.length > 0"
            size="sm"
            variant="ghost"
            class="min-h-7 px-2 text-xs"
            :aria-expanded="expanded"
            @click="expanded = !expanded"
          >
            <ChevronUp v-if="expanded" class="size-3.5" aria-hidden="true" />
            <ChevronDown v-else class="size-3.5" aria-hidden="true" />
            {{ expanded ? copy.probe.collapseTools : copy.probe.expandTools(result.toolCount) }}
          </Button>
        </div>

        <p v-if="result.toolCount === 0" class="text-[11px] text-[var(--muted)]">
          {{ copy.probe.noTools }}
        </p>

        <!-- Expandable searchable tools list -->
        <div
          v-if="expanded && result.tools.length > 0"
          class="grid min-w-0 gap-2 border-t border-[var(--border)] pt-2"
        >
          <label class="relative block">
            <Search
              class="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-[var(--subtle)]"
              aria-hidden="true"
            />
            <Input
              v-model="toolSearch"
              class="min-h-8 bg-[var(--panel)] pr-2.5 pl-8 text-xs"
              :placeholder="copy.probe.searchToolsPlaceholder"
              :aria-label="copy.probe.searchToolsPlaceholder"
            />
          </label>

          <p v-if="result.toolsTruncated" class="text-[11px] text-[var(--muted)]">
            {{ copy.probe.toolsTruncated(result.tools.length, result.toolCount) }}
          </p>

          <p v-if="filteredTools.length === 0" class="py-2 text-center text-xs text-[var(--muted)]">
            {{ copy.probe.noMatchingTools }}
          </p>

          <ul
            v-else
            class="m-0 grid max-h-56 list-none divide-y divide-[var(--border)] overflow-auto rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] p-0"
          >
            <li
              v-for="tool in filteredTools"
              :key="tool.name"
              class="grid gap-0.5 px-2.5 py-2 text-xs"
            >
              <code class="font-[var(--font-mono)] font-semibold text-[var(--ink)]">
                {{ tool.name }}
              </code>
              <span v-if="tool.description" class="text-[11px] leading-relaxed text-[var(--muted)]">
                {{ tool.description }}
              </span>
            </li>
          </ul>
        </div>
      </div>

      <!-- Failed / Auth Error / Timeout Alert -->
      <div
        v-else
        role="alert"
        class="grid min-w-0 gap-1.5 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs"
      >
        <div class="flex flex-wrap items-center gap-1.5">
          <Badge :variant="statusBadgeVariant(result.status)">
            <AlertTriangle class="size-3" aria-hidden="true" />
            {{ copy.probe.status[result.status] }}
          </Badge>
          <Badge variant="default">
            <Clock class="size-3" aria-hidden="true" />
            {{ copy.probe.latency(result.latencyMs) }}
          </Badge>
          <Badge v-if="result.protocolVersion" variant="default">
            {{ copy.probe.protocolLabel }} {{ result.protocolVersion }}
          </Badge>
        </div>

        <p class="break-words text-[var(--destructive)]">
          {{ result.errorMessage || error || copy.probe.failedFallback }}
        </p>

        <div v-if="result.stderrSnippet" class="grid gap-1">
          <span class="text-[11px] font-semibold text-[var(--muted)]">{{ copy.probe.stderrLabel }}</span>
          <pre class="m-0 max-h-32 overflow-auto whitespace-pre-wrap break-all rounded border border-[var(--border)] bg-[var(--bg)] p-2 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ result.stderrSnippet }}</pre>
        </div>
      </div>
    </template>
  </div>
</template>
