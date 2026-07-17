<script setup lang="ts">
import { computed } from "vue";
import { AlertTriangle, Check, FileDiff, GitMerge, Link2, RotateCcw, Unlink } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { SkillPlanDto } from "../skills/plans";
import { useAssetsCopy } from "../i18n";

interface Props {
  plan: SkillPlanDto | null;
  pending?: boolean;
}

const props = withDefaults(defineProps<Props>(), { pending: false });

const emit = defineEmits<{
  close: [];
  apply: [];
  acceptUpstream: [];
  restoreUpstream: [];
}>();

const copy = useAssetsCopy();
const strategy = computed(() => props.plan?.updateStrategy ?? "merge");
const restoring = computed(() => strategy.value === "restore_upstream");
const reconnecting = computed(() => strategy.value === "reconnect_upstream");
const detaching = computed(() => strategy.value === "keep_local_detach");
const destructive = computed(() => restoring.value || reconnecting.value);
const upToDate = computed(() => {
  const plan = props.plan;
  return plan !== null
    && strategy.value === "merge"
    && !plan.canApply
    && plan.conflicts.length === 0
    && plan.resultContentHash === plan.expectedContentHash;
});
const localDiffersFromUpstream = computed(() => {
  const plan = props.plan;
  return upToDate.value && Boolean(plan?.incomingContentHash) && plan?.incomingContentHash !== plan?.expectedContentHash;
});
const title = computed(() => {
  if (restoring.value) return copy.value.skillWorkspace.updateReview.restoreTitle;
  if (reconnecting.value) return copy.value.skillWorkspace.updateReview.reconnectTitle;
  if (detaching.value) return copy.value.skillWorkspace.updateReview.detachTitle;
  return copy.value.skillWorkspace.updateReview.title;
});
const description = computed(() => {
  if (!props.plan) return undefined;
  if (restoring.value) return copy.value.skillWorkspace.updateReview.restoreDescription;
  if (reconnecting.value) return copy.value.skillWorkspace.updateReview.reconnectDescription;
  if (detaching.value) return copy.value.skillWorkspace.updateReview.detachDescription;
  if (upToDate.value) return copy.value.skillWorkspace.updateReview.upToDateDescription;
  return copy.value.skillWorkspace.updateReview.description(props.plan.targetRevision);
});
const primaryLabel = computed(() => {
  if (restoring.value) return copy.value.skillWorkspace.updateReview.restore;
  if (reconnecting.value) return copy.value.skillWorkspace.updateReview.reconnect;
  if (detaching.value) return copy.value.skillWorkspace.updateReview.detachConfirm;
  if (upToDate.value) return copy.value.skillWorkspace.updateReview.upToDate;
  return copy.value.skillWorkspace.updateReview.apply;
});
</script>

<template>
  <AppDialog
    :open="plan !== null"
    :title="title"
    :description="description"
    :close-label="copy.skillWorkspace.dialog.close"
    size="lg"
    class="z-[101]"
    overlay-class="z-[100]"
    content-class="overflow-auto p-0"
    footer-class="justify-between px-6 py-3 max-[680px]:flex-col max-[680px]:items-stretch"
    @update:open="!$event && emit('close')"
  >
    <div v-if="plan" class="grid gap-5 p-6 max-[680px]:p-4">
      <section class="flex flex-wrap items-center gap-2" aria-label="Update summary">
        <Badge :variant="plan.conflicts.length ? 'warning' : 'success'">
          <AlertTriangle v-if="plan.conflicts.length" class="size-3.5" aria-hidden="true" />
          <RotateCcw v-else-if="restoring" class="size-3.5" aria-hidden="true" />
          <Link2 v-else-if="reconnecting" class="size-3.5" aria-hidden="true" />
          <Unlink v-else-if="detaching" class="size-3.5" aria-hidden="true" />
          <Check v-else-if="upToDate" class="size-3.5" aria-hidden="true" />
          <GitMerge v-else class="size-3.5" aria-hidden="true" />
          {{ plan.conflicts.length ? copy.skillWorkspace.updateReview.conflicted : upToDate ? copy.skillWorkspace.updateReview.upToDate : copy.skillWorkspace.updateReview.ready }}
        </Badge>
        <span v-if="plan.targetRevision" class="font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ plan.targetRevision.slice(0, 12) }}</span>
      </section>

      <p v-if="destructive" class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2.5 text-sm text-[var(--ink)]"><AlertTriangle class="mr-2 inline size-4 text-[var(--destructive)]" aria-hidden="true" />{{ copy.skillWorkspace.updateReview.destructiveWarning }}</p>

      <section v-if="!detaching" class="grid gap-2.5">
        <h3 class="text-sm font-[760] text-[var(--ink)]">{{ copy.skillWorkspace.updateReview.files }}</h3>
        <ul class="m-0 grid list-none gap-1.5 p-0">
          <li v-for="change in plan.fileChanges ?? []" :key="`${change.kind}:${change.path}`" class="grid min-h-10 grid-cols-[28px_92px_minmax(0,1fr)] items-center gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 text-xs">
            <FileDiff class="size-4 text-[var(--muted)]" aria-hidden="true" />
            <strong class="text-[var(--muted)]">{{ copy.skillWorkspace.updateReview.changeKind[change.kind] }}</strong>
            <code class="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap text-[var(--ink)]">{{ change.path }}</code>
          </li>
        </ul>
        <p v-if="upToDate || (reconnecting && !(plan.fileChanges?.length))" class="text-sm text-[var(--muted)]">{{ copy.skillWorkspace.updateReview.noChanges }}</p>
      </section>

      <section v-if="plan.conflicts.length" class="grid gap-2.5">
        <h3 class="text-sm font-[760] text-[var(--destructive)]">{{ copy.skillWorkspace.updateReview.conflicts }}</h3>
        <p v-for="conflict in plan.conflicts" :key="conflict.path" class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2.5 font-[var(--font-mono)] text-xs text-[var(--ink)]">{{ conflict.path }}</p>
      </section>
    </div>

    <template #footer>
      <div class="ml-auto flex gap-2 max-[680px]:w-full max-[680px]:flex-col">
        <Button v-if="localDiffersFromUpstream" variant="destructive" :disabled="pending" @click="emit('restoreUpstream')">{{ copy.skillWorkspace.dialog.restoreUpstream }}</Button>
        <Button v-if="plan?.conflicts.length" :disabled="pending" @click="emit('acceptUpstream')">{{ copy.skillWorkspace.updateReview.acceptUpstream }}</Button>
        <Button :variant="destructive ? 'destructive' : 'primary'" :loading="pending" :disabled="!plan?.canApply" @click="emit('apply')">{{ primaryLabel }}</Button>
      </div>
    </template>
  </AppDialog>
</template>
