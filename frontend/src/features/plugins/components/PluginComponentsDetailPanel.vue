<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginComponentRecord, PluginRecord } from "../types";
import PluginMetricGrid from "./PluginMetricGrid.vue";
import PluginPanelHeader from "./PluginPanelHeader.vue";

const props = defineProps<{ plugin: PluginRecord }>();
const emit = defineEmits<{ detach: [component: PluginComponentRecord] }>();
const copy = usePluginCopy();

const metrics = computed(() => [
  { value: props.plugin.components.filter((item) => item.type === "skill").length, label: copy.value.detailView.skills },
  { value: props.plugin.components.filter((item) => item.type === "mcp").length, label: copy.value.detailView.mcpServer },
  { value: props.plugin.components.filter((item) => item.type === "app").length, label: copy.value.detailView.app },
  { value: 0, label: copy.value.detailView.ownershipConflicts },
]);
</script>

<template>
  <div class="grid gap-4">
    <PluginPanelHeader :title="copy.detailView.managedComponents" :description="copy.detailView.componentsDescription">
      <template #actions><Badge>{{ copy.labels.componentCount(plugin.components.length) }}</Badge><Badge variant="success">{{ copy.detailView.allHealthy }}</Badge></template>
    </PluginPanelHeader>

    <section data-testid="plugin-ownership-note" class="grid grid-cols-[34px_minmax(0,1fr)_auto] items-center gap-3 rounded-[var(--radius-md)] border border-[color-mix(in_srgb,var(--blue)_30%,var(--border))] bg-[var(--blue-soft)] p-3.5 max-[680px]:grid-cols-[34px_minmax(0,1fr)]">
      <div class="grid size-8 place-items-center rounded-lg border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">OW</div>
      <div><strong class="block text-xs">{{ copy.detailView.ownershipTitle(plugin.name) }}</strong><p class="mt-1 text-[11px] leading-relaxed text-[var(--muted)]">{{ copy.detailView.ownershipDescription }}</p></div>
      <Badge class="border-[color-mix(in_srgb,var(--blue)_30%,var(--border))] bg-[var(--blue-soft)] text-[var(--blue)] max-[680px]:col-start-2">Package owned</Badge>
    </section>

    <PluginMetricGrid :metrics="metrics" />

    <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]">
      <div class="hidden min-h-10 items-center gap-4 border-b border-[var(--border)] px-4 text-[10px] font-[720] text-[var(--muted)] uppercase min-[1180px]:grid min-[1180px]:grid-cols-[minmax(260px,1.35fr)_minmax(190px,.8fr)_minmax(190px,.8fr)_minmax(176px,auto)]">
        <span>{{ copy.detail.components }}</span><span>{{ copy.detailView.packagePath }}</span><span>{{ copy.detailView.effectiveState }}</span><span class="text-right">{{ copy.detailView.actions }}</span>
      </div>
      <div data-testid="plugin-component-table" class="grid min-[680px]:grid-cols-2 min-[1180px]:grid-cols-[minmax(260px,1.35fr)_minmax(190px,.8fr)_minmax(190px,.8fr)_minmax(176px,auto)]">
        <template v-for="component in plugin.components" :key="component.id">
          <div class="grid min-w-0 grid-cols-[34px_minmax(0,1fr)] items-center gap-3 border-b border-[var(--border)] p-3.5 last:border-b-0 min-[680px]:[&:nth-last-child(-n+2)]:border-b-0 min-[1180px]:min-h-[68px] min-[1180px]:[&:nth-last-child(-n+4)]:border-b-0">
            <div class="grid size-8 place-items-center rounded-lg border border-[var(--border)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">{{ component.type === 'skill' ? 'SK' : component.type === 'mcp' ? 'MC' : 'AP' }}</div>
            <div class="min-w-0"><strong class="block truncate text-xs">{{ component.name }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ component.detail }}</span></div>
          </div>
          <div class="min-w-0 border-b border-[var(--border)] px-3.5 py-3 last:border-b-0 min-[680px]:[&:nth-last-child(-n+2)]:border-b-0 min-[1180px]:flex min-[1180px]:min-h-[68px] min-[1180px]:flex-col min-[1180px]:justify-center min-[1180px]:[&:nth-last-child(-n+4)]:border-b-0"><span class="mb-1 block text-[10px] text-[var(--muted)] min-[1180px]:hidden">{{ copy.detailView.packagePath }}</span><strong class="block break-all text-[11px]">{{ component.relativePath ?? component.id }}</strong><span v-if="component.contentHash" class="mt-1 block font-[var(--font-mono)] text-[10px] text-[var(--muted)]">Hash {{ component.contentHash }}</span></div>
          <div class="min-w-0 border-b border-[var(--border)] px-3.5 py-3 last:border-b-0 min-[680px]:[&:nth-last-child(-n+2)]:border-b-0 min-[1180px]:flex min-[1180px]:min-h-[68px] min-[1180px]:flex-col min-[1180px]:justify-center min-[1180px]:[&:nth-last-child(-n+4)]:border-b-0"><span class="mb-1 block text-[10px] text-[var(--muted)] min-[1180px]:hidden">{{ copy.detailView.effectiveState }}</span><strong class="block text-[11px]">{{ component.state === 'connected' ? copy.labels.compatible : copy.labels.codexUser }}</strong><span class="mt-1 block text-[10px] text-[var(--muted)]">{{ copy.detailView.effectiveSource(component.effectiveSource ?? plugin.name) }}</span></div>
          <div class="flex min-h-[56px] flex-wrap items-center gap-2 border-b border-[var(--border)] px-3.5 py-3 last:border-b-0 min-[680px]:[&:nth-last-child(-n+2)]:border-b-0 min-[1180px]:min-h-[68px] min-[1180px]:justify-end min-[1180px]:[&:nth-last-child(-n+4)]:border-b-0 max-[680px]:[&_[data-slot=button]]:min-h-11">
            <template v-if="component.type === 'skill'"><Button as-child><RouterLink to="/assets?kind=skills&state=in-use">{{ copy.actions.viewSkill }}</RouterLink></Button><Button @click="emit('detach', component)">{{ copy.actions.detach }}</Button></template>
            <Badge v-else variant="success">{{ component.state === 'connected' ? copy.labels.compatible : copy.labels.enabled }}</Badge>
          </div>
        </template>
      </div>
    </section>
  </div>
</template>
