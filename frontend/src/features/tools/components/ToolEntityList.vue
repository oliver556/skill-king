<script setup lang="ts">
import { shallowRef } from "vue";
import { ChevronDown, ChevronUp } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import { desktopDownloadUrl, isToolUnhealthy } from "../mappers";
import ToolEntityRow from "./ToolEntityRow.vue";
import type { ToolAction, ToolRowView } from "../types";

const props = defineProps<{
  tools: readonly ToolRowView[];
  moreTools?: readonly ToolRowView[];
  moreLabel?: string;
  viewMode?: "list" | "grid";
  hideKindBadge?: boolean;
}>();
const emit = defineEmits<{ action: [action: ToolAction | "manage", tool: ToolRowView, options?: { forceOfficialRegistry?: boolean }] }>();
const copy = useToolsCopy();
const moreOpen = shallowRef(false);

function forwardAction(action: ToolAction | "manage", tool: ToolRowView, options?: { forceOfficialRegistry?: boolean }) {
  if (options) {
    emit("action", action, tool, options);
  } else {
    emit("action", action, tool);
  }
}

function badgeVariant(tool: ToolRowView) {
  if (isToolUnhealthy(tool)) return "destructive";
  if (tool.updateState === "available") return "warning";
  if (tool.installState === "installed") return "success";
  return "default";
}

function statusText(status: string) {
  return (copy.value.status as Record<string, string>)[status] ?? status;
}

function actionLabel(action: ToolAction | "manage") {
  return copy.value.actions[action];
}
</script>

<template>
  <div v-if="viewMode === 'grid'" class="grid gap-3">
    <div class="grid grid-cols-[repeat(auto-fill,minmax(290px,1fr))] gap-3">
      <article
        v-for="tool in tools"
        :key="tool.definition.id"
        class="flex flex-col justify-between gap-3 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-4 transition hover:border-[var(--border-strong)]"
      >
        <div class="flex items-start gap-3">
          <div class="grid size-10 shrink-0 place-items-center rounded-[9px] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-xs font-bold text-[var(--accent)]">{{ tool.mark }}</div>
          <div class="min-w-0 flex-1">
            <div class="flex items-center justify-between gap-2">
              <h3 class="truncate text-sm font-[740]" :class="tool.installState === 'installed' ? 'text-[var(--ink)]' : 'text-[var(--muted)]'">{{ tool.definition.name }}</h3>
              <Badge :variant="badgeVariant(tool)">{{ statusText(tool.statusLabel) }}</Badge>
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-1.5 font-[var(--font-mono)] text-xs text-[var(--muted)]">
              <strong class="text-[var(--ink)]">{{ tool.currentVersion || '-' }}</strong>
              <template v-if="tool.updateState === 'available' && tool.latestVersion">
                → <strong class="text-[var(--warning)]">{{ tool.latestVersion }}</strong>
              </template>
              <Badge v-if="tool.alternatePaths?.length" variant="warning">{{ copy.multiplePathsBadge }}</Badge>
            </div>
          </div>
        </div>
        <div class="truncate rounded-[var(--radius-sm)] bg-[var(--panel-2)] px-2.5 py-1.5 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
          {{ tool.executablePath || tool.definition.description }}
        </div>
        <div class="flex items-center justify-between gap-2">
          <div class="flex flex-wrap gap-1">
            <Badge v-if="tool.installState === 'installed'">Skill {{ tool.assetCounts.skills }}</Badge>
            <Badge v-if="tool.assetCounts.mcpServers > 0">MCP {{ tool.assetCounts.mcpServers }}</Badge>
          </div>
          <div class="flex items-center gap-1.5">
            <Button
              v-if="tool.primaryAction !== 'manage'"
              size="sm"
              :variant="tool.primaryAction === 'install' || tool.primaryAction === 'update' || tool.primaryAction === 'repair' ? 'primary' : 'default'"
              :disabled="Boolean(tool.activeOperation)"
              @click="forwardAction(tool.primaryAction, tool)"
            >
              {{ actionLabel(tool.primaryAction) }}
            </Button>
            <Button
              v-else-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'"
              size="sm"
              :disabled="Boolean(tool.activeOperation)"
              @click="forwardAction('repair', tool)"
            >
              {{ copy.actions.repair }}
            </Button>
            <Button
              v-else-if="tool.definition.managementMode !== 'full' && tool.updateState === 'available'"
              size="sm"
              variant="primary"
              as-child
            >
              <a :href="desktopDownloadUrl(tool.definition.id, tool.definition.officialDocs)" target="_blank" rel="noreferrer">{{ copy.downloadUpdate }}</a>
            </Button>
            <Button
              v-else-if="tool.definition.managementMode !== 'full' && tool.installState !== 'installed'"
              size="sm"
              as-child
            >
              <a :href="desktopDownloadUrl(tool.definition.id, tool.definition.officialDocs)" target="_blank" rel="noreferrer">{{ copy.downloadApp }}</a>
            </Button>
            <Button size="sm" :disabled="Boolean(tool.activeOperation)" @click="forwardAction('manage', tool)">{{ copy.manage }}</Button>
          </div>
        </div>
      </article>
    </div>

    <div v-if="moreTools?.length" class="grid gap-3">
      <Button
        variant="outline"
        size="sm"
        class="w-fit border-[var(--border)] bg-[var(--panel)] text-[var(--muted)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
        :aria-expanded="moreOpen"
        @click="moreOpen = !moreOpen"
      >
        <span>{{ props.moreLabel || copy.moreTools }}</span>
        <span class="rounded-full bg-[var(--panel-2)] px-1.5 py-0.5 font-[var(--font-mono)] text-[10px]">{{ moreTools.length }}</span>
        <ChevronUp v-if="moreOpen" class="size-3.5" aria-hidden="true" />
        <ChevronDown v-else class="size-3.5" aria-hidden="true" />
      </Button>
      <div v-if="moreOpen" class="grid grid-cols-[repeat(auto-fill,minmax(290px,1fr))] gap-3">
        <article
          v-for="tool in moreTools"
          :key="tool.definition.id"
          class="flex flex-col justify-between gap-3 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-4"
        >
          <div class="flex items-start gap-3">
            <div class="grid size-10 shrink-0 place-items-center rounded-[9px] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-xs font-bold text-[var(--muted)]">{{ tool.mark }}</div>
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <h3 class="truncate text-sm font-[740] text-[var(--muted)]">{{ tool.definition.name }}</h3>
                <Badge>{{ statusText(tool.statusLabel) }}</Badge>
              </div>
              <p class="mt-1 line-clamp-1 text-xs text-[var(--muted)]">{{ tool.definition.description }}</p>
            </div>
          </div>
          <div class="flex items-center justify-end gap-1.5">
            <Button v-if="tool.definition.managementMode === 'full'" size="sm" variant="primary" @click="forwardAction('install', tool)">{{ copy.actions.install }}</Button>
            <Button v-else size="sm" as-child>
              <a :href="desktopDownloadUrl(tool.definition.id, tool.definition.officialDocs)" target="_blank" rel="noreferrer">{{ copy.downloadApp }}</a>
            </Button>
            <Button size="sm" @click="forwardAction('manage', tool)">{{ copy.manage }}</Button>
          </div>
        </article>
      </div>
    </div>
  </div>

  <section v-else class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]">
    <ToolEntityRow
      v-for="tool in tools"
      :key="tool.definition.id"
      :tool="tool"
      :hide-kind-badge="hideKindBadge"
      @action="forwardAction"
    />
    <template v-if="moreTools?.length">
      <Button
        variant="ghost"
        class="flex min-h-[46px] w-full justify-between rounded-none border-0 border-t border-[var(--border)] bg-transparent px-4 py-3 text-left text-[13px] font-medium text-[var(--muted)] hover:translate-y-0 hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
        :aria-expanded="moreOpen"
        @click="moreOpen = !moreOpen"
      >
        <span class="inline-flex items-center gap-2">
          <span>{{ props.moreLabel || copy.moreTools }}</span>
          <span class="rounded-full border border-[var(--border)] bg-[var(--panel-2)] px-2 py-0.5 font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ moreTools.length }}</span>
        </span>
        <ChevronUp v-if="moreOpen" class="size-4 text-[var(--subtle)]" aria-hidden="true" />
        <ChevronDown v-else class="size-4 text-[var(--subtle)]" aria-hidden="true" />
      </Button>
      <template v-if="moreOpen">
        <ToolEntityRow
          v-for="tool in moreTools"
          :key="tool.definition.id"
          :tool="tool"
          :hide-kind-badge="hideKindBadge"
          @action="forwardAction"
        />
      </template>
    </template>
  </section>
</template>
