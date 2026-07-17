<script setup lang="ts">
import { computed, onScopeDispose, shallowRef } from "vue";
import { useRoute, useRouter } from "vue-router";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import PluginEntityList from "../components/PluginEntityList.vue";
import PluginOperationDialog from "../components/PluginOperationDialog.vue";
import { usePluginCopy } from "../i18n";
import { buildPluginMocks } from "../pluginMocks";
import type { PluginOperation, PluginRecord, PluginView } from "../types";

const route = useRoute();
const router = useRouter();
const copy = usePluginCopy();
const activeOperation = shallowRef<PluginOperation | null>(null);
const selectedPlugin = shallowRef<PluginRecord | null>(null);
const toastMessage = shallowRef("");
let toastTimer: number | undefined;

const plugins = computed(() => buildPluginMocks(copy.value).filter((plugin) => plugin.installed));
const view = computed<PluginView>(() => route.query.view === "review" ? "review" : "installed");
const reviewPlugins = computed<readonly PluginRecord[]>(() => {
  const browser = plugins.value.find((plugin) => plugin.id === "browser");
  const sites = plugins.value.find((plugin) => plugin.id === "sites");
  return [
    ...(browser ? [browser] : []),
    ...(sites ? [{ ...sites, id: "ui-workflows", name: "ui-workflows", mark: "UI", status: "component-conflict" as const, description: "Plugin Skill finesse-ui has the same name as an independently installed Skill. Choose the active source without merging ownership." }] : []),
  ];
});
const visiblePlugins = computed(() => view.value === "review" ? reviewPlugins.value : plugins.value);
const componentCount = computed(() => plugins.value.reduce((total, plugin) => total + plugin.components.length, 0));

function setView(next: PluginView) {
  void router.push({ path: "/plugins", query: next === "review" ? { view: "review" } : {} });
}

function openOperation(mode: PluginOperation, plugin: PluginRecord) {
  activeOperation.value = mode;
  selectedPlugin.value = plugin;
}

function showToast(mode: PluginOperation, plugin: PluginRecord) {
  toastMessage.value = `${plugin.name} · ${mode}`;
  if (toastTimer) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => { toastMessage.value = ""; }, 2600);
}

onScopeDispose(() => {
  if (toastTimer) window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="mx-auto grid gap-[18px]">
    <header class="flex items-end justify-between gap-5 max-[760px]:flex-col max-[760px]:items-stretch">
      <div><h1 class="text-2xl leading-[1.08] font-[760]">{{ view === 'review' ? copy.page.reviewTitle : copy.page.title }}</h1><p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)]">{{ view === 'review' ? copy.page.reviewDescription : copy.page.description }}</p><div class="mt-3 flex flex-wrap gap-2"><Badge variant="success">{{ copy.page.installedCount(plugins.length) }}</Badge><Badge variant="warning">{{ copy.page.reviewCount(plugins.filter((plugin) => plugin.status !== 'enabled').length) }}</Badge><Badge>{{ copy.page.componentCount(componentCount) }}</Badge></div></div>
      <div class="flex flex-wrap items-center gap-2 max-[760px]:[&_[data-slot=button]]:min-h-11"><div class="inline-flex rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]"><Button variant="ghost" size="sm" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)]': view === 'installed' }" @click="setView('installed')">{{ copy.page.installed }}</Button><Button variant="ghost" size="sm" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)]': view === 'review' }" @click="setView('review')">{{ copy.page.review }}</Button></div><Button variant="primary" as-child><RouterLink to="/marketplace?kind=plugins">{{ copy.page.browse }}</RouterLink></Button></div>
    </header>
    <PluginEntityList :plugins="visiblePlugins" :context="view" @operation="openOperation" />
    <PluginOperationDialog :open="activeOperation !== null" :mode="activeOperation" :plugin="selectedPlugin" @update:open="activeOperation = $event ? activeOperation : null" @confirm="showToast" />
    <div v-if="toastMessage" class="fixed right-6 bottom-6 z-[110] min-h-11 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] px-4 py-3 text-[13px] shadow-[var(--shadow-soft)]" role="status" aria-live="polite">{{ toastMessage }}</div>
  </div>
</template>
