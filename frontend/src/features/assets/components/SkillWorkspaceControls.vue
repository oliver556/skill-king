<script setup lang="ts">
import { computed } from "vue";
import { LayoutGrid, List } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { SearchField } from "@/components/ui/search-field";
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
      <SearchField v-model="search" class="max-[680px]:min-h-[46px]" :placeholder="copy.skillWorkspace.controls.searchPlaceholder" :label="copy.skillWorkspace.controls.searchAria" />

      <div class="flex min-w-0 flex-wrap items-center gap-2 max-[1120px]:justify-between max-[680px]:grid max-[680px]:grid-cols-1 max-[680px]:gap-2.5">
        <div class="flex items-center max-[680px]:justify-between">
          <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.skillWorkspace.controls.display">
            <Button variant="ghost" size="sm" class="size-8 min-h-0 border-transparent bg-transparent p-0 text-[var(--muted)] max-[680px]:size-11" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': layout === 'list' }" :aria-label="copy.skillWorkspace.controls.list" :title="copy.skillWorkspace.controls.list" :aria-pressed="layout === 'list'" @click="layout = 'list'">
              <List class="size-3.5" aria-hidden="true" />
            </Button>
            <Button variant="ghost" size="sm" class="size-8 min-h-0 border-transparent bg-transparent p-0 text-[var(--muted)] max-[680px]:size-11" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': layout === 'card' }" :aria-label="copy.skillWorkspace.controls.card" :title="copy.skillWorkspace.controls.card" :aria-pressed="layout === 'card'" @click="layout = 'card'">
              <LayoutGrid class="size-3.5" aria-hidden="true" />
            </Button>
          </div>
        </div>
        <div class="flex items-center max-[680px]:justify-between">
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
        <Select v-model="status" class="min-h-11 w-fit min-w-[128px] font-bold max-[680px]:w-full" :aria-label="copy.skillWorkspace.controls.status" :options="statusOptions" />
        <Select v-model="platform" class="min-h-11 w-fit min-w-[128px] font-bold max-[680px]:w-full" :aria-label="copy.skillWorkspace.controls.platform" :options="platformOptions" />
        <Select v-model="sort" class="min-h-11 w-fit min-w-[128px] font-bold max-[680px]:w-full" :aria-label="copy.skillWorkspace.controls.sort" :options="sortOptions" />
      </div>
      <div class="whitespace-nowrap text-right text-xs text-[var(--muted)] max-[680px]:text-left">
        {{ copy.skillWorkspace.controls.resultSummary(resultCount, sourceCount) }}
      </div>
    </div>
  </section>
</template>
