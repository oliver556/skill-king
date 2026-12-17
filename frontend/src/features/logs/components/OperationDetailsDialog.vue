<script setup lang="ts">
import { RotateCcw } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useLogsCopy } from "../i18n";
import type { OperationDetailModel } from "../types";

defineProps<{
  open: boolean;
  operation: OperationDetailModel | null;
  rollbackPending?: boolean;
}>();

const emit = defineEmits<{
  "update:open": [open: boolean];
  rollback: [operationId: string];
}>();

const copy = useLogsCopy();

function formatTime(value?: string) {
  return value ? new Date(value).toLocaleString() : "-";
}

function statusLabelFor(status: string) {
  const dict = copy.value.status as Record<string, string>;
  return dict[status] ?? status;
}

function statusVariantFor(status: string) {
  if (status === "failed") return "destructive" as const;
  if (status === "succeeded") return "success" as const;
  if (status === "awaiting_authorization" || status === "verifying") return "warning" as const;
  return "default" as const;
}
</script>

<template>
  <AppDialog :open="open" :title="copy.detailTitle" :close-label="copy.close" size="lg" @update:open="emit('update:open', $event)">
    <div v-if="operation" class="grid grid-cols-[minmax(0,1.25fr)_minmax(260px,.75fr)] gap-6 max-[760px]:grid-cols-1">
      <section class="min-w-0">
        <h3 class="mb-3 text-xs font-bold text-[var(--muted)]">{{ copy.timeline }}</h3>
        <div v-if="operation.events.length" class="grid gap-0">
          <div v-for="event in operation.events" :key="event.id" class="grid grid-cols-[12px_minmax(0,1fr)_auto] gap-3 border-b border-[var(--border)] py-3 last:border-b-0">
            <span
              class="mt-1.5 size-2 rounded-full"
              :class="event.succeeded === false ? 'bg-[var(--destructive)]' : 'bg-[var(--accent)]'"
            />
            <div class="min-w-0">
              <strong class="block text-sm">{{ event.kind }}</strong>
              <p class="mt-1 text-xs leading-relaxed text-[var(--muted)]">{{ event.message }}</p>
              <code v-if="event.path" class="mt-1 block truncate font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ event.path }}</code>
            </div>
            <time class="text-xs text-[var(--subtle)]">{{ formatTime(event.occurredAt) }}</time>
          </div>
        </div>
        <p v-else class="text-sm text-[var(--muted)]">{{ copy.noEvents }}</p>

        <div v-if="operation.failureMessage || operation.failureDetail" class="mt-4 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] p-3 text-xs">
          <strong class="block font-bold text-[var(--destructive)]">{{ copy.failureDetail }}</strong>
          <p v-if="operation.failureMessage" class="mt-1 text-[var(--ink)]">{{ operation.failureMessage }}</p>
          <p v-if="operation.failureDetail" class="mt-1 break-all font-[var(--font-mono)] text-[var(--muted)]">{{ operation.failureDetail }}</p>
        </div>
      </section>

      <aside class="border-l border-[var(--border)] pl-5 max-[760px]:border-t max-[760px]:border-l-0 max-[760px]:pt-5 max-[760px]:pl-0">
        <h3 class="mb-3 text-xs font-bold text-[var(--muted)]">{{ copy.summary }}</h3>
        <dl class="grid gap-0 text-sm">
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ operation.entityType === 'tool' ? copy.tool : copy.target }}</dt>
            <dd class="text-right font-semibold">{{ operation.targetName }}</dd>
          </div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.typeLabel }}</dt>
            <dd>{{ copy.type[operation.entityType] }}</dd>
          </div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.operationId }}</dt>
            <dd class="break-all text-right font-[var(--font-mono)] text-xs">{{ operation.id }}</dd>
          </div>
          <div v-if="operation.planId" class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.planId }}</dt>
            <dd class="break-all text-right font-[var(--font-mono)] text-xs">{{ operation.planId }}</dd>
          </div>
          <div v-if="operation.entityType !== 'tool'" class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.backupPath }}</dt>
            <dd class="break-all text-right font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ operation.backupPath || copy.noBackup }}</dd>
          </div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.startedAt }}</dt>
            <dd>{{ formatTime(operation.startedAt) }}</dd>
          </div>
          <div class="flex justify-between gap-4 border-b border-[var(--border)] py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.completedAt }}</dt>
            <dd>{{ formatTime(operation.completedAt) }}</dd>
          </div>
          <div v-if="operation.entityType === 'tool'" class="flex justify-between gap-4 py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.compensation }}</dt>
            <dd>
              {{ operation.compensationAttempted ? copy.attempted : copy.notAttempted }}
              <template v-if="operation.compensationAttempted"> · {{ operation.compensationSucceeded ? copy.succeeded : copy.failed }}</template>
            </dd>
          </div>
          <div v-else class="flex justify-between gap-4 py-2.5">
            <dt class="text-[var(--muted)]">{{ copy.rollbackStatus }}</dt>
            <dd>
              {{ operation.rolledBack ? copy.rolledBack : operation.canRollback ? copy.rollbackAvailable : copy.rollbackUnavailable }}
            </dd>
          </div>
        </dl>
        <div class="mt-4 flex flex-wrap gap-2">
          <Badge :variant="statusVariantFor(operation.status)">{{ statusLabelFor(operation.status) }}</Badge>
          <Badge v-if="operation.rolledBack" variant="warning">{{ copy.rolledBack }}</Badge>
        </div>
      </aside>
    </div>
    <template #footer>
      <Button
        v-if="operation && operation.canRollback && !operation.rolledBack"
        variant="destructive"
        :disabled="rollbackPending"
        @click="emit('rollback', operation.id)"
      >
        <RotateCcw class="size-3.5" aria-hidden="true" />
        {{ copy.rollback.button }}
      </Button>
      <Button @click="emit('update:open', false)">{{ copy.close }}</Button>
    </template>
  </AppDialog>
</template>
