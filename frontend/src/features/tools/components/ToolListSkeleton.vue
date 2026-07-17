<script setup lang="ts">
import { Skeleton } from "@/components/ui/skeleton";
</script>

<template><section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]" aria-busy="true"><div v-for="index in 3" :key="index" class="grid min-h-[104px] grid-cols-[44px_minmax(0,1fr)_180px_104px] items-center gap-4 border-b border-[var(--border)] p-3.5 last:border-0 max-[680px]:grid-cols-[40px_minmax(0,1fr)]"><Skeleton class="size-11" /><div class="grid gap-2"><Skeleton class="h-4 w-44" /><Skeleton class="h-3 w-full max-w-md" /><Skeleton class="h-3 w-56" /></div><Skeleton class="h-10 w-36 max-[680px]:col-start-2" /><Skeleton class="h-9 w-[104px] max-[680px]:col-start-2" /></div></section></template>
