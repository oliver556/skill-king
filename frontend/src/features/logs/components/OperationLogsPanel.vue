<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";
import { useSkillsQuery } from "@/features/assets/skills/queries";

import { useLogsCopy } from "../i18n";
import {
  usePluginOperationsQuery,
  useSkillOperationsQuery,
  useToolOperationDetailQuery,
  useToolOperationsQuery,
} from "../queries";
import type { ToolOperation } from "../types";
import OperationDetailsDialog from "./OperationDetailsDialog.vue";

interface UnifiedOperationRow {
  key: string;
  id: string;
  entityType: "skill" | "plugin" | "tool";
  actionCategory: "install" | "update" | "repair" | "uninstall" | "skill";
  actionLabel: string;
  symbol: string;
  targetName: string;
  targetSubtitle: string;
  startedAt: string;
  statusKey: string;
  statusLabel: string;
  statusVariant: "success" | "destructive" | "warning" | "default";
  toolOperation?: ToolOperation;
}

const copy = useLogsCopy();
const toolQuery = useToolOperationsQuery();
const skillOpQuery = useSkillOperationsQuery();
const pluginOpQuery = usePluginOperationsQuery();
const skillsQuery = useSkillsQuery("managed");

const search = shallowRef("");
const entityType = shallowRef("all");
const action = shallowRef("all");
const status = shallowRef("all");
const selectedId = shallowRef<string | null>(null);
const detailOpen = shallowRef(false);
const detailQuery = useToolOperationDetailQuery(selectedId);

const typeOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allTypes },
  { value: "skill", label: copy.value.type.skill },
  { value: "plugin", label: copy.value.type.plugin },
  { value: "tool", label: copy.value.type.tool },
]);

const actionOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allActions },
  { value: "install", label: copy.value.action.install },
  { value: "update", label: copy.value.action.update },
  { value: "repair", label: copy.value.action.repair },
  { value: "uninstall", label: copy.value.action.uninstall },
]);

const statusOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allResults },
  { value: "succeeded", label: copy.value.status.succeeded },
  { value: "failed", label: copy.value.status.failed },
  { value: "cancelled", label: copy.value.status.cancelled },
]);

const skillNameMap = computed(() => {
  const map = new Map<string, string>();
  for (const group of skillsQuery.data.value?.sourceGroups ?? []) {
    for (const skill of group.skills ?? []) {
      map.set(skill.id, skill.name);
    }
  }
  return map;
});

function actionLabelFor(raw: string): string {
  const dict = copy.value.action as Record<string, string>;
  return dict[raw] ?? raw;
}

function actionCategoryFor(raw: string): UnifiedOperationRow["actionCategory"] {
  if (raw.includes("install") && !raw.includes("uninstall")) return "install";
  if (raw.includes("uninstall") || raw.includes("delete")) return "uninstall";
  if (raw.includes("update")) return "update";
  if (raw.includes("repair")) return "repair";
  return "skill";
}

function symbolFor(raw: string): string {
  const map: Record<string, string> = {
    install: "IN",
    marketplace_install: "IN",
    update: "UP",
    repair: "FX",
    uninstall: "RM",
    delete: "RM",
    bind: "ON",
    unbind: "OF",
    adopt: "AD",
    edit: "ED",
    enable: "ON",
    disable: "OF",
  };
  return map[raw] ?? "OP";
}

function normalizeStatus(raw: string): { key: string; label: string; variant: UnifiedOperationRow["statusVariant"] } {
  const lower = raw.toLowerCase();
  const statusCopy = copy.value.status as Record<string, string>;
  if (lower === "succeeded" || lower === "completed" || lower === "applied") {
    return { key: "succeeded", label: statusCopy.succeeded ?? raw, variant: "success" };
  }
  if (lower === "failed" || lower === "error") {
    return { key: "failed", label: statusCopy.failed ?? raw, variant: "destructive" };
  }
  if (lower === "cancelled" || lower === "canceled") {
    return { key: "cancelled", label: statusCopy.cancelled ?? raw, variant: "default" };
  }
  return {
    key: lower,
    label: statusCopy[lower] ?? raw,
    variant: lower === "awaiting_authorization" || lower === "verifying" ? "warning" : "default",
  };
}

function typeBadgeVariant(type: UnifiedOperationRow["entityType"]) {
  if (type === "skill") return "default" as const;
  if (type === "plugin") return "warning" as const;
  return "success" as const;
}

const isPending = computed(() => toolQuery.isPending.value && skillOpQuery.isPending.value);

const operations = computed<UnifiedOperationRow[]>(() => {
  const rows: UnifiedOperationRow[] = [];

  for (const op of toolQuery.data.value?.operations ?? []) {
    const st = normalizeStatus(op.status);
    rows.push({
      key: `tool-${op.id}`,
      id: op.id,
      entityType: "tool",
      actionCategory: actionCategoryFor(op.action),
      actionLabel: actionLabelFor(op.action),
      symbol: symbolFor(op.action),
      targetName: op.beforeSnapshot.definition.name,
      targetSubtitle: op.beforeSnapshot.installChannel && op.beforeSnapshot.installChannel !== "unknown" ? op.beforeSnapshot.installChannel : "",
      startedAt: op.startedAt,
      statusKey: st.key,
      statusLabel: st.label,
      statusVariant: st.variant,
      toolOperation: op,
    });
  }

  for (const op of skillOpQuery.data.value?.operations ?? []) {
    const rawKind = (op.kind ?? "skill").toLowerCase();
    const isPluginOp = Boolean(op.pluginId) || rawKind.startsWith("plugin_");
    const st = normalizeStatus(op.status);
    const resolvedName = isPluginOp
      ? (op.pluginId ?? op.id.slice(0, 12))
      : ((op.skillId && skillNameMap.value.get(op.skillId))
        || (op.skillId ? `Skill (${op.skillId.slice(0, 8)})` : op.id.slice(0, 12)));
    rows.push({
      key: `op-${op.id}`,
      id: op.id,
      entityType: isPluginOp ? "plugin" : "skill",
      actionCategory: actionCategoryFor(rawKind),
      actionLabel: actionLabelFor(rawKind.replace(/^plugin_/, "")),
      symbol: symbolFor(rawKind.replace(/^plugin_/, "")),
      targetName: resolvedName,
      targetSubtitle: "",
      startedAt: op.startedAt,
      statusKey: st.key,
      statusLabel: st.label,
      statusVariant: st.variant,
    });
  }

  for (const op of pluginOpQuery.data.value?.operations ?? []) {
    const rawAction = (op.action ?? "plugin").toLowerCase();
    const st = normalizeStatus(op.status);
    rows.push({
      key: `plugin-${op.id}`,
      id: op.id,
      entityType: "plugin",
      actionCategory: actionCategoryFor(rawAction),
      actionLabel: actionLabelFor(rawAction),
      symbol: symbolFor(rawAction),
      targetName: op.pluginId ?? op.id.slice(0, 12),
      targetSubtitle: "",
      startedAt: op.startedAt ?? "",
      statusKey: st.key,
      statusLabel: st.label,
      statusVariant: st.variant,
    });
  }

  rows.sort((a, b) => b.startedAt.localeCompare(a.startedAt));

  const needle = search.value.trim().toLocaleLowerCase();
  return rows.filter((row) => {
    if (entityType.value !== "all" && row.entityType !== entityType.value) return false;
    if (action.value !== "all" && row.actionCategory !== action.value) return false;
    if (status.value !== "all" && row.statusKey !== status.value) return false;
    if (!needle) return true;
    return `${row.id} ${row.targetName} ${row.actionLabel} ${copy.value.type[row.entityType]}`
      .toLocaleLowerCase()
      .includes(needle);
  });
});

function openDetails(operation: ToolOperation) {
  selectedId.value = operation.id;
  detailOpen.value = true;
}
</script>

<template>
  <section class="grid min-w-0 gap-3.5">
    <div class="flex min-w-0 flex-wrap gap-2.5 border-b border-[var(--border)] pb-3.5">
      <label class="relative min-w-[260px] flex-1 max-[680px]:min-w-full">
        <Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-[var(--subtle)]" aria-hidden="true" />
        <Input v-model="search" class="min-h-10 bg-[var(--panel)] pr-3 pl-9 text-sm" :placeholder="copy.searchOperations" :aria-label="copy.searchOperations" />
      </label>
      <Select v-model="entityType" class="min-h-10 w-[136px] bg-[var(--panel)]" :options="typeOptions" />
      <Select v-model="action" class="min-h-10 w-[150px] bg-[var(--panel)]" :options="actionOptions" />
      <Select v-model="status" class="min-h-10 w-[150px] bg-[var(--panel)]" :options="statusOptions" />
    </div>

    <div class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div class="grid min-h-10 grid-cols-[52px_minmax(160px,1.1fr)_minmax(140px,.85fr)_96px_156px_96px_96px] items-center gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 text-xs font-bold text-[var(--muted)] max-[960px]:hidden">
        <span></span>
        <span>{{ copy.table.operation }}</span>
        <span>{{ copy.table.target }}</span>
        <span>{{ copy.table.type }}</span>
        <span>{{ copy.table.time }}</span>
        <span>{{ copy.table.result }}</span>
        <span></span>
      </div>
      <div v-if="isPending" class="p-6 text-center text-sm text-[var(--muted)]">...</div>
      <div v-else-if="operations.length === 0" class="p-6 text-center text-sm text-[var(--muted)]">{{ copy.empty }}</div>
      <article v-for="row in operations" :key="row.key" class="grid min-h-[56px] grid-cols-[52px_minmax(160px,1.1fr)_minmax(140px,.85fr)_96px_156px_96px_96px] items-center gap-3 border-b border-[var(--border)] px-4 last:border-b-0 max-[960px]:grid-cols-[44px_minmax(0,1fr)_auto] max-[960px]:gap-y-2 max-[960px]:py-3">
        <span class="grid size-8 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[11px] font-bold text-[var(--accent)]">{{ row.symbol }}</span>
        <div class="min-w-0">
          <strong class="block truncate text-sm max-[960px]:overflow-visible max-[960px]:whitespace-normal">{{ row.actionLabel }}</strong>
        </div>
        <div class="min-w-0 max-[960px]:col-start-2">
          <strong class="block truncate text-sm">{{ row.targetName }}</strong>
          <span v-if="row.targetSubtitle" class="mt-0.5 block truncate text-xs text-[var(--muted)]">{{ row.targetSubtitle }}</span>
        </div>
        <Badge :variant="typeBadgeVariant(row.entityType)" class="w-fit max-[960px]:col-start-2">{{ copy.type[row.entityType] }}</Badge>
        <time class="text-xs text-[var(--muted)] max-[960px]:col-start-2">{{ row.startedAt ? new Date(row.startedAt).toLocaleString() : "-" }}</time>
        <Badge :variant="row.statusVariant" class="w-fit max-[960px]:col-start-3 max-[960px]:row-start-1">{{ row.statusLabel }}</Badge>
        <div class="flex justify-end max-[960px]:col-start-3 max-[960px]:row-start-3">
          <Button v-if="row.toolOperation" @click="openDetails(row.toolOperation)">{{ copy.details }}</Button>
        </div>
      </article>
    </div>

    <OperationDetailsDialog v-model:open="detailOpen" :operation="detailQuery.data.value ?? null" />
  </section>
</template>
