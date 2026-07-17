<script setup lang="ts">
import { Skeleton } from "@/components/ui/skeleton";

withDefaults(defineProps<{ region?: "all" | "header" | "content" | "footer" }>(), {
  region: "all",
});
</script>

<template>
  <div data-slot="skill-detail-skeleton" class="contents">
    <div v-if="region === 'all' || region === 'header'" class="grid flex-1 gap-2.5" aria-hidden="true">
      <div class="flex flex-wrap items-center gap-[9px]"><Skeleton class="block h-6 w-[210px] rounded-[5px]" /><Skeleton class="block h-3 w-12 rounded-[5px]" /><Skeleton class="block h-7 w-[118px] rounded-full" /></div>
      <Skeleton class="block h-3 w-[min(580px,86%)] rounded-[5px]" />
      <div class="flex flex-wrap items-center gap-[9px]"><Skeleton class="block h-3 w-[68px] rounded-[5px]" /><Skeleton class="block h-7 w-[190px] rounded-full" /><Skeleton class="block h-7 w-[152px] rounded-full" /></div>
    </div>

    <div v-if="region === 'all' || region === 'content'" class="grid min-h-full content-start grid-cols-[minmax(0,1fr)_350px] [grid-template-areas:'document_harness'_'locations_locations'] max-[860px]:grid-cols-1 max-[860px]:[grid-template-areas:'document'_'harness'_'locations']" aria-hidden="true">
      <main class="flex min-h-0 flex-col px-6 pb-[18px] [grid-area:document] max-[860px]:min-h-[330px]">
        <div class="flex min-h-[46px] items-center justify-between gap-4"><Skeleton class="block h-[13px] w-[86px] rounded-[5px]" /><Skeleton class="block size-[34px] rounded-full" /></div>
        <Skeleton class="block h-0 min-h-[230px] flex-1 rounded-[var(--radius-md)]" />
      </main>
      <aside class="min-w-0 border-l border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_42%,transparent)] px-6 py-[22px] [grid-area:harness] max-[860px]:border-t max-[860px]:border-l-0">
        <div class="flex min-h-[46px] items-center justify-between gap-4"><Skeleton class="block h-[13px] w-[86px] rounded-[5px]" /><Skeleton class="block h-3 w-[76px] rounded-[5px]" /></div>
        <div v-for="index in 5" :key="index" class="grid min-h-[58px] grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-[11px] border-t border-[var(--border)]"><Skeleton class="block size-8 rounded-[5px]" /><span class="grid gap-2"><Skeleton class="block h-3 w-[42%] rounded-[5px]" /><Skeleton class="block h-3 w-[78%] rounded-[5px]" /></span><Skeleton class="block h-9 w-[70px] rounded-full" /></div>
      </aside>
      <section class="border-t border-[var(--border)] p-6 [grid-area:locations]">
        <div class="flex min-h-[46px] items-center justify-between gap-4"><Skeleton class="block h-[13px] w-[86px] rounded-[5px]" /><Skeleton class="block h-3 w-[76px] rounded-[5px]" /></div>
        <Skeleton class="my-1 mb-4 block h-3 w-[46%] rounded-[5px]" />
        <Skeleton class="mb-4 block h-[76px] rounded-[var(--radius-md)]" />
        <div v-for="index in 5" :key="index" class="grid min-h-[58px] grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-[11px] border-t border-[var(--border)]"><Skeleton class="block size-8 rounded-[5px]" /><span class="grid gap-2"><Skeleton class="block h-3 w-[42%] rounded-[5px]" /><Skeleton class="block h-3 w-[78%] rounded-[5px]" /></span><Skeleton class="block h-9 w-[70px] rounded-full" /></div>
      </section>
    </div>

    <div v-if="region === 'all' || region === 'footer'" class="flex flex-1 items-center justify-between gap-2" aria-hidden="true"><Skeleton class="block h-3 w-44 rounded-[5px]" /><span class="flex gap-2"><Skeleton class="block h-9 w-[100px] rounded-full" /><Skeleton class="block h-9 w-[100px] rounded-full" /></span></div>
  </div>
</template>
