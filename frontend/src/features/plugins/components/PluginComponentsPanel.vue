<script setup lang="ts">
import { RouterLink } from "vue-router";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginComponentRecord } from "../types";

defineProps<{ components: readonly PluginComponentRecord[] }>();

const emit = defineEmits<{
  detach: [component: PluginComponentRecord];
}>();

const copy = usePluginCopy();
</script>

<template>
  <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_95%,transparent)] p-[18px]">
    <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detail.components }}</h2><Badge>{{ copy.labels.componentCount(components.length) }}</Badge></div>
    <div class="grid gap-2">
      <div v-for="component in components" :key="component.id" class="grid min-h-[58px] grid-cols-[34px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 py-2 max-[680px]:grid-cols-[32px_minmax(0,1fr)]">
        <div class="grid size-8 place-items-center rounded-lg border border-[var(--border)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">{{ component.type.slice(0, 2).toUpperCase() }}</div>
        <div><strong class="block text-[13px]">{{ component.name }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ component.detail }}</span></div>
        <div class="flex items-center gap-2 max-[680px]:col-start-2 max-[680px]:[&_[data-slot=button]]:min-h-11">
          <template v-if="component.type === 'skill'">
            <Button as-child><RouterLink to="/assets?kind=skills&state=in-use">{{ copy.actions.viewSkill }}</RouterLink></Button>
            <Button @click="emit('detach', component)">{{ copy.actions.detach }}</Button>
          </template>
          <Badge v-else variant="success">{{ component.state === 'connected' ? copy.labels.compatible : copy.labels.enabled }}</Badge>
        </div>
      </div>
    </div>
  </section>
</template>
