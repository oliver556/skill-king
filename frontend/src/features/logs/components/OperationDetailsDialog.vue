<script setup lang="ts">
import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useLogsCopy } from "../i18n";
import type { ToolOperation } from "../types";

defineProps<{ open: boolean; operation: ToolOperation | null }>();
const emit = defineEmits<{ "update:open": [open: boolean] }>();
const copy = useLogsCopy();

function formatTime(value?: string) {
  return value ? new Date(value).toLocaleString() : "-";
}
</script>

<template>
  <AppDialog :open="open" :title="copy.detailTitle" :close-label="copy.close" size="lg" @update:open="emit('update:open', $event)">
    <div v-if="operation" class="grid grid-cols-[minmax(0,1.25fr)_minmax(260px,.75fr)] gap-6 max-[760px]:grid-cols-1">
      <section>
        <h3 class="mb-3 text-xs font-bold text-[var(--muted)]">{{ copy.timeline }}</h3>
        <div v-if="operation.events.length" class="grid gap-0">
          <div v-for="event in operation.events" :key="`${event.occurredAt}-${event.kind}`" class="grid grid-cols-[12px_minmax(0,1fr)_auto] gap-3 border-b border-[var(--border)] py-3 last:border-b-0">
            <span class="mt-1.5 size-2 rounded-full bg-[var(--accent)]" />
            <div><strong class="block text-sm">{{ event.kind }}</strong><p class="mt-1 text-xs leading-relaxed text-[var(--muted)]">{{ event.message }}</p></div>
            <time class="text-xs text-[var(--subtle)]">{{ formatTime(event.occurredAt) }}</time>
          </div>
        </div>
        <p v-else class="text-sm text-[var(--muted)]">{{ copy.noEvents }}</p>
      </section>
      <aside class="border-l border-[var(--border)] pl-5 max-[760px]:border-t max-[760px]:border-l-0 max-[760px]:pt-5 max-[760px]:pl-0">
        <h3 class="mb-3 text-xs font-bold text-[var(--muted)]">{{ copy.summary }}</h3>
        <dl class="grid gap-0 text-sm">
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5"><dt class="text-[var(--muted)]">{{ copy.tool }}</dt><dd class="font-semibold">{{ operation.beforeSnapshot.definition.name }}</dd></div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5"><dt class="text-[var(--muted)]">{{ copy.operationId }}</dt><dd class="break-all font-[var(--font-mono)] text-xs">{{ operation.id }}</dd></div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5"><dt class="text-[var(--muted)]">{{ copy.startedAt }}</dt><dd>{{ formatTime(operation.startedAt) }}</dd></div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5"><dt class="text-[var(--muted)]">{{ copy.completedAt }}</dt><dd>{{ formatTime(operation.completedAt) }}</dd></div>
          <div class="flex justify-between gap-4 py-2.5"><dt class="text-[var(--muted)]">{{ copy.compensation }}</dt><dd>{{ operation.compensationAttempted ? copy.attempted : copy.notAttempted }}<template v-if="operation.compensationAttempted"> · {{ operation.compensationSucceeded ? copy.succeeded : copy.failed }}</template></dd></div>
        </dl>
        <Badge class="mt-4" :variant="operation.status === 'failed' ? 'destructive' : operation.status === 'succeeded' ? 'success' : 'default'">{{ copy.status[operation.status] }}</Badge>
      </aside>
    </div>
    <template #footer><Button @click="emit('update:open', false)">{{ copy.close }}</Button></template>
  </AppDialog>
</template>
