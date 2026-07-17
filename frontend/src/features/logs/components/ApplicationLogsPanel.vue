<script setup lang="ts">
import { computed, nextTick, shallowRef, useTemplateRef, watch } from "vue";
import { CirclePause, CirclePlay, Search } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";

import { useApplicationLogStream } from "../composables/useApplicationLogStream";
import { useLogsCopy } from "../i18n";
import { useApplicationLogsQuery } from "../queries";

const copy = useLogsCopy();
const query = useApplicationLogsQuery();
const paused = shallowRef(false);
const search = shallowRef("");
const level = shallowRef("all");
const module = shallowRef("all");
const consoleElement = useTemplateRef<HTMLElement>("consoleElement");
const { liveEntries } = useApplicationLogStream(() => !paused.value);

const entries = computed(() => [...(query.data.value?.entries ?? []), ...liveEntries.value]);
const modules = computed(() => [...new Set(entries.value.map((entry) => entry.module))].sort());
const levelOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allLevels },
  { value: "info", label: "INFO" },
  { value: "warn", label: "WARN" },
  { value: "error", label: "ERROR" },
]);
const moduleOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allModules },
  ...modules.value.map((value) => ({ value, label: value })),
]);
const visibleEntries = computed(() => {
  const needle = search.value.trim().toLocaleLowerCase();
  return entries.value.filter((entry) => {
    if (level.value !== "all" && entry.level.toLocaleLowerCase() !== level.value) return false;
    if (module.value !== "all" && entry.module !== module.value) return false;
    return !needle || `${entry.module} ${entry.message}`.toLocaleLowerCase().includes(needle);
  });
});

watch(visibleEntries, async () => {
  if (paused.value) return;
  await nextTick();
  if (consoleElement.value) consoleElement.value.scrollTop = consoleElement.value.scrollHeight;
});

async function togglePaused() {
  paused.value = !paused.value;
  if (!paused.value) {
    liveEntries.value = [];
    await query.refetch();
  }
}

function time(timestamp: string) {
  return new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit", fractionalSecondDigits: 3 }).format(new Date(timestamp));
}
</script>

<template>
  <section class="grid min-w-0 gap-3.5">
    <div class="flex flex-wrap items-end justify-between gap-3 border-b border-[var(--border)] pb-3.5">
      <div class="flex min-w-0 flex-wrap gap-2.5">
        <label class="relative min-w-[240px] flex-1 max-[680px]:min-w-full">
          <Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-[var(--subtle)]" aria-hidden="true" />
          <Input v-model="search" class="min-h-10 bg-[var(--panel)] pr-3 pl-9 text-sm" :placeholder="copy.searchApplication" :aria-label="copy.searchApplication" />
        </label>
        <Select v-model="level" class="min-h-10 w-[140px] bg-[var(--panel)]" :options="levelOptions" />
        <Select v-model="module" class="min-h-10 w-[160px] bg-[var(--panel)]" :options="moduleOptions" />
      </div>
      <div class="flex items-center gap-2">
        <span class="flex items-center gap-1.5 text-xs" :class="paused ? 'text-[var(--muted)]' : 'text-[var(--success)]'"><span class="size-1.5 rounded-full bg-current" :class="{ 'animate-pulse': !paused }" />{{ paused ? copy.paused : copy.live }}</span>
        <Button @click="togglePaused"><CirclePlay v-if="paused" class="size-4" aria-hidden="true" /><CirclePause v-else class="size-4" aria-hidden="true" />{{ paused ? copy.resume : copy.pause }}</Button>
      </div>
    </div>

    <div class="grid h-[min(640px,calc(100dvh-300px))] min-h-[420px] grid-cols-[180px_minmax(0,1fr)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[#080b10] max-[760px]:h-[min(600px,calc(100dvh-280px))] max-[760px]:min-h-[420px] max-[760px]:grid-cols-1 max-[760px]:grid-rows-[auto_minmax(0,1fr)]">
      <aside class="border-r border-[#202938] bg-[#0d1118] p-2.5 max-[760px]:flex max-[760px]:overflow-x-auto max-[760px]:border-r-0 max-[760px]:border-b">
        <Button variant="ghost" class="flex w-full items-center justify-between gap-2 bg-[#172131] px-3 py-2 text-left text-xs text-[#d6deeb] max-[760px]:w-auto max-[760px]:shrink-0" @click="module = 'all'"><strong>{{ copy.allModules }}</strong><span>{{ entries.length }}</span></Button>
        <Button v-for="item in modules" :key="item" variant="ghost" class="mt-1 flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-xs text-[#8796aa] hover:bg-[#131b27] max-[760px]:mt-0 max-[760px]:w-auto max-[760px]:shrink-0" :class="{ 'bg-[#172131] text-[#d6deeb]': module === item }" @click="module = item"><span>{{ item }}</span><span>{{ entries.filter((entry) => entry.module === item).length }}</span></Button>
      </aside>
      <div class="grid min-h-0 grid-rows-[auto_minmax(0,1fr)_auto]">
        <header class="flex items-center justify-between border-b border-[#202938] px-4 py-3"><strong class="font-[var(--font-mono)] text-xs text-[#d6deeb]">skill-king.log</strong><span class="font-[var(--font-mono)] text-[10px] text-[#718096]">TAIL</span></header>
        <div ref="consoleElement" class="min-h-0 overflow-auto p-4 font-[var(--font-mono)] text-[11px] leading-[1.75]" role="log" :aria-label="copy.application">
          <div v-if="query.isPending.value" class="text-[#718096]">...</div>
          <div v-else-if="visibleEntries.length === 0" class="text-[#718096]">{{ copy.empty }}</div>
          <div v-for="(entry, index) in visibleEntries" :key="`${entry.timestamp}-${index}`" class="grid grid-cols-[88px_54px_100px_minmax(0,1fr)] gap-2 text-[#bac6d6] max-[680px]:grid-cols-[76px_48px_minmax(0,1fr)] max-[680px]:gap-y-0.5 max-[680px]:border-b max-[680px]:border-[#151c27] max-[680px]:py-1.5">
            <span class="text-[#718096]">{{ time(entry.timestamp) }}</span>
            <strong :class="entry.level.toLowerCase() === 'error' ? 'text-[var(--destructive)]' : entry.level.toLowerCase() === 'warn' ? 'text-[var(--warning)]' : 'text-[#70b7ff]'">{{ entry.level.toUpperCase() }}</strong>
            <span class="text-[#8fa2ba]">{{ entry.module }}</span>
            <span class="break-words max-[680px]:col-span-3">{{ entry.message }}</span>
          </div>
        </div>
        <footer class="border-t border-[#202938] px-4 py-2 font-[var(--font-mono)] text-[10px] text-[#718096]">{{ copy.visible(visibleEntries.length) }}</footer>
      </div>
    </div>
  </section>
</template>
