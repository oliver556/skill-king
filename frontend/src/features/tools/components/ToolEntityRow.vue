<script setup lang="ts">
import { shallowRef } from "vue";
import { ChevronDown, ChevronUp, LoaderCircle } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useToolsCopy } from "../i18n";
import { desktopDownloadUrl, isToolUnhealthy } from "../mappers";
import type { ToolAction, ToolRowView } from "../types";

const props = defineProps<{ tool: ToolRowView; hideKindBadge?: boolean }>();
const emit = defineEmits<{ action: [action: ToolAction | "manage", tool: ToolRowView, options?: { forceOfficialRegistry?: boolean }] }>();
const copy = useToolsCopy();
const expanded = shallowRef(false);
const copied = shallowRef(false);

function actionLabel(action: ToolAction | "manage") {
  return copy.value.actions[action];
}

function statusText(status: string) {
  return (copy.value.status as Record<string, string>)[status] ?? status;
}

function badgeVariant(tool: ToolRowView) {
  if (isToolUnhealthy(tool)) return "destructive";
  if (tool.updateState === "available") return "warning";
  if (tool.installState === "installed") return "success";
  return "default";
}

async function copyExecutablePath() {
  if (!props.tool.executablePath) return;
  try {
    await navigator.clipboard.writeText(props.tool.executablePath);
    copied.value = true;
    setTimeout(() => { copied.value = false; }, 1600);
  } catch {
    // ignore clipboard errors in non-secure contexts
  }
}
</script>

<template>
  <article class="border-b border-[var(--border)] last:border-b-0">
    <div
      class="grid min-h-[82px] cursor-pointer grid-cols-[42px_minmax(220px,1.3fr)_minmax(170px,.65fr)_minmax(180px,.7fr)_auto] items-center gap-3.5 px-4 py-3 transition hover:bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] max-[1080px]:grid-cols-[42px_minmax(200px,1fr)_minmax(160px,.7fr)_auto] max-[680px]:grid-cols-[38px_minmax(0,1fr)]"
      @click="expanded = !expanded"
    >
      <div class="grid size-10 place-items-center rounded-[9px] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-xs font-bold text-[var(--accent)] max-[680px]:size-9">{{ tool.mark }}</div>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-[14.5px] font-[740]" :class="tool.installState === 'installed' ? 'text-[var(--ink)]' : 'text-[var(--muted)]'">{{ tool.definition.name }}</h2>
          <Badge :variant="badgeVariant(tool)">{{ statusText(tool.statusLabel) }}</Badge>
          <Badge v-if="!hideKindBadge">{{ tool.definition.kind === 'cli' ? copy.aiCli : copy.desktop }}</Badge>
          <Badge v-if="tool.alternatePaths?.length" variant="warning">{{ copy.multiplePathsBadge }}</Badge>
        </div>
        <p class="mt-1 overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-[11.5px]" :class="isToolUnhealthy(tool) ? 'text-[var(--destructive)]' : 'text-[var(--muted)]'">
          {{ tool.executablePath || tool.definition.description }}
        </p>
      </div>
      <div class="grid gap-0.5 text-xs text-[var(--muted)] max-[680px]:col-start-2">
        <span>
          {{ copy.currentVersion }}
          <strong class="font-[var(--font-mono)] text-[var(--ink)]">{{ tool.currentVersion || '-' }}</strong>
          <template v-if="tool.updateState === 'available' && tool.latestVersion">
            → <strong class="font-[var(--font-mono)] text-[var(--warning)]">{{ tool.latestVersion }}</strong>
          </template>
        </span>
        <span class="font-[var(--font-mono)] text-[11px]"><strong class="font-medium text-[var(--ink)]">{{ tool.installChannel }}</strong> · {{ copy.scopes[tool.installScope] }}</span>
      </div>
      <div class="flex flex-wrap gap-1.5 max-[1080px]:hidden max-[680px]:col-start-2 max-[680px]:flex">
        <Badge>Skill {{ tool.assetCounts.skills }}</Badge>
        <Badge>MCP {{ tool.assetCounts.mcpServers }}</Badge>
        <Badge>Plugin {{ tool.assetCounts.plugins }}</Badge>
      </div>
      <div class="flex min-w-[136px] items-center justify-end gap-2 max-[680px]:col-start-2 max-[680px]:justify-start" @click.stop>
        <Button v-if="tool.primaryAction !== 'manage'" :variant="tool.primaryAction === 'install' || tool.primaryAction === 'update' || tool.primaryAction === 'repair' ? 'primary' : 'default'" :disabled="Boolean(tool.activeOperation)" @click="emit('action', tool.primaryAction, props.tool)">
          <LoaderCircle v-if="tool.activeOperation" class="size-4 animate-spin" aria-hidden="true" />
          {{ tool.activeOperation ? statusText(tool.activeOperation.status) : actionLabel(tool.primaryAction) }}
        </Button>
        <Button
          v-else-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'"
          :disabled="Boolean(tool.activeOperation)"
          @click="emit('action', 'repair', props.tool)"
        >
          {{ copy.actions.repair }}
        </Button>
        <Button
          v-else-if="tool.definition.managementMode !== 'full' && tool.updateState === 'available'"
          variant="primary"
          as-child
        >
          <a :href="desktopDownloadUrl(props.tool.definition.id, props.tool.definition.officialDocs)" target="_blank" rel="noreferrer">{{ copy.downloadUpdate }}</a>
        </Button>
        <Button
          v-else-if="tool.definition.managementMode !== 'full' && tool.installState !== 'installed'"
          as-child
        >
          <a :href="desktopDownloadUrl(props.tool.definition.id, props.tool.definition.officialDocs)" target="_blank" rel="noreferrer">{{ copy.downloadApp }}</a>
        </Button>
        <Button :disabled="Boolean(tool.activeOperation)" @click="emit('action', 'manage', props.tool)">{{ copy.manage }}</Button>
        <Button
          variant="ghost"
          size="icon"
          class="size-8 border-transparent bg-transparent text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
          :aria-expanded="expanded"
          @click="expanded = !expanded"
        >
          <ChevronUp v-if="expanded" class="size-4" aria-hidden="true" />
          <ChevronDown v-else class="size-4" aria-hidden="true" />
        </Button>
      </div>
    </div>

    <div v-if="expanded" class="grid gap-3 border-t border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] py-3.5 pr-4 pl-[68px] max-[680px]:pl-4">
      <p class="text-xs text-[var(--muted)]">{{ tool.definition.description }}</p>

      <div class="flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3 py-2 text-xs">
        <code class="font-[var(--font-mono)] text-[var(--ink)] break-all">{{ tool.executablePath || copy.notDetectedHint }}</code>
        <Button v-if="tool.executablePath" type="button" size="sm" @click="copyExecutablePath">
          {{ copied ? copy.copiedPath : copy.copyPath }}
        </Button>
      </div>

      <div v-if="tool.alternatePaths?.length" class="grid gap-1 rounded-[var(--radius-sm)] border border-[color-mix(in_srgb,var(--warning)_35%,var(--border))] bg-[var(--warning-soft)] p-2.5 text-xs">
        <strong class="text-[var(--warning)]">{{ copy.alternatePathsTitle }}</strong>
        <p class="text-[var(--muted)]">{{ copy.alternatePathsHint }}</p>
        <code v-for="alt in tool.alternatePaths" :key="alt" class="font-[var(--font-mono)] text-[var(--ink)] break-all">{{ alt }}</code>
      </div>

      <div v-if="tool.diagnostics.length" class="grid gap-1.5">
        <div v-for="diag in tool.diagnostics.filter((d) => d.code !== 'multiple_installations')" :key="diag.code + diag.message" class="rounded-[var(--radius-sm)] border border-[color-mix(in_srgb,var(--warning)_30%,var(--border))] bg-[var(--warning-soft)] p-2.5 text-xs">
          <p class="font-medium text-[var(--warning)]">{{ diag.message }}</p>
          <pre v-if="diag.detail" class="mt-1 whitespace-pre-wrap font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ diag.detail }}</pre>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-end gap-2">
        <Button v-if="tool.definition.managementMode === 'full' && tool.installState === 'installed' && tool.installChannel !== 'homebrew'" size="sm" @click="emit('action', 'repair', props.tool, { forceOfficialRegistry: true })">
          {{ copy.reinstallOfficial }}
        </Button>
        <Button v-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'" size="sm" variant="destructive" @click="emit('action', 'uninstall', props.tool)">
          {{ copy.actions.uninstall }}
        </Button>
        <Button size="sm" as-child>
          <a :href="tool.definition.officialDocs" target="_blank" rel="noreferrer">{{ copy.officialDocs }} ↗</a>
        </Button>
      </div>
    </div>
  </article>
</template>
