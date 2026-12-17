<template>
  <div class="mx-auto grid gap-5">
    <!-- Top Header + Primary Actions -->
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-4 max-[680px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[.12em] text-[var(--accent)] uppercase">{{ copy.eyebrow }}</div>
        <h1 class="mt-1.5 text-2xl leading-[1.1] font-[760] tracking-[-.03em] text-[var(--ink)]">{{ copy.title }}</h1>
        <p class="mt-1.5 max-w-[72ch] text-sm text-[var(--muted)]">{{ copy.description }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5 max-[680px]:justify-start">
        <Button :loading="isScanning" @click="scanLocal">
          <RefreshCw v-if="!isScanning" class="size-3.5" aria-hidden="true" />
          {{ isScanning ? copy.actions.scanning : copy.actions.scanLocal }}
        </Button>
        <Button as-child><RouterLink to="/tools">{{ copy.actions.installTools }}</RouterLink></Button>
        <Button as-child><RouterLink :to="{ path: '/marketplace', query: { kind: 'skills' } }">{{ copy.actions.exploreMarketplace }}</RouterLink></Button>
        <Button v-if="pendingSkills > 0" as-child variant="primary">
          <RouterLink :to="{ path: '/assets', query: { kind: 'skills', state: 'review' } }">{{ copy.actions.reviewPending(pendingSkills) }}</RouterLink>
        </Button>
      </div>
    </div>

    <!-- Unified Core & Extension Asset Metric Cards -->
    <section class="grid grid-cols-4 gap-3.5 max-[1080px]:grid-cols-2 max-[680px]:grid-cols-1" :aria-label="copy.stats.summaryAria">
      <RouterLink
        v-for="card in metricCards"
        :key="card.key"
        :to="card.to"
        class="grid gap-2 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-4 transition-colors duration-150 hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]"
      >
        <div class="flex items-center justify-between gap-2 text-xs font-semibold text-[var(--muted)]">
          <span>{{ card.label }}</span>
          <Badge :variant="card.badgeVariant">{{ card.badge }}</Badge>
        </div>
        <div class="font-[var(--font-mono)] text-3xl leading-none font-extrabold tracking-[-.04em] text-[var(--ink)] tabular-nums">{{ card.value }}</div>
        <div class="text-xs text-[var(--subtle)]">{{ card.foot }}</div>
      </RouterLink>
    </section>

    <!-- Lower Two-Column Layout -->
    <div class="grid grid-cols-[minmax(0,1.15fr)_minmax(300px,.85fr)] items-start gap-4 max-[1020px]:grid-cols-1">
      <!-- Left: Pending Items + Quick Actions + Recent Operations -->
      <div class="grid gap-4">
        <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
          <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
            <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.todo.title }}</h2>
            <Badge :variant="todoItems.length > 0 ? 'warning' : 'success'">
              {{ todoItems.length > 0 ? copy.todo.badgeCount(todoItems.length) : copy.todo.allClearBadge }}
            </Badge>
          </div>
          <div class="grid gap-1.5 p-2.5">
            <template v-if="todoItems.length > 0">
              <RouterLink
                v-for="item in todoItems"
                :key="item.key"
                :to="item.to"
                class="flex items-center gap-3 rounded-[var(--radius-sm)] px-3 py-2.5 transition-colors hover:bg-[var(--panel-2)]"
              >
                <div
                  class="grid size-9 shrink-0 place-items-center rounded-[var(--radius-sm)] font-[var(--font-mono)] text-sm font-bold"
                  :class="item.tone === 'warning' ? 'bg-[var(--warning-soft)] text-[var(--warning)]' : 'bg-[var(--accent-soft)] text-[var(--accent)]'"
                >
                  {{ item.count }}
                </div>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-semibold text-[var(--ink)]">{{ item.title }}</div>
                  <div class="mt-0.5 truncate text-xs text-[var(--muted)]">{{ item.desc }}</div>
                </div>
                <Button as="span" size="sm">{{ item.btn }}</Button>
              </RouterLink>
            </template>
            <div v-else class="px-3 py-6 text-center text-xs text-[var(--muted)]">{{ copy.todo.allClearText }}</div>
          </div>
        </section>

        <!-- Quick Actions -->
        <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]" :aria-label="copy.quickActions.title">
          <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
            <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.quickActions.title }}</h2>
            <span class="text-xs text-[var(--subtle)]">{{ copy.quickActions.subtitle }}</span>
          </div>
          <div class="grid grid-cols-2 gap-2 p-3 max-[680px]:grid-cols-1">
            <Button
              variant="ghost"
              :disabled="isScanning"
              class="flex h-auto w-full items-center justify-start gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2.5 text-left font-normal transition-colors hover:border-[var(--border-strong)] hover:bg-[var(--panel-3)] disabled:opacity-60"
              @click="scanLocal"
            >
              <div class="grid size-8 shrink-0 place-items-center rounded-[var(--radius-sm)] bg-[var(--accent-soft)] text-[var(--accent)]">
                <RefreshCw class="size-4" :class="{ 'animate-spin': isScanning }" aria-hidden="true" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-semibold text-[var(--ink)]">{{ isScanning ? copy.actions.scanning : copy.quickActions.scanLocal }}</div>
                <div class="mt-0.5 truncate text-xs text-[var(--muted)]">{{ copy.quickActions.scanLocalDesc }}</div>
              </div>
            </Button>

            <RouterLink
              v-for="action in quickActionLinks"
              :key="action.key"
              :to="action.to"
              class="flex items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2.5 transition-colors hover:border-[var(--border-strong)] hover:bg-[var(--panel-3)]"
            >
              <div class="grid size-8 shrink-0 place-items-center rounded-[var(--radius-sm)] bg-[var(--panel)] text-[var(--accent)]">
                <component :is="action.icon" class="size-4" aria-hidden="true" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-semibold text-[var(--ink)]">{{ action.label }}</div>
                <div class="mt-0.5 truncate text-xs text-[var(--muted)]">{{ action.desc }}</div>
              </div>
            </RouterLink>
          </div>
        </section>

        <!-- Recent Operations -->
        <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
          <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
            <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.recentLogs.title }}</h2>
            <Button as-child size="sm"><RouterLink to="/logs">{{ copy.actions.viewAll }}</RouterLink></Button>
          </div>
          <div class="grid gap-1 p-2.5">
            <template v-if="recentOperations.length > 0">
              <RouterLink
                v-for="op in recentOperations"
                :key="op.key"
                to="/logs"
                class="flex items-center justify-between gap-3 rounded-[var(--radius-sm)] px-3 py-2 transition-colors hover:bg-[var(--panel-2)]"
              >
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="truncate text-sm font-semibold text-[var(--ink)]">{{ op.actionLabel }} · {{ op.targetName }}</span>
                    <Badge variant="default">{{ op.typeLabel }}</Badge>
                  </div>
                  <div class="mt-0.5 font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ op.time }}</div>
                </div>
                <Badge :variant="op.statusVariant">{{ op.statusLabel }}</Badge>
              </RouterLink>
            </template>
            <div v-else class="px-3 py-6 text-center text-xs text-[var(--muted)]">{{ copy.recentLogs.empty }}</div>
          </div>
        </section>
      </div>

      <!-- Right: Local AI Tools + Local Service Status -->
      <div class="grid gap-4">
        <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
          <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
            <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.localTools.title }}</h2>
            <Button as-child size="sm"><RouterLink to="/tools">{{ copy.actions.manageAll }}</RouterLink></Button>
          </div>
          <div class="grid gap-1.5 p-2.5">
            <template v-if="tools.length > 0">
              <RouterLink
                v-for="tool in tools"
                :key="tool.definition.id"
                to="/tools"
                class="flex items-center gap-3 rounded-[var(--radius-sm)] px-3 py-2.5 transition-colors hover:bg-[var(--panel-2)]"
              >
                <div
                  class="grid size-8 shrink-0 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[11px] font-bold text-[var(--accent)]"
                  :class="{ 'opacity-45': tool.installState !== 'installed' }"
                >
                  {{ tool.definition.name.slice(0, 2).toUpperCase() }}
                </div>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-semibold text-[var(--ink)]">{{ tool.definition.name }}</div>
                  <div class="mt-0.5 truncate font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
                    {{ tool.currentVersion ? `v${tool.currentVersion}` : copy.localTools.noVersion }}<template v-if="isToolUpdatable(tool)"> → v{{ tool.latestVersion }}</template>
                  </div>
                </div>
                <Badge :variant="isToolUpdatable(tool) ? 'warning' : tool.installState === 'installed' ? 'success' : 'default'">
                  {{ isToolUpdatable(tool) ? copy.localTools.updatable : tool.installState === 'installed' ? copy.localTools.installed : copy.localTools.notInstalled }}
                </Badge>
              </RouterLink>
            </template>
            <div v-else class="grid gap-1 px-3 py-6 text-center">
              <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.localTools.emptyTitle }}</div>
              <div class="text-xs text-[var(--muted)]">{{ copy.localTools.emptyDesc }}</div>
            </div>
          </div>
        </section>

        <!-- Local Service Status -->
        <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]" :aria-label="copy.serviceStatus.title">
          <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
            <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.serviceStatus.title }}</h2>
            <Badge :variant="serviceRunning ? 'success' : 'destructive'">
              {{ serviceRunning ? copy.serviceStatus.running : copy.serviceStatus.offline }}
            </Badge>
          </div>
          <dl class="grid divide-y divide-[var(--border)] px-4 py-1 text-xs">
            <div class="flex items-center justify-between gap-3 py-2.5">
              <dt class="text-[var(--muted)]">{{ copy.serviceStatus.serviceLabel }}</dt>
              <dd class="font-semibold text-[var(--ink)]">{{ serviceRunning ? copy.serviceStatus.running : copy.serviceStatus.offline }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-2.5">
              <dt class="text-[var(--muted)]">{{ copy.serviceStatus.versionLabel }}</dt>
              <dd class="font-[var(--font-mono)] text-[var(--ink)]">{{ serviceVersion }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-2.5">
              <dt class="text-[var(--muted)]">{{ copy.serviceStatus.addressLabel }}</dt>
              <dd class="truncate font-[var(--font-mono)] text-[var(--ink)]">{{ serviceAddress }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-2.5">
              <dt class="text-[var(--muted)]">{{ copy.serviceStatus.inventoryLabel }}</dt>
              <dd>
                <Badge :variant="inventoryHealthy ? 'success' : 'warning'">
                  {{ inventoryStatusLabel }}
                </Badge>
              </dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-2.5">
              <dt class="text-[var(--muted)]">{{ copy.serviceStatus.recentScanLabel }}</dt>
              <dd class="font-[var(--font-mono)] text-[var(--ink)]">{{ recentScanLabel }}</dd>
            </div>
          </dl>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { BookOpen, Plug, RefreshCw, ShieldAlert, Store, Terminal, Wrench } from "lucide-vue-next";
import { computed, shallowRef } from "vue";
import { RouterLink } from "vue-router";

import { queryKeys } from "@/api/queryKeys";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useScanSkillsMutation, useSkillsQuery } from "@/features/assets/skills/queries";
import { useLogsCopy } from "@/features/logs/i18n";
import { usePluginOperationsQuery, useSkillOperationsQuery, useToolOperationsQuery } from "@/features/logs/queries";
import { usePluginsQuery, useScanPluginsMutation } from "@/features/plugins/queries";
import { useScanToolsMutation, useToolsQuery } from "@/features/tools/queries";
import type { ToolSnapshot } from "@/features/tools/types";

import { getOverview, type OverviewQueueKind } from "../api";
import { useOverviewCopy } from "../i18n";

const queryClient = useQueryClient();
const overviewQuery = useQuery({ queryKey: queryKeys.overview.all, queryFn: getOverview });
const pluginsQuery = usePluginsQuery();
const toolsQuery = useToolsQuery();
const skillsQuery = useSkillsQuery("managed");
const skillOpsQuery = useSkillOperationsQuery();
const toolOpsQuery = useToolOperationsQuery();
const pluginOpsQuery = usePluginOperationsQuery();
const scanSkillsMutation = useScanSkillsMutation();
const scanToolsMutation = useScanToolsMutation();
const scanPluginsMutation = useScanPluginsMutation();

const copy = useOverviewCopy();
const logsCopy = useLogsCopy();
const isScanning = shallowRef(false);

const overview = computed(() => overviewQuery.data.value);
const plugins = computed(() => pluginsQuery.data.value?.plugins ?? []);
const tools = computed(() => toolsQuery.data.value?.tools ?? []);

function isToolUpdatable(tool: ToolSnapshot): boolean {
  if (tool.updateState === "available") return true;
  return Boolean(tool.installState === "installed" && tool.latestVersion && tool.currentVersion && tool.latestVersion !== tool.currentVersion);
}

async function scanLocal() {
  if (isScanning.value) return;
  isScanning.value = true;
  try {
    await Promise.allSettled([
      scanSkillsMutation.mutateAsync(undefined),
      scanToolsMutation.mutateAsync(undefined),
      scanPluginsMutation.mutateAsync(undefined),
    ]);
    await queryClient.invalidateQueries({ queryKey: queryKeys.overview.all });
  } finally {
    isScanning.value = false;
  }
}

const inUseSkills = computed(() => overview.value?.summary.skills.inUse ?? 0);
const pendingSkills = computed(() => overview.value?.summary.skills.needsReview ?? 0);
const totalSkills = computed(() => overview.value?.summary.skills.total ?? inUseSkills.value + pendingSkills.value);

const mcpHealthy = computed(() => overview.value?.summary.mcpServers.inUse ?? 0);
const mcpIssues = computed(() => overview.value?.summary.mcpServers.needsReview ?? 0);
const mcpTotal = computed(() => overview.value?.summary.mcpServers.total ?? mcpHealthy.value + mcpIssues.value);

const commandsSynced = computed(() => overview.value?.summary.slashCommands.inUse ?? 0);
const commandsDrifted = computed(() => overview.value?.summary.slashCommands.needsReview ?? 0);
const commandsTotal = computed(() => overview.value?.summary.slashCommands.total ?? commandsSynced.value + commandsDrifted.value);

const rulesActive = computed(() => overview.value?.summary.rules?.inUse ?? 0);
const rulesNeedsSync = computed(() => overview.value?.summary.rules?.needsReview ?? 0);
const rulesTotal = computed(() => overview.value?.summary.rules?.total ?? 0);

const hooksHealthy = computed(() => overview.value?.summary.hooks?.inUse ?? 0);
const hooksZombie = computed(() => overview.value?.summary.hooks?.needsReview ?? 0);
const hooksTotal = computed(() => overview.value?.summary.hooks?.total ?? hooksHealthy.value + hooksZombie.value);

const pluginsSummary = computed(() => {
  const fromOverview = overview.value?.summary.plugins;
  if (fromOverview) {
    return fromOverview;
  }
  const attention = plugins.value.filter((p) => p.updateState === "update_available").length;
  return { total: plugins.value.length, inUse: plugins.value.length, needsReview: attention };
});

const installedTools = computed(() => {
  if (tools.value.length > 0) {
    return tools.value.filter((t) => t.installState === "installed").length;
  }
  return overview.value?.summary.harnessRoots ?? 0;
});
const totalTools = computed(() => (tools.value.length > 0 ? tools.value.length : (overview.value?.harnesses.length ?? 0)));
const updatableTools = computed(() => tools.value.filter(isToolUpdatable).length);

const queueCounts = computed(() => {
  const map = new Map<OverviewQueueKind, number>();
  for (const queue of overview.value?.queues ?? []) {
    map.set(queue.kind, queue.count);
  }
  return map;
});

function queueCount(kind: OverviewQueueKind, fallback: number): number {
  return queueCounts.value.get(kind) ?? fallback;
}

const skillNameMap = computed(() => {
  const map = new Map<string, string>();
  for (const group of skillsQuery.data.value?.sourceGroups ?? []) {
    for (const s of group.skills ?? []) map.set(s.id, s.name);
  }
  return map;
});

const totalOperationsCount = computed(
  () =>
    (skillOpsQuery.data.value?.operations?.length ?? 0)
    + (toolOpsQuery.data.value?.operations?.length ?? 0)
    + (pluginOpsQuery.data.value?.operations?.length ?? 0),
);

const metricCards = computed(() => [
  {
    key: "skills",
    to: { path: "/assets", query: { kind: "skills" } },
    label: copy.value.stats.skillsLabel,
    badge: pendingSkills.value > 0 ? copy.value.stats.skillsPending(pendingSkills.value) : copy.value.stats.skillsSynced,
    badgeVariant: (pendingSkills.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: inUseSkills.value,
    foot: copy.value.stats.skillsFoot(totalSkills.value),
  },
  {
    key: "plugins",
    to: "/plugins",
    label: copy.value.stats.pluginsLabel,
    badge: pluginsSummary.value.needsReview > 0 ? copy.value.stats.pluginsAttention(pluginsSummary.value.needsReview) : copy.value.stats.pluginsInstalled,
    badgeVariant: (pluginsSummary.value.needsReview > 0 ? "warning" : "default") as "warning" | "success" | "default",
    value: pluginsSummary.value.inUse,
    foot: copy.value.stats.pluginsFoot(pluginsSummary.value.total, pluginsSummary.value.needsReview),
  },
  {
    key: "mcp",
    to: { path: "/assets", query: { kind: "mcp" } },
    label: copy.value.stats.mcpLabel,
    badge: mcpIssues.value > 0 ? copy.value.stats.mcpIssues(mcpIssues.value) : copy.value.stats.mcpHealthy,
    badgeVariant: (mcpIssues.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: mcpHealthy.value,
    foot: copy.value.stats.mcpFoot(mcpTotal.value),
  },
  {
    key: "commands",
    to: { path: "/assets", query: { kind: "slash-commands" } },
    label: copy.value.stats.commandsLabel,
    badge: commandsDrifted.value > 0 ? copy.value.stats.commandsDrifted(commandsDrifted.value) : copy.value.stats.commandsSynced,
    badgeVariant: (commandsDrifted.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: commandsSynced.value,
    foot: copy.value.stats.commandsFoot(commandsTotal.value),
  },
  {
    key: "rules",
    to: "/rules",
    label: copy.value.stats.rulesLabel,
    badge: rulesNeedsSync.value > 0 ? copy.value.stats.rulesNeedsSync(rulesNeedsSync.value) : copy.value.stats.rulesSynced,
    badgeVariant: (rulesNeedsSync.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: rulesActive.value,
    foot: copy.value.stats.rulesFoot(rulesTotal.value),
  },
  {
    key: "hooks",
    to: "/hooks",
    label: copy.value.stats.hooksLabel,
    badge: hooksZombie.value > 0 ? copy.value.stats.hooksZombie(hooksZombie.value) : copy.value.stats.hooksHealthy,
    badgeVariant: (hooksZombie.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: hooksHealthy.value,
    foot: copy.value.stats.hooksFoot(hooksTotal.value),
  },
  {
    key: "tools",
    to: "/tools",
    label: copy.value.stats.toolsLabel,
    badge: updatableTools.value > 0 ? copy.value.stats.pluginsUpdatable(updatableTools.value) : copy.value.stats.toolsDetected,
    badgeVariant: (updatableTools.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: installedTools.value,
    foot: copy.value.stats.toolsFoot(totalTools.value),
  },
  {
    key: "logs",
    to: "/logs",
    label: copy.value.stats.logsLabel,
    badge: copy.value.stats.logsBadge,
    badgeVariant: "default" as const,
    value: totalOperationsCount.value,
    foot: copy.value.stats.logsFoot,
  },
]);

const todoItems = computed(() => {
  const items: Array<{ key: string; count: number; tone: "warning" | "accent"; title: string; desc: string; btn: string; to: string | Record<string, unknown> }> = [];
  const pendingSkillCount = queueCount("skill", pendingSkills.value);
  const pendingMcpCount = queueCount("mcp", mcpIssues.value);
  const pendingCommandCount = queueCount("slash_command", commandsDrifted.value);
  const pendingHookCount = queueCount("hook", hooksZombie.value);
  const pendingRuleCount = queueCount("rule", rulesNeedsSync.value);
  const pendingToolCount = queueCount("tool", updatableTools.value);
  const pendingPluginCount = queueCount("plugin", pluginsSummary.value.needsReview);

  if (pendingSkillCount > 0) {
    items.push({
      key: "skills",
      count: pendingSkillCount,
      tone: "warning",
      title: copy.value.todo.skillsTitle,
      desc: copy.value.todo.skillsDesc(pendingSkillCount),
      btn: copy.value.actions.goHandle,
      to: { path: "/assets", query: { kind: "skills", state: "review" } },
    });
  }
  if (pendingMcpCount > 0) {
    items.push({
      key: "mcp",
      count: pendingMcpCount,
      tone: "warning",
      title: copy.value.todo.mcpTitle,
      desc: copy.value.todo.mcpDesc(pendingMcpCount),
      btn: copy.value.actions.fixIssues,
      to: { path: "/assets", query: { kind: "mcp" } },
    });
  }
  if (pendingCommandCount > 0) {
    items.push({
      key: "slash_command",
      count: pendingCommandCount,
      tone: "warning",
      title: copy.value.todo.commandsTitle,
      desc: copy.value.todo.commandsDesc(pendingCommandCount),
      btn: copy.value.actions.syncNow,
      to: { path: "/assets", query: { kind: "slash-commands" } },
    });
  }
  if (pendingHookCount > 0) {
    items.push({
      key: "hook",
      count: pendingHookCount,
      tone: "warning",
      title: copy.value.todo.hooksTitle,
      desc: copy.value.todo.hooksDesc(pendingHookCount),
      btn: copy.value.actions.cleanHooks,
      to: "/hooks",
    });
  }
  if (pendingRuleCount > 0) {
    items.push({
      key: "rule",
      count: pendingRuleCount,
      tone: "accent",
      title: copy.value.todo.rulesTitle,
      desc: copy.value.todo.rulesDesc(pendingRuleCount),
      btn: copy.value.actions.syncNow,
      to: "/rules",
    });
  }
  if (pendingToolCount > 0) {
    items.push({
      key: "tools",
      count: pendingToolCount,
      tone: "warning",
      title: copy.value.todo.toolsTitle,
      desc: copy.value.todo.toolsDesc(pendingToolCount),
      btn: copy.value.actions.viewUpdates,
      to: "/tools",
    });
  }
  if (pendingPluginCount > 0) {
    items.push({
      key: "plugins",
      count: pendingPluginCount,
      tone: "accent",
      title: copy.value.todo.pluginsTitle,
      desc: copy.value.todo.pluginsDesc(pendingPluginCount),
      btn: copy.value.actions.checkUpdates,
      to: "/plugins",
    });
  }
  return items;
});

const quickActionLinks = computed(() => [
  {
    key: "tools",
    to: "/tools",
    icon: Wrench,
    label: copy.value.quickActions.manageTools,
    desc: copy.value.quickActions.manageToolsDesc,
  },
  {
    key: "marketplace",
    to: { path: "/marketplace", query: { kind: "skills" } },
    icon: Store,
    label: copy.value.quickActions.exploreMarketplace,
    desc: copy.value.quickActions.exploreMarketplaceDesc,
  },
  {
    key: "mcp",
    to: { path: "/assets", query: { kind: "mcp" } },
    icon: Plug,
    label: copy.value.quickActions.viewMcp,
    desc: copy.value.quickActions.viewMcpDesc,
  },
  {
    key: "commands",
    to: { path: "/assets", query: { kind: "slash-commands" } },
    icon: Terminal,
    label: copy.value.quickActions.viewCommands,
    desc: copy.value.quickActions.viewCommandsDesc,
  },
  {
    key: "rules",
    to: "/rules",
    icon: BookOpen,
    label: copy.value.quickActions.viewRules,
    desc: copy.value.quickActions.viewRulesDesc,
  },
  {
    key: "hooks",
    to: "/hooks",
    icon: ShieldAlert,
    label: copy.value.quickActions.viewHooks,
    desc: copy.value.quickActions.viewHooksDesc,
  },
]);

const serviceRunning = computed(() => {
  if (overviewQuery.isError.value) return false;
  return overview.value?.serviceStatus?.running ?? true;
});

const serviceVersion = computed(() => overview.value?.serviceStatus?.version ?? copy.value.serviceStatus.unknownValue);

const serviceAddress = computed(() => {
  if (overview.value?.serviceStatus?.address) {
    return overview.value.serviceStatus.address;
  }
  if (typeof window !== "undefined" && window.location?.origin) {
    return window.location.origin;
  }
  return copy.value.serviceStatus.unknownValue;
});

const degradedModules = computed(() => overview.value?.serviceStatus?.degradedModules ?? []);
const inventoryHealthy = computed(() => overview.value?.serviceStatus?.inventoryHealthy ?? degradedModules.value.length === 0);
const inventoryStatusLabel = computed(() =>
  inventoryHealthy.value
    ? copy.value.serviceStatus.inventoryHealthy
    : copy.value.serviceStatus.inventoryDegraded(degradedModules.value),
);

const recentScanLabel = computed(() => {
  const raw = overview.value?.serviceStatus?.recentScanAt;
  if (!raw) return copy.value.serviceStatus.noScanYet;
  const parsed = new Date(raw);
  return Number.isNaN(parsed.getTime()) ? raw : parsed.toLocaleString();
});

const recentOperations = computed(() => {
  const actionDict = logsCopy.value.action as Record<string, string>;
  const statusDict = logsCopy.value.status as Record<string, string>;
  const rows: Array<{
    key: string;
    actionLabel: string;
    targetName: string;
    typeLabel: string;
    time: string;
    rawTime: string;
    statusLabel: string;
    statusVariant: "success" | "destructive" | "default";
  }> = [];

  for (const op of skillOpsQuery.data.value?.operations ?? []) {
    const rawKind = (op.kind ?? "skill").toLowerCase();
    const isPlugin = Boolean(op.pluginId) || rawKind.startsWith("plugin_");
    const cleanKind = rawKind.replace(/^plugin_/, "");
    const targetName = isPlugin
      ? (op.pluginId ?? op.id.slice(0, 10))
      : ((op.skillId && skillNameMap.value.get(op.skillId)) || (op.skillId ? `Skill (${op.skillId.slice(0, 8)})` : op.id.slice(0, 10)));
    const ok = ["succeeded", "completed", "applied"].includes(op.status.toLowerCase());
    const failed = ["failed", "error"].includes(op.status.toLowerCase());
    rows.push({
      key: `op-${op.id}`,
      actionLabel: actionDict[cleanKind] ?? cleanKind,
      targetName,
      typeLabel: isPlugin ? logsCopy.value.type.plugin : logsCopy.value.type.skill,
      time: op.startedAt ? new Date(op.startedAt).toLocaleString() : "-",
      rawTime: op.startedAt ?? "",
      statusLabel: ok ? statusDict.succeeded : failed ? statusDict.failed : op.status,
      statusVariant: ok ? "success" : failed ? "destructive" : "default",
    });
  }

  for (const op of toolOpsQuery.data.value?.operations ?? []) {
    const ok = op.status === "succeeded";
    const failed = op.status === "failed";
    rows.push({
      key: `tool-${op.id}`,
      actionLabel: actionDict[op.action] ?? op.action,
      targetName: op.beforeSnapshot.definition.name,
      typeLabel: logsCopy.value.type.tool,
      time: op.startedAt ? new Date(op.startedAt).toLocaleString() : "-",
      rawTime: op.startedAt ?? "",
      statusLabel: statusDict[op.status] ?? op.status,
      statusVariant: ok ? "success" : failed ? "destructive" : "default",
    });
  }

  for (const op of pluginOpsQuery.data.value?.operations ?? []) {
    const rawAction = (op.action ?? "plugin").toLowerCase();
    const cleanAction = rawAction.replace(/^plugin_/, "");
    const statusLower = op.status.toLowerCase();
    const ok = ["succeeded", "completed", "applied"].includes(statusLower);
    const failed = ["failed", "error"].includes(statusLower);
    rows.push({
      key: `plugin-${op.id}`,
      actionLabel: actionDict[cleanAction] ?? cleanAction,
      targetName: op.pluginId ?? op.id.slice(0, 10),
      typeLabel: logsCopy.value.type.plugin,
      time: op.startedAt ? new Date(op.startedAt).toLocaleString() : "-",
      rawTime: op.startedAt ?? "",
      statusLabel: ok ? statusDict.succeeded : failed ? statusDict.failed : (statusDict[statusLower] ?? op.status),
      statusVariant: ok ? "success" : failed ? "destructive" : "default",
    });
  }

  return rows.sort((a, b) => b.rawTime.localeCompare(a.rawTime)).slice(0, 4);
});
</script>
