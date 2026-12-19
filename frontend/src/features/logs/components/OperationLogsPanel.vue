<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { RotateCcw, Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";
import { useSkillsQuery } from "@/features/assets/skills/queries";

import { useLogsCopy } from "../i18n";
import {
  useApplyRollbackPlanMutation,
  useCreateRollbackPlanMutation,
  usePluginOperationsQuery,
  useSkillOperationDetailQuery,
  useSkillOperationsQuery,
  useToolOperationDetailQuery,
  useToolOperationsQuery,
} from "../queries";
import type {
  OperationDetailModel,
  PluginOperationRecord,
  SkillOperation,
  SkillPlan,
  ToolOperation,
} from "../types";
import OperationDetailsDialog from "./OperationDetailsDialog.vue";
import RollbackPlanDialog from "./RollbackPlanDialog.vue";

interface UnifiedOperationRow {
  key: string;
  id: string;
  entityType: "skill" | "plugin" | "mcp" | "tool";
  actionCategory: "install" | "update" | "repair" | "uninstall" | "rollback" | "skill";
  actionLabel: string;
  symbol: string;
  targetName: string;
  targetSubtitle: string;
  startedAt: string;
  statusKey: string;
  statusLabel: string;
  statusVariant: "success" | "destructive" | "warning" | "default";
  rolledBack: boolean;
  canRollback: boolean;
  toolOperation?: ToolOperation;
  skillOperation?: SkillOperation;
  pluginOperation?: PluginOperationRecord;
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

const selectedRow = shallowRef<UnifiedOperationRow | null>(null);
const detailOpen = shallowRef(false);
const selectedToolId = computed(() =>
  detailOpen.value && selectedRow.value?.entityType === "tool" ? selectedRow.value.id : null,
);
const selectedSkillOpId = computed(() =>
  detailOpen.value && selectedRow.value?.skillOperation ? selectedRow.value.id : null,
);
const toolDetailQuery = useToolOperationDetailQuery(selectedToolId);
const skillDetailQuery = useSkillOperationDetailQuery(selectedSkillOpId);

const rollbackOpen = shallowRef(false);
const rollbackTargetId = shallowRef<string | null>(null);
const rollbackPlan = shallowRef<SkillPlan | null>(null);
const rollbackError = shallowRef("");
const rollbackNotice = shallowRef("");

const createRollbackPlanMutation = useCreateRollbackPlanMutation();
const applyRollbackPlanMutation = useApplyRollbackPlanMutation();

const typeOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allTypes },
  { value: "skill", label: copy.value.type.skill },
  { value: "plugin", label: copy.value.type.plugin },
  { value: "mcp", label: copy.value.type.mcp },
  { value: "tool", label: copy.value.type.tool },
]);

const actionOptions = computed<readonly SelectOption[]>(() => [
  { value: "all", label: copy.value.allActions },
  { value: "install", label: copy.value.action.install },
  { value: "update", label: copy.value.action.update },
  { value: "repair", label: copy.value.action.repair },
  { value: "uninstall", label: copy.value.action.uninstall },
  { value: "rollback", label: copy.value.action.rollback },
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
  if (raw.includes("rollback")) return "rollback";
  if (raw.includes("install") && !raw.includes("uninstall")) return "install";
  if (raw.includes("uninstall") || raw.includes("delete")) return "uninstall";
  if (raw.includes("update") || raw.includes("sync")) return "update";
  if (raw.includes("repair") || raw.includes("fix")) return "repair";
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
    copy: "CP",
    enable: "ON",
    disable: "OF",
    rollback: "RB",
    mcp_adopt: "AD",
    mcp_upsert: "ED",
    mcp_bind: "ON",
    mcp_unbind: "OF",
    mcp_sync: "SY",
    mcp_fix: "FX",
    mcp_delete: "RM",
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
  if (type === "skill" || type === "mcp") return "default" as const;
  if (type === "plugin") return "warning" as const;
  return "success" as const;
}

const isPending = computed(() => toolQuery.isPending.value && skillOpQuery.isPending.value);

const operations = computed<UnifiedOperationRow[]>(() => {
  const rows: UnifiedOperationRow[] = [];
  const seenAuditIds = new Set<string>();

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
      rolledBack: false,
      canRollback: false,
      toolOperation: op,
    });
  }

  for (const op of skillOpQuery.data.value?.operations ?? []) {
    seenAuditIds.add(op.id);
    const rawKind = (op.kind ?? "skill").toLowerCase();
    const isPluginOp = Boolean(op.pluginId) || rawKind.startsWith("plugin_");
    const isMcpOp = Boolean(op.mcpServerId) || rawKind.startsWith("mcp_");
    const st = normalizeStatus(op.status);
    const normalizedAction = isPluginOp ? rawKind.replace(/^plugin_/, "") : rawKind;
    const resolvedName = isPluginOp
      ? (op.pluginId ?? op.id.slice(0, 12))
      : isMcpOp
        ? (op.mcpServerId ?? op.id.slice(0, 12))
        : ((op.skillId && skillNameMap.value.get(op.skillId))
          || (op.skillId ? `Skill (${op.skillId.slice(0, 8)})` : op.id.slice(0, 12)));
    rows.push({
      key: `op-${op.id}`,
      id: op.id,
      entityType: isPluginOp ? "plugin" : isMcpOp ? "mcp" : "skill",
      actionCategory: actionCategoryFor(rawKind),
      actionLabel: actionLabelFor(normalizedAction),
      symbol: symbolFor(normalizedAction),
      targetName: resolvedName,
      targetSubtitle: op.rolledBack ? copy.value.rolledBack : "",
      startedAt: op.startedAt,
      statusKey: st.key,
      statusLabel: st.label,
      statusVariant: st.variant,
      rolledBack: Boolean(op.rolledBack),
      canRollback: Boolean(op.canRollback) && !op.rolledBack,
      skillOperation: op,
    });
  }

  for (const op of pluginOpQuery.data.value?.operations ?? []) {
    if (seenAuditIds.has(op.id)) continue;
    const rawAction = (op.action ?? op.kind ?? "plugin").toLowerCase().replace(/^plugin_/, "");
    const st = normalizeStatus(op.status);
    rows.push({
      key: `plugin-${op.id}`,
      id: op.id,
      entityType: "plugin",
      actionCategory: actionCategoryFor(rawAction),
      actionLabel: actionLabelFor(rawAction),
      symbol: symbolFor(rawAction),
      targetName: op.pluginId ?? op.id.slice(0, 12),
      targetSubtitle: op.rolledBack ? copy.value.rolledBack : "",
      startedAt: op.startedAt ?? "",
      statusKey: st.key,
      statusLabel: st.label,
      statusVariant: st.variant,
      rolledBack: Boolean(op.rolledBack),
      canRollback: Boolean(op.canRollback) && !op.rolledBack,
      pluginOperation: op,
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

const activeDetail = computed<OperationDetailModel | null>(() => {
  const row = selectedRow.value;
  if (!row) return null;

  if (row.entityType === "tool") {
    const op = toolDetailQuery.data.value ?? row.toolOperation;
    if (!op) return null;
    return {
      id: op.id,
      entityType: "tool",
      targetName: op.beforeSnapshot.definition.name,
      actionLabel: row.actionLabel,
      status: op.status,
      planId: op.planId,
      startedAt: op.startedAt,
      completedAt: op.completedAt,
      compensationAttempted: op.compensationAttempted,
      compensationSucceeded: op.compensationSucceeded,
      failureMessage: op.failure?.error.message,
      failureDetail: op.failure?.error.detail,
      events: op.events.map((event, index) => ({
        id: `${event.occurredAt}-${event.kind}-${index}`,
        kind: event.kind,
        message: event.message,
        occurredAt: event.occurredAt,
      })),
    };
  }

  if (row.skillOperation) {
    const op = skillDetailQuery.data.value ?? row.skillOperation;
    return {
      id: op.id,
      entityType: row.entityType,
      targetName: row.targetName,
      actionLabel: row.actionLabel,
      status: op.status,
      planId: op.planId,
      startedAt: op.startedAt,
      completedAt: op.completedAt,
      rolledBack: op.rolledBack,
      backupPath: op.backupPath,
      canRollback: Boolean(op.canRollback) && !op.rolledBack,
      failureMessage: op.failure?.error.message,
      failureDetail: op.failure?.error.detail,
      events: (op.events ?? []).map((event) => ({
        id: event.id,
        kind: event.kind,
        message: event.message,
        occurredAt: event.occurredAt,
        succeeded: event.succeeded,
        path: event.path,
      })),
    };
  }

  if (row.pluginOperation) {
    const op = row.pluginOperation;
    return {
      id: op.id,
      entityType: "plugin",
      targetName: row.targetName,
      actionLabel: row.actionLabel,
      status: op.status,
      planId: op.planId,
      startedAt: op.startedAt,
      completedAt: op.completedAt,
      rolledBack: op.rolledBack,
      backupPath: op.backupPath,
      canRollback: Boolean(op.canRollback) && !op.rolledBack,
      failureMessage: op.failure?.error.message,
      failureDetail: op.failure?.error.detail,
      events: (op.events ?? []).map((event) => ({
        id: event.id,
        kind: event.kind,
        message: event.message,
        occurredAt: event.occurredAt,
        succeeded: event.succeeded,
        path: event.path,
      })),
    };
  }

  return null;
});

function openDetails(row: UnifiedOperationRow) {
  selectedRow.value = row;
  detailOpen.value = true;
}

function formatError(error: unknown, fallback: string) {
  if (error instanceof Error && error.message.trim()) {
    return error.message;
  }
  return fallback;
}

async function startRollback(operationId: string) {
  detailOpen.value = false;
  rollbackNotice.value = "";
  rollbackError.value = "";
  rollbackPlan.value = null;
  rollbackTargetId.value = operationId;
  rollbackOpen.value = true;
  try {
    rollbackPlan.value = await createRollbackPlanMutation.mutateAsync(operationId);
  } catch (error) {
    rollbackError.value = formatError(error, copy.value.rollback.loadFailed);
  }
}

async function confirmRollback(planId: string) {
  rollbackError.value = "";
  try {
    const result = await applyRollbackPlanMutation.mutateAsync(planId);
    rollbackOpen.value = false;
    rollbackPlan.value = null;
    rollbackTargetId.value = null;
    rollbackNotice.value = copy.value.rollback.succeededNotice(result.operationId);
  } catch (error) {
    rollbackError.value = formatError(error, copy.value.rollback.applyFailed);
  }
}

function handleRollbackDialogOpen(open: boolean) {
  rollbackOpen.value = open;
  if (!open) {
    rollbackError.value = "";
    rollbackPlan.value = null;
    rollbackTargetId.value = null;
  }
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

    <p v-if="rollbackNotice" role="status" class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3.5 py-2.5 text-xs text-[var(--ink)]">
      {{ rollbackNotice }}
    </p>

    <div class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div class="grid min-h-10 grid-cols-[52px_minmax(160px,1.1fr)_minmax(140px,.85fr)_96px_156px_96px_minmax(160px,auto)] items-center gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 text-xs font-bold text-[var(--muted)] max-[960px]:hidden">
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
      <article
        v-for="row in operations"
        :key="row.key"
        class="grid min-h-[56px] grid-cols-[52px_minmax(160px,1.1fr)_minmax(140px,.85fr)_96px_156px_96px_minmax(160px,auto)] items-center gap-3 border-b border-[var(--border)] px-4 last:border-b-0 max-[960px]:grid-cols-[44px_minmax(0,1fr)_auto] max-[960px]:gap-y-2 max-[960px]:py-3"
      >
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
        <div class="flex flex-wrap items-center gap-1 max-[960px]:col-start-3 max-[960px]:row-start-1">
          <Badge :variant="row.statusVariant" class="w-fit">{{ row.statusLabel }}</Badge>
          <Badge v-if="row.rolledBack" variant="warning" class="w-fit">{{ copy.rolledBack }}</Badge>
        </div>
        <div class="flex justify-end gap-2 max-[960px]:col-start-3 max-[960px]:row-start-3">
          <Button
            v-if="row.canRollback"
            size="sm"
            variant="ghost"
            :disabled="createRollbackPlanMutation.isPending.value || applyRollbackPlanMutation.isPending.value"
            @click="startRollback(row.id)"
          >
            <RotateCcw class="size-3.5" aria-hidden="true" />
            {{ copy.rollback.button }}
          </Button>
          <Button size="sm" @click="openDetails(row)">{{ copy.details }}</Button>
        </div>
      </article>
    </div>

    <OperationDetailsDialog
      v-model:open="detailOpen"
      :operation="activeDetail"
      :rollback-pending="createRollbackPlanMutation.isPending.value || applyRollbackPlanMutation.isPending.value"
      @rollback="startRollback"
    />

    <RollbackPlanDialog
      :open="rollbackOpen"
      :operation-id="rollbackTargetId"
      :plan="rollbackPlan"
      :loading="createRollbackPlanMutation.isPending.value"
      :applying="applyRollbackPlanMutation.isPending.value"
      :error="rollbackError"
      @update:open="handleRollbackDialogOpen"
      @confirm="confirmRollback"
    />
  </section>
</template>
