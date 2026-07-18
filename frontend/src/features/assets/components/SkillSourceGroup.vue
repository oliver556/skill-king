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
import SkillSourceLogo from "./SkillSourceLogo.vue";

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
  <section :class="showHeader ? 'overflow-hidden rounded-[var(--radius-lg)] border border-[var(--skill-group-line)] bg-[var(--skill-group)]' : 'contents'">
    <header v-if="showHeader" class="relative grid min-h-[76px] cursor-pointer grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3 bg-[var(--skill-group-head)] px-3.5 py-3 pr-14 max-[680px]:grid-cols-[38px_minmax(0,1fr)]" :class="{ 'border-b border-[var(--skill-group-divider)]': !collapsed }">
      <Button
        variant="ghost"
        class="group absolute inset-0 z-0 h-auto w-full cursor-pointer rounded-[var(--radius-lg)] p-0 hover:translate-y-0 hover:bg-transparent"
        :aria-expanded="!collapsed"
        :aria-controls="`skill-source-${source.id}`"
        :aria-label="collapsed ? copy.skillWorkspace.source.expand : copy.skillWorkspace.source.collapse"
        @click="emit('toggleGroup', source.id)"
      >
        <ChevronDown data-slot="source-accordion-icon" class="absolute top-1/2 right-4 size-4 -translate-y-1/2 text-[var(--muted)] transition-[transform,color] duration-150 group-hover:text-[var(--ink)]" :class="{ 'rotate-180': !collapsed }" aria-hidden="true" />
      </Button>
      <SkillSourceLogo class="pointer-events-none relative z-10" :source="source" />
      <div class="pointer-events-none relative z-10 min-w-0">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <h2 class="text-[15px] font-[780]">
            <a v-if="source.repositoryUrl" class="pointer-events-auto inline-flex items-center gap-1.5 text-[var(--ink)] hover:text-[var(--accent)]" :href="source.repositoryUrl" target="_blank" rel="noreferrer noopener">{{ source.repositoryLabel ?? source.name }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <template v-else>{{ source.repositoryLabel ?? source.name }}</template>
          </h2>
          <Badge :variant="source.badgeTone === 'accent' ? 'success' : source.badgeTone === 'warning' ? 'warning' : 'default'">{{ copy.skillWorkspace.source.kind[source.kind] }}</Badge>
          <Badge>{{ copy.skillWorkspace.source.skillCount(source.skills.length) }}</Badge>
        </div>
      </div>
      <div v-if="source.action === 'plugin'" class="pointer-events-none relative z-10 flex items-center gap-2 max-[680px]:col-span-full max-[680px]:flex-wrap max-[680px]:justify-start max-[680px]:[&_[data-slot=button]]:min-h-11">
        <Button class="pointer-events-auto" @click="emit('sourceAction', source.action, source)">{{ copy.skillWorkspace.source.viewPlugin }}</Button>
      </div>
    </header>

    <div :id="`skill-source-${source.id}`" v-show="!collapsed || !showHeader" :class="!showHeader ? 'contents' : layout === 'card' ? 'grid grid-cols-3 gap-2.5 bg-[var(--skill-group-items)] px-2.5 pt-2.5 pb-[11px] max-[1200px]:grid-cols-2 max-[680px]:grid-cols-1' : 'grid grid-cols-1 gap-2 bg-[var(--skill-group-items)] px-2.5 pt-2.5 pb-[11px]'">
      <article
        v-for="skill in source.skills"
        :key="skill.id"
        class="grid cursor-pointer items-center gap-3.5 rounded-[var(--radius-sm)] border border-[var(--skill-row-line)] bg-[var(--skill-row)] transition-[border-color,background,transform] duration-150 hover:border-[var(--border-strong)] hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]"
        :class="layout === 'card'
          ? skill.managementState === 'candidate'
            ? 'relative min-h-0 grid-cols-[22px_minmax(0,1fr)] items-start p-3.5'
            : 'relative min-h-0 grid-cols-[22px_minmax(0,1fr)] grid-rows-[auto_auto] items-start gap-y-3 p-3.5'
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
          <p data-slot="skill-card-description" class="mt-[5px] w-full text-[13px] leading-[1.45] text-[var(--muted)]" :class="layout === 'card' && skill.managementState !== 'candidate' ? 'line-clamp-2 whitespace-normal' : 'overflow-hidden text-ellipsis whitespace-nowrap'">{{ skill.description }}</p>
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
