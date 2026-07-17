<script setup lang="ts">
import { computed, shallowRef } from "vue";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginOperationRecord, PluginRecord } from "../types";
import PluginMetricGrid from "./PluginMetricGrid.vue";
import PluginPanelHeader from "./PluginPanelHeader.vue";

const props = defineProps<{ plugin: PluginRecord }>();
const copy = usePluginCopy();
const selectedId = shallowRef(props.plugin.detailRecord?.operations[0]?.id ?? "");
const operations = computed(() => props.plugin.detailRecord?.operations ?? []);
const selected = computed(() => operations.value.find((item) => item.id === selectedId.value) ?? operations.value[0]);
const metrics = computed(() => [
  { value: operations.value.length, label: copy.value.detailView.recentOperationsCount },
  { value: operations.value.filter((item) => item.status === "success" || item.status === "passed").length, label: copy.value.detail.success },
  { value: 0, label: copy.value.detailView.failed },
  { value: operations.value.filter((item) => item.rollback).length, label: copy.value.detailView.rollbackCount },
]);

function operationMark(operation: PluginOperationRecord) {
  return operation.type.slice(0, 2).toUpperCase();
}
</script>

<template>
  <div class="grid gap-4">
    <PluginPanelHeader :title="copy.detailView.operationHistory" :description="copy.detailView.operationsDescription">
      <template #actions><Button>{{ copy.detailView.allTypes }}</Button><Button>{{ copy.detailView.allResults }}</Button><Button>{{ copy.detailView.exportRecords }}</Button></template>
    </PluginPanelHeader>
    <PluginMetricGrid :metrics="metrics" />
    <div class="grid grid-cols-[minmax(0,1.35fr)_minmax(330px,.65fr)] items-start gap-4 max-[1080px]:grid-cols-1">
      <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]" :aria-label="copy.detailView.operationHistory">
        <Button v-for="operation in operations" :key="operation.id" variant="ghost" class="grid h-auto min-h-[64px] w-full grid-cols-[34px_minmax(150px,1fr)_minmax(100px,.55fr)_minmax(130px,.65fr)_auto] items-center justify-stretch gap-3 rounded-none border-0 border-b border-[var(--border)] px-3 py-2.5 text-left last:border-b-0 hover:translate-y-0 max-[680px]:grid-cols-[34px_minmax(0,1fr)]" :class="selected?.id === operation.id ? 'bg-[var(--panel-2)] shadow-[inset_2px_0_0_var(--accent)]' : ''" @click="selectedId = operation.id">
          <span class="grid size-8 place-items-center rounded-lg border border-[var(--border)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">{{ operationMark(operation) }}</span>
          <span class="min-w-0"><strong class="block truncate text-xs">{{ operation.title }}</strong><span class="mt-1 block truncate font-[var(--font-mono)] text-[10px] font-normal text-[var(--muted)]">{{ operation.id }} · {{ operation.source }}</span></span>
          <span class="max-[680px]:col-start-2"><strong class="block text-[11px]">{{ operation.time }}</strong><span class="mt-1 block text-[10px] font-normal text-[var(--muted)]">{{ operation.duration }}</span></span>
          <span class="max-[680px]:col-start-2"><strong class="block text-[11px]">{{ operation.impact }}</strong></span>
          <Badge variant="success" class="max-[680px]:col-start-2 max-[680px]:justify-self-start">{{ operation.status === 'passed' ? copy.detail.passed : copy.detail.success }}</Badge>
        </Button>
      </section>
      <aside v-if="selected" class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <div class="flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ selected.title }}</h2><Badge v-if="selected.rollback" variant="success">{{ copy.detailView.rollbackAvailable }}</Badge></div>
          <dl class="mt-3 divide-y divide-[var(--border)]"><div v-for="item in [[copy.detailView.operationId, selected.id], [copy.detailView.initiatedBy, selected.source], [copy.detailView.plan, selected.impact], [copy.detailView.backup, selected.rollback ? copy.detailView.days30 : copy.detailView.none]]" :key="item[0]" class="flex items-center justify-between gap-4 py-3 text-xs"><dt class="text-[var(--muted)]">{{ item[0] }}</dt><dd class="text-right font-[700]">{{ item[1] }}</dd></div></dl>
          <div v-if="selected.events.length" class="mt-3 grid"><div v-for="event in selected.events" :key="event.title" class="grid grid-cols-[14px_minmax(0,1fr)] gap-2.5 pb-3 last:pb-0"><span class="mt-1 size-2 rounded-full bg-[var(--accent)] shadow-[0_0_0_3px_var(--accent-soft)]"></span><div><strong class="block text-[11px]">{{ event.title }}</strong><span class="mt-1 block text-[10px] text-[var(--muted)]">{{ event.detail }}</span></div></div></div>
        </section>
        <section v-if="selected.rollback" class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <h2 class="text-[15px] font-[760]">{{ copy.detailView.recovery }}</h2><pre class="mt-3 whitespace-pre-wrap break-all rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--bg)] p-3 font-[var(--font-mono)] text-[10px] leading-relaxed text-[var(--muted)]">backups/{{ selected.id }}/
├── package-previous
└── installation.json</pre><div class="mt-3 flex flex-wrap gap-2"><Button>{{ copy.detailView.copyDetails }}</Button><Button>{{ copy.detailView.createRollbackPlan }}</Button></div>
        </section>
      </aside>
    </div>
  </div>
</template>
