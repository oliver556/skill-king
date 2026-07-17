<script setup lang="ts">
import { computed } from "vue";
import { LayoutGrid, List, Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";
import { useAssetsCopy } from "../i18n";
import {
  skillHarnesses,
  type SkillGrouping,
  type SkillLayout,
  type SkillPlatformFilter,
  type SkillSort,
  type SkillStatusFilter,
} from "../types";

interface Props {
  resultCount: number;
  sourceCount: number;
}

defineProps<Props>();

const search = defineModel<string>("search", { required: true });
const layout = defineModel<SkillLayout>("layout", { required: true });
const grouping = defineModel<SkillGrouping>("grouping", { required: true });
const status = defineModel<SkillStatusFilter>("status", { required: true });
const platform = defineModel<SkillPlatformFilter>("platform", { required: true });
const sort = defineModel<SkillSort>("sort", { required: true });

const copy = useAssetsCopy();
const statusOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.skillWorkspace.controls.allStatuses },
  { value: "enabled", label: copy.value.skillWorkspace.controls.enabled },
  { value: "partial", label: copy.value.skillWorkspace.controls.partial },
  { value: "disabled", label: copy.value.skillWorkspace.controls.disabled },
]);
const platformOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.skillWorkspace.controls.allPlatforms },
  ...skillHarnesses.map((harness) => ({ value: harness.id, label: copy.value.skillWorkspace.harnesses[harness.id] })),
]);
const sortOptions = computed<readonly SelectOption[]>(() => [
  { value: "coverage", label: copy.value.skillWorkspace.controls.coverage },
  { value: "recent", label: copy.value.skillWorkspace.controls.recent },
  { value: "name", label: copy.value.skillWorkspace.controls.name },
]);
</script>

<template>
  <section class="mb-3.5 grid gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-3 shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)] max-[680px]:mb-[15px]">
    <div class="grid grid-cols-[minmax(320px,1fr)_auto] items-center gap-2.5 max-[1120px]:grid-cols-1">
      <label class="grid min-h-[42px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 focus-within:shadow-[var(--ring)] max-[680px]:min-h-[46px]">
        <Search class="size-4 text-[var(--muted)]" aria-hidden="true" />
        <Input v-model="search" class="min-h-0 min-w-0 rounded-none border-0 bg-transparent p-0 shadow-none placeholder:text-[var(--subtle)] focus:border-transparent focus:shadow-none" :placeholder="copy.skillWorkspace.controls.searchPlaceholder" :aria-label="copy.skillWorkspace.controls.searchAria" />
        <Badge>{{ resultCount }}</Badge>
      </label>

      <div class="flex min-w-0 flex-wrap items-center gap-2 max-[1120px]:justify-between max-[680px]:grid max-[680px]:grid-cols-1 max-[680px]:gap-2.5">
        <div class="flex items-center gap-2 max-[680px]:justify-between">
          <span class="whitespace-nowrap text-[11px] text-[var(--subtle)]">{{ copy.skillWorkspace.controls.display }}</span>
          <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.skillWorkspace.controls.display">
            <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-10" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': layout === 'list' }" :aria-pressed="layout === 'list'" @click="layout = 'list'">
              <List class="size-3.5" aria-hidden="true" /> {{ copy.skillWorkspace.controls.list }}
            </Button>
            <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-10" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': layout === 'card' }" :aria-pressed="layout === 'card'" @click="layout = 'card'">
              <LayoutGrid class="size-3.5" aria-hidden="true" /> {{ copy.skillWorkspace.controls.card }}
            </Button>
          </div>
        </div>
        <div class="flex items-center gap-2 max-[680px]:justify-between">
          <span class="whitespace-nowrap text-[11px] text-[var(--subtle)]">{{ copy.skillWorkspace.controls.organization }}</span>
          <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.skillWorkspace.controls.organization">
            <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-10" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': grouping === 'none' }" :aria-pressed="grouping === 'none'" @click="grouping = 'none'">
              {{ copy.skillWorkspace.controls.ungrouped }}
            </Button>
            <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-10" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': grouping === 'source' }" :aria-pressed="grouping === 'source'" @click="grouping = 'source'">
              {{ copy.skillWorkspace.controls.bySource }}
            </Button>
          </div>
        </div>
      </div>
    </div>

    <div class="flex items-center justify-between gap-3 border-t border-[var(--border)] pt-2.5 max-[680px]:flex-col max-[680px]:items-stretch">
      <div class="flex min-w-0 flex-wrap items-center gap-2 max-[680px]:grid max-[680px]:grid-cols-1">
        <label class="inline-grid min-h-11 w-[187px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2 whitespace-nowrap rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] pr-2 pl-2.5 text-xs text-[var(--muted)] focus-within:shadow-[var(--ring)] max-[680px]:w-full max-[680px]:grid-cols-[48px_minmax(0,1fr)]">
          <span>{{ copy.skillWorkspace.controls.status }}</span>
          <Select v-model="status" class="min-h-[42px] w-full min-w-0 rounded-none border-0 bg-transparent p-0 font-bold text-[var(--ink)] shadow-none" :aria-label="copy.skillWorkspace.controls.status" :options="statusOptions" />
        </label>
        <label class="inline-grid min-h-11 w-[211px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2 whitespace-nowrap rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] pr-2 pl-2.5 text-xs text-[var(--muted)] focus-within:shadow-[var(--ring)] max-[680px]:w-full max-[680px]:grid-cols-[48px_minmax(0,1fr)]">
          <span>{{ copy.skillWorkspace.controls.platform }}</span>
          <Select v-model="platform" class="min-h-[42px] w-full min-w-0 rounded-none border-0 bg-transparent p-0 font-bold text-[var(--ink)] shadow-none" :aria-label="copy.skillWorkspace.controls.platform" :options="platformOptions" />
        </label>
        <label class="inline-grid min-h-11 w-[236px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2 whitespace-nowrap rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] pr-2 pl-2.5 text-xs text-[var(--muted)] focus-within:shadow-[var(--ring)] max-[680px]:w-full max-[680px]:grid-cols-[48px_minmax(0,1fr)]">
          <span>{{ copy.skillWorkspace.controls.sort }}</span>
          <Select v-model="sort" class="min-h-[42px] w-full min-w-0 rounded-none border-0 bg-transparent p-0 font-bold text-[var(--ink)] shadow-none" :aria-label="copy.skillWorkspace.controls.sort" :options="sortOptions" />
        </label>
      </div>
      <div class="whitespace-nowrap text-right text-xs text-[var(--muted)] max-[680px]:text-left">
        {{ copy.skillWorkspace.controls.resultSummary(resultCount, sourceCount) }}
      </div>
    </div>
  </section>
</template>
