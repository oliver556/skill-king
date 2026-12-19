<script setup lang="ts">
import { computed, onScopeDispose, ref, shallowRef } from "vue";
import {
  Activity,
  AlertTriangle,
  Check,
  Circle,
  Eye,
  GitCompare,
  KeyRound,
  Lock,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  Wrench,
} from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import {
  MCP_HARNESS_IDS,
  type MCPAdoptPlanRequest,
  type MCPHarnessBindingState,
  type MCPHarnessKind,
  type MCPProbeResult,
  type MCPServerItem,
  type MCPSyncPlanRequest,
  type SkillPlan,
  type UpsertMCPServerRequest,
} from "../api";
import { useMcpCopy } from "../i18n";
import {
  useApplyMCPPlanMutation,
  useCreateMCPAdoptPlanMutation,
  useCreateMCPBindPlanMutation,
  useCreateMCPDeletePlanMutation,
  useCreateMCPFixPlanMutation,
  useCreateMCPSyncPlanMutation,
  useCreateMCPUnbindPlanMutation,
  useCreateMCPUpsertPlanMutation,
  useMCPServerDetailQuery,
  useMCPServersQuery,
  useMcpSecretsQuery,
  useProbeMcpServerMutation,
  useScanMCPServersMutation,
} from "../queries";
import {
  formatCommandLine,
  formatMcpError,
  formatRedactionLabel,
  harnessLabel,
  hasVariantConflict,
  isApiErrorCode,
  isServerAdopted,
  isUnadoptedDrifted,
  resolveHarnessState,
} from "../utils";
import McpDetailDialog from "./McpDetailDialog.vue";
import McpDriftAdoptDialog from "./McpDriftAdoptDialog.vue";
import McpPlanPreviewDialog from "./McpPlanPreviewDialog.vue";
import McpProbeResultPanel from "./McpProbeResultPanel.vue";
import McpSecretsDialog from "./McpSecretsDialog.vue";
import McpUpsertDialog from "./McpUpsertDialog.vue";

type FilterKind = "all" | "managed" | "observed" | "drifted" | "issues" | "external_readonly";

const copy = useMcpCopy();

const serversQuery = useMCPServersQuery();
const scanMutation = useScanMCPServersMutation();
const createUpsertPlanMutation = useCreateMCPUpsertPlanMutation();
const createAdoptPlanMutation = useCreateMCPAdoptPlanMutation();
const createBindPlanMutation = useCreateMCPBindPlanMutation();
const createUnbindPlanMutation = useCreateMCPUnbindPlanMutation();
const createSyncPlanMutation = useCreateMCPSyncPlanMutation();
const createFixPlanMutation = useCreateMCPFixPlanMutation();
const createDeletePlanMutation = useCreateMCPDeletePlanMutation();
const applyPlanMutation = useApplyMCPPlanMutation();
const probeMutation = useProbeMcpServerMutation();

const secretsOpen = shallowRef(false);
const probingIds = ref<Record<string, boolean>>({});
const probeResultsById = ref<Record<string, MCPProbeResult>>({});
const probeErrorsById = ref<Record<string, string>>({});

const filter = shallowRef<FilterKind>("all");
const searchQuery = shallowRef("");
const notice = shallowRef("");
const errorMessage = shallowRef("");
let noticeTimer: number | undefined;

onScopeDispose(() => {
  if (noticeTimer !== undefined) {
    window.clearTimeout(noticeTimer);
  }
});

function flash(msg: string) {
  errorMessage.value = "";
  notice.value = msg;
  if (noticeTimer !== undefined) {
    window.clearTimeout(noticeTimer);
  }
  noticeTimer = window.setTimeout(() => {
    if (notice.value === msg) notice.value = "";
  }, 4000);
}

const servers = computed(() => serversQuery.data.value?.servers ?? []);

const counts = computed(() => {
  const list = servers.value;
  return {
    all: list.length,
    managed: list.filter(
      (s) => s.managementState === "managed" || s.managementState === "disabled",
    ).length,
    observed: list.filter((s) => s.managementState === "observed").length,
    drifted: list.filter((s) => s.managementState === "drifted").length,
    issues: list.filter((s) => s.health === "broken_path" || s.issues.length > 0).length,
    external_readonly: list.filter((s) => s.managementState === "external_readonly").length,
  };
});

const filteredServers = computed(() => {
  const needle = searchQuery.value.trim().toLocaleLowerCase();
  return servers.value.filter((srv) => {
    if (filter.value === "managed" && srv.managementState !== "managed" && srv.managementState !== "disabled") {
      return false;
    }
    if (filter.value === "observed" && srv.managementState !== "observed") return false;
    if (filter.value === "drifted" && srv.managementState !== "drifted") return false;
    if (filter.value === "issues" && srv.health !== "broken_path" && srv.issues.length === 0) {
      return false;
    }
    if (filter.value === "external_readonly" && srv.managementState !== "external_readonly") {
      return false;
    }
    if (!needle) return true;
    const haystack = [
      srv.name,
      srv.id,
      srv.command ?? "",
      ...(srv.args ?? []),
      srv.url ?? "",
      srv.sourceLabel ?? "",
      ...Object.keys(srv.bindings ?? {}).filter((k) => srv.bindings[k]),
    ]
      .join(" ")
      .toLocaleLowerCase();
    return haystack.includes(needle);
  });
});

// --- Plan Preview Dialog State ---
const planDialogOpen = shallowRef(false);
const activePlan = shallowRef<SkillPlan | null>(null);
const planServerName = shallowRef("");
const planLoading = shallowRef(false);
const planError = shallowRef("");
const lastPlanFactory = shallowRef<(() => Promise<SkillPlan>) | null>(null);

const isPlanBusy = computed(
  () =>
    planLoading.value
    || applyPlanMutation.isPending.value
    || createUpsertPlanMutation.isPending.value
    || createAdoptPlanMutation.isPending.value
    || createBindPlanMutation.isPending.value
    || createUnbindPlanMutation.isPending.value
    || createSyncPlanMutation.isPending.value
    || createFixPlanMutation.isPending.value
    || createDeletePlanMutation.isPending.value,
);

async function openPlanFlow(
  serverName: string,
  factory: () => Promise<SkillPlan>,
  options?: {
    onAdoptConflict?: () => void;
    keepDialogClosedOnError?: boolean;
  },
): Promise<boolean> {
  errorMessage.value = "";
  planError.value = "";
  planServerName.value = serverName;
  lastPlanFactory.value = factory;
  activePlan.value = null;
  planLoading.value = true;
  if (!options?.keepDialogClosedOnError) {
    planDialogOpen.value = true;
  }

  try {
    const plan = await factory();
    activePlan.value = plan;
    planDialogOpen.value = true;
    return true;
  } catch (err) {
    if (isApiErrorCode(err, "mcp_adopt_conflict") && options?.onAdoptConflict) {
      planDialogOpen.value = false;
      options.onAdoptConflict();
      return false;
    }
    const msg = formatMcpError(err, copy.value.planCreateFailed, copy.value);
    if (options?.keepDialogClosedOnError) {
      planDialogOpen.value = false;
      notice.value = "";
      errorMessage.value = msg;
    } else {
      planError.value = msg;
    }
    return false;
  } finally {
    planLoading.value = false;
  }
}

async function handleRetryPlan() {
  const factory = lastPlanFactory.value;
  if (!factory) return;
  planError.value = "";
  planLoading.value = true;
  try {
    await scanMutation.mutateAsync();
    activePlan.value = await factory();
  } catch (err) {
    planError.value = formatMcpError(err, copy.value.planCreateFailed, copy.value);
  } finally {
    planLoading.value = false;
  }
}

async function handleConfirmApply(planId: string) {
  planError.value = "";
  const appliedKind = activePlan.value?.kind;
  const appliedName = planServerName.value || activePlan.value?.mcpServerId || "";
  try {
    const res = await applyPlanMutation.mutateAsync(planId);
    planDialogOpen.value = false;
    activePlan.value = null;
    detailServerId.value = null;
    const notices = copy.value.appliedNotices;
    const formatter =
      appliedKind && appliedKind in notices
        ? notices[appliedKind as keyof typeof notices]
        : notices.default;
    flash(formatter(appliedName, res.operationId));
  } catch (err) {
    planError.value = formatMcpError(err, copy.value.planApplyFailed, copy.value);
  }
}

function handlePlanDialogOpen(open: boolean) {
  planDialogOpen.value = open;
  if (!open) {
    planError.value = "";
    activePlan.value = null;
  }
}

// --- Drift & Adopt Dialog State ---
const driftAdoptOpen = shallowRef(false);
const driftAdoptMode = shallowRef<"adopt" | "sync">("adopt");
const driftAdoptServer = shallowRef<MCPServerItem | null>(null);
const driftAdoptSource = shallowRef<MCPHarnessKind | null>(null);
const driftAdoptBindTargets = shallowRef<MCPHarnessKind[]>([]);
const driftAdoptGuidance = shallowRef("");
const driftAdoptError = shallowRef("");

function openDriftAdoptDialog(
  mode: "adopt" | "sync",
  server: MCPServerItem,
  options?: {
    sourceHarness?: MCPHarnessKind | null;
    bindTargets?: MCPHarnessKind[];
    guidance?: string;
  },
) {
  errorMessage.value = "";
  driftAdoptError.value = "";
  driftAdoptMode.value = mode === "sync" && !isServerAdopted(server) ? "adopt" : mode;
  driftAdoptServer.value = server;
  driftAdoptSource.value = options?.sourceHarness ?? null;
  driftAdoptBindTargets.value = options?.bindTargets ?? [];
  driftAdoptGuidance.value = options?.guidance ?? "";
  driftAdoptOpen.value = true;
}

async function handleSubmitAdopt(payload: MCPAdoptPlanRequest) {
  const srv = driftAdoptServer.value;
  if (!srv) return;
  driftAdoptError.value = "";
  const ok = await openPlanFlow(
    srv.name,
    () => createAdoptPlanMutation.mutateAsync({ id: srv.id, payload }),
    { keepDialogClosedOnError: true },
  );
  if (ok) {
    driftAdoptOpen.value = false;
  } else {
    driftAdoptError.value = errorMessage.value;
    errorMessage.value = "";
  }
}

async function handleSubmitSync(payload: MCPSyncPlanRequest) {
  const srv = driftAdoptServer.value;
  if (!srv) return;
  driftAdoptError.value = "";
  const ok = await openPlanFlow(
    srv.name,
    () => createSyncPlanMutation.mutateAsync({ id: srv.id, payload }),
    { keepDialogClosedOnError: true },
  );
  if (ok) {
    driftAdoptOpen.value = false;
  } else {
    driftAdoptError.value = errorMessage.value;
    errorMessage.value = "";
  }
}

// --- Upsert (Create / Edit) Dialog State ---
const upsertOpen = shallowRef(false);
const editingServer = shallowRef<MCPServerItem | null>(null);
const upsertError = shallowRef("");
const secretsQuery = useMcpSecretsQuery(computed(() => upsertOpen.value || secretsOpen.value));
const vaultSecrets = computed(() => secretsQuery.data.value?.secrets ?? []);

function openCreateDialog() {
  errorMessage.value = "";
  upsertError.value = "";
  editingServer.value = null;
  upsertOpen.value = true;
}

function openEditDialog(server: MCPServerItem) {
  if (server.managementState === "external_readonly") return;
  errorMessage.value = "";
  upsertError.value = "";
  detailServerId.value = null;
  editingServer.value = server;
  upsertOpen.value = true;
}

async function handleSubmitUpsert(payload: UpsertMCPServerRequest) {
  upsertError.value = "";
  const ok = await openPlanFlow(
    payload.name,
    () => createUpsertPlanMutation.mutateAsync(payload),
    { keepDialogClosedOnError: true },
  );
  if (ok) {
    upsertOpen.value = false;
  } else {
    upsertError.value = errorMessage.value;
    errorMessage.value = "";
  }
}

// --- Detail Dialog State ---
const detailServerId = shallowRef<string | null>(null);
const detailQuery = useMCPServerDetailQuery(detailServerId);
const activeDetailServer = computed<MCPServerItem | null>(() => {
  if (!detailServerId.value) return null;
  const fetched = detailQuery.data.value;
  if (fetched && fetched.id === detailServerId.value) return fetched;
  return servers.value.find((s) => s.id === detailServerId.value) ?? null;
});

function openDetailDialog(server: MCPServerItem) {
  errorMessage.value = "";
  detailServerId.value = server.id;
}

function effectiveProbeFor(server: MCPServerItem): MCPProbeResult | null {
  return probeResultsById.value[server.id] ?? server.lastProbe ?? null;
}

async function handleProbeServer(server: MCPServerItem) {
  probingIds.value = { ...probingIds.value, [server.id]: true };
  const nextErrors = { ...probeErrorsById.value };
  delete nextErrors[server.id];
  probeErrorsById.value = nextErrors;
  try {
    const result = await probeMutation.mutateAsync({ id: server.id });
    probeResultsById.value = { ...probeResultsById.value, [server.id]: result };
  } catch (err) {
    const nextResults = { ...probeResultsById.value };
    delete nextResults[server.id];
    probeResultsById.value = nextResults;
    probeErrorsById.value = {
      ...probeErrorsById.value,
      [server.id]: formatMcpError(err, copy.value.probe.failedFallback, copy.value),
    };
  } finally {
    const nextProbing = { ...probingIds.value };
    delete nextProbing[server.id];
    probingIds.value = nextProbing;
  }
}

// --- Workspace Actions ---
async function handleRescan() {
  errorMessage.value = "";
  try {
    const res = await scanMutation.mutateAsync();
    flash(copy.value.rescanDone(res.servers.length));
  } catch (err) {
    notice.value = "";
    errorMessage.value = formatMcpError(err, copy.value.scanFailed, copy.value);
  }
}

function triggerAdopt(server: MCPServerItem, options?: {
  sourceHarness?: MCPHarnessKind;
  bindTargets?: MCPHarnessKind[];
}) {
  if (server.managementState === "external_readonly") return;
  detailServerId.value = null;
  if (hasVariantConflict(server)) {
    openDriftAdoptDialog("adopt", server, {
      sourceHarness: options?.sourceHarness ?? null,
      bindTargets: options?.bindTargets ?? [],
    });
    return;
  }
  const payload: MCPAdoptPlanRequest = {};
  if (options?.sourceHarness) payload.sourceHarness = options.sourceHarness;
  if (options?.bindTargets && options.bindTargets.length > 0) {
    payload.bindTargets = options.bindTargets;
  }
  void openPlanFlow(
    server.name,
    () => createAdoptPlanMutation.mutateAsync({ id: server.id, payload }),
    {
      onAdoptConflict: () =>
        openDriftAdoptDialog("adopt", server, {
          sourceHarness: options?.sourceHarness ?? null,
          bindTargets: options?.bindTargets ?? [],
        }),
    },
  );
}

function triggerFix(server: MCPServerItem, harness?: MCPHarnessKind) {
  if (server.managementState === "external_readonly") return;
  detailServerId.value = null;
  const targetHarness = harness ?? server.issues[0]?.harness;
  void openPlanFlow(
    server.name,
    () =>
      createFixPlanMutation.mutateAsync({
        id: server.id,
        payload: targetHarness ? { harness: targetHarness } : {},
      }),
  );
}

function triggerDelete(server: MCPServerItem, scope: "all" | "bindings_only") {
  if (server.managementState === "external_readonly") return;
  detailServerId.value = null;
  void openPlanFlow(
    server.name,
    () => createDeletePlanMutation.mutateAsync({ id: server.id, payload: { scope } }),
  );
}

function handleCapsuleClick(server: MCPServerItem, harness: MCPHarnessKind) {
  const state = resolveHarnessState(server, harness);
  if (state === "readonly_external" || server.managementState === "external_readonly") {
    return;
  }
  if (state === "broken_path") {
    triggerFix(server, harness);
    return;
  }
  if (!isServerAdopted(server)) {
    openDriftAdoptDialog("adopt", server, {
      sourceHarness: state === "unmanaged" ? harness : null,
      bindTargets: state === "disabled" ? [harness] : [],
      guidance: copy.value.driftAdopt.adoptGuidance,
    });
    return;
  }
  if (state === "synced") {
    void openPlanFlow(server.name, () =>
      createUnbindPlanMutation.mutateAsync({ id: server.id, payload: { harnesses: [harness] } }),
    );
    return;
  }
  if (state === "drifted") {
    openDriftAdoptDialog("sync", server, { sourceHarness: harness });
    return;
  }
  // state === "disabled" on adopted server -> bind
  void openPlanFlow(server.name, () =>
    createBindPlanMutation.mutateAsync({ id: server.id, payload: { harnesses: [harness] } }),
  );
}

function capsuleTitle(server: MCPServerItem, harness: MCPHarnessKind): string {
  const label = harnessLabel(harness, copy.value);
  const state = resolveHarnessState(server, harness);
  if (state === "readonly_external") {
    return copy.value.capsuleAction.readonly_external(label, server.readonlyReason);
  }
  if (state === "synced") return copy.value.capsuleAction.synced(label);
  if (state === "drifted") return copy.value.capsuleAction.drifted(label);
  if (state === "unmanaged") return copy.value.capsuleAction.unmanaged(label);
  if (state === "broken_path") return copy.value.capsuleAction.broken_path(label);
  return !isServerAdopted(server)
    ? copy.value.capsuleAction.disabledObserved(label)
    : copy.value.capsuleAction.disabledManaged(label);
}

function capsuleClasses(state: MCPHarnessBindingState): string {
  switch (state) {
    case "synced":
      return "border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent-2)] hover:border-[var(--accent)]";
    case "drifted":
      return "border-[color-mix(in_srgb,var(--warning)_50%,var(--border))] bg-[var(--warning-soft)] text-[var(--warning)] hover:border-[var(--warning)]";
    case "unmanaged":
      return "border-dashed border-[var(--border-strong)] bg-[var(--panel-2)] text-[var(--ink)] hover:border-[var(--accent-line)]";
    case "broken_path":
      return "border-[var(--destructive-line)] bg-[var(--destructive-soft)] text-[var(--destructive)] hover:border-[var(--destructive)]";
    case "readonly_external":
      return "border-[var(--border)] bg-[var(--panel-2)] text-[var(--subtle)] opacity-60 cursor-not-allowed";
    case "disabled":
    default:
      return "border-[var(--border)] bg-[var(--panel-2)] text-[var(--muted)] opacity-75 hover:border-[var(--border-strong)] hover:opacity-100";
  }
}

function managementBadgeVariant(state: MCPServerItem["managementState"]): "success" | "warning" | "default" {
  if (state === "managed") return "success";
  if (state === "drifted") return "warning";
  return "default";
}

function transportTooltip(transport: string): string {
  return transport === "http"
    ? copy.value.transportTooltip.http
    : copy.value.transportTooltip.stdio;
}

const filterTabs = computed<readonly { id: FilterKind; label: string }[]>(() => [
  { id: "all", label: copy.value.filters.all(counts.value.all) },
  { id: "managed", label: copy.value.filters.managed(counts.value.managed) },
  { id: "observed", label: copy.value.filters.observed(counts.value.observed) },
  { id: "drifted", label: copy.value.filters.drifted(counts.value.drifted) },
  { id: "issues", label: copy.value.filters.issues(counts.value.issues) },
  { id: "external_readonly", label: copy.value.filters.external_readonly(counts.value.external_readonly) },
]);

const listLoadError = computed(() => {
  const err = serversQuery.error.value;
  return err ? formatMcpError(err, copy.value.loadFailed, copy.value) : "";
});
</script>

<template>
  <div class="grid w-full min-w-0 grid-cols-[minmax(0,1fr)] gap-5">
    <!-- Header -->
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-4 max-[680px]:grid-cols-1">
      <div class="min-w-0">
        <h1 class="text-2xl font-[760] tracking-[-.03em] text-[var(--ink)]">{{ copy.title }}</h1>
        <p class="mt-1.5 text-sm text-[var(--muted)]">{{ copy.subtitle }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="outline" @click="secretsOpen = true">
          <KeyRound class="size-3.5" aria-hidden="true" />
          {{ copy.secrets.openButton }}
        </Button>
        <Button :loading="scanMutation.isPending.value" @click="handleRescan">
          <RefreshCw class="size-3.5" aria-hidden="true" />
          {{ scanMutation.isPending.value ? copy.rescanning : copy.rescan }}
        </Button>
        <Button variant="primary" @click="openCreateDialog">
          <Plus class="size-3.5" aria-hidden="true" />
          {{ copy.addMcp }}
        </Button>
      </div>
    </div>

    <!-- Status Notice -->
    <div
      v-if="notice"
      role="status"
      class="rounded-[var(--radius-md)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-4 py-2.5 text-sm text-[var(--ink)]"
    >
      {{ notice }}
    </div>

    <!-- Page-Level Error Alert -->
    <div
      v-if="errorMessage || listLoadError"
      role="alert"
      class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-2.5 text-sm text-[var(--destructive)]"
    >
      <span class="min-w-0 break-words">{{ errorMessage || listLoadError }}</span>
      <Button v-if="errorMessage" size="sm" variant="ghost" @click="errorMessage = ''">
        {{ copy.dismiss }}
      </Button>
    </div>

    <!-- Summary Badges & Controls -->
    <div class="grid min-w-0 gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <Badge variant="success">{{ copy.summary.managed(counts.managed) }}</Badge>
        <Badge v-if="counts.observed > 0" variant="default">{{ copy.summary.observed(counts.observed) }}</Badge>
        <Badge v-if="counts.drifted > 0" variant="warning">{{ copy.summary.drifted(counts.drifted) }}</Badge>
        <Badge v-if="counts.issues > 0" variant="warning">{{ copy.summary.issues(counts.issues) }}</Badge>
        <Badge v-if="counts.external_readonly > 0" variant="default">
          <Lock class="size-3" aria-hidden="true" />
          {{ copy.summary.readonly(counts.external_readonly) }}
        </Badge>
        <Badge variant="default">{{ copy.summary.redactedProtection }}</Badge>
      </div>

      <div class="flex min-w-0 flex-wrap items-center justify-between gap-3">
        <div
          class="flex max-w-full flex-wrap items-center gap-1 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-1"
          role="group"
        >
          <Button
            v-for="tab in filterTabs"
            :key="tab.id"
            size="sm"
            variant="ghost"
            :aria-pressed="filter === tab.id"
            :class="filter === tab.id ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'"
            @click="filter = tab.id"
          >
            {{ tab.label }}
          </Button>
        </div>

        <label class="relative min-w-[220px] flex-1 max-w-[320px] max-[680px]:max-w-none max-[680px]:min-w-full">
          <Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-[var(--subtle)]" aria-hidden="true" />
          <Input
            v-model="searchQuery"
            class="min-h-9 bg-[var(--panel)] pr-3 pl-9 text-xs"
            :placeholder="copy.searchPlaceholder"
            :aria-label="copy.searchPlaceholder"
          />
        </label>
      </div>
    </div>

    <!-- Server List -->
    <section class="min-w-0 overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div v-if="serversQuery.isPending.value" class="p-8 text-center text-sm text-[var(--muted)]">
        {{ copy.loading }}
      </div>
      <div v-else-if="filteredServers.length === 0" class="p-8 text-center text-sm text-[var(--muted)]">
        {{ copy.empty }}
      </div>
      <div v-else class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 p-2.5">
        <article
          v-for="srv in filteredServers"
          :key="srv.id"
          class="flex min-w-0 items-start gap-3.5 rounded-[var(--radius-sm)] border border-transparent px-3.5 py-3 transition-colors hover:border-[var(--border)] hover:bg-[var(--panel-2)] max-[780px]:flex-wrap"
        >
          <!-- Icon Tile -->
          <div
            class="grid size-9 shrink-0 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[11px] font-bold"
            :class="
              srv.managementState === 'external_readonly'
                ? 'text-[var(--subtle)]'
                : srv.health === 'broken_path' || srv.managementState === 'drifted'
                  ? 'text-[var(--warning)]'
                  : 'text-[var(--accent)]'
            "
          >
            <Lock v-if="srv.managementState === 'external_readonly'" class="size-4" aria-hidden="true" />
            <span v-else>MCP</span>
          </div>

          <!-- Content -->
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-1.5">
              <strong class="text-sm text-[var(--ink)]">{{ srv.name }}</strong>

              <Badge :variant="managementBadgeVariant(srv.managementState)">
                <Lock v-if="srv.managementState === 'external_readonly'" class="size-3" aria-hidden="true" />
                {{ copy.managementState[srv.managementState] }}
              </Badge>

              <Badge v-if="srv.health === 'broken_path'" variant="warning">
                <AlertTriangle class="size-3" aria-hidden="true" />
                {{ copy.health.broken_path }}
              </Badge>

              <Badge v-if="srv.health === 'probe_failed'" variant="destructive">
                <AlertTriangle class="size-3" aria-hidden="true" />
                {{ copy.health.probe_failed }}
              </Badge>

              <Badge v-if="srv.secretRefs && srv.secretRefs.length > 0" variant="default">
                <KeyRound class="size-3" aria-hidden="true" />
                {{ copy.probe.secretRefsBadge(srv.secretRefs.length) }}
              </Badge>

              <span v-if="srv.sourceLabel" class="group/tip relative inline-flex">
                <Badge
                  :variant="srv.sourceType === 'npx_cache' || srv.sourceType === 'external_app' ? 'warning' : 'default'"
                >
                  {{ srv.sourceLabel }}
                </Badge>
                <span
                  v-if="srv.sourceDetail"
                  class="pointer-events-none absolute top-full left-1/2 z-30 mt-1.5 -translate-x-1/2 whitespace-nowrap rounded-md border border-[var(--border-strong)] bg-[var(--panel-3)] px-2.5 py-1 text-[11px] font-normal text-[var(--ink)] opacity-0 shadow-lg transition-opacity duration-100 group-hover/tip:opacity-100"
                >
                  {{ srv.sourceDetail }}
                </span>
              </span>

              <span class="group/tip relative inline-flex">
                <Badge variant="default">{{ srv.transport }}</Badge>
                <span
                  class="pointer-events-none absolute top-full left-1/2 z-30 mt-1.5 -translate-x-1/2 whitespace-nowrap rounded-md border border-[var(--border-strong)] bg-[var(--panel-3)] px-2.5 py-1 text-[11px] font-normal text-[var(--ink)] opacity-0 shadow-lg transition-opacity duration-100 group-hover/tip:opacity-100"
                >
                  {{ transportTooltip(srv.transport) }}
                </span>
              </span>

              <Badge v-if="formatRedactionLabel(srv, copy)" variant="default">
                {{ formatRedactionLabel(srv, copy) }}
              </Badge>
            </div>

            <!-- Redacted Command / URL -->
            <div class="mt-1 truncate font-[var(--font-mono)] text-xs text-[var(--muted)]" :title="formatCommandLine(srv)">
              {{ formatCommandLine(srv) }}
            </div>

            <!-- Readonly Reason -->
            <div
              v-if="srv.managementState === 'external_readonly'"
              class="mt-1 flex items-start gap-1.5 text-xs text-[var(--subtle)]"
            >
              <Lock class="mt-0.5 size-3 shrink-0 text-[var(--warning)]" aria-hidden="true" />
              <span>{{ srv.readonlyReason || copy.readonlyBanner.defaultReason }}</span>
            </div>

            <!-- Broken Path Issue -->
            <div v-if="srv.issues.length > 0" class="mt-1 text-xs text-[var(--warning)]">
              {{ srv.issues[0]?.reason }}
            </div>

            <!-- 6-Harness Interactive Capsules -->
            <div class="mt-2.5 flex flex-wrap gap-1.5">
              <Button
                v-for="hid in MCP_HARNESS_IDS"
                :key="hid"
                size="sm"
                variant="outline"
                class="min-h-7 gap-1 px-2 py-0.5 font-[var(--font-mono)] text-[11px]"
                :class="capsuleClasses(resolveHarnessState(srv, hid))"
                :data-harness="hid"
                :data-binding-state="resolveHarnessState(srv, hid)"
                :disabled="resolveHarnessState(srv, hid) === 'readonly_external' || isPlanBusy"
                :aria-label="capsuleTitle(srv, hid)"
                :title="capsuleTitle(srv, hid)"
                @click="handleCapsuleClick(srv, hid)"
              >
                <Check
                  v-if="resolveHarnessState(srv, hid) === 'synced'"
                  class="size-3 shrink-0"
                  aria-hidden="true"
                />
                <AlertTriangle
                  v-else-if="resolveHarnessState(srv, hid) === 'drifted'"
                  class="size-3 shrink-0"
                  aria-hidden="true"
                />
                <Eye
                  v-else-if="resolveHarnessState(srv, hid) === 'unmanaged'"
                  class="size-3 shrink-0"
                  aria-hidden="true"
                />
                <Wrench
                  v-else-if="resolveHarnessState(srv, hid) === 'broken_path'"
                  class="size-3 shrink-0"
                  aria-hidden="true"
                />
                <Lock
                  v-else-if="resolveHarnessState(srv, hid) === 'readonly_external'"
                  class="size-3 shrink-0"
                  aria-hidden="true"
                />
                <Circle
                  v-else
                  class="size-2.5 shrink-0 opacity-60"
                  aria-hidden="true"
                />
                <span>{{ harnessLabel(hid, copy) }}</span>
              </Button>
            </div>

            <!-- Inline Protocol Probe Result / Error -->
            <div v-if="effectiveProbeFor(srv) || probeErrorsById[srv.id]" class="mt-2.5">
              <McpProbeResultPanel
                :result="effectiveProbeFor(srv)"
                :error="probeErrorsById[srv.id] ?? ''"
              />
            </div>
          </div>

          <!-- Row Actions -->
          <div class="flex shrink-0 flex-wrap items-center gap-1.5 max-[780px]:w-full max-[780px]:justify-end">
            <Button
              size="sm"
              variant="outline"
              :loading="Boolean(probingIds[srv.id])"
              @click="handleProbeServer(srv)"
            >
              <Activity class="size-3.5" aria-hidden="true" />
              {{ probingIds[srv.id] ? copy.probe.probing : copy.probe.button }}
            </Button>
            <template v-if="srv.managementState !== 'external_readonly'">
              <Button
                v-if="srv.managementState === 'observed'"
                size="sm"
                variant="primary"
                :disabled="isPlanBusy"
                @click="triggerAdopt(srv)"
              >
                {{ copy.actions.adopt }}
              </Button>
              <Button
                v-if="isUnadoptedDrifted(srv)"
                size="sm"
                variant="primary"
                :disabled="isPlanBusy"
                @click="openDriftAdoptDialog('adopt', srv)"
              >
                <GitCompare class="size-3.5" aria-hidden="true" />
                {{ copy.actions.chooseSourceAdopt }}
              </Button>
              <Button
                v-else-if="srv.managementState === 'drifted'"
                size="sm"
                variant="primary"
                :disabled="isPlanBusy"
                @click="openDriftAdoptDialog('sync', srv)"
              >
                <GitCompare class="size-3.5" aria-hidden="true" />
                {{ copy.actions.resolveDrift }}
              </Button>
              <Button
                v-if="srv.issues.length > 0"
                size="sm"
                variant="primary"
                :disabled="isPlanBusy"
                @click="triggerFix(srv)"
              >
                <Wrench class="size-3.5" aria-hidden="true" />
                {{ copy.actions.fixPath }}
              </Button>
            </template>

            <Button size="sm" @click="openDetailDialog(srv)">
              {{ copy.actions.details }}
            </Button>

            <template v-if="srv.managementState !== 'external_readonly'">
              <Button size="sm" variant="outline" :disabled="isPlanBusy" @click="openEditDialog(srv)">
                <Pencil class="size-3.5" aria-hidden="true" />
                {{ copy.actions.edit }}
              </Button>
              <Button size="sm" variant="destructive" :disabled="isPlanBusy" @click="triggerDelete(srv, 'all')">
                <Trash2 class="size-3.5" aria-hidden="true" />
                {{ copy.actions.delete }}
              </Button>
            </template>
          </div>
        </article>
      </div>
    </section>

    <!-- Plan Diff Preview & Confirm Dialog -->
    <McpPlanPreviewDialog
      :open="planDialogOpen"
      :plan="activePlan"
      :server-name="planServerName"
      :loading="planLoading"
      :applying="applyPlanMutation.isPending.value"
      :error="planError"
      :can-retry="lastPlanFactory !== null"
      @update:open="handlePlanDialogOpen"
      @confirm="handleConfirmApply"
      @retry="handleRetryPlan"
    />

    <!-- Multi-Harness Drift / Adopt Source Dialog -->
    <McpDriftAdoptDialog
      :open="driftAdoptOpen"
      :mode="driftAdoptMode"
      :server="driftAdoptServer"
      :initial-source-harness="driftAdoptSource"
      :initial-bind-targets="driftAdoptBindTargets"
      :guidance="driftAdoptGuidance"
      :pending="createAdoptPlanMutation.isPending.value || createSyncPlanMutation.isPending.value"
      :error="driftAdoptError"
      @update:open="driftAdoptOpen = $event"
      @submit-adopt="handleSubmitAdopt"
      @submit-sync="handleSubmitSync"
    />

    <!-- Create / Edit MCP Dialog -->
    <McpUpsertDialog
      :open="upsertOpen"
      :editing-server="editingServer"
      :available-secrets="vaultSecrets"
      :pending="createUpsertPlanMutation.isPending.value"
      :error="upsertError"
      @update:open="upsertOpen = $event"
      @submit="handleSubmitUpsert"
      @open-secrets="secretsOpen = true"
    />

    <!-- Detail Dialog -->
    <McpDetailDialog
      :open="detailServerId !== null"
      :server="activeDetailServer"
      :probe-result="activeDetailServer ? effectiveProbeFor(activeDetailServer) : null"
      :probing="Boolean(activeDetailServer && probingIds[activeDetailServer.id])"
      :probe-error="activeDetailServer ? (probeErrorsById[activeDetailServer.id] ?? '') : ''"
      :loading="detailQuery.isPending.value"
      :busy="isPlanBusy"
      @update:open="detailServerId = $event ? detailServerId : null"
      @probe="handleProbeServer"
      @edit="openEditDialog"
      @adopt="triggerAdopt"
      @sync="openDriftAdoptDialog(isUnadoptedDrifted($event) ? 'adopt' : 'sync', $event)"
      @fix="triggerFix"
      @delete-bindings="triggerDelete($event, 'bindings_only')"
      @delete-all="triggerDelete($event, 'all')"
    />

    <!-- Secret Vault Dialog -->
    <McpSecretsDialog
      :open="secretsOpen"
      @update:open="secretsOpen = $event"
    />
  </div>
</template>
