<script setup lang="ts">
import { ChevronLeft } from "lucide-vue-next";
import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import { desktopDownloadUrl as resolveDesktopDownloadUrl } from "../mappers";
import type { ToolAction, ToolRowView, ToolSettingsResponse } from "../types";

const props = defineProps<{
  open: boolean;
  tool: ToolRowView | null;
  settings?: ToolSettingsResponse | null;
  inline?: boolean;
}>();
const emit = defineEmits<{
  "update:open": [open: boolean];
  action: [action: ToolAction, tool: ToolRowView, options?: { forceOfficialRegistry?: boolean }];
  openSettings: [];
}>();
const copy = useToolsCopy();

function healthText(state: string) {
  return (copy.value.status as Record<string, string>)[state] ?? state;
}

function desktopDownloadUrl(tool: ToolRowView) {
  return resolveDesktopDownloadUrl(tool.definition.id, tool.definition.officialDocs);
}
</script>

<template>
  <section v-if="inline && open && tool" class="grid overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]">
    <div class="flex items-center gap-2 border-b border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] px-5 py-2.5">
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-2.5 py-1 text-xs font-[650] text-[var(--ink)] transition hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]"
        @click="emit('update:open', false)"
      >
        <ChevronLeft class="size-3.5" aria-hidden="true" />
        <span>{{ copy.title }}</span>
      </button>
      <span class="text-xs text-[var(--subtle)]">/</span>
      <span class="truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ tool.definition.name }}</span>
    </div>

    <div class="border-b border-[var(--border)] px-6 py-5">
      <h2 class="text-[22px] leading-[1.2] font-[760] text-[var(--ink)]">{{ tool.definition.name }}</h2>
      <p class="mt-2 text-sm text-[var(--muted)]">{{ copy.manageDescription }}</p>
    </div>

    <div class="grid gap-4 p-6">
      <div class="grid grid-cols-2 gap-3 text-sm max-[560px]:grid-cols-1">
        <div><span class="text-[var(--muted)]">{{ copy.health }}</span><strong class="mt-1 block">{{ healthText(tool.healthState) }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.currentVersion }}</span><strong class="mt-1 block">{{ tool.currentVersion || '-' }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.latestVersion }}</span><strong class="mt-1 block">{{ tool.latestVersion || '-' }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.channel }}</span><strong class="mt-1 block">{{ tool.installChannel }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.scope }}</span><strong class="mt-1 block">{{ copy.scopes[tool.installScope] }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.detectedAt }}</span><strong class="mt-1 block">{{ new Date(tool.detectedAt).toLocaleString() }}</strong></div>
      </div>
      <div v-if="tool.definition.managementMode === 'full' && tool.installChannel !== 'homebrew'" class="flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2.5 text-xs">
        <div class="min-w-0">
          <span class="text-[var(--muted)]">{{ copy.npmRegistry }}: </span>
          <code class="font-[var(--font-mono)] text-[var(--ink)]">{{ props.settings?.effectiveNpmRegistry || 'https://registry.npmjs.org/' }}</code>
        </div>
        <Button type="button" size="sm" @click="emit('openSettings')">{{ copy.configureSource }}</Button>
      </div>
      <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3 font-[var(--font-mono)] text-xs break-all">{{ tool.executablePath || copy.noPath }}</div>
      <div v-if="tool.alternatePaths?.length" class="grid gap-1.5 rounded-[var(--radius-md)] border border-[color-mix(in_srgb,var(--warning)_35%,var(--border))] bg-[var(--warning-soft)] p-3 text-xs">
        <strong class="text-[var(--warning)]">{{ copy.alternatePathsTitle }}</strong>
        <p class="text-[var(--muted)]">{{ copy.alternatePathsHint }}</p>
        <code v-for="alt in tool.alternatePaths" :key="alt" class="font-[var(--font-mono)] text-[var(--ink)] break-all">{{ alt }}</code>
      </div>
      <div class="flex flex-wrap gap-2"><Badge>Skill {{ tool.assetCounts.skills }}</Badge><Badge>MCP {{ tool.assetCounts.mcpServers }}</Badge><Badge>Slash {{ tool.assetCounts.slashCommands }}</Badge><Badge>Plugin {{ tool.assetCounts.plugins }}</Badge></div>
      <div v-if="tool.diagnostics.length" class="grid gap-2">
        <div v-for="item in tool.diagnostics" :key="item.code + item.message" class="rounded-[var(--radius-md)] border border-[color-mix(in_srgb,var(--warning)_30%,var(--border))] bg-[var(--warning-soft)] p-3 text-xs">
          <p class="font-medium text-[var(--warning)]">{{ item.message }}</p>
          <pre v-if="item.detail" class="mt-1 whitespace-pre-wrap font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ item.detail }}</pre>
        </div>
      </div>
    </div>

    <footer class="flex flex-wrap items-center justify-end gap-2.5 border-t border-[var(--border)] px-6 py-3.5">
      <Button as-child><a :href="tool.definition.officialDocs" target="_blank" rel="noreferrer">{{ copy.officialDocs }}</a></Button>
      <Button v-if="tool.definition.managementMode !== 'full' && tool.updateState === 'available'" variant="primary" as-child>
        <a :href="desktopDownloadUrl(tool)" target="_blank" rel="noreferrer">{{ copy.downloadUpdate }}</a>
      </Button>
      <Button v-if="tool.definition.managementMode === 'full'" @click="emit('action', 'repair', props.tool!)">{{ copy.actions.repair }}</Button>
      <Button v-if="tool.definition.managementMode === 'full' && tool.installChannel !== 'homebrew'" @click="emit('action', 'repair', props.tool!, { forceOfficialRegistry: true })">{{ copy.reinstallOfficial }}</Button>
      <Button v-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'" variant="destructive" @click="emit('action', 'uninstall', props.tool!)">{{ copy.actions.uninstall }}</Button>
    </footer>
  </section>

  <AppDialog v-else :open="open" :title="tool?.definition.name ?? copy.title" :description="copy.manageDescription" size="md" @update:open="emit('update:open', $event)">
    <div v-if="tool" class="grid gap-4">
      <div class="grid grid-cols-2 gap-3 text-sm max-[560px]:grid-cols-1">
        <div><span class="text-[var(--muted)]">{{ copy.health }}</span><strong class="mt-1 block">{{ healthText(tool.healthState) }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.currentVersion }}</span><strong class="mt-1 block">{{ tool.currentVersion || '-' }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.latestVersion }}</span><strong class="mt-1 block">{{ tool.latestVersion || '-' }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.channel }}</span><strong class="mt-1 block">{{ tool.installChannel }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.scope }}</span><strong class="mt-1 block">{{ copy.scopes[tool.installScope] }}</strong></div>
        <div><span class="text-[var(--muted)]">{{ copy.detectedAt }}</span><strong class="mt-1 block">{{ new Date(tool.detectedAt).toLocaleString() }}</strong></div>
      </div>
      <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3 font-[var(--font-mono)] text-xs break-all">{{ tool.executablePath || copy.noPath }}</div>
      <div v-if="tool.alternatePaths?.length" class="grid gap-1.5 rounded-[var(--radius-md)] border border-[color-mix(in_srgb,var(--warning)_35%,var(--border))] bg-[var(--warning-soft)] p-3 text-xs">
        <strong class="text-[var(--warning)]">{{ copy.alternatePathsTitle }}</strong>
        <code v-for="alt in tool.alternatePaths" :key="alt" class="font-[var(--font-mono)] text-[var(--ink)] break-all">{{ alt }}</code>
      </div>
      <div class="flex flex-wrap gap-2"><Badge>Skill {{ tool.assetCounts.skills }}</Badge><Badge>MCP {{ tool.assetCounts.mcpServers }}</Badge><Badge>Slash {{ tool.assetCounts.slashCommands }}</Badge><Badge>Plugin {{ tool.assetCounts.plugins }}</Badge></div>
      <div v-if="tool.diagnostics.length" class="grid gap-2">
        <div v-for="item in tool.diagnostics" :key="item.code + item.message" class="text-sm text-[var(--warning)]">
          <p>{{ item.message }}</p>
          <pre v-if="item.detail" class="mt-1 whitespace-pre-wrap font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ item.detail }}</pre>
        </div>
      </div>
    </div>
    <template v-if="tool" #footer>
      <Button as-child><a :href="tool.definition.officialDocs" target="_blank" rel="noreferrer">{{ copy.officialDocs }}</a></Button>
      <Button v-if="tool.definition.managementMode === 'full'" @click="emit('action', 'repair', props.tool!)">{{ copy.actions.repair }}</Button>
      <Button v-if="tool.definition.managementMode === 'full' && tool.installChannel !== 'homebrew'" @click="emit('action', 'repair', props.tool!, { forceOfficialRegistry: true })">{{ copy.reinstallOfficial }}</Button>
      <Button v-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'" variant="destructive" @click="emit('action', 'uninstall', props.tool!)">{{ copy.actions.uninstall }}</Button>
    </template>
  </AppDialog>
</template>
