<script setup lang="ts">
import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import type { ToolAction, ToolRowView } from "../types";

const props = defineProps<{ open: boolean; tool: ToolRowView | null }>();
const emit = defineEmits<{ "update:open": [open: boolean]; action: [action: ToolAction, tool: ToolRowView] }>();
const copy = useToolsCopy();
</script>

<template>
  <AppDialog :open="open" :title="tool?.definition.name ?? copy.title" :description="copy.manageDescription" size="md" @update:open="emit('update:open', $event)">
    <div v-if="tool" class="grid gap-4">
      <div class="grid grid-cols-2 gap-3 text-sm max-[560px]:grid-cols-1"><div><span class="text-[var(--muted)]">{{ copy.currentVersion }}</span><strong class="mt-1 block">{{ tool.currentVersion || '-' }}</strong></div><div><span class="text-[var(--muted)]">{{ copy.latestVersion }}</span><strong class="mt-1 block">{{ tool.latestVersion || '-' }}</strong></div><div><span class="text-[var(--muted)]">{{ copy.channel }}</span><strong class="mt-1 block">{{ tool.installChannel }}</strong></div><div><span class="text-[var(--muted)]">{{ copy.scope }}</span><strong class="mt-1 block">{{ copy.scopes[tool.installScope] }}</strong></div><div><span class="text-[var(--muted)]">{{ copy.detectedAt }}</span><strong class="mt-1 block">{{ new Date(tool.detectedAt).toLocaleString() }}</strong></div></div>
      <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3 font-[var(--font-mono)] text-xs break-all">{{ tool.executablePath || copy.noPath }}</div>
      <div class="flex flex-wrap gap-2"><Badge>Skill {{ tool.assetCounts.skills }}</Badge><Badge>MCP {{ tool.assetCounts.mcpServers }}</Badge><Badge>Slash {{ tool.assetCounts.slashCommands }}</Badge><Badge>Plugin {{ tool.assetCounts.plugins }}</Badge></div>
      <div v-if="tool.diagnostics.length" class="grid gap-2"><p v-for="item in tool.diagnostics" :key="item.code" class="text-sm text-[var(--warning)]">{{ item.message }}</p></div>
    </div>
    <template v-if="tool" #footer><Button as-child><a :href="tool.definition.officialDocs" target="_blank" rel="noreferrer">{{ copy.officialDocs }}</a></Button><Button v-if="tool.definition.managementMode === 'full'" @click="emit('action', 'repair', props.tool!)">{{ copy.actions.repair }}</Button><Button v-if="tool.definition.managementMode === 'full' && tool.installState === 'installed'" variant="destructive" @click="emit('action', 'uninstall', props.tool!)">{{ copy.actions.uninstall }}</Button></template>
  </AppDialog>
</template>
