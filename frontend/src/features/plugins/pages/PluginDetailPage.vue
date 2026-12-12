<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError } from "@/api/client";
import { Button } from "@/components/ui/button";
import PluginDetailContent from "../components/PluginDetailContent.vue";
import PluginOperationDialog from "../components/PluginOperationDialog.vue";
import { useApplyPluginPlanMutation, useCreatePluginPlanMutation, usePluginDetailQuery, usePluginOperationsQuery } from "../queries";
import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginPlanDto, PluginRecord } from "../types";

const route = useRoute();
const router = useRouter();
const copy = usePluginCopy();
const pluginId = computed(() => typeof route.params.id === "string" ? route.params.id : "");
const pluginQuery = usePluginDetailQuery(pluginId);
const operationsQuery = usePluginOperationsQuery();
const createPlanMutation = useCreatePluginPlanMutation();
const applyMutation = useApplyPluginPlanMutation();
const operation = shallowRef<PluginOperation | null>(null);
const activePlan = shallowRef<PluginPlanDto | null>(null);
const operationError = shallowRef("");
const hostRunning = shallowRef(false);
const plugin = computed(() => pluginQuery.data.value);
const operations = computed(() => (operationsQuery.data.value?.operations ?? []).filter((item) => item.pluginId === plugin.value?.id));
function closeDialog() { operation.value = null; activePlan.value = null; operationError.value = ""; hostRunning.value = false; }

async function openOperation(mode: PluginOperation, record: PluginRecord) {
  if (!record.contentHash) return;
  operation.value = mode;
  activePlan.value = null;
  operationError.value = "";
  hostRunning.value = false;
  try { activePlan.value = await createPlanMutation.mutateAsync({ id: record.id, action: mode, expectedContentHash: record.contentHash }); }
  catch (error) { operationError.value = error instanceof Error ? error.message : String(error); operation.value = null; }
}

async function applyPlan(planId: string) {
  try {
    await applyMutation.mutateAsync(planId);
    const uninstalling = operation.value === "uninstall";
    closeDialog();
    if (uninstalling) await router.push("/plugins");
  } catch (error) {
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
  <section v-if="pluginQuery.isPending.value" class="grid min-h-[360px] place-items-center text-sm text-[var(--muted)]" role="status">Loading Plugin</section>
  <section v-else-if="pluginQuery.isError.value || !plugin" class="grid min-h-[360px] place-items-center gap-3 text-sm text-[var(--muted)]"><p>Plugin not found.</p><Button @click="pluginQuery.refetch()">Retry</Button></section>
  <PluginDetailContent v-else :plugin="plugin" :operations="operations" @operation="openOperation" />
  <PluginOperationDialog v-if="plugin" :open="activePlan !== null" :mode="operation" :plugin="plugin" :plan="activePlan" :pending="applyMutation.isPending.value" :host-running="hostRunning" :error="operationError" @update:open="$event ? undefined : closeDialog()" @apply="applyPlan" />
</template>
