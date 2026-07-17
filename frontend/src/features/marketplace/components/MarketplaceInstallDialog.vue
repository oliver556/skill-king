<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { AlertTriangle, CheckCircle2, RefreshCw } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { useApplyPlanMutation } from "@/features/assets/skills/mutations";
import { useMarketplaceCopy } from "../i18n";
import {
  useCreateMarketplaceInstallIntentMutation,
  useCreateMarketplaceInstallPlanMutation,
} from "../queries";
import type {
  MarketplaceInstallIntentDto,
  MarketplaceInstallTargetDto,
  MarketplaceSkillPlanDto,
} from "../types";

const props = defineProps<{ open: boolean; itemId: string | null }>();
const emit = defineEmits<{ close: []; installed: [localSkillId: string] }>();

const copy = useMarketplaceCopy();
const intentMutation = useCreateMarketplaceInstallIntentMutation();
const planMutation = useCreateMarketplaceInstallPlanMutation();
const applyMutation = useApplyPlanMutation();
const response = shallowRef<MarketplaceInstallIntentDto | null>(null);
const plan = shallowRef<MarketplaceSkillPlanDto | null>(null);
const selectedTargets = shallowRef<ReadonlySet<string>>(new Set());
const errorMessage = shallowRef("");

const busy = computed(() => intentMutation.isPending.value || planMutation.isPending.value || applyMutation.isPending.value);
const selected = computed(() => response.value?.targets.filter((target) => selectedTargets.value.has(targetKey(target))) ?? []);

function targetKey(target: MarketplaceInstallTargetDto): string {
  return `${target.harness}:${target.scope}`;
}

function targetLabel(target: MarketplaceInstallTargetDto): string {
  return copy.value.install.harnesses[target.harness];
}

function toggleTarget(target: MarketplaceInstallTargetDto, checked: boolean) {
  const next = new Set(selectedTargets.value);
  if (checked) next.add(targetKey(target));
  else next.delete(targetKey(target));
  selectedTargets.value = next;
  plan.value = null;
}

function errorText(error: unknown): string {
  return error instanceof Error && error.message ? error.message : copy.value.install.unavailable;
}

async function prepare(itemId: string) {
  response.value = null;
  plan.value = null;
  errorMessage.value = "";
  selectedTargets.value = new Set();
  try {
    const result = await intentMutation.mutateAsync(itemId);
    if (!props.open || props.itemId !== itemId) return;
    response.value = result;
    selectedTargets.value = new Set(result.targets.filter((target) => target.default).map(targetKey));
  } catch (error) {
    if (props.open && props.itemId === itemId) errorMessage.value = errorText(error);
  }
}

async function reviewPlan() {
  if (!response.value || selected.value.length === 0 || busy.value) return;
  errorMessage.value = "";
  try {
    plan.value = await planMutation.mutateAsync({
      intentId: response.value.intent.id,
      request: { targets: selected.value.map(({ harness, scope }) => ({ harness, scope })) },
    });
  } catch (error) {
    errorMessage.value = errorText(error);
  }
}

async function applyInstallation() {
  if (!plan.value?.canApply || busy.value) return;
  errorMessage.value = "";
  try {
    const localSkillId = plan.value.skillId;
    await applyMutation.mutateAsync(plan.value.id);
    emit("installed", localSkillId);
  } catch (error) {
    errorMessage.value = errorText(error);
  }
}

watch(
  [() => props.open, () => props.itemId],
  ([open, itemId]) => {
    if (open && itemId) void prepare(itemId);
  },
  { immediate: true },
);
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.install.title"
    :description="copy.install.description"
    :close-label="copy.install.close"
    size="md"
    content-class="p-0"
    @update:open="!$event && emit('close')"
  >
    <div v-if="intentMutation.isPending.value && !response" class="grid min-h-[300px] place-items-center" role="status" :aria-label="copy.install.loading">
      <div class="grid justify-items-center gap-3 text-sm text-[var(--muted)]"><RefreshCw class="size-5 animate-spin" aria-hidden="true" />{{ copy.install.loading }}</div>
    </div>

    <div v-else class="grid gap-5 p-5 max-[680px]:p-4">
      <div v-if="errorMessage" class="flex items-start gap-2 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] p-3 text-sm" role="alert">
        <AlertTriangle class="mt-0.5 size-4 shrink-0 text-[var(--destructive)]" aria-hidden="true" />{{ errorMessage }}
      </div>

      <template v-if="response">
        <section>
          <h3 class="text-sm font-[740] text-[var(--ink)]">{{ copy.install.source }}</h3>
          <dl class="mt-2 grid gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-xs [&>div]:grid [&>div]:grid-cols-[110px_minmax(0,1fr)] [&_dd]:break-all [&_dd]:font-[var(--font-mono)] [&_dt]:text-[var(--muted)]">
            <div><dt>{{ copy.install.repository }}</dt><dd>{{ response.intent.repository }}</dd></div>
            <div><dt>{{ copy.install.path }}</dt><dd>{{ response.intent.sourcePath }}</dd></div>
            <div><dt>{{ copy.install.revision }}</dt><dd>{{ response.intent.revision }}</dd></div>
            <div><dt>{{ copy.install.contentHash }}</dt><dd>{{ response.intent.contentHash }}</dd></div>
          </dl>
        </section>

        <section>
          <h3 class="text-sm font-[740] text-[var(--ink)]">{{ copy.install.targets }}</h3>
          <div class="mt-2 grid gap-2">
            <label v-for="target in response.targets" :key="targetKey(target)" class="flex min-h-11 cursor-pointer items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-sm">
              <Checkbox :model-value="selectedTargets.has(targetKey(target))" @update:model-value="toggleTarget(target, $event)" />
              <span>{{ targetLabel(target) }}</span>
            </label>
          </div>
          <p v-if="selected.length === 0" class="mt-2 text-xs text-[var(--destructive)]">{{ copy.install.targetsRequired }}</p>
        </section>

        <section v-if="plan" class="grid gap-3 border-t border-[var(--border)] pt-5">
          <div class="flex items-center gap-2"><CheckCircle2 class="size-4 text-[var(--accent)]" aria-hidden="true" /><h3 class="text-sm font-[740] text-[var(--ink)]">{{ copy.install.plan }}</h3></div>
          <div>
            <h4 class="text-xs font-[700] text-[var(--muted)]">{{ copy.install.actions }}</h4>
            <ol class="mt-2 grid gap-2 text-sm"><li v-for="action in plan.actions" :key="action.id" class="rounded-[var(--radius-sm)] border border-[var(--border)] p-3">{{ action.description }}</li></ol>
          </div>
          <div v-if="plan.risks.length"><h4 class="text-xs font-[700] text-[var(--muted)]">{{ copy.install.risks }}</h4><ul class="mt-1 grid gap-1 text-xs text-[var(--muted)]"><li v-for="risk in plan.risks" :key="risk">{{ risk }}</li></ul></div>
          <div v-if="plan.conflicts.length"><h4 class="text-xs font-[700] text-[var(--destructive)]">{{ copy.install.conflicts }}</h4><ul class="mt-1 grid gap-1 text-xs"><li v-for="conflict in plan.conflicts" :key="conflict.code">{{ conflict.message }}</li></ul></div>
        </section>
      </template>
    </div>

    <template #footer>
      <Button :disabled="busy" @click="emit('close')">{{ copy.install.close }}</Button>
      <Button v-if="response && !plan" variant="primary" :disabled="selected.length === 0" :loading="planMutation.isPending.value" @click="reviewPlan">{{ copy.install.review }}</Button>
      <Button v-else-if="plan" variant="primary" :disabled="!plan.canApply" :loading="applyMutation.isPending.value" @click="applyInstallation">{{ copy.install.apply }}</Button>
    </template>
  </AppDialog>
</template>
