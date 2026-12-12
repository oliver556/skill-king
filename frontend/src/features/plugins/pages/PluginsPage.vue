<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { ApiError } from "@/api/client";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import PluginEntityList from "../components/PluginEntityList.vue";
import PluginOperationDialog from "../components/PluginOperationDialog.vue";
import { usePluginCopy } from "../i18n";
import { useApplyPluginPlanMutation, useCreatePluginPlanMutation, usePluginsQuery, useScanPluginsMutation } from "../queries";
import type { PluginOperation, PluginPlanDto, PluginRecord } from "../types";

const copy = usePluginCopy();
const pluginsQuery = usePluginsQuery();
const scanMutation = useScanPluginsMutation();
const createPlanMutation = useCreatePluginPlanMutation();
const applyMutation = useApplyPluginPlanMutation();
const activeOperation = shallowRef<PluginOperation | null>(null);
const selectedPlugin = shallowRef<PluginRecord | null>(null);
const activePlan = shallowRef<PluginPlanDto | null>(null);
const operationError = shallowRef("");
const hostRunning = shallowRef(false);
const plugins = computed(() => pluginsQuery.data.value?.plugins ?? []);
const summary = computed(() => pluginsQuery.data.value?.summary);
const sourceCount = computed(() => new Set(plugins.value.map((plugin) => plugin.marketplaceName)).size);
const diagnostic = computed(() => {
  const item = pluginsQuery.data.value?.diagnostics[0];
  if (!item) return undefined;
  return item.detail ? `${item.message}: ${item.detail}` : item.message;
});

function closeDialog() { activeOperation.value = null; activePlan.value = null; operationError.value = ""; hostRunning.value = false; }

async function openOperation(mode: PluginOperation, plugin: PluginRecord) {
  if (!plugin.contentHash) return;
  selectedPlugin.value = plugin;
  activeOperation.value = mode;
  activePlan.value = null;
  operationError.value = "";
  hostRunning.value = false;
  try { activePlan.value = await createPlanMutation.mutateAsync({ id: plugin.id, action: mode, expectedContentHash: plugin.contentHash }); }
  catch (error) { operationError.value = error instanceof Error ? error.message : String(error); activeOperation.value = null; }
}

async function applyPlan(planId: string) {
  operationError.value = "";
  try { await applyMutation.mutateAsync(planId); closeDialog(); }
  catch (error) {
    if (error instanceof ApiError && error.code === "plugin_host_running") {
      hostRunning.value = true;
      operationError.value = copy.value.operation.hostRunning;
      return;
    }
    operationError.value = error instanceof Error ? error.message : String(error);
  }
}
</script>

<template>
  <div class="mx-auto grid gap-[18px]">
    <header class="flex items-end justify-between gap-5 max-[760px]:flex-col max-[760px]:items-stretch">
      <div><h1 class="text-2xl leading-[1.08] font-[760]">{{ copy.page.title }}</h1><p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)]">{{ copy.page.description }}</p><div class="mt-3 flex flex-wrap gap-2"><Badge variant="success">{{ copy.page.installedCount(summary?.installed ?? 0) }}</Badge><Badge>{{ copy.page.sourceCount(sourceCount) }}</Badge></div></div>
      <Button :disabled="scanMutation.isPending.value" @click="scanMutation.mutate()">{{ copy.page.scan }}</Button>
    </header>
    <p v-if="operationError && !activeOperation" class="text-xs text-[var(--destructive)]" role="alert">{{ operationError }}</p>
    <PluginEntityList :plugins="plugins" :loading="pluginsQuery.isPending.value" :error="pluginsQuery.isError.value" :diagnostic="diagnostic" @retry="pluginsQuery.refetch()" @operation="openOperation" />
    <PluginOperationDialog :open="activePlan !== null" :mode="activeOperation" :plugin="selectedPlugin" :plan="activePlan" :pending="applyMutation.isPending.value" :host-running="hostRunning" :error="operationError" @update:open="$event ? undefined : closeDialog()" @apply="applyPlan" />
  </div>
</template>
