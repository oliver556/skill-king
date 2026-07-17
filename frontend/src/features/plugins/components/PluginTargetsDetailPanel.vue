<script setup lang="ts">
import { computed } from "vue";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginRecord } from "../types";
import PluginMetricGrid from "./PluginMetricGrid.vue";
import PluginPanelHeader from "./PluginPanelHeader.vue";

const props = defineProps<{ plugin: PluginRecord }>();
const emit = defineEmits<{ repair: [] }>();
const copy = usePluginCopy();

const installation = computed(() => props.plugin.detailRecord?.installation ?? {
  id: `${props.plugin.id}_installation`, harness: "Codex", scope: "User", enabled: true,
  targetPath: props.plugin.path, configProjection: "~/.codex/config.toml",
  ownershipManifest: `installations/${props.plugin.id}.json`, lastSynced: "-", health: "healthy" as const,
});
const metrics = computed(() => [
  { value: 1, label: copy.value.detailView.activeInstallations },
  { value: installation.value.enabled ? 1 : 0, label: copy.value.detailView.enabledCount },
  { value: `${props.plugin.components.length}/${props.plugin.components.length}`, label: copy.value.detailView.projectedComponents },
  { value: copy.value.detailView.healthy, label: copy.value.detailView.verifiedRecently },
]);
</script>

<template>
  <div class="grid gap-4">
    <PluginPanelHeader :title="copy.labels.targets" :description="copy.detailView.targetsDescription">
      <template #actions><Button @click="emit('repair')">{{ copy.detailView.redetect }}</Button></template>
    </PluginPanelHeader>
    <PluginMetricGrid :metrics="metrics" />
    <div class="grid grid-cols-[minmax(0,1.25fr)_minmax(310px,.75fr)] items-start gap-4 max-[1080px]:grid-cols-1">
      <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
        <header class="grid grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3 border-b border-[var(--border)] pb-4 max-[680px]:grid-cols-[42px_minmax(0,1fr)]">
          <div class="grid size-10 place-items-center rounded-[10px] border border-[var(--border)] font-[var(--font-mono)] text-[11px] font-bold text-[var(--accent)]">CX</div>
          <div><h3 class="text-sm font-[760]">{{ installation.harness }} · {{ installation.scope }}</h3><p class="mt-1 font-[var(--font-mono)] text-[10px] text-[var(--muted)]">{{ installation.id }}</p></div>
          <Badge variant="success" class="max-[680px]:col-start-2 max-[680px]:justify-self-start">{{ copy.labels.enabled }}</Badge>
        </header>
        <dl class="mt-4 grid grid-cols-2 gap-px overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--border)] max-[680px]:grid-cols-1">
          <div v-for="item in [[copy.labels.version, plugin.version], [copy.detailView.current, installation.scope], ['Target path', installation.targetPath], ['Config projection', installation.configProjection], ['Ownership manifest', installation.ownershipManifest], ['Last synced', installation.lastSynced]]" :key="item[0]" class="min-h-[68px] bg-[var(--panel-2)] p-3"><dt class="text-[10px] text-[var(--muted)]">{{ item[0] }}</dt><dd class="mt-1.5 break-all font-[var(--font-mono)] text-[11px] font-[700]">{{ item[1] }}</dd></div>
        </dl>
        <div class="mt-4 grid gap-2">
          <div v-for="item in [[copy.detailView.componentProjection, copy.detailView.componentProjectionCopy, `${plugin.components.length}/${plugin.components.length}`], [copy.detailView.localChanges, copy.detailView.noLocalChanges, copy.detailView.none], [copy.detailView.runtimeStatus, copy.detailView.runtimeStatusCopy, copy.detailView.healthy]]" :key="item[0]" class="flex min-h-[52px] items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3"><div><strong class="block text-xs">{{ item[0] }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ item[1] }}</span></div><Badge variant="success">{{ item[2] }}</Badge></div>
        </div>
      </section>
      <aside class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]"><div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detailView.compatibility }}</h2><Badge>{{ copy.detailView.toolCount(plugin.targets.length) }}</Badge></div><div class="grid gap-2"><div v-for="target in plugin.targets" :key="target.id" class="flex min-h-[58px] items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3"><div><strong class="block text-xs">{{ target.name }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ target.compatibility === 'installed' ? copy.detailView.nativeFormat : target.compatibility === 'partial' ? copy.detailView.partialExport : copy.detailView.incompatiblePackage }}</span></div><Badge :variant="target.compatibility === 'installed' ? 'success' : target.compatibility === 'partial' ? 'warning' : 'default'">{{ target.compatibility === 'installed' ? copy.labels.compatible : target.compatibility === 'partial' ? 'Partial' : copy.labels.incompatible }}</Badge></div></div></section>
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]"><h2 class="text-[15px] font-[760]">{{ copy.detailView.scopeRules }}</h2><dl class="mt-3 divide-y divide-[var(--border)]"><div v-for="item in [[copy.detailView.current, installation.scope], [copy.detailView.projectInstallations, '0'], [copy.detailView.priorityConflicts, copy.detailView.none]]" :key="item[0]" class="flex items-center justify-between gap-4 py-3 text-xs"><dt class="text-[var(--muted)]">{{ item[0] }}</dt><dd class="font-[700]">{{ item[1] }}</dd></div></dl></section>
      </aside>
    </div>
  </div>
</template>
