<script setup lang="ts">
import { computed } from "vue";
import { AlertTriangle, ArrowRight, CheckCircle2 } from "lucide-vue-next";
import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginPlanDto, PluginRecord } from "../types";

const props = defineProps<{ open: boolean; mode: PluginOperation | null; plugin: PluginRecord | null; plan: PluginPlanDto | null; pending?: boolean; hostRunning?: boolean; error?: string }>();
const emit = defineEmits<{ apply: [planId: string]; "update:open": [open: boolean] }>();
const copy = usePluginCopy();
const mode = computed<PluginOperation>(() => props.mode ?? "enable");
const title = computed(() => copy.value.operation.title(mode.value, props.plugin?.name ?? "Plugin"));
const description = computed(() => copy.value.operation.description(mode.value));
const confirmLabel = computed(() => props.pending
  ? copy.value.operation.applying
  : props.hostRunning
    ? copy.value.operation.blockedConfirm(mode.value)
    : copy.value.operation.confirm(mode.value));
const visibleRisks = computed(() => props.plan?.risks.filter((risk) => !risk.includes("Quit Codex Desktop before Apply")) ?? []);
</script>

<template>
  <AppDialog :open="open" :title="title" :description="description" :close-label="copy.actions.close" size="lg" content-class="p-5 max-[680px]:p-4" @update:open="emit('update:open', $event)">
    <div v-if="plan" class="grid gap-5"><div class="flex items-start gap-3 border border-[var(--warning)] bg-[color-mix(in_srgb,var(--warning)_8%,var(--panel))] p-3.5"><AlertTriangle class="mt-0.5 size-4 shrink-0 text-[var(--warning)]" aria-hidden="true" /><div class="grid gap-1"><strong class="text-sm">{{ copy.operation.requirementTitle }}</strong><p class="text-xs leading-5 text-[var(--muted)]">{{ copy.operation.requirement }}</p></div></div><section><div class="flex items-center justify-between gap-3"><h3 class="text-xs font-bold uppercase text-[var(--muted)]">{{ copy.operation.planActions }}</h3><Badge>{{ plan.actions.length }}</Badge></div><ol class="mt-3 divide-y divide-[var(--border)] border-y border-[var(--border)]"><li v-for="action in plan.actions" :key="action.id" class="grid grid-cols-[28px_minmax(0,1fr)] gap-3 py-3 text-xs"><span class="grid size-7 place-items-center bg-[var(--panel-2)]">{{ action.order + 1 }}</span><div><strong>{{ action.description }}</strong><div class="mt-1 flex items-center gap-2 font-[var(--font-mono)] text-[10px] text-[var(--muted)]"><span class="truncate">{{ action.sourcePath }}</span><ArrowRight v-if="action.sourcePath && action.targetPath" class="size-3" aria-hidden="true" /><span class="truncate">{{ action.targetPath }}</span></div></div></li></ol></section><section v-if="visibleRisks.length"><h3 class="text-xs font-bold uppercase text-[var(--muted)]">{{ copy.operation.risks }}</h3><div v-for="risk in visibleRisks" :key="risk" class="mt-2 flex items-start gap-2 border-l-2 border-[var(--warning)] pl-3 text-xs text-[var(--muted)]"><AlertTriangle class="size-4" aria-hidden="true" />{{ risk }}</div></section><div class="flex items-center gap-2 text-xs text-[var(--muted)]"><CheckCircle2 class="size-4 text-[var(--accent)]" aria-hidden="true" />{{ copy.operation.officialInstall }}</div><p v-if="error" role="alert" class="text-xs text-[var(--destructive)]">{{ error }}</p></div>
    <template #footer><Button :disabled="pending" @click="emit('update:open', false)">{{ copy.actions.cancel }}</Button><Button :variant="mode === 'uninstall' ? 'destructive' : 'primary'" :disabled="pending || hostRunning || !plan?.canApply" @click="plan && emit('apply', plan.id)">{{ confirmLabel }}</Button></template>
  </AppDialog>
</template>
