<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useQueryClient } from "@tanstack/vue-query";
import { Button } from "@/components/ui/button";
import { queryKeys } from "@/api/queryKeys";
import ToolEntityList from "../components/ToolEntityList.vue";
import ToolListSkeleton from "../components/ToolListSkeleton.vue";
import ToolManageDialog from "../components/ToolManageDialog.vue";
import ToolOperationDialog from "../components/ToolOperationDialog.vue";
import ToolPageHeader from "../components/ToolPageHeader.vue";
import ToolSearchField from "../components/ToolSearchField.vue";
import ToolUninstallDialog from "../components/ToolUninstallDialog.vue";
import { mapToolRow } from "../mappers";
import { useToolActionMutation } from "../mutations";
import { useScanToolsMutation, useToolOperationQuery, useToolsQuery } from "../queries";
import type { ToolAction, ToolOperationStatus, ToolRowView } from "../types";

const search = shallowRef("");
const selectedTool = shallowRef<ToolRowView | null>(null);
const manageOpen = shallowRef(false);
const uninstallOpen = shallowRef(false);
const operationId = shallowRef<string | null>(null);
const liveOperationOpen = shallowRef(false);
const liveOperationId = shallowRef<string | null>(null);
const liveToolName = shallowRef("");
const liveAction = shallowRef<ToolAction>("update");
const liveInitialStatus = shallowRef<ToolOperationStatus>("queued");
const toolsQuery = useToolsQuery();
const scanMutation = useScanToolsMutation();
const actionMutation = useToolActionMutation();
const operationQuery = useToolOperationQuery(operationId);
const queryClient = useQueryClient();
const emptySummary = { detected: 0, updatesAvailable: 0, notInstalled: 0 };

const rows = computed(() => (toolsQuery.data.value?.tools ?? []).map(mapToolRow));
const visibleTools = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return query ? rows.value.filter((tool) => `${tool.definition.name} ${tool.definition.description} ${tool.executablePath ?? ""}`.toLocaleLowerCase().includes(query)) : rows.value;
});

async function runAction(action: ToolAction | "manage", tool: ToolRowView) {
  selectedTool.value = tool;
  if (action === "manage") { manageOpen.value = true; return; }
  if (action === "uninstall") { uninstallOpen.value = true; return; }
  const accepted = await actionMutation.mutateAsync({ id: tool.definition.id, action });
  operationId.value = accepted.operationId;
  manageOpen.value = false;
  openLiveOperation(accepted.operationId, tool.definition.name, action, accepted.status);
}

async function confirmUninstall(tool: ToolRowView) {
  uninstallOpen.value = false;
  manageOpen.value = false;
  const accepted = await actionMutation.mutateAsync({ id: tool.definition.id, action: "uninstall" });
  operationId.value = accepted.operationId;
  openLiveOperation(accepted.operationId, tool.definition.name, "uninstall", accepted.status);
}

function openLiveOperation(id: string, toolName: string, action: ToolAction, status: ToolOperationStatus) {
  liveOperationId.value = id;
  liveToolName.value = toolName;
  liveAction.value = action;
  liveInitialStatus.value = status;
  liveOperationOpen.value = true;
}

watch(() => operationQuery.data.value?.status, async (status) => {
  if (status === "succeeded" || status === "failed" || status === "cancelled") {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: queryKeys.tools.all }),
      queryClient.invalidateQueries({ queryKey: queryKeys.clients.all }),
      queryClient.invalidateQueries({ queryKey: queryKeys.overview.all }),
    ]);
  }
});
</script>

<template>
  <div class="mx-auto grid gap-[18px]">
    <ToolPageHeader :summary="toolsQuery.data.value?.summary ?? emptySummary" :scanning="scanMutation.isPending.value" @scan="scanMutation.mutate()" />
    <ToolSearchField v-model="search" />
    <ToolListSkeleton v-if="toolsQuery.isPending.value" />
    <section v-else-if="toolsQuery.isError.value" class="grid min-h-64 place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]"><Button @click="toolsQuery.refetch()">Retry</Button></section>
    <ToolEntityList v-else :tools="visibleTools" @action="runAction" />
    <ToolManageDialog v-model:open="manageOpen" :tool="selectedTool" @action="runAction" />
    <ToolUninstallDialog v-model:open="uninstallOpen" :tool="selectedTool" @confirm="confirmUninstall" />
    <ToolOperationDialog v-model:open="liveOperationOpen" :operation-id="liveOperationId" :tool-name="liveToolName" :action="liveAction" :initial-status="liveInitialStatus" />
  </div>
</template>
