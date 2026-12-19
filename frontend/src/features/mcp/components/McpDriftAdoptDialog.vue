<script setup lang="ts">
import { computed, ref, shallowRef, watch } from "vue";
import { ArrowDownToLine, ArrowUpFromLine, Check, GitCompare } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";

import {
  type MCPAdoptPlanRequest,
  type MCPHarnessKind,
  type MCPServerItem,
  type MCPSyncPlanRequest,
} from "../api";
import { useMcpCopy } from "../i18n";
import { formatCommandLine, harnessLabel, isServerAdopted, listOrderedVariants } from "../utils";

const props = withDefaults(defineProps<{
  open: boolean;
  mode: "adopt" | "sync";
  server: MCPServerItem | null;
  initialSourceHarness?: MCPHarnessKind | null;
  initialBindTargets?: MCPHarnessKind[];
  guidance?: string;
  pending?: boolean;
  error?: string;
}>(), {
  initialSourceHarness: null,
  initialBindTargets: () => [],
  guidance: "",
  pending: false,
  error: "",
});

const emit = defineEmits<{
  "update:open": [open: boolean];
  submitAdopt: [payload: MCPAdoptPlanRequest];
  submitSync: [payload: MCPSyncPlanRequest];
}>();

const copy = useMcpCopy();

const effectiveMode = computed<"adopt" | "sync">(() => {
  if (props.mode === "sync" && props.server && !isServerAdopted(props.server)) {
    return "adopt";
  }
  return props.mode;
});

const variants = computed(() => (props.server ? listOrderedVariants(props.server) : []));
const direction = shallowRef<"push_canonical" | "pull_harness">("push_canonical");
const selectedSource = shallowRef<MCPHarnessKind | null>(null);
const alignOtherHarnesses = shallowRef(false);
const targetSelection = ref<Record<string, boolean>>({});

watch(
  () => [props.open, effectiveMode.value, props.server?.id, props.initialSourceHarness] as const,
  ([isOpen]) => {
    if (!isOpen || !props.server) return;
    const list = listOrderedVariants(props.server);
    const driftedVariants = list.filter((variant) => variant.bindingState === "drifted");

    direction.value = "push_canonical";
    alignOtherHarnesses.value = false;

    const preferredSource = props.initialSourceHarness
      ?? driftedVariants[0]?.harness
      ?? list[0]?.harness
      ?? null;
    selectedSource.value = preferredSource;

    const nextTargets: Record<string, boolean> = {};
    for (const variant of list) {
      if (effectiveMode.value === "sync") {
        nextTargets[variant.harness] = variant.bindingState === "drifted";
      } else {
        nextTargets[variant.harness] = false;
      }
    }
    if (effectiveMode.value === "sync" && !Object.values(nextTargets).some(Boolean)) {
      for (const variant of list) {
        nextTargets[variant.harness] = true;
      }
    }
    targetSelection.value = nextTargets;
  },
  { immediate: true },
);

const title = computed(() => {
  const name = props.server?.name ?? "";
  return effectiveMode.value === "adopt"
    ? copy.value.driftAdopt.adoptTitle(name)
    : copy.value.driftAdopt.syncTitle(name);
});

const description = computed(() =>
  effectiveMode.value === "adopt"
    ? copy.value.driftAdopt.adoptDescription
    : copy.value.driftAdopt.syncDescription,
);

const selectedTargetHarnesses = computed<MCPHarnessKind[]>(() =>
  variants.value
    .map((variant) => variant.harness)
    .filter((harness) => Boolean(targetSelection.value[harness])),
);

const bindTargetsSummary = computed(() =>
  (props.initialBindTargets ?? []).map((hid) => harnessLabel(hid, copy.value)).join(", "),
);

const canSubmit = computed(() => {
  if (!props.server || props.pending) return false;
  if (effectiveMode.value === "adopt") {
    return variants.value.length === 0 || selectedSource.value !== null;
  }
  if (direction.value === "pull_harness") {
    return selectedSource.value !== null;
  }
  return selectedTargetHarnesses.value.length > 0;
});

function handleSubmit() {
  if (!props.server || !canSubmit.value) return;
  if (effectiveMode.value === "adopt") {
    const payload: MCPAdoptPlanRequest = {
      alignOtherHarnesses: alignOtherHarnesses.value,
    };
    if (selectedSource.value) {
      payload.sourceHarness = selectedSource.value;
    }
    if (props.initialBindTargets && props.initialBindTargets.length > 0) {
      payload.bindTargets = [...props.initialBindTargets];
    }
    emit("submitAdopt", payload);
    return;
  }

  if (direction.value === "pull_harness") {
    const otherTargets = selectedTargetHarnesses.value.filter((h) => h !== selectedSource.value);
    emit("submitSync", {
      direction: "pull_harness",
      sourceHarness: selectedSource.value ?? undefined,
      targetHarnesses: otherTargets.length > 0 ? otherTargets : undefined,
    });
    return;
  }

  emit("submitSync", {
    direction: "push_canonical",
    targetHarnesses: selectedTargetHarnesses.value,
  });
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="title"
    :description="description"
    :close-label="copy.close"
    size="lg"
    @update:open="!pending && emit('update:open', $event)"
  >
    <div v-if="server" class="grid min-w-0 gap-4">
      <div
        v-if="error"
        role="alert"
        class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
      >
        {{ error }}
      </div>

      <!-- Sync mode: direction switcher + canonical summary -->
      <section v-if="effectiveMode === 'sync'" class="grid gap-3">
        <div class="grid gap-1.5">
          <span class="text-xs font-bold text-[var(--muted)]">{{ copy.driftAdopt.directionLabel }}</span>
          <div class="flex flex-wrap gap-2">
            <Button
              size="sm"
              :variant="direction === 'push_canonical' ? 'primary' : 'outline'"
              :aria-pressed="direction === 'push_canonical'"
              @click="direction = 'push_canonical'"
            >
              <ArrowUpFromLine class="size-3.5" aria-hidden="true" />
              {{ copy.driftAdopt.pushCanonical }}
            </Button>
            <Button
              size="sm"
              :variant="direction === 'pull_harness' ? 'primary' : 'outline'"
              :aria-pressed="direction === 'pull_harness'"
              @click="direction = 'pull_harness'"
            >
              <ArrowDownToLine class="size-3.5" aria-hidden="true" />
              {{ copy.driftAdopt.pullHarness }}
            </Button>
          </div>
          <p class="text-xs text-[var(--muted)]">
            {{ direction === "push_canonical" ? copy.driftAdopt.pushHint : copy.driftAdopt.pullHint }}
          </p>
        </div>

        <div class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-xs">
          <div class="mb-1.5 font-bold text-[var(--ink)]">{{ copy.driftAdopt.canonicalSummary }}</div>
          <div class="grid gap-1 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
            <div>transport: {{ server.transport }}</div>
            <div class="break-all">{{ formatCommandLine(server) }}</div>
            <div v-if="server.maskedEnv && Object.keys(server.maskedEnv).length > 0" class="break-all">
              env: {{ JSON.stringify(server.maskedEnv) }}
            </div>
            <div v-if="server.maskedHeaders && Object.keys(server.maskedHeaders).length > 0" class="break-all">
              headers: {{ JSON.stringify(server.maskedHeaders) }}
            </div>
          </div>
        </div>
      </section>

      <!-- Adopt mode: guidance & bindTargets notice -->
      <div
        v-if="effectiveMode === 'adopt' && guidance"
        role="status"
        class="rounded-[var(--radius-sm)] border border-[color-mix(in_srgb,var(--warning)_40%,var(--border))] bg-[var(--warning-soft)] px-3.5 py-2.5 text-xs text-[var(--ink)]"
      >
        {{ guidance }}
      </div>

      <div
        v-if="effectiveMode === 'adopt' && bindTargetsSummary"
        class="rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-3.5 py-2.5 text-xs text-[var(--ink)]"
      >
        {{ copy.driftAdopt.bindTargetsNotice(bindTargetsSummary) }}
      </div>

      <!-- Variant comparison cards -->
      <section class="grid min-w-0 gap-2.5">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[var(--muted)]">
            {{
              effectiveMode === "adopt" || direction === "pull_harness"
                ? copy.driftAdopt.selectSource
                : copy.driftAdopt.selectTargetHarnesses
            }}
          </span>
          <Badge>{{ variants.length }}</Badge>
        </div>

        <p v-if="variants.length === 0" class="text-xs text-[var(--muted)]">
          {{ copy.driftAdopt.noVariants }}
        </p>

        <div v-else class="grid min-w-0 grid-cols-1 gap-2.5 md:grid-cols-2">
          <article
            v-for="variant in variants"
            :key="variant.harness"
            class="grid min-w-0 gap-2 rounded-[var(--radius-sm)] border p-3 text-xs transition-colors"
            :class="
              (effectiveMode === 'adopt' || direction === 'pull_harness') && selectedSource === variant.harness
                ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                : 'border-[var(--border)] bg-[var(--panel-2)]'
            "
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-1.5">
                <strong class="text-sm text-[var(--ink)]">{{ harnessLabel(variant.harness, copy) }}</strong>
                <Badge :variant="variant.bindingState === 'drifted' ? 'warning' : 'default'">
                  {{ copy.bindingState[variant.bindingState] }}
                </Badge>
              </div>

              <Button
                v-if="effectiveMode === 'adopt' || direction === 'pull_harness'"
                size="sm"
                :variant="selectedSource === variant.harness ? 'primary' : 'outline'"
                :aria-pressed="selectedSource === variant.harness"
                @click="selectedSource = variant.harness"
              >
                <Check v-if="selectedSource === variant.harness" class="size-3.5" aria-hidden="true" />
                {{ selectedSource === variant.harness ? copy.driftAdopt.variantSelected : harnessLabel(variant.harness, copy) }}
              </Button>

              <label
                v-else
                class="inline-flex cursor-pointer items-center gap-2 text-xs text-[var(--ink)]"
              >
                <Checkbox
                  :model-value="Boolean(targetSelection[variant.harness])"
                  @update:model-value="targetSelection[variant.harness] = Boolean($event)"
                />
                <span>{{ harnessLabel(variant.harness, copy) }}</span>
              </label>
            </div>

            <code class="block break-all font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">
              {{ variant.configPath }}
            </code>

            <div class="grid gap-1 rounded border border-[var(--border)] bg-[var(--bg)] p-2 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
              <div>transport: {{ variant.transport }}</div>
              <div class="break-all">{{ formatCommandLine(variant) }}</div>
              <div v-if="variant.maskedEnv && Object.keys(variant.maskedEnv).length > 0" class="break-all">
                env: {{ JSON.stringify(variant.maskedEnv) }}
              </div>
              <div v-if="variant.maskedHeaders && Object.keys(variant.maskedHeaders).length > 0" class="break-all">
                headers: {{ JSON.stringify(variant.maskedHeaders) }}
              </div>
              <div v-if="variant.fingerprint" class="text-[10px] text-[var(--subtle)]">
                {{ copy.driftAdopt.fingerprintLabel }}: {{ variant.fingerprint.slice(0, 16) }}
              </div>
            </div>

            <p v-if="variant.diffSummary" class="text-[11px] text-[var(--warning)]">
              {{ variant.diffSummary }}
            </p>
          </article>
        </div>
      </section>

      <!-- Adopt mode: align other harnesses toggle -->
      <label
        v-if="effectiveMode === 'adopt' && variants.length > 1"
        class="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3.5 py-2.5 text-xs text-[var(--ink)]"
      >
        <Checkbox v-model="alignOtherHarnesses" />
        <span>{{ copy.driftAdopt.alignOthers }}</span>
      </label>

      <!-- Pull mode: optional align other harnesses -->
      <section
        v-if="effectiveMode === 'sync' && direction === 'pull_harness' && variants.length > 1"
        class="grid gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3"
      >
        <span class="text-xs font-bold text-[var(--muted)]">{{ copy.driftAdopt.selectTargetHarnesses }}</span>
        <div class="flex flex-wrap gap-3">
          <label
            v-for="variant in variants.filter((v) => v.harness !== selectedSource)"
            :key="variant.harness"
            class="inline-flex cursor-pointer items-center gap-2 text-xs text-[var(--ink)]"
          >
            <Checkbox
              :model-value="Boolean(targetSelection[variant.harness])"
              @update:model-value="targetSelection[variant.harness] = Boolean($event)"
            />
            <span>{{ harnessLabel(variant.harness, copy) }}</span>
          </label>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <Button :disabled="pending" @click="emit('update:open', false)">
          {{ copy.cancel }}
        </Button>
        <Button
          variant="primary"
          :loading="pending"
          :disabled="!canSubmit"
          @click="handleSubmit"
        >
          <GitCompare class="size-3.5" aria-hidden="true" />
          {{ pending ? copy.driftAdopt.generating : copy.driftAdopt.previewPlan }}
        </Button>
      </div>
    </template>
  </AppDialog>
</template>
