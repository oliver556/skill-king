<script setup lang="ts">
import { computed } from "vue";
import { Copy, Folder, ScanSearch } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useAssetsCopy } from "../i18n";
import { skillHarnesses, type SkillHarness, type SkillRecord } from "../types";

interface Props {
  skill: SkillRecord;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  notify: [message: string];
}>();

const copy = useAssetsCopy();
const managedLocation = computed(() => {
  if (props.skill.managementState !== "managed") return undefined;
  return props.skill.document?.path.replace(/\/SKILL\.md$/, "");
});
const discoveredLocations = computed(() => uniqueByPath(props.skill.physicalLocations ?? [])
  .filter((location) => location.path !== managedLocation.value)
  .map((location) => ({
    ...location,
    harnesses: harnessesForLocation(location.id),
  })));
const locationSummary = computed(() => copy.value.skillWorkspace.dialog.locationSummary(
  managedLocation.value ? 1 : 0,
  discoveredLocations.value.length,
));

function uniqueByPath<T extends { path: string }>(items: readonly T[]): T[] {
  const seen = new Set<string>();
  return items.filter((item) => {
    if (seen.has(item.path)) return false;
    seen.add(item.path);
    return true;
  });
}

function harnessesForLocation(locationId: string): SkillHarness[] {
  const observations = (props.skill.discoveryObservations ?? []).filter(
    (observation) => observation.physicalLocationId === locationId && observation.harness,
  );
  const direct = observations.filter((observation) => observation.relation === "direct");
  const harnesses = new Set((direct.length > 0 ? direct : observations).map((observation) => observation.harness!));
  return skillHarnesses.flatMap((harness) => harnesses.has(harness.id) ? [harness.id] : []);
}

function copyPath(path: string) {
  void navigator.clipboard?.writeText(path);
  emit("notify", copy.value.skillWorkspace.dialog.pathCopied);
}
</script>

<template>
  <section class="border-t border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_86%,var(--panel-2))] p-6 max-[560px]:p-[18px]">
    <div class="mb-1 flex items-center justify-between gap-4">
      <h3 class="text-[13px] font-[780] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.locations }}</h3>
      <span class="font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ locationSummary }}</span>
    </div>
    <div v-if="managedLocation" class="mt-5 mb-5">
      <h4 class="mb-2 text-xs font-[760] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.managedLocation }}</h4>
      <div class="grid grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3 py-2.5">
        <span class="grid size-8 place-items-center text-[var(--accent)]"><Folder class="size-4" aria-hidden="true" /></span>
        <code class="min-w-0 font-[var(--font-mono)] text-[11px] leading-[1.55] text-[var(--muted)] [overflow-wrap:anywhere]">{{ managedLocation }}</code>
        <Button size="icon" class="size-9 text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.copyPath" @click="copyPath(managedLocation)"><Copy class="size-4" aria-hidden="true" /></Button>
      </div>
    </div>

    <div :class="{ 'mt-5': !managedLocation }">
      <p v-if="discoveredLocations.length === 0" class="rounded-[var(--radius-sm)] border border-dashed border-[var(--border)] px-3 py-4 text-xs text-[var(--muted)]">{{ copy.skillWorkspace.dialog.noDiscoveredLocations }}</p>
      <div v-else class="grid overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)]">
        <div v-for="location in discoveredLocations" :key="location.path" class="grid grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-3 border-b border-[var(--border)] px-3 py-2.5 last:border-b-0">
          <span class="grid size-8 place-items-center text-[var(--muted)]"><ScanSearch class="size-4" aria-hidden="true" /></span>
          <div class="grid min-w-0 gap-1.5">
            <code class="font-[var(--font-mono)] text-[11px] leading-[1.55] text-[var(--muted)] [overflow-wrap:anywhere]">{{ location.path }}</code>
            <div v-if="location.harnesses.length > 0" class="flex flex-wrap gap-1.5">
              <Badge v-for="harness in location.harnesses" :key="harness">{{ copy.skillWorkspace.harnesses[harness] }}</Badge>
            </div>
          </div>
          <Button size="icon" class="size-9 text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.copyPath" @click="copyPath(location.path)"><Copy class="size-4" aria-hidden="true" /></Button>
        </div>
      </div>
    </div>
  </section>
</template>
