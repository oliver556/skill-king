<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { useRoute, useRouter } from "vue-router";

import PluginDetailContent from "../components/PluginDetailContent.vue";
import PluginOperationDialog from "../components/PluginOperationDialog.vue";
import PluginUninstallDialog from "../components/PluginUninstallDialog.vue";
import { usePluginCopy } from "../i18n";
import { buildPluginMocks } from "../pluginMocks";
import type { PluginComponentRecord, PluginOperation, PluginRecord } from "../types";

const route = useRoute();
const router = useRouter();
const copy = usePluginCopy();
const operation = shallowRef<PluginOperation | null>(null);
const uninstallOpen = shallowRef(false);
const selectedComponent = shallowRef<PluginComponentRecord | null>(null);

const plugin = computed(() => buildPluginMocks(copy.value).find((item) => item.id === route.params.id && item.installed));
const dialogPlugin = computed(() => {
  if (!plugin.value || operation.value !== "detach" || !selectedComponent.value) return plugin.value ?? null;
  return { ...plugin.value, name: selectedComponent.value.name };
});

function openOperation(mode: PluginOperation | "uninstall", _plugin: PluginRecord, component?: PluginComponentRecord) {
  selectedComponent.value = component ?? null;
  if (mode === "uninstall") {
    uninstallOpen.value = true;
    return;
  }
  operation.value = mode;
}

function finishUninstall() {
  uninstallOpen.value = false;
  void router.push("/plugins");
}
</script>

<template>
  <PluginDetailContent v-if="plugin" :plugin="plugin" @operation="openOperation" />
  <section v-else class="mx-auto grid min-h-[360px] max-w-[1360px] place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]"><p class="text-[var(--muted)]">Plugin not found.</p></section>
  <PluginOperationDialog v-if="plugin" :open="operation !== null" :mode="operation" :plugin="dialogPlugin" @update:open="operation = $event ? operation : null" @confirm="operation = null" />
  <PluginUninstallDialog v-if="plugin" :open="uninstallOpen" :plugin="plugin" @update:open="uninstallOpen = $event" @confirm="finishUninstall" />
</template>
