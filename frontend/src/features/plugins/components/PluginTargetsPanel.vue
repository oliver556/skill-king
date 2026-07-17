<script setup lang="ts">
import { Badge } from "@/components/ui/badge";

import { usePluginCopy } from "../i18n";
import type { PluginTargetRecord } from "../types";

defineProps<{ targets: readonly PluginTargetRecord[] }>();
const copy = usePluginCopy();
</script>

<template>
  <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_95%,transparent)] p-[18px]">
    <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.labels.targets }}</h2><Badge variant="success">{{ copy.labels.installationCount(1) }}</Badge></div>
    <div class="grid gap-2">
      <div v-for="target in targets" :key="target.id" class="grid min-h-[64px] grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 max-[680px]:grid-cols-[38px_minmax(0,1fr)]">
        <div class="grid size-10 place-items-center rounded-[10px] border border-[var(--border)] font-[var(--font-mono)] text-[11px] font-bold text-[var(--accent)]">{{ target.name.slice(0, 2).toUpperCase() }}</div>
        <div><strong class="block text-[13px]">{{ target.name }} · {{ target.scope }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ target.detail }}</span></div>
        <Badge :variant="target.compatible ? 'success' : 'default'" class="max-[680px]:col-start-2 max-[680px]:justify-self-start">{{ target.compatible ? copy.labels.compatible : copy.labels.incompatible }}</Badge>
      </div>
    </div>
  </section>
</template>
