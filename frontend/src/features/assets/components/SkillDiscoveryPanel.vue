<script setup lang="ts">
import { computed } from "vue";

import { useAssetsCopy } from "../i18n";
import { skillHarnesses, type SkillHarness, type SkillRecord } from "../types";
import HarnessIcon from "./HarnessIcon.vue";

interface Props {
  skill: SkillRecord;
}

const props = defineProps<Props>();
const copy = useAssetsCopy();

const rows = computed(() => {
  const byHarness = new Map<SkillHarness, { harness: SkillHarness; relation: string; sightings: number }>();
  for (const observation of props.skill.discoveryObservations ?? []) {
    if (!observation.harness) continue;
    const current = byHarness.get(observation.harness);
    byHarness.set(observation.harness, {
      harness: observation.harness,
      relation: current?.relation === "direct" || observation.relation === "direct" ? "direct" : observation.relation,
      sightings: (current?.sightings ?? 0) + 1,
    });
  }
  return skillHarnesses.map((harness) => {
    const discovered = byHarness.get(harness.id);
    if (discovered) {
      return {
        ...discovered,
        state: discovered.relation === "direct" ? "direct" : "compatible",
      } as const;
    }
    const planned = props.skill.bindings?.some(
      (binding) => binding.harness === harness.id && binding.bindingState === "deferred",
    ) ?? false;
    return {
      harness: harness.id,
      relation: "",
      sightings: 0,
      state: planned ? "planned" : "unavailable",
    } as const;
  });
});
const discoveredCount = computed(() => rows.value.filter((row) => row.state === "direct" || row.state === "compatible").length);

function stateLabel(row: (typeof rows.value)[number]): string {
  if (row.state === "direct" || row.state === "compatible") {
    return copy.value.skillWorkspace.dialog.discoveryRelation[row.state];
  }
  return copy.value.skillWorkspace.dialog.harnessState[row.state];
}
</script>

<template>
  <aside class="min-h-0 min-w-0 overflow-y-auto border-l border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_42%,transparent)] max-[860px]:border-t max-[860px]:border-l-0">
    <section class="px-6 py-[22px]">
      <div class="mb-3 flex items-center justify-between gap-4">
        <h3 class="text-[13px] font-[780] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.discoveryEvidence }}</h3>
        <span class="whitespace-nowrap font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ copy.skillWorkspace.dialog.discoveryCoverage(discoveredCount, rows.length) }}</span>
      </div>
      <div class="grid">
        <div v-for="row in rows" :key="row.harness" :data-harness="row.harness" class="grid min-h-[58px] grid-cols-[36px_minmax(0,1fr)] items-center gap-3 border-b border-[var(--border)] last:border-b-0">
          <HarnessIcon :harness="row.harness" :state="row.state === 'direct' || row.state === 'compatible' ? 'external' : 'unavailable'" :label="copy.skillWorkspace.harnesses[row.harness]" :state-label="stateLabel(row)" />
          <span class="grid min-w-0 gap-1">
            <strong class="text-[13px] text-[var(--ink)]">{{ copy.skillWorkspace.harnesses[row.harness] }}</strong>
            <small class="text-[11px] text-[var(--muted)]">{{ stateLabel(row) }}<template v-if="row.sightings > 1"> · {{ copy.skillWorkspace.dialog.discoverySightings(row.sightings) }}</template></small>
          </span>
        </div>
      </div>
    </section>
  </aside>
</template>
