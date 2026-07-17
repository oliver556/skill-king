<script setup lang="ts">
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginRecord, PluginVersionRecord } from "../types";
import PluginPanelHeader from "./PluginPanelHeader.vue";

defineProps<{ plugin: PluginRecord }>();
const emit = defineEmits<{ update: [] }>();
const copy = usePluginCopy();

function versionLabel(version: PluginVersionRecord) {
  if (version.status === "candidate") return copy.value.detailView.candidate;
  if (version.status === "current") return copy.value.detailView.currentVersionBadge;
  return copy.value.detailView.rollbackAvailable;
}
</script>

<template>
  <div class="grid gap-4">
    <PluginPanelHeader :title="copy.detail.versions" :description="copy.detailView.versionsDescription">
      <template #actions><Button @click="emit('update')">{{ copy.detailView.recheck }}</Button><Button>{{ copy.detailView.versionPolicy }}</Button></template>
    </PluginPanelHeader>
    <section v-if="plugin.nextVersion" class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-5 rounded-[var(--radius-lg)] border border-[color-mix(in_srgb,var(--accent)_30%,var(--border))] bg-[color-mix(in_srgb,var(--accent-soft)_55%,var(--panel))] p-[18px] max-[680px]:grid-cols-1">
      <div><Badge variant="warning">{{ copy.detailView.stableUpdate }}</Badge><div class="mt-3 flex items-center gap-3 font-[var(--font-mono)] text-[22px] font-[760]"><span>{{ plugin.version }}</span><span class="text-[var(--muted)]">→</span><span>{{ plugin.nextVersion }}</span></div><ul class="mt-3 list-disc space-y-1 pl-5 text-[11px] leading-relaxed text-[var(--muted)]"><li>sites-building routing and preview-state fixes.</li><li>sites-hosting pre-publish integrity checks.</li><li>Component count and permission declarations remain unchanged.</li></ul></div>
      <div class="flex flex-wrap gap-2"><Button>{{ copy.detailView.viewChanges }}</Button><Button variant="secondary" @click="emit('update')">{{ copy.detailView.updateTo(plugin.nextVersion) }}</Button></div>
    </section>
    <div class="grid grid-cols-[minmax(0,1.25fr)_minmax(300px,.75fr)] items-start gap-4 max-[1080px]:grid-cols-1">
      <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
        <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detailView.versionHistory }}</h2><Badge>{{ copy.detailView.retainedVersions(plugin.detailRecord?.versions.length ?? 1) }}</Badge></div>
        <div class="grid gap-2">
          <div v-for="version in plugin.detailRecord?.versions ?? []" :key="version.version" class="grid min-h-[62px] grid-cols-[minmax(100px,.45fr)_minmax(130px,.65fr)_minmax(190px,1.15fr)_auto] items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 max-[760px]:grid-cols-2 max-[460px]:grid-cols-1">
            <div><strong class="block text-xs">{{ version.version }}</strong><Badge :variant="version.status === 'candidate' ? 'warning' : version.status === 'current' ? 'success' : 'default'" class="mt-1.5">{{ versionLabel(version) }}</Badge></div>
            <div><strong class="block text-[11px]">{{ version.releasedAt }}</strong><span class="mt-1 block text-[10px] text-[var(--muted)]">OpenAI Bundled</span></div>
            <div><strong class="block text-[11px]">{{ version.summary }}</strong><code class="mt-1 block text-[10px] text-[var(--muted)]">{{ version.checksum }}</code></div>
            <Button v-if="version.status === 'candidate'" @click="emit('update')">{{ copy.detailView.candidate }}</Button><Badge v-else>{{ version.status === 'current' ? copy.labels.checksum : copy.detailView.rollbackAvailable }}</Badge>
          </div>
        </div>
      </section>
      <aside class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]"><h2 class="text-[15px] font-[760]">{{ copy.detailView.versionPolicy }}</h2><dl class="mt-3 divide-y divide-[var(--border)]"><div v-for="item in [[copy.detailView.updateChannel, 'Stable'], [copy.detailView.automaticInstall, copy.detailView.off], [copy.detailView.versionPin, copy.detailView.notPinned], [copy.detailView.snapshotRetention, copy.detailView.days30]]" :key="item[0]" class="flex items-center justify-between gap-4 py-3 text-xs"><dt class="text-[var(--muted)]">{{ item[0] }}</dt><dd class="font-[700]">{{ item[1] }}</dd></div></dl></section>
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]"><h2 class="text-[15px] font-[760]">{{ copy.detailView.preflightChecks }}</h2><div class="mt-3 grid gap-2"><div v-for="item in [[copy.detailView.localChanges, copy.detailView.noChanges], [copy.detailView.permissionChanges, copy.detailView.noChanges], [copy.detailView.rollbackAvailable, copy.detailView.healthy]]" :key="item[0]" class="flex items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-xs"><span>{{ item[0] }}</span><Badge variant="success">{{ item[1] }}</Badge></div></div></section>
      </aside>
    </div>
  </div>
</template>
