<script setup lang="ts">
import { computed, shallowRef } from "vue";

import CollapsibleSourceGroup from "@/components/app/CollapsibleSourceGroup.vue";
import { Badge } from "@/components/ui/badge";

import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginRecord } from "../types";
import PluginEntityRow from "./PluginEntityRow.vue";

const props = defineProps<{ marketplaceName: string; plugins: readonly PluginRecord[] }>();
const emit = defineEmits<{ operation: [mode: PluginOperation, plugin: PluginRecord] }>();
const copy = usePluginCopy();
const collapsed = shallowRef(false);
const groupId = computed(() => `plugin-source-${props.marketplaceName.replace(/[^a-zA-Z0-9_-]/g, "-")}`);
const mark = computed(() => props.marketplaceName.split("-").map((part) => part[0]).join("").slice(0, 2).toUpperCase());
const isOfficial = computed(() => props.marketplaceName === "openai-bundled" || props.marketplaceName === "openai-primary-runtime");
const sortedPlugins = computed(() => [...props.plugins].sort((left, right) => Number(left.enabledState === "disabled") - Number(right.enabledState === "disabled")));
</script>

<template>
  <CollapsibleSourceGroup :content-id="groupId" :collapsed="collapsed" :expand-label="copy.inventory.expandAria(marketplaceName)" :collapse-label="copy.inventory.collapseAria(marketplaceName)" content-class="bg-[var(--skill-group-items)]" @toggle="collapsed = !collapsed">
    <template #leading><div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-[11px] font-extrabold text-[var(--accent-2)] max-[680px]:size-[38px]">{{ mark }}</div></template>
    <template #main>
      <div class="flex min-w-0 flex-wrap items-center gap-2"><h2 class="text-[15px] font-[780]">{{ marketplaceName }}</h2><Badge v-if="isOfficial" variant="success">{{ copy.inventory.official }}</Badge><Badge>{{ copy.inventory.sourceKind(marketplaceName) }}</Badge></div>
      <p class="mt-1 text-[11px] text-[var(--muted)]">{{ copy.inventory.sourceDescription(marketplaceName) }}</p>
    </template>
    <template #actions><span class="whitespace-nowrap font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ copy.inventory.groupCount(plugins.length) }}</span></template>
    <PluginEntityRow v-for="plugin in sortedPlugins" :key="plugin.id" :plugin="plugin" @operation="emit('operation', $event, plugin)" />
  </CollapsibleSourceGroup>
</template>
