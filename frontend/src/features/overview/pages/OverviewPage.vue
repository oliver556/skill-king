<template>
  <div class="mx-auto grid gap-6">
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-[18px] max-[680px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[.12em] text-[var(--accent)] uppercase">{{ copy.eyebrow }}</div>
        <h1 class="mt-[7px] text-2xl leading-[1.08] font-[760] tracking-[-.03em] text-[var(--ink)] [text-wrap:balance]">{{ copy.title }}</h1>
        <p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)] [text-wrap:pretty]">{{ copy.description }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5 max-[680px]:justify-start">
        <Button>{{ common.actions.runDiscovery }}</Button>
        <Button as-child variant="primary"><RouterLink :to="{ path: '/assets', query: { kind: 'skills', state: 'review' } }">{{ common.actions.reviewItems }}</RouterLink></Button>
      </div>
    </div>

    <section class="grid grid-cols-4 overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] max-[1080px]:grid-cols-2 max-[680px]:grid-cols-1" :aria-label="copy.stats.summaryAria">
      <div v-for="item in statItems" :key="item.label" class="min-h-[152px] border-r border-[var(--border)] p-5 last:border-r-0 max-[680px]:border-r-0 max-[680px]:border-b max-[680px]:last:border-b-0">
        <div class="font-[var(--font-mono)] text-[44px] leading-[.95] font-extrabold tracking-[-.06em] text-[var(--ink)] tabular-nums">{{ item.value }}</div>
        <div class="mt-3 text-[15px] font-[720]">{{ item.label }}</div>
        <div class="mt-[18px] text-xs text-[var(--muted)]">{{ item.note }}</div>
      </div>
    </section>

    <div class="grid grid-cols-[minmax(0,1.25fr)_minmax(330px,.75fr)] items-start gap-[22px] max-[1080px]:grid-cols-1">
      <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)]">
        <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] px-[18px] py-4"><h2 class="text-[15px] font-[720] tracking-[-.02em]">{{ copy.actionRoutes.title }}</h2><span class="font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ copy.actionRoutes.meta }}</span></div>
        <RouterLink class="grid min-h-[78px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3.5 border-b border-[var(--border)] px-[18px] py-3.5 transition-[background,transform] duration-150 last:border-b-0 hover:-translate-y-px hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]" :to="{ path: '/assets', query: { kind: 'skills', state: 'review' } }">
          <div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">SK</div><div><div class="font-bold">{{ copy.actionRoutes.skillsTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.actionRoutes.skillsCopy }}</div></div><Button as="span">{{ common.actions.open }}</Button>
        </RouterLink>
        <RouterLink class="grid min-h-[78px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3.5 border-b border-[var(--border)] px-[18px] py-3.5 transition-[background,transform] duration-150 last:border-b-0 hover:-translate-y-px hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]" :to="{ path: '/assets', query: { kind: 'mcp', state: 'review' } }">
          <div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">MC</div><div><div class="font-bold">{{ copy.actionRoutes.mcpTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.actionRoutes.mcpCopy }}</div></div><Button as="span">{{ common.actions.open }}</Button>
        </RouterLink>
        <RouterLink class="grid min-h-[78px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3.5 border-b border-[var(--border)] px-[18px] py-3.5 transition-[background,transform] duration-150 last:border-b-0 hover:-translate-y-px hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]" :to="{ path: '/assets', query: { kind: 'slash-commands', state: 'review' } }">
          <div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">/</div><div><div class="font-bold">{{ copy.actionRoutes.slashTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.actionRoutes.slashCopy }}</div></div><Button as="span">{{ common.actions.open }}</Button>
        </RouterLink>
        <RouterLink class="grid min-h-[78px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3.5 border-b border-[var(--border)] px-[18px] py-3.5 transition-[background,transform] duration-150 last:border-b-0 hover:-translate-y-px hover:bg-[color-mix(in_srgb,var(--panel-2)_86%,var(--accent-soft))]" :to="{ path: '/plugins', query: { view: 'review' } }">
          <div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">PL</div><div><div class="font-bold">{{ copy.actionRoutes.pluginTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.actionRoutes.pluginCopy }}</div></div><Button as="span">{{ common.actions.open }}</Button>
        </RouterLink>
      </section>
      <aside class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-[18px] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)]">
        <div class="grid gap-2.5">
          <div v-for="item in reviewItems" :key="item.label" class="grid grid-cols-[44px_minmax(0,1fr)] items-center gap-3 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3">
            <div class="grid size-11 place-items-center rounded-[var(--radius-sm)] bg-[var(--warning-soft)] font-[var(--font-mono)] text-lg font-extrabold text-[var(--warning)]">0</div><div><div class="font-bold">{{ item.label }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ item.copy }}</div></div>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { RouterLink } from "vue-router";

import { useCommonCopy, useGlossary } from "@/i18n";
import { Button } from "@/components/ui/button";

import { getOverview } from "../api";
import { useOverviewCopy } from "../i18n";

const query = useQuery({ queryKey: ["overview"], queryFn: getOverview });
const overview = computed(() => query.data.value);
const copy = useOverviewCopy();
const common = useCommonCopy();
const glossary = useGlossary();
const statItems = computed(() => [
  { value: overview.value?.summary.skills.total ?? 0, label: glossary.value.skills, note: copy.value.stats.skillNote },
  { value: overview.value?.summary.mcpServers.total ?? 0, label: glossary.value.mcpServers, note: copy.value.stats.mcpNote },
  { value: 3, label: glossary.value.plugins, note: copy.value.stats.pluginNote },
  { value: 5, label: copy.value.stats.toolLabel, note: copy.value.stats.toolNote },
]);
const reviewItems = computed(() => [
  { label: glossary.value.skills, copy: copy.value.review.skillsCopy },
  { label: glossary.value.mcp, copy: copy.value.review.mcpCopy },
  { label: copy.value.review.slashTitle, copy: copy.value.review.slashCopy },
]);
</script>
