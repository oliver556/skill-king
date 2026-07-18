<script setup lang="ts">
import { computed, onScopeDispose, shallowRef } from "vue";
import { useRoute, useRouter } from "vue-router";

import { useGlossary } from "@/i18n";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import MarketplaceSkillsView from "../components/MarketplaceSkillsView.vue";
import MarketplacePluginsView from "../components/MarketplacePluginsView.vue";
import { useMarketplaceCopy } from "../i18n";
import type { MarketplaceKind } from "../types";

const route = useRoute();
const router = useRouter();
const copy = useMarketplaceCopy();
const glossary = useGlossary();
const kinds: readonly MarketplaceKind[] = ["skills", "plugins", "mcp", "cli"];
const toastMessage = shallowRef("");
let toastTimer: number | undefined;

const kind = computed<MarketplaceKind>(() => {
  const value = route.query.kind;
  return kinds.includes(value as MarketplaceKind) ? (value as MarketplaceKind) : "skills";
});

function setKind(nextKind: MarketplaceKind) {
  void router.push({ path: "/marketplace", query: { kind: nextKind } });
}

function kindLabel(option: MarketplaceKind) {
  if (option === "skills") return glossary.value.skill;
  if (option === "plugins") return glossary.value.plugin;
  if (option === "mcp") return glossary.value.mcp;
  return glossary.value.cli;
}

function showToast(message: string) {
  toastMessage.value = message;
  if (toastTimer) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => { toastMessage.value = ""; }, 2800);
}

onScopeDispose(() => {
  if (toastTimer) window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="mx-auto grid gap-[18px]">
    <header class="flex items-end justify-between gap-[18px] max-[680px]:flex-col max-[680px]:items-stretch">
      <div>
        <h1 class="text-2xl leading-[1.08] font-[760] text-[var(--ink)] [text-wrap:balance]">{{ copy.title[kind] }}</h1>
      </div>
      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.title[kind]">
        <Button v-for="option in kinds" :key="option" variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)]" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': kind === option }" :aria-pressed="kind === option" @click="setKind(option)">{{ kindLabel(option) }}</Button>
      </div>
    </header>

    <MarketplaceSkillsView v-if="kind === 'skills'" />

    <MarketplacePluginsView v-else-if="kind === 'plugins'" />

    <section v-else-if="kind === 'mcp'" class="grid grid-cols-2 gap-3 max-[680px]:grid-cols-1">
      <article v-for="item in [copy.mcp.github, copy.mcp.playwright]" :key="item.title" class="flex min-h-[190px] flex-col rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-[18px] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)] max-[680px]:min-h-[170px]">
        <div class="flex items-center justify-between gap-3"><h2 class="text-base text-[var(--ink)]">{{ item.title }}</h2><Badge>{{ item.badge }}</Badge></div>
        <p class="mt-3.5 text-[13px] leading-relaxed text-[var(--muted)]">{{ item.copy }}</p>
        <div class="mt-auto flex justify-end pt-5"><Button variant="primary" @click="showToast(copy.messages.mcpQueued(item.title))">{{ item.action }}</Button></div>
      </article>
    </section>

    <section v-else class="grid min-h-[240px] place-items-center border-y border-[var(--border)] text-sm text-[var(--muted)]">
      <p>{{ copy.cli.unavailable }}</p>
    </section>

    <div v-if="toastMessage" class="fixed right-6 bottom-6 z-[110] flex min-h-[46px] max-w-[min(360px,calc(100vw-32px))] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border-strong)] bg-[color-mix(in_srgb,var(--panel)_96%,transparent)] px-4 text-[var(--ink)] shadow-[0_18px_46px_rgba(3,7,13,.34)] backdrop-blur-[18px] max-[680px]:right-3 max-[680px]:bottom-3" role="status" aria-live="polite"><span class="size-2 rounded-full bg-[var(--accent)] shadow-[0_0_0_4px_var(--accent-soft)]"></span>{{ toastMessage }}</div>
  </div>
</template>
