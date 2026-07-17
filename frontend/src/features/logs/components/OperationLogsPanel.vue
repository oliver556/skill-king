<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, type SelectOption } from "@/components/ui/select";

import { useLogsCopy } from "../i18n";
import { useToolOperationDetailQuery, useToolOperationsQuery } from "../queries";
import type { ToolOperation } from "../types";
import OperationDetailsDialog from "./OperationDetailsDialog.vue";

const copy = useLogsCopy();
const query = useToolOperationsQuery();
const search = shallowRef("");
const action = shallowRef("all");
const status = shallowRef("all");
const selectedId = shallowRef<string | null>(null);
const detailOpen = shallowRef(false);
const detailQuery = useToolOperationDetailQuery(selectedId);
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

const operations = computed(() => {
  const needle = search.value.trim().toLocaleLowerCase();
  return (query.data.value?.operations ?? []).filter((operation) => {
    if (action.value !== "all" && operation.action !== action.value) return false;
    if (status.value !== "all" && operation.status !== status.value) return false;
    return !needle || `${operation.id} ${operation.toolId} ${operation.beforeSnapshot.definition.name}`.toLocaleLowerCase().includes(needle);
  });
});

function openDetails(operation: ToolOperation) {
  selectedId.value = operation.id;
  detailOpen.value = true;
}

function symbol(value: ToolOperation["action"]) {
  return { install: "IN", update: "UP", repair: "FX", uninstall: "RM" }[value];
}

function badgeVariant(value: ToolOperation["status"]) {
  if (value === "succeeded") return "success" as const;
  if (value === "failed") return "destructive" as const;
  if (value === "awaiting_authorization" || value === "verifying") return "warning" as const;
  return "default" as const;
}
</script>

<template>
  <section class="grid min-w-0 gap-3.5">
    <div class="flex min-w-0 flex-wrap gap-2.5 border-b border-[var(--border)] pb-3.5">
      <label class="relative min-w-[260px] flex-1 max-[680px]:min-w-full">
        <Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-[var(--subtle)]" aria-hidden="true" />
        <Input v-model="search" class="min-h-10 bg-[var(--panel)] pr-3 pl-9 text-sm" :placeholder="copy.searchOperations" :aria-label="copy.searchOperations" />
      </label>
      <Select v-model="action" class="min-h-10 w-[150px] bg-[var(--panel)]" :options="actionOptions" />
      <Select v-model="status" class="min-h-10 w-[150px] bg-[var(--panel)]" :options="statusOptions" />
    </div>

    <div class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div class="grid min-h-10 grid-cols-[52px_minmax(180px,1.2fr)_minmax(150px,.8fr)_150px_110px_100px] items-center gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 text-xs font-bold text-[var(--muted)] max-[900px]:hidden"><span></span><span>{{ copy.table.operation }}</span><span>{{ copy.table.target }}</span><span>{{ copy.table.time }}</span><span>{{ copy.table.result }}</span><span></span></div>
      <div v-if="query.isPending.value" class="p-6 text-center text-sm text-[var(--muted)]">...</div>
      <div v-else-if="operations.length === 0" class="p-6 text-center text-sm text-[var(--muted)]">{{ copy.empty }}</div>
      <article v-for="operation in operations" :key="operation.id" class="grid min-h-[78px] grid-cols-[52px_minmax(180px,1.2fr)_minmax(150px,.8fr)_150px_110px_100px] items-center gap-3 border-b border-[var(--border)] px-4 last:border-b-0 max-[900px]:grid-cols-[44px_minmax(0,1fr)_auto] max-[900px]:gap-y-2 max-[900px]:py-3">
        <span class="grid size-9 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[11px] font-bold text-[var(--accent)]">{{ symbol(operation.action) }}</span>
        <div class="min-w-0"><strong class="block truncate text-sm max-[900px]:overflow-visible max-[900px]:whitespace-normal">{{ copy.action[operation.action] }} {{ operation.beforeSnapshot.definition.name }}</strong><span class="mt-1 block truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ operation.id }}</span></div>
        <div class="min-w-0 max-[900px]:col-start-2"><strong class="block truncate text-sm">{{ operation.beforeSnapshot.definition.name }}</strong><span class="mt-1 block text-xs text-[var(--muted)]">{{ operation.beforeSnapshot.installChannel }}</span></div>
        <time class="text-xs text-[var(--muted)] max-[900px]:col-start-2">{{ new Date(operation.startedAt).toLocaleString() }}</time>
        <Badge :variant="badgeVariant(operation.status)" class="w-fit max-[900px]:col-start-3 max-[900px]:row-start-1">{{ copy.status[operation.status] }}</Badge>
        <Button class="max-[900px]:col-start-3 max-[900px]:row-start-3" @click="openDetails(operation)">{{ copy.details }}</Button>
      </article>
    </div>

    <OperationDetailsDialog v-model:open="detailOpen" :operation="detailQuery.data.value ?? null" />
  </section>
</template>
