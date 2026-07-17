<script setup lang="ts">
import { ChevronDown, ChevronRight, ExternalLink } from "lucide-vue-next";

import { useCommonCopy } from "@/i18n";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";

import { useAssetsCopy } from "../i18n";
import { bindingVisualState, skillBindingCoverage } from "../skills/viewMappers";
import { skillHarnesses, type SkillBindingVisualState, type SkillLayout, type SkillSource, type SkillSourceAction } from "../types";
import HarnessIcon from "./HarnessIcon.vue";

interface Props {
  source: SkillSource;
  layout: SkillLayout;
  showHeader: boolean;
  collapsed: boolean;
  selectedIds: ReadonlySet<string>;
}

defineProps<Props>();

const emit = defineEmits<{
  toggleGroup: [sourceId: string];
  toggleSelection: [skillId: string];
  openSkill: [skillId: string];
  sourceAction: [action: SkillSourceAction, source: SkillSource];
}>();

const copy = useAssetsCopy();
const common = useCommonCopy();

function harnessState(skill: SkillSource["skills"][number], harnessId: (typeof skillHarnesses)[number]["id"]) {
  const bindings = skill.bindings?.filter((candidate) => candidate.harness === harnessId) ?? [];
  return bindingVisualState(skill, bindings);
}

function enabledCount(skill: SkillSource["skills"][number]): number {
  return skillBindingCoverage(skill).enabled;
}

function discoveredHarnesses(skill: SkillSource["skills"][number]) {
  const discovered = new Set(
    skill.bindings
      ?.filter((binding) => binding.availabilityState !== "none")
      .map((binding) => binding.harness) ?? [],
  );
  return skillHarnesses.filter((harness) => discovered.has(harness.id));
}

function stateLabel(state: SkillBindingVisualState): string {
  return copy.value.skillWorkspace.dialog.harnessState[state];
}

</script>

<template>
  <section :class="showHeader ? 'overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)]' : 'contents'">
    <header v-if="showHeader" class="grid min-h-[76px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3 bg-[color-mix(in_srgb,var(--panel-2)_58%,transparent)] px-3.5 py-3 max-[680px]:grid-cols-[38px_minmax(0,1fr)]" :class="{ 'border-b border-[var(--border)]': !collapsed }">
      <div class="grid size-[42px] place-items-center rounded-[10px] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-3)_82%,var(--accent-soft))] font-[var(--font-mono)] text-xs font-extrabold text-[var(--accent-2)] max-[680px]:size-[38px]">{{ source.mark }}</div>
      <div class="min-w-0">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <h2 class="text-[15px] font-[780]">
            <a v-if="source.repositoryUrl" class="inline-flex items-center gap-1.5 text-[var(--ink)] hover:text-[var(--accent)]" :href="source.repositoryUrl" target="_blank" rel="noreferrer noopener">{{ source.repositoryLabel ?? source.name }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <template v-else>{{ source.repositoryLabel ?? source.name }}</template>
          </h2>
          <Badge :variant="source.badgeTone === 'accent' ? 'success' : source.badgeTone === 'warning' ? 'warning' : 'default'">{{ source.badge }}</Badge>
          <Badge>{{ copy.skillWorkspace.source.skillCount(source.skills.length) }}</Badge>
        </div>
      </div>
      <div class="flex items-center gap-2 max-[680px]:col-span-full max-[680px]:flex-wrap max-[680px]:justify-start max-[680px]:[&_[data-slot=button]]:min-h-11">
        <Button v-if="source.action === 'plugin'" @click="emit('sourceAction', source.action, source)">{{ copy.skillWorkspace.source.viewPlugin }}</Button>
        <Button class="source-accordion" :aria-expanded="!collapsed" @click="emit('toggleGroup', source.id)">
          <ChevronDown data-slot="source-accordion-icon" class="size-3.5 shrink-0 text-[var(--muted)] transition-transform duration-150" :class="{ '-rotate-90': collapsed }" aria-hidden="true" />
          {{ collapsed ? copy.skillWorkspace.source.expand : copy.skillWorkspace.source.collapse }}
        </Button>
      </div>
    </header>

    <div v-show="!collapsed || !showHeader" :class="!showHeader ? 'contents' : layout === 'card' ? 'grid grid-cols-3 gap-2.5 bg-[color-mix(in_srgb,var(--bg-2)_42%,transparent)] px-2.5 pt-2.5 pb-[11px] max-[1200px]:grid-cols-2 max-[680px]:grid-cols-1' : 'grid grid-cols-1 gap-2 bg-[color-mix(in_srgb,var(--bg-2)_42%,transparent)] px-2.5 pt-2.5 pb-[11px]'">
      <article
        v-for="skill in source.skills"
        :key="skill.id"
        class="grid cursor-pointer items-center gap-3.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_92%,transparent)] transition-[border-color,background,transform] duration-150 hover:border-[var(--border-strong)] hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]"
        :class="layout === 'card'
          ? skill.managementState === 'candidate'
            ? 'relative min-h-0 grid-cols-[22px_minmax(0,1fr)] items-start p-3.5'
            : 'relative min-h-[204px] grid-cols-[22px_minmax(0,1fr)] grid-rows-[minmax(112px,auto)_auto] items-start p-3.5'
          : skill.managementState === 'candidate'
            ? 'min-h-[88px] grid-cols-[22px_minmax(0,1fr)_28px] px-3.5 py-3'
            : 'min-h-[88px] grid-cols-[22px_minmax(0,1fr)_minmax(290px,auto)_28px] px-3.5 py-3 max-[680px]:grid-cols-[22px_minmax(0,1fr)_28px] max-[680px]:grid-rows-[auto_auto]'"
        @click="emit('openSkill', skill.id)"
      >
        <Checkbox
          class="relative size-[18px] rounded-[5px] border border-[var(--border-strong)] bg-[var(--panel-2)]"
          :class="{ 'border-[var(--accent-line)] bg-[var(--accent-soft)]': selectedIds.has(skill.id) }"
          :model-value="selectedIds.has(skill.id)"
          :aria-label="copy.skillWorkspace.selection.select(skill.name)"
          @click.stop
          @update:model-value="emit('toggleSelection', skill.id)"
        />
        <div data-slot="skill-card-content" class="min-w-0">
          <div data-slot="skill-card-title" class="flex min-w-0 flex-wrap items-center gap-2" :class="{ 'pr-8': layout === 'card' }">
            <h3 class="text-[15px] font-[780]">{{ skill.name }}</h3>
            <Badge :variant="skill.badgeTone === 'accent' ? 'success' : skill.badgeTone === 'warning' ? 'warning' : 'default'">{{ copy.skillWorkspace.dialog.managementState[skill.managementState] }}</Badge>
            <template v-if="skill.managementState === 'candidate' && layout !== 'card'">
              <span class="ml-1 inline-flex items-center gap-1.5">
                <HarnessIcon
                  v-for="harness in discoveredHarnesses(skill)"
                  :key="harness.id"
                  :harness="harness.id"
                  state="external"
                  :label="copy.skillWorkspace.harnesses[harness.id]"
                  :state-label="stateLabel('external')"
                  size="xs"
                />
              </span>
              <span class="text-[11px] font-[650] text-[var(--muted)]">{{ copy.skillWorkspace.selection.discoveredHarnesses(discoveredHarnesses(skill).length) }}</span>
            </template>
          </div>
          <div v-if="skill.managementState === 'candidate' && layout === 'card'" data-slot="skill-card-candidate-evidence" class="mt-2 flex w-full flex-wrap items-center gap-2">
            <span class="inline-flex items-center gap-1.5">
              <HarnessIcon
                v-for="harness in discoveredHarnesses(skill)"
                :key="harness.id"
                :harness="harness.id"
                state="external"
                :label="copy.skillWorkspace.harnesses[harness.id]"
                :state-label="stateLabel('external')"
                size="xs"
              />
            </span>
            <span class="text-[11px] font-[650] text-[var(--muted)]">{{ copy.skillWorkspace.selection.discoveredHarnesses(discoveredHarnesses(skill).length) }}</span>
          </div>
          <p data-slot="skill-card-description" class="mt-[5px] w-full overflow-hidden text-ellipsis whitespace-nowrap text-[13px] leading-[1.45] text-[var(--muted)]">{{ skill.description }}</p>
        </div>
        <div v-if="skill.managementState !== 'candidate'" class="grid min-w-0 grid-cols-[minmax(0,auto)_auto] items-center gap-3.5 justify-self-end" :class="layout === 'card' ? 'col-span-full row-start-2 w-full justify-self-stretch border-t border-[var(--border)] pt-3' : 'max-[680px]:col-start-2 max-[680px]:col-end-4 max-[680px]:row-start-2 max-[680px]:w-full max-[680px]:justify-self-stretch'" :aria-label="copy.skillWorkspace.selection.coverageAria">
          <div class="inline-flex min-w-0 items-center gap-2 max-[680px]:gap-[5px]">
            <HarnessIcon
              v-for="harness in skillHarnesses"
              :key="harness.id"
              :harness="harness.id"
              :state="harnessState(skill, harness.id)"
              :label="copy.skillWorkspace.harnesses[harness.id]"
              :state-label="stateLabel(harnessState(skill, harness.id))"
              size="sm"
            />
          </div>
          <div class="inline-flex min-w-[50px] items-baseline justify-end whitespace-nowrap font-[var(--font-mono)] text-lg font-extrabold tabular-nums"><strong class="text-[var(--accent)]">{{ enabledCount(skill) }}</strong><span class="text-[var(--subtle)]">/{{ skillHarnesses.length }}</span></div>
        </div>
        <Button data-slot="skill-card-open" variant="ghost" size="icon" class="grid size-7 place-items-center rounded-lg border-transparent text-[var(--subtle)] transition-[transform,color,border-color,background] duration-150 group-hover:translate-x-0.5" :class="layout === 'card' ? 'absolute top-3 right-3' : skill.managementState === 'candidate' ? 'col-start-3 row-start-1' : undefined" :aria-label="`${common.actions.open} ${skill.name}`" @click.stop="emit('openSkill', skill.id)"><ChevronRight class="size-4" aria-hidden="true" /></Button>
      </article>
    </div>
  </section>
</template>
