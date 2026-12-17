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
        <Button as-child><RouterLink :to="{ path: '/marketplace', query: { kind: 'skills' } }">{{ copy.actions.exploreMarketplace }}</RouterLink></Button>
        <Button v-if="pendingSkills > 0" as-child variant="primary">
          <RouterLink :to="{ path: '/assets', query: { kind: 'skills', state: 'review' } }">{{ copy.actions.reviewPending(pendingSkills) }}</RouterLink>
        </Button>
      </div>
    </div>

    <!-- 4 Unified Core Metric Cards -->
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
      <!-- Left: Pending Items + Recent Operations -->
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

      <!-- Right: Local AI Tools -->
      <section class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
        <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3">
          <h2 class="text-xs font-bold tracking-[.03em] text-[var(--muted)] uppercase">{{ copy.localTools.title }}</h2>
          <Button as-child size="sm"><RouterLink :to="{ path: '/assets', query: { kind: 'cli' } }">{{ copy.actions.manageAll }}</RouterLink></Button>
        </div>
        <div class="grid gap-1.5 p-2.5">
          <RouterLink
            v-for="tool in tools"
            :key="tool.definition.id"
            :to="{ path: '/assets', query: { kind: 'cli' } }"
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
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { RouterLink } from "vue-router";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useSkillsQuery } from "@/features/assets/skills/queries";
import { useLogsCopy } from "@/features/logs/i18n";
import { usePluginOperationsQuery, useSkillOperationsQuery, useToolOperationsQuery } from "@/features/logs/queries";
import { usePluginsQuery } from "@/features/plugins/queries";
import { useToolsQuery } from "@/features/tools/queries";
import type { ToolSnapshot } from "@/features/tools/types";

import { getOverview } from "../api";
import { useOverviewCopy } from "../i18n";

const overviewQuery = useQuery({ queryKey: ["overview"], queryFn: getOverview });
const pluginsQuery = usePluginsQuery();
const toolsQuery = useToolsQuery();
const skillsQuery = useSkillsQuery("managed");
const skillOpsQuery = useSkillOperationsQuery();
const toolOpsQuery = useToolOperationsQuery();
const pluginOpsQuery = usePluginOperationsQuery();

const copy = useOverviewCopy();
const logsCopy = useLogsCopy();

const overview = computed(() => overviewQuery.data.value);
const plugins = computed(() => pluginsQuery.data.value?.plugins ?? []);
const tools = computed(() => toolsQuery.data.value?.tools ?? []);

function isToolUpdatable(tool: ToolSnapshot): boolean {
  if (tool.updateState === "available") return true;
  return Boolean(tool.installState === "installed" && tool.latestVersion && tool.currentVersion && tool.latestVersion !== tool.currentVersion);
}

const inUseSkills = computed(() => overview.value?.summary.skills.inUse ?? 0);
const pendingSkills = computed(() => overview.value?.summary.skills.needsReview ?? 0);
const totalSkills = computed(() => overview.value?.summary.skills.total ?? inUseSkills.value + pendingSkills.value);
const updatablePlugins = computed(() => plugins.value.filter((p) => p.updateState === "update_available").length);
const installedTools = computed(() => tools.value.filter((t) => t.installState === "installed").length);
const updatableTools = computed(() => tools.value.filter(isToolUpdatable).length);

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
    to: { path: "/assets", query: { kind: "plugins" } },
    label: copy.value.stats.pluginsLabel,
    badge: updatablePlugins.value > 0 ? copy.value.stats.pluginsUpdatable(updatablePlugins.value) : copy.value.stats.pluginsInstalled,
    badgeVariant: (updatablePlugins.value > 0 ? "warning" : "default") as "warning" | "success" | "default",
    value: plugins.value.length,
    foot: copy.value.stats.pluginsFoot(updatablePlugins.value),
  },
  {
    key: "tools",
    to: { path: "/assets", query: { kind: "cli" } },
    label: copy.value.stats.toolsLabel,
    badge: updatableTools.value > 0 ? copy.value.stats.pluginsUpdatable(updatableTools.value) : copy.value.stats.toolsDetected,
    badgeVariant: (updatableTools.value > 0 ? "warning" : "success") as "warning" | "success" | "default",
    value: installedTools.value,
    foot: copy.value.stats.toolsFoot(tools.value.length),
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
  const items: Array<{ key: string; count: number; tone: "warning" | "accent"; title: string; desc: string; btn: string; to: Record<string, unknown> }> = [];
  if (pendingSkills.value > 0) {
    items.push({
      key: "skills",
      count: pendingSkills.value,
      tone: "warning",
      title: copy.value.todo.skillsTitle,
      desc: copy.value.todo.skillsDesc(pendingSkills.value),
      btn: copy.value.actions.goHandle,
      to: { path: "/assets", query: { kind: "skills", state: "review" } },
    });
  }
  if (updatableTools.value > 0) {
    items.push({
      key: "tools",
      count: updatableTools.value,
      tone: "warning",
      title: copy.value.todo.toolsTitle,
      desc: copy.value.todo.toolsDesc(updatableTools.value),
      btn: copy.value.actions.viewUpdates,
      to: { path: "/assets", query: { kind: "cli" } },
    });
  }
  if (updatablePlugins.value > 0) {
    items.push({
      key: "plugins",
      count: updatablePlugins.value,
      tone: "accent",
      title: copy.value.todo.pluginsTitle,
      desc: copy.value.todo.pluginsDesc(updatablePlugins.value),
      btn: copy.value.actions.checkUpdates,
      to: { path: "/assets", query: { kind: "plugins" } },
    });
  }
  return items;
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
