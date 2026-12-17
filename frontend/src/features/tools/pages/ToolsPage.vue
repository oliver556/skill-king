<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useQueryClient } from "@tanstack/vue-query";
import { LayoutGrid, List, Monitor, Terminal } from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { Select, type SelectOption } from "@/components/ui/select";
import { queryKeys } from "@/api/queryKeys";
import ToolEntityList from "../components/ToolEntityList.vue";
import ToolListSkeleton from "../components/ToolListSkeleton.vue";
import ToolManageDialog from "../components/ToolManageDialog.vue";
import ToolOperationDialog from "../components/ToolOperationDialog.vue";
import ToolPageHeader from "../components/ToolPageHeader.vue";
import ToolSearchField from "../components/ToolSearchField.vue";
import ToolSettingsDialog from "../components/ToolSettingsDialog.vue";
import ToolUninstallDialog from "../components/ToolUninstallDialog.vue";
import { useToolsCopy } from "../i18n";
import { mapToolRow, PRIMARY_TOOL_IDS } from "../mappers";
import { useToolActionMutation } from "../mutations";
import { useScanToolsMutation, useToolOperationQuery, useToolSettingsQuery, useToolsQuery } from "../queries";
import type { ToolAction, ToolOperationStatus, ToolRowView } from "../types";

const copy = useToolsCopy();
const search = shallowRef("");
const kindFilter = shallowRef<"all" | "cli" | "desktop_app">("all");
const statusFilter = shallowRef<"all" | "installed" | "updatable" | "not_installed">("all");
const viewMode = shallowRef<"list" | "grid">("list");

const statusOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.filters.allStatus },
  { value: "installed", label: copy.value.filters.installed },
  { value: "updatable", label: copy.value.filters.updatable },
  { value: "not_installed", label: copy.value.filters.notInstalled },
]);
const selectedTool = shallowRef<ToolRowView | null>(null);
const manageOpen = shallowRef(false);
const settingsOpen = shallowRef(false);
const uninstallOpen = shallowRef(false);
const operationId = shallowRef<string | null>(null);
const liveOperationOpen = shallowRef(false);
const liveOperationId = shallowRef<string | null>(null);
const liveToolName = shallowRef("");
const liveAction = shallowRef<ToolAction>("update");
const liveInitialStatus = shallowRef<ToolOperationStatus>("queued");
const toolsQuery = useToolsQuery();
const settingsQuery = useToolSettingsQuery();
const scanMutation = useScanToolsMutation();
const actionMutation = useToolActionMutation();
const operationQuery = useToolOperationQuery(operationId);
const queryClient = useQueryClient();
const emptySummary = { detected: 0, updatesAvailable: 0, notInstalled: 0 };

const rows = computed(() => (toolsQuery.data.value?.tools ?? []).map(mapToolRow));
const visibleTools = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return rows.value.filter((tool) => {
    if (kindFilter.value === "cli" && tool.definition.kind !== "cli") return false;
    if (kindFilter.value === "desktop_app" && tool.definition.kind !== "desktop_app") return false;
    if (statusFilter.value === "installed" && tool.installState !== "installed") return false;
    if (statusFilter.value === "updatable" && tool.updateState !== "available") return false;
    if (statusFilter.value === "not_installed" && tool.installState === "installed") return false;
    if (!query) return true;
    return `${tool.definition.name} ${tool.definition.id} ${tool.definition.description} ${tool.executablePath ?? ""} ${tool.installChannel}`
      .toLocaleLowerCase()
      .includes(query);
  });
});

function sortByStatus(list: ToolRowView[]) {
  return [...list].sort((a, b) => {
    const instDiff = Number(b.installState === "installed") - Number(a.installState === "installed");
    if (instDiff !== 0) return instDiff;
    return Number(b.updateState === "available") - Number(a.updateState === "available");
  });
}

const shouldFold = computed(() => !search.value.trim() && kindFilter.value === "all" && statusFilter.value === "all");

const cliAll = computed(() => sortByStatus(visibleTools.value.filter((t) => t.definition.kind === "cli")));
const cliPrimary = computed(() => shouldFold.value
  ? cliAll.value.filter((t) => t.installState === "installed" || PRIMARY_TOOL_IDS.has(t.definition.id))
  : cliAll.value);
const cliMore = computed(() => shouldFold.value
  ? cliAll.value.filter((t) => t.installState !== "installed" && !PRIMARY_TOOL_IDS.has(t.definition.id))
  : []);

const desktopAll = computed(() => sortByStatus(visibleTools.value.filter((t) => t.definition.kind === "desktop_app")));
const desktopPrimary = computed(() => shouldFold.value
  ? desktopAll.value.filter((t) => t.installState === "installed" || PRIMARY_TOOL_IDS.has(t.definition.id))
  : desktopAll.value);
const desktopMore = computed(() => shouldFold.value
  ? desktopAll.value.filter((t) => t.installState !== "installed" && !PRIMARY_TOOL_IDS.has(t.definition.id))
  : []);

async function runAction(action: ToolAction | "manage", tool: ToolRowView, options?: { forceOfficialRegistry?: boolean }) {
  selectedTool.value = tool;
  if (action === "manage") { manageOpen.value = true; return; }
  if (action === "uninstall") { uninstallOpen.value = true; return; }
  const accepted = await actionMutation.mutateAsync({
    id: tool.definition.id,
    action,
    forceOfficialRegistry: options?.forceOfficialRegistry,
  });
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
    <ToolManageDialog
      v-if="manageOpen && selectedTool"
      v-model:open="manageOpen"
      :inline="true"
      :tool="selectedTool"
      :settings="settingsQuery.data.value ?? null"
      @action="runAction"
      @open-settings="settingsOpen = true"
    />
    <template v-else>
    <ToolPageHeader
      :summary="toolsQuery.data.value?.summary ?? emptySummary"
      :scanning="scanMutation.isPending.value"
      :settings="settingsQuery.data.value ?? null"
      @scan="scanMutation.mutate()"
      @open-settings="settingsOpen = true"
    />
    <section class="grid gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-3 shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)]">
      <div class="grid grid-cols-[minmax(260px,1fr)_auto] items-center gap-2.5 max-[980px]:grid-cols-1">
        <ToolSearchField v-model="search" />

        <div class="flex min-w-0 flex-wrap items-center gap-2 max-[980px]:justify-between">
          <!-- Kind segmented switcher (matching SkillWorkspaceControls) -->
          <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]">
            <Button
              v-for="tab in ([
                { value: 'all', label: copy.filters.all },
                { value: 'cli', label: copy.filters.cli },
                { value: 'desktop_app', label: copy.filters.desktop },
              ] as const)"
              :key="tab.value"
              variant="ghost"
              size="sm"
              class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] hover:translate-y-0"
              :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': kindFilter === tab.value }"
              :aria-pressed="kindFilter === tab.value"
              @click="kindFilter = tab.value"
            >
              {{ tab.label }}
            </Button>
          </div>

          <Select
            v-model="statusFilter"
            class="min-h-[38px] w-fit min-w-[132px] font-[650]"
            :options="statusOptions"
          />

          <!-- List / Grid view switcher (matching SkillWorkspaceControls) -->
          <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]">
            <Button
              variant="ghost"
              size="sm"
              class="size-8 min-h-0 border-transparent bg-transparent p-0 text-[var(--muted)] hover:translate-y-0"
              :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': viewMode === 'list' }"
              :aria-label="copy.views.list"
              :title="copy.views.list"
              :aria-pressed="viewMode === 'list'"
              @click="viewMode = 'list'"
            >
              <List class="size-3.5" aria-hidden="true" />
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="size-8 min-h-0 border-transparent bg-transparent p-0 text-[var(--muted)] hover:translate-y-0"
              :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': viewMode === 'grid' }"
              :aria-label="copy.views.grid"
              :title="copy.views.grid"
              :aria-pressed="viewMode === 'grid'"
              @click="viewMode = 'grid'"
            >
              <LayoutGrid class="size-3.5" aria-hidden="true" />
            </Button>
          </div>
        </div>
      </div>
    </section>

    <ToolListSkeleton v-if="toolsQuery.isPending.value" />
    <section v-else-if="toolsQuery.isError.value" class="grid min-h-64 place-items-center rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]"><Button @click="toolsQuery.refetch()">Retry</Button></section>
    <div v-else class="grid gap-6">
      <section v-if="kindFilter !== 'desktop_app' && cliAll.length" class="grid gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <span class="grid size-6 place-items-center rounded-[6px] bg-[var(--panel-2)] text-[var(--muted)]"><Terminal class="size-3.5" aria-hidden="true" /></span>
          <h2 class="text-sm font-bold text-[var(--ink)]">{{ copy.cliSectionTitle }}</h2>
          <span class="rounded-full bg-[var(--panel-2)] px-2 py-0.5 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
            {{ copy.detectedOfTotal(cliAll.filter((t) => t.installState === 'installed').length, cliAll.length) }}
          </span>
          <span class="text-xs text-[var(--subtle)]">· {{ copy.cliSectionSubtitle }}</span>
        </div>
        <ToolEntityList :tools="cliPrimary" :more-tools="cliMore" :more-label="copy.moreCliTools" :view-mode="viewMode" :hide-kind-badge="true" @action="runAction" />
      </section>

      <section v-if="kindFilter !== 'cli' && desktopAll.length" class="grid gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <span class="grid size-6 place-items-center rounded-[6px] bg-[var(--panel-2)] text-[var(--muted)]"><Monitor class="size-3.5" aria-hidden="true" /></span>
          <h2 class="text-sm font-bold text-[var(--ink)]">{{ copy.desktopSectionTitle }}</h2>
          <span class="rounded-full bg-[var(--panel-2)] px-2 py-0.5 font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
            {{ copy.detectedOfTotal(desktopAll.filter((t) => t.installState === 'installed').length, desktopAll.length) }}
          </span>
          <span class="text-xs text-[var(--subtle)]">· {{ copy.desktopSectionSubtitle }}</span>
        </div>
        <ToolEntityList :tools="desktopPrimary" :more-tools="desktopMore" :more-label="copy.moreDesktopTools" :view-mode="viewMode" :hide-kind-badge="true" @action="runAction" />
      </section>
    </div>
    </template>
    <ToolSettingsDialog v-model:open="settingsOpen" :settings="settingsQuery.data.value ?? null" @saved="scanMutation.mutate()" />
    <ToolUninstallDialog v-model:open="uninstallOpen" :tool="selectedTool" @confirm="confirmUninstall" />
    <ToolOperationDialog v-model:open="liveOperationOpen" :operation-id="liveOperationId" :tool-name="liveToolName" :action="liveAction" :initial-status="liveInitialStatus" />
  </div>
</template>
