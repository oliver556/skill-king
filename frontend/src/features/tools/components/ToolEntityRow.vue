<script setup lang="ts">
import { LoaderCircle } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useToolsCopy } from "../i18n";
import type { ToolAction, ToolRowView } from "../types";

const props = defineProps<{ tool: ToolRowView }>();
const emit = defineEmits<{ action: [action: ToolAction | "manage", tool: ToolRowView] }>();
const copy = useToolsCopy();

function actionLabel(action: ToolAction | "manage") {
  return copy.value.actions[action];
}

function statusText(status: string) {
  return (copy.value.status as Record<string, string>)[status] ?? status;
}
</script>

<template>
  <article class="grid min-h-[104px] grid-cols-[44px_minmax(240px,1.3fr)_minmax(180px,.65fr)_minmax(210px,.8fr)_auto] items-center gap-3.5 border-b border-[var(--border)] p-3.5 last:border-b-0 max-[1080px]:grid-cols-[44px_minmax(220px,1fr)_minmax(180px,.7fr)_auto] max-[680px]:grid-cols-[40px_minmax(0,1fr)]">
    <div class="grid size-11 place-items-center rounded-[8px] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-xs font-bold text-[var(--accent)] max-[680px]:size-10">{{ tool.mark }}</div>
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-2">
        <h2 class="text-[15px] font-[780]">{{ tool.definition.name }}</h2>
        <Badge :variant="tool.updateState === 'available' ? 'warning' : tool.installState === 'installed' ? 'success' : 'default'">{{ statusText(tool.statusLabel) }}</Badge>
        <Badge>{{ tool.definition.kind === 'cli' ? copy.aiCli : copy.desktop }}</Badge>
      </div>
      <p class="mt-1.5 text-xs text-[var(--muted)]">{{ tool.definition.description }}</p>
      <p class="mt-1.5 overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ tool.executablePath || copy.noPath }}</p>
    </div>
    <div class="grid gap-1 text-xs text-[var(--muted)] max-[680px]:col-start-2">
      <span>{{ copy.currentVersion }} <strong class="text-[var(--ink)]">{{ tool.currentVersion || '-' }}</strong></span>
      <span>{{ copy.latestVersion }} {{ tool.latestVersion || '-' }}</span>
      <span>{{ copy.channel }} <strong class="text-[var(--ink)]">{{ tool.installChannel }}</strong></span>
      <span>{{ copy.scope }} <strong class="text-[var(--ink)]">{{ copy.scopes[tool.installScope] }}</strong></span>
    </div>
    <div class="flex flex-wrap gap-1.5 max-[1080px]:hidden max-[680px]:col-start-2 max-[680px]:flex">
      <Badge>Skill {{ tool.assetCounts.skills }}</Badge><Badge>MCP {{ tool.assetCounts.mcpServers }}</Badge><Badge>Plugin {{ tool.assetCounts.plugins }}</Badge>
    </div>
    <div class="flex min-w-[104px] justify-end gap-2 max-[680px]:col-start-2 max-[680px]:justify-start">
      <Button v-if="tool.primaryAction !== 'manage'" :variant="tool.primaryAction === 'install' || tool.primaryAction === 'update' || tool.primaryAction === 'repair' ? 'primary' : 'default'" :disabled="Boolean(tool.activeOperation)" @click="emit('action', tool.primaryAction, props.tool)">
        <LoaderCircle v-if="tool.activeOperation" class="size-4 animate-spin" aria-hidden="true" />
        {{ tool.activeOperation ? statusText(tool.activeOperation.status) : actionLabel(tool.primaryAction) }}
      </Button>
      <Button :disabled="Boolean(tool.activeOperation)" @click="emit('action', 'manage', props.tool)">{{ copy.manage }}</Button>
    </div>
  </article>
</template>
