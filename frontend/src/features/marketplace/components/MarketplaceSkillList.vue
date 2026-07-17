<script setup lang="ts">
import { ChevronRight, RefreshCw } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useLocale } from "@/i18n";
import { useMarketplaceCopy } from "../i18n";
import { formatMarketplaceInstalls } from "../presentation";
import type { MarketplaceCacheStatus, MarketplaceLayout, MarketplaceSkillSummaryDto } from "../types";

defineProps<{
  items: readonly MarketplaceSkillSummaryDto[];
  layout: MarketplaceLayout;
  pending: boolean;
  error: boolean;
  cacheStatus?: MarketplaceCacheStatus;
  fetchedAt?: string;
}>();

defineEmits<{
  retry: [];
  select: [id: string];
  openLocal: [localSkillId: string];
}>();

const copy = useMarketplaceCopy();
const { locale } = useLocale();

function formatFetchedAt(value?: string) {
  return value ? new Intl.DateTimeFormat(locale.value, { dateStyle: "medium", timeStyle: "short" }).format(new Date(value)) : "";
}
</script>

<template>
  <div v-if="pending" class="grid min-h-[280px] place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]" role="status" :aria-label="copy.states.loading">
    <div class="grid justify-items-center gap-3 text-sm text-[var(--muted)]"><RefreshCw class="size-5 animate-spin" aria-hidden="true" />{{ copy.states.loading }}</div>
  </div>

  <section v-else-if="error" class="grid min-h-[280px] place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-5 text-center">
    <div class="grid justify-items-center gap-3"><h2 class="text-base text-[var(--ink)]">{{ copy.states.unavailable }}</h2><p class="text-sm text-[var(--muted)]">{{ copy.states.unavailableCopy }}</p><Button @click="$emit('retry')">{{ copy.states.retry }}</Button></div>
  </section>

  <template v-else>
    <div v-if="cacheStatus === 'stale'" class="rounded-[var(--radius-sm)] border border-[#9a742f66] bg-[#9a742f14] px-3 py-2 text-xs text-[var(--muted)]" role="status">
      {{ copy.states.stale(formatFetchedAt(fetchedAt)) }}
    </div>

    <section v-if="items.length" class="grid" :class="layout === 'card' ? 'grid-cols-3 gap-2.5 max-[1180px]:grid-cols-2 max-[760px]:grid-cols-1' : 'gap-2'" :aria-label="copy.controls.searchAria">
      <article v-for="item in items" :key="item.id" class="min-w-0 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] transition-[border-color,background,transform] duration-150 hover:-translate-y-px hover:border-[var(--border-strong)] hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]">
        <Button variant="ghost" class="grid h-full w-full min-w-0 cursor-pointer items-center gap-3.5 rounded-none border-0 bg-transparent p-3.5 text-left hover:translate-y-0 hover:bg-transparent" :class="layout === 'card' ? 'min-h-[210px] grid-cols-[42px_minmax(0,1fr)_20px] grid-rows-[auto_1fr_auto]' : 'min-h-[92px] grid-cols-[42px_minmax(0,1fr)_auto_20px] max-[760px]:grid-cols-[42px_minmax(0,1fr)_20px]'" @click="item.installationStatus === 'installed' && item.localSkillId ? $emit('openLocal', item.localSkillId) : $emit('select', item.id)">
          <div class="grid size-[42px] place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel-3)] font-[var(--font-mono)] text-[11px] font-extrabold text-[var(--accent-2)]">SK</div>
          <div class="min-w-0 self-start">
            <div class="flex min-w-0 flex-wrap items-center gap-2"><h3 class="break-words text-[15px] font-[780] text-[var(--ink)]">{{ item.name }}</h3><Badge>{{ copy.labels.indexed }}</Badge><Badge v-if="item.installationStatus === 'installed'" variant="success">{{ copy.labels.installed }}</Badge></div>
            <p class="mt-[5px] text-[13px] leading-[1.45] text-[var(--muted)]" :class="layout === 'card' ? 'line-clamp-3' : 'line-clamp-2'">{{ item.description }}</p>
            <div class="mt-2 overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ item.repository }}</div>
          </div>
          <div class="whitespace-nowrap text-right" :class="layout === 'card' ? 'col-start-1 col-end-4 row-start-3 border-t border-[var(--border)] pt-3 text-left' : 'max-[760px]:col-start-2 max-[760px]:text-left'"><strong class="font-[var(--font-mono)] text-sm text-[var(--ink)]">{{ item.installationStatus === 'installed' ? copy.detail.openLocal : copy.labels.installs(formatMarketplaceInstalls(item.installs)) }}</strong></div>
          <ChevronRight class="size-4 text-[var(--subtle)]" aria-hidden="true" />
        </Button>
      </article>
    </section>

    <section v-else class="grid min-h-[280px] place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-5 text-center"><h2 class="text-base text-[var(--ink)]">{{ copy.states.empty }}</h2></section>
  </template>
</template>
