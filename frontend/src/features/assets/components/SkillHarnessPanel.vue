<script setup lang="ts">
import { computed } from "vue";

import { Button } from "@/components/ui/button";
import type { ClientPresence } from "@/features/clients/types";
import { useAssetsCopy } from "../i18n";
import { isBindingEnabled, skillBindingCoverage } from "../skills/viewMappers";
import {
  skillHarnesses,
  type SkillBinding,
  type SkillBindingRequest,
  type SkillBindingVisualState,
  type SkillRecord,
  type SkillWritableScope,
} from "../types";
import HarnessIcon from "./HarnessIcon.vue";

interface Props {
  skill: SkillRecord;
  clients: ClientPresence;
  pendingRequest?: SkillBindingRequest | null;
}

const props = withDefaults(defineProps<Props>(), { pendingRequest: null });

const emit = defineEmits<{
  bindingRequest: [request: SkillBindingRequest];
}>();

const copy = useAssetsCopy();
const writableHarnesses = new Set<SkillBinding["harness"]>(["codex", "claude_code", "cursor", "antigravity"]);
const rows = computed(() => skillHarnesses.flatMap((harness) => {
  const matchingBindings = props.skill.bindings?.filter((candidate) => candidate.harness === harness.id) ?? [];
  const bindings: readonly (SkillBinding | undefined)[] = matchingBindings.length > 0
    ? matchingBindings
    : [undefined];
  return bindings.map((binding) => {
    const enabled = binding ? isBindingEnabled(binding) : false;
    const supported = writableHarnesses.has(harness.id);
    const state: SkillBindingVisualState = enabled
      ? "enabled"
      : props.clients[harness.id] && supported
        ? "available"
        : "unavailable";
    const writable = binding?.scope === undefined || binding.scope === "user" || binding.scope === "repo";
    const action: SkillBindingRequest["kind"] | null = binding?.bindingState === "direct_enabled" && writable
      ? "unbind"
      : (binding === undefined || ((binding.scope === undefined || binding.scope === "user") && binding.bindingState === "disabled"))
        && state === "available"
        ? "bind"
        : null;
    return {
      ...harness,
      binding,
      state,
      action,
      canChange: props.skill.managementState === "managed" && action !== null,
    };
  });
}));
const enabledHarnessCount = computed(() => skillBindingCoverage(props.skill).enabled);

function stateLabel(state: SkillBindingVisualState): string {
	if (state === "unavailable") return copy.value.skillWorkspace.dialog.unavailable;
  return copy.value.skillWorkspace.dialog.harnessState[state];
}

function requestBindingChange(
  kind: SkillBindingRequest["kind"],
  harness: SkillBindingRequest["harness"],
  scope?: SkillBinding["scope"],
) {
  if (kind === "bind") {
    emit("bindingRequest", { kind, harness, scope: "user" });
    return;
  }
  const writableScope: SkillWritableScope = scope === "repo" ? "repo" : "user";
  emit("bindingRequest", { kind, harness, scope: writableScope });
}

function isPending(
  kind: SkillBindingRequest["kind"],
  harness: SkillBindingRequest["harness"],
  scope?: SkillBinding["scope"],
): boolean {
  const writableScope: SkillWritableScope = kind === "unbind" && scope === "repo" ? "repo" : "user";
  return props.pendingRequest?.kind === kind
    && props.pendingRequest.harness === harness
    && props.pendingRequest.scope === writableScope;
}
</script>

<template>
  <aside class="min-h-0 min-w-0 overflow-y-auto border-l border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_42%,transparent)] max-[860px]:border-t max-[860px]:border-l-0">
    <section class="px-6 py-[22px]">
      <div class="mb-3 flex items-center justify-between gap-4">
        <h3 class="text-[13px] font-[780] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.harness }}</h3>
        <span class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ copy.skillWorkspace.dialog.harnessCoverage(enabledHarnessCount, skillHarnesses.length) }}</span>
      </div>
      <div class="grid">
        <div v-for="harness in rows" :key="`${harness.id}:${harness.binding?.scope ?? 'user'}:${harness.binding?.targetPath ?? ''}`" class="grid min-h-[58px] grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-2.5 border-b border-[var(--border)] py-1.5 last:border-b-0 max-[560px]:grid-cols-[28px_minmax(0,1fr)]" :data-state="harness.state">
          <HarnessIcon :harness="harness.id" :state="harness.state" :label="copy.skillWorkspace.harnesses[harness.id]" :state-label="stateLabel(harness.state)" />
          <span class="flex min-w-0 items-center gap-2">
            <strong class="overflow-hidden text-ellipsis whitespace-nowrap text-[13px] text-[var(--ink)]">{{ copy.skillWorkspace.harnesses[harness.id] }}</strong>
            <span
              data-testid="client-state-indicator"
              :data-state="harness.state"
              class="size-2 shrink-0 rounded-full motion-reduce:animate-none"
              :class="harness.state === 'enabled'
                ? 'animate-pulse bg-[var(--accent)] shadow-[0_0_0_4px_var(--accent-soft)]'
                : harness.state === 'available'
                  ? 'animate-pulse bg-[var(--warning)] shadow-[0_0_0_4px_var(--warning-soft)]'
                  : 'bg-[var(--subtle)] opacity-55'"
              aria-hidden="true"
            />
          </span>
          <Button
            v-if="harness.canChange"
            :variant="harness.action === 'unbind' ? 'destructive' : 'default'"
            :loading="isPending(harness.action!, harness.id, harness.binding?.scope)"
            :disabled="pendingRequest !== null"
            :aria-label="`${harness.action === 'unbind' ? copy.skillWorkspace.dialog.disable : copy.skillWorkspace.dialog.enable} ${copy.skillWorkspace.harnesses[harness.id]} (${harness.binding?.scope ?? 'user'})`"
            class="min-h-9 min-w-[68px] max-[560px]:col-start-2 max-[560px]:justify-self-start"
            @click="requestBindingChange(harness.action!, harness.id, harness.binding?.scope)"
          >
            {{ harness.action === "unbind" ? copy.skillWorkspace.dialog.disable : copy.skillWorkspace.dialog.enable }}
          </Button>
        </div>
      </div>
    </section>
  </aside>
</template>
