<script setup lang="ts">
import { RefreshCw, Search } from "lucide-vue-next";
import { computed, shallowRef } from "vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginRecord } from "../types";
import PluginSourceGroup from "./PluginSourceGroup.vue";

const props = defineProps<{ plugins: readonly PluginRecord[]; loading?: boolean; error?: boolean; diagnostic?: string }>();
const emit = defineEmits<{ operation: [mode: PluginOperation, plugin: PluginRecord]; retry: [] }>();
const copy = usePluginCopy();
const query = shallowRef("");
const visiblePlugins = computed(() => {
  const needle = query.value.trim().toLocaleLowerCase();
  return props.plugins.filter((plugin) => {
    if (!needle) return true;
    return [plugin.name, plugin.description, plugin.marketplaceName, ...plugin.components.flatMap((component) => [component.name, component.type])].join(" ").toLocaleLowerCase().includes(needle);
  });
});
const groups = computed(() => {
  const grouped = new Map<string, PluginRecord[]>();
  for (const plugin of visiblePlugins.value) grouped.set(plugin.marketplaceName, [...(grouped.get(plugin.marketplaceName) ?? []), plugin]);
  return [...grouped.entries()].map(([marketplaceName, plugins]) => ({ marketplaceName, plugins }));
});
function forwardOperation(mode: PluginOperation, plugin: PluginRecord) { emit("operation", mode, plugin); }
</script>

<template>
  <section class="grid gap-3.5" :aria-label="copy.page.title">
    <div v-if="loading" class="grid min-h-52 place-items-center p-6" role="status"><RefreshCw class="size-5 animate-spin text-[var(--accent)]" aria-hidden="true" /><span class="sr-only">{{ copy.states.loading }}</span></div>
    <div v-else-if="error" class="grid min-h-52 place-items-center gap-3 p-6 text-center"><p class="text-sm text-[var(--muted)]">{{ copy.states.error }}</p><Button @click="emit('retry')">{{ copy.states.retry }}</Button></div>
    <div v-else-if="diagnostic" class="grid min-h-52 place-items-center p-6 text-center text-sm text-[var(--warning)]" role="alert">{{ diagnostic }}</div>
    <div v-else-if="plugins.length === 0" class="grid min-h-52 place-items-center p-6 text-sm text-[var(--muted)]">{{ copy.states.empty }}</div>
    <template v-else>
      <div class="grid grid-cols-[minmax(260px,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-3 max-[760px]:grid-cols-1">
        <label class="relative block"><span class="sr-only">{{ copy.inventory.searchAria }}</span><Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-[var(--subtle)]" aria-hidden="true" /><Input v-model="query" type="search" role="searchbox" class="pl-9" :aria-label="copy.inventory.searchAria" :placeholder="copy.inventory.searchPlaceholder" /></label>
        <span class="text-xs text-[var(--muted)]">{{ copy.inventory.resultCount(visiblePlugins.length) }}</span>
      </div>
      <div v-if="groups.length" class="grid gap-3"><PluginSourceGroup v-for="group in groups" :key="group.marketplaceName" :marketplace-name="group.marketplaceName" :plugins="group.plugins" @operation="forwardOperation" /></div>
      <div v-else class="grid min-h-44 place-items-center border border-[var(--border)] p-6 text-center"><div><strong class="text-sm">{{ copy.inventory.noMatches }}</strong><p class="mt-1 text-xs text-[var(--muted)]">{{ copy.inventory.noMatchesHint }}</p></div></div>
    </template>
  </section>
</template>
