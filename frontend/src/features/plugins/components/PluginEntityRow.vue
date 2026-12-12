<script setup lang="ts">
import { Power, PowerOff, RefreshCw } from "lucide-vue-next";
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { usePluginCopy } from "../i18n";
import type { PluginComponentType, PluginOperation, PluginRecord } from "../types";

const props = defineProps<{ plugin: PluginRecord }>();
const emit = defineEmits<{ operation: [mode: PluginOperation, plugin: PluginRecord] }>();
const copy = usePluginCopy();
const componentTypes: readonly PluginComponentType[] = ["skill", "mcp", "app"];
const componentCounts = computed(() => componentTypes.map((type) => ({ type, count: props.plugin.components.filter((component) => component.type === type).length })).filter((item) => item.count > 0));
const version = computed(() => props.plugin.installedVersion ?? props.plugin.availableVersion ?? "-");
const detailPath = computed(() => `/plugins/${encodeURIComponent(props.plugin.id)}`);
</script>

<template>
  <article :data-enabled-state="plugin.enabledState" class="grid min-h-16 grid-cols-[36px_minmax(240px,1fr)_minmax(130px,.36fr)_minmax(300px,.7fr)] items-center gap-3 border-b border-[var(--border)] px-3 py-2.5 transition-colors last:border-b-0 max-[1080px]:grid-cols-[36px_minmax(220px,1fr)_minmax(280px,.7fr)] max-[760px]:grid-cols-[36px_minmax(0,1fr)]" :class="plugin.enabledState === 'disabled' ? 'border-l-2 border-l-[var(--warning)] bg-[var(--warning-soft)] hover:bg-[color-mix(in_srgb,var(--warning-soft)_82%,var(--panel-2))]' : 'hover:bg-[var(--panel-2)]'">
    <div class="grid size-9 place-items-center rounded-[var(--radius-sm)] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[10px] font-extrabold text-[var(--accent-2)]">{{ plugin.mark }}</div>
    <div class="min-w-0"><div class="flex flex-wrap items-center gap-2"><RouterLink class="text-[13px] font-[760] hover:underline" :to="detailPath">{{ plugin.name }}</RouterLink><Badge variant="success">{{ copy.labels.installed }}</Badge><Badge v-if="plugin.enabledState !== 'unknown'" :variant="plugin.enabledState === 'enabled' ? 'success' : 'warning'">{{ plugin.enabledState === 'enabled' ? copy.labels.enabled : copy.labels.notEnabled }}</Badge><Badge v-if="plugin.updateState === 'update_available'" variant="warning">{{ copy.labels.updateAvailable }}</Badge><Badge v-if="plugin.updateState === 'auto_managed'">{{ copy.labels.autoManaged }}</Badge></div><p class="mt-1 line-clamp-1 text-[11px] text-[var(--muted)]">{{ plugin.description }}</p></div>
    <div class="grid gap-0.5 text-[10px] text-[var(--subtle)] max-[1080px]:hidden"><span>{{ copy.labels.version }}</span><strong class="font-[var(--font-mono)] text-[11px] text-[var(--ink)]">{{ version }}</strong></div>
    <div class="flex items-center justify-between gap-2 max-[760px]:col-start-2 max-[760px]:flex-wrap"><div class="flex gap-1.5"><Badge v-for="component in componentCounts" :key="component.type">{{ component.type.toUpperCase() }} {{ component.count }}</Badge></div><div class="flex shrink-0 items-center gap-2"><Button v-if="plugin.actions.includes('enable')" @click="emit('operation', 'enable', plugin)"><Power class="size-4" aria-hidden="true" />{{ copy.actions.enable }}</Button><Button v-if="plugin.actions.includes('disable')" @click="emit('operation', 'disable', plugin)"><PowerOff class="size-4" aria-hidden="true" />{{ copy.actions.disable }}</Button><Button v-if="plugin.actions.includes('update')" @click="emit('operation', 'update', plugin)"><RefreshCw class="size-4" aria-hidden="true" />{{ copy.actions.update }}</Button><Button as-child><RouterLink :to="detailPath">{{ copy.actions.view }}</RouterLink></Button></div></div>
  </article>
</template>
