<script setup lang="ts">
import { computed, shallowRef } from "vue";

import { Input } from "@/components/ui/input";
import { Search } from "lucide-vue-next";
import { PluginEntityList, PluginOperationDialog, buildPluginMocks, usePluginCopy, type PluginOperation, type PluginRecord } from "@/features/plugins";

const copy = usePluginCopy();
const search = shallowRef("");
const operation = shallowRef<PluginOperation | null>(null);
const selectedPlugin = shallowRef<PluginRecord | null>(null);

const plugins = computed(() => buildPluginMocks(copy.value).filter((plugin) => !plugin.installed));
const visiblePlugins = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  if (!query) return plugins.value;
  return plugins.value.filter((plugin) => `${plugin.name} ${plugin.description} ${plugin.source}`.toLocaleLowerCase().includes(query));
});

function openOperation(mode: PluginOperation, plugin: PluginRecord) {
  operation.value = mode;
  selectedPlugin.value = plugin;
}
</script>

<template>
  <div class="grid gap-3.5">
    <section class="grid gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-3">
      <label class="grid min-h-[42px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 focus-within:shadow-[var(--ring)] max-[680px]:min-h-11"><Search class="size-4 text-[var(--muted)]" aria-hidden="true" /><Input v-model="search" class="min-h-0 rounded-none border-0 bg-transparent p-0 shadow-none" placeholder="Search Plugin, component, or publisher" aria-label="Search Marketplace Plugins" /><span class="text-xs text-[var(--muted)]">{{ visiblePlugins.length }}</span></label>
      <div class="flex items-center justify-between gap-3 border-t border-[var(--border)] pt-2.5 text-xs text-[var(--muted)] max-[680px]:flex-col max-[680px]:items-start"><span>Codex · OpenAI Bundled · OpenAI Curated</span><strong class="text-[var(--ink)]">{{ plugins.length }} Plugins</strong></div>
    </section>
    <PluginEntityList :plugins="visiblePlugins" context="marketplace" @operation="openOperation" />
    <PluginOperationDialog :open="operation !== null" :mode="operation" :plugin="selectedPlugin" @update:open="operation = $event ? operation : null" @confirm="operation = null" />
  </div>
</template>
