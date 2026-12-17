<script setup lang="ts">
import { computed } from "vue";
import { AlertTriangle, ArrowRight, CheckCircle2, RotateCcw, ShieldAlert } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useLogsCopy } from "../i18n";
import type { SkillPlan } from "../types";

const props = withDefaults(defineProps<{
  open: boolean;
  operationId: string | null;
  plan: SkillPlan | null;
  loading?: boolean;
  applying?: boolean;
  error?: string;
}>(), {
  loading: false,
  applying: false,
  error: "",
});

const emit = defineEmits<{
  "update:open": [open: boolean];
  confirm: [planId: string];
}>();

const copy = useLogsCopy();

const targetOperationId = computed(() => props.plan?.rollbackOperationId ?? props.operationId ?? "");
const hasConflicts = computed(() => (props.plan?.conflicts.length ?? 0) > 0);
const canConfirm = computed(() =>
  !props.loading
  && !props.applying
  && props.plan !== null
  && props.plan.canApply
  && !hasConflicts.value,
);
const description = computed(() =>
  targetOperationId.value ? copy.value.rollback.description(targetOperationId.value) : undefined,
);
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.rollback.title"
    :description="description"
    :close-label="copy.close"
    size="lg"
    @update:open="!applying && emit('update:open', $event)"
  >
    <div v-if="loading" class="py-8 text-center text-sm text-[var(--muted)]">
      {{ copy.rollback.loading }}
    </div>

    <div v-else-if="plan" class="grid gap-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <Badge :variant="hasConflicts || !plan.canApply ? 'destructive' : 'success'">
          <ShieldAlert v-if="hasConflicts || !plan.canApply" class="size-3.5" aria-hidden="true" />
          <CheckCircle2 v-else class="size-3.5" aria-hidden="true" />
          {{ hasConflicts || !plan.canApply ? copy.rollback.blocked : copy.rollback.ready }}
        </Badge>
        <span class="font-[var(--font-mono)] text-xs text-[var(--muted)]">
          {{ copy.rollback.targetOperation }}: {{ targetOperationId }}
        </span>
      </div>

      <section class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3.5 py-2.5 text-xs">
        <span class="font-bold text-[var(--muted)]">{{ copy.rollback.backupSource }}</span>
        <code class="mt-1 block break-all font-[var(--font-mono)] text-[var(--ink)]">{{ plan.sourcePath }}</code>
      </section>

      <section v-if="hasConflicts" class="grid gap-2.5 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] p-3.5">
        <div class="flex items-start gap-2.5">
          <AlertTriangle class="mt-0.5 size-4 shrink-0 text-[var(--destructive)]" aria-hidden="true" />
          <div class="grid gap-1">
            <h3 class="text-xs font-bold text-[var(--destructive)]">{{ copy.rollback.conflicts }}</h3>
            <p class="text-xs leading-relaxed text-[var(--ink)]">{{ copy.rollback.conflictsHint }}</p>
          </div>
        </div>
        <ul class="m-0 grid list-none gap-1.5 p-0">
          <li
            v-for="conflict in plan.conflicts"
            :key="`${conflict.code}-${conflict.path}`"
            class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--panel)] px-3 py-2 text-xs"
          >
            <strong class="block text-[var(--destructive)]">{{ conflict.message }}</strong>
            <code class="mt-0.5 block break-all font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ conflict.path }}</code>
          </li>
        </ul>
      </section>

      <section class="grid gap-2.5">
        <div class="flex items-center justify-between gap-3">
          <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.rollback.affectedPaths }}</h3>
          <Badge>{{ plan.actions.length }}</Badge>
        </div>
        <ol class="m-0 divide-y divide-[var(--border)] rounded-[var(--radius-sm)] border border-[var(--border)] p-0">
          <li v-for="action in plan.actions" :key="action.id" class="grid grid-cols-[auto_minmax(0,1fr)] items-start gap-3 px-3.5 py-3 text-xs">
            <Badge :variant="action.kind === 'remove_created_path' ? 'warning' : 'default'">
              {{ action.kind === "remove_created_path" ? copy.rollback.removeAction : copy.rollback.restoreAction }}
            </Badge>
            <div class="min-w-0">
              <strong class="block text-[var(--ink)]">{{ action.description }}</strong>
              <div class="mt-1 flex flex-wrap items-center gap-1.5 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
                <span class="truncate">{{ action.sourcePath }}</span>
                <ArrowRight class="size-3 shrink-0" aria-hidden="true" />
                <span class="break-all text-[var(--ink)]">{{ action.targetPath }}</span>
              </div>
            </div>
          </li>
        </ol>
      </section>

      <section v-if="plan.risks.length" class="grid gap-2">
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.rollback.risks }}</h3>
        <div
          v-for="risk in plan.risks"
          :key="risk"
          class="flex items-start gap-2 border-l-2 border-[var(--warning)] pl-3 text-xs leading-relaxed text-[var(--muted)]"
        >
          <AlertTriangle class="mt-0.5 size-3.5 shrink-0 text-[var(--warning)]" aria-hidden="true" />
          <span>{{ risk }}</span>
        </div>
      </section>

      <p v-if="error" role="alert" class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]">
        {{ error }}
      </p>
    </div>

    <div v-else-if="error" role="alert" class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3.5 py-3 text-xs text-[var(--destructive)]">
      {{ error }}
    </div>

    <template #footer>
      <Button :disabled="applying" @click="emit('update:open', false)">{{ copy.rollback.cancel }}</Button>
      <Button
        variant="destructive"
        :loading="applying"
        :disabled="!canConfirm"
        @click="plan && emit('confirm', plan.id)"
      >
        <RotateCcw class="size-3.5" aria-hidden="true" />
        {{ applying ? copy.rollback.applying : copy.rollback.confirm }}
      </Button>
    </template>
  </AppDialog>
</template>
