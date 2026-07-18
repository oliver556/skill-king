<script setup lang="ts">
import { RefreshCw } from "lucide-vue-next";
import { shallowRef } from "vue";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useLocale } from "@/i18n";
import { useMarketplaceCopy } from "../i18n";
import { formatMarketplaceInstalls } from "../presentation";
import type { MarketplaceCacheStatus, MarketplaceLayout, MarketplaceSkillSummaryDto } from "../types";
import MarketplaceSkillLogo from "./MarketplaceSkillLogo.vue";

defineProps<{
  items: readonly MarketplaceSkillSummaryDto[];
  layout: MarketplaceLayout;
  pending: boolean;
  error: boolean;
  installingItemId?: string | null;
  cacheStatus?: MarketplaceCacheStatus;
  fetchedAt?: string;
}>();

defineEmits<{
  retry: [];
  select: [id: string];
  install: [id: string];
  openLocal: [localSkillId: string, state: "in_use" | "needs_review"];
}>();

const copy = useMarketplaceCopy();
const { locale } = useLocale();
const settledLogos = shallowRef<ReadonlySet<string>>(new Set());

function logoKey(item: MarketplaceSkillSummaryDto) {
  return `${item.id}:${item.repository}`;
}

function isLogoSettled(item: MarketplaceSkillSummaryDto) {
  return settledLogos.value.has(logoKey(item));
}

function markLogoSettled(item: MarketplaceSkillSummaryDto) {
  settledLogos.value = new Set(settledLogos.value).add(logoKey(item));
}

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

    <section v-if="items.length" class="grid" :class="layout === 'card' ? 'grid-cols-3 gap-3 max-[1180px]:grid-cols-2 max-[760px]:grid-cols-1' : 'gap-2'" :aria-label="copy.controls.searchAria">
      <article
        v-for="item in items"
        :key="item.id"
        data-marketplace-skill-card
        :data-layout="layout"
        :data-loading="!isLogoSettled(item)"
        class="relative min-w-0 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-4 transition-[border-color,background,transform] duration-150 hover:-translate-y-px hover:border-[var(--border-strong)] hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]"
        :class="layout === 'card' ? 'grid min-h-[190px] grid-rows-[1fr_auto]' : 'grid min-h-[96px] grid-cols-[minmax(0,1fr)_auto] items-center gap-4 max-[680px]:grid-cols-1'"
      >
        <div
          v-if="!isLogoSettled(item)"
          class="pointer-events-none absolute inset-4 z-10 grid"
          :class="layout === 'card' ? 'grid-rows-[1fr_auto]' : 'grid-cols-[minmax(0,1fr)_auto] items-center gap-4 max-[680px]:grid-cols-1'"
          role="status"
          :aria-label="copy.states.loading"
        >
          <div class="grid min-w-0 grid-cols-[48px_minmax(0,1fr)] items-start gap-3">
            <Skeleton class="size-12 rounded-[7px]" />
            <div class="grid min-w-0 content-start gap-2">
              <Skeleton class="h-4 w-[min(180px,72%)]" />
              <Skeleton class="h-3 w-[min(140px,58%)]" />
              <Skeleton class="mt-1 h-3 w-full" />
              <Skeleton class="h-3 w-[82%]" />
            </div>
          </div>
          <div
            class="flex items-center"
            :class="layout === 'card' ? 'mt-4 justify-between gap-3 border-t border-[var(--border)] pt-3' : 'justify-end gap-4 max-[680px]:justify-between max-[680px]:border-t max-[680px]:border-[var(--border)] max-[680px]:pt-3'"
          >
            <Skeleton class="h-3 w-20" />
            <Skeleton class="h-8 w-[74px]" />
          </div>
        </div>

        <Button
          variant="ghost"
          class="grid min-h-0 min-w-0 cursor-pointer grid-cols-[48px_minmax(0,1fr)] items-start justify-start gap-3 whitespace-normal rounded-none border-0 bg-transparent p-0 text-left font-normal transition-opacity duration-150 hover:translate-y-0 hover:bg-transparent motion-reduce:transition-none"
          :class="isLogoSettled(item) ? 'visible opacity-100' : 'invisible opacity-0'"
          :aria-label="copy.actions.openDetails(item.name)"
          @click="$emit('select', item.id)"
        >
          <MarketplaceSkillLogo :name="item.name" :repository="item.repository" @settled="markLogoSettled(item)" />
          <span class="grid min-w-0 gap-1.5">
            <span class="flex min-w-0 flex-wrap items-center gap-2">
              <strong class="break-words text-[15px] font-[780] text-[var(--ink)]">{{ item.name }}</strong>
              <Badge v-if="item.installationStatus === 'installed'" variant="success">{{ copy.labels.installed }}</Badge>
            </span>
            <span class="overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-xs text-[var(--subtle)]">{{ item.repository }}</span>
            <span class="mt-1 text-[13px] leading-[1.5] text-[var(--muted)]" :class="layout === 'card' ? 'line-clamp-2' : 'line-clamp-1'">{{ item.description }}</span>
          </span>
        </Button>

        <footer
          class="flex items-center transition-opacity duration-150 motion-reduce:transition-none"
          :class="[
            layout === 'card' ? 'mt-4 justify-between gap-3 border-t border-[var(--border)] pt-3' : 'justify-end gap-4 max-[680px]:justify-between max-[680px]:border-t max-[680px]:border-[var(--border)] max-[680px]:pt-3',
            isLogoSettled(item) ? 'visible opacity-100' : 'invisible opacity-0',
          ]"
        >
          <span class="whitespace-nowrap font-[var(--font-mono)] text-xs text-[var(--muted)]" :class="layout === 'list' ? 'text-right' : ''">{{ copy.labels.installs(formatMarketplaceInstalls(item.installs)) }}</span>
          <Button
            v-if="item.installationStatus === 'installed' && item.localSkillId"
            size="sm"
            :aria-label="copy.actions.openLocalSkill(item.name)"
            @click="$emit('openLocal', item.localSkillId, item.localSkillState === 'needs_review' ? 'needs_review' : 'in_use')"
          >
            {{ copy.actions.openLocal }}
          </Button>
          <Button
            v-else
            size="sm"
            :loading="installingItemId === item.id"
            :aria-label="copy.actions.installSkill(item.name)"
            @click="$emit('install', item.id)"
          >
            {{ installingItemId === item.id ? copy.actions.installing : copy.actions.install }}
          </Button>
        </footer>
      </article>
    </section>

    <section v-else class="grid min-h-[280px] place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-5 text-center"><h2 class="text-base text-[var(--ink)]">{{ copy.states.empty }}</h2></section>
  </template>
</template>
