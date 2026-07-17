<script setup lang="ts">
import { computed } from "vue";
import { LayoutGrid, List, Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";
import { useMarketplaceCopy } from "../i18n";
import type { MarketplaceLayout, MarketplaceSort } from "../types";

defineProps<{ resultCount: number }>();

const search = defineModel<string>("search", { required: true });
const layout = defineModel<MarketplaceLayout>("layout", { required: true });
const sort = defineModel<MarketplaceSort>("sort", { required: true });
const copy = useMarketplaceCopy();
const sortOptions = computed<readonly SelectOption[]>(() => [
  { value: "relevance", label: copy.value.controls.relevance },
  { value: "popular", label: copy.value.controls.popular },
  { value: "name", label: copy.value.controls.name },
]);
</script>

<template>
  <section class="grid gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-3 shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)]">
    <div class="grid grid-cols-[minmax(280px,1fr)_auto_auto] items-center gap-2.5 max-[760px]:grid-cols-1">
      <label class="grid min-h-[42px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 focus-within:shadow-[var(--ring)]">
        <Search class="size-4 text-[var(--muted)]" aria-hidden="true" />
        <Input v-model="search" class="min-h-0 min-w-0 rounded-none border-0 bg-transparent p-0 shadow-none placeholder:text-[var(--subtle)]" :placeholder="copy.controls.searchPlaceholder" :aria-label="copy.controls.searchAria" />
        <Badge>{{ resultCount }}</Badge>
      </label>

      <label class="inline-grid min-h-[42px] w-[190px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 text-xs text-[var(--muted)] focus-within:shadow-[var(--ring)] max-[760px]:w-full">
        <span>{{ copy.controls.sort }}</span>
        <Select v-model="sort" class="min-h-10 min-w-0 rounded-none border-0 bg-transparent p-0 font-bold text-[var(--ink)] shadow-none" :aria-label="copy.controls.sort" :options="sortOptions" />
      </label>

      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.controls.view">
        <Button variant="ghost" size="sm" class="min-h-8 flex-1 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)]" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)]': layout === 'list' }" :aria-pressed="layout === 'list'" @click="layout = 'list'"><List class="size-3.5" aria-hidden="true" />{{ copy.controls.list }}</Button>
        <Button variant="ghost" size="sm" class="min-h-8 flex-1 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)]" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)]': layout === 'card' }" :aria-pressed="layout === 'card'" @click="layout = 'card'"><LayoutGrid class="size-3.5" aria-hidden="true" />{{ copy.controls.cards }}</Button>
      </div>
    </div>
  </section>
</template>
