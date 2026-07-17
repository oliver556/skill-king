<script setup lang="ts">
import { Package, ShieldAlert } from "lucide-vue-next";
import { RouterLink } from "vue-router";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginRecord } from "../types";

interface Props {
  plugins: readonly PluginRecord[];
  context: "installed" | "review" | "marketplace";
}

defineProps<Props>();

const emit = defineEmits<{
  operation: [mode: PluginOperation, plugin: PluginRecord];
}>();

const copy = usePluginCopy();

function statusLabel(plugin: PluginRecord) {
  if (plugin.status === "permission-review") return copy.value.labels.permissionReview;
  if (plugin.status === "update-available") return copy.value.labels.updateAvailable;
  if (plugin.status === "component-conflict") return copy.value.labels.componentConflict;
  return copy.value.labels.enabled;
}

function statusVariant(plugin: PluginRecord) {
  return plugin.status === "enabled" ? "success" : "warning";
}

function sourceLabel(plugin: PluginRecord) {
  return plugin.sourceTier === "bundled" ? copy.value.labels.bundled : copy.value.labels.curated;
}

function operationFor(plugin: PluginRecord): PluginOperation {
  if (!plugin.installed) return "install";
  if (plugin.status === "component-conflict") return "detach";
  if (plugin.status === "permission-review") return "permissions";
  return "update";
}

function operationLabel(plugin: PluginRecord) {
  if (!plugin.installed) return copy.value.actions.reviewInstall;
  if (plugin.status === "component-conflict") return copy.value.actions.resolveConflict;
  if (plugin.status === "permission-review") return copy.value.actions.reviewPermissions;
  return copy.value.actions.checkUpdates;
}
</script>

<template>
  <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_95%,transparent)]" :aria-label="copy.page.title">
    <article
      v-for="plugin in plugins"
      :key="plugin.id"
      class="grid min-h-[92px] grid-cols-[44px_minmax(240px,1.35fr)_minmax(160px,.65fr)_minmax(190px,.8fr)_auto] items-center gap-3.5 border-b border-[var(--border)] p-3.5 last:border-b-0 hover:bg-[color-mix(in_srgb,var(--panel-2)_74%,transparent)] max-[1180px]:grid-cols-[44px_minmax(220px,1fr)_minmax(160px,.6fr)_auto] max-[760px]:grid-cols-[40px_minmax(0,1fr)] max-[760px]:gap-x-3 max-[760px]:p-3.5"
    >
      <div class="grid size-11 place-items-center rounded-[10px] border border-[var(--border-strong)] bg-[var(--panel-2)] font-[var(--font-mono)] text-xs font-extrabold text-[var(--accent-2)] max-[760px]:size-10">{{ plugin.mark }}</div>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <RouterLink v-if="plugin.installed" class="text-[15px] font-[780] text-[var(--ink)] hover:text-[var(--accent-2)] hover:underline hover:underline-offset-4" :to="`/plugins/${plugin.id}`">{{ plugin.name }}</RouterLink>
          <h2 v-else class="text-[15px] font-[780] text-[var(--ink)]">{{ plugin.name }}</h2>
          <Badge :variant="plugin.installed ? statusVariant(plugin) : 'default'">{{ plugin.installed ? statusLabel(plugin) : copy.actions.reviewInstall }}</Badge>
          <Badge>{{ sourceLabel(plugin) }}</Badge>
        </div>
        <p class="mt-1.5 text-xs leading-[1.5] text-[var(--muted)] [text-wrap:pretty]">{{ plugin.description }}</p>
        <p class="mt-1.5 overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ plugin.path }}</p>
      </div>
      <div class="grid gap-1 text-xs text-[var(--muted)] max-[760px]:col-start-2"><span>{{ copy.labels.version }} <strong class="text-[var(--ink)]">{{ plugin.version }}</strong></span><span>{{ copy.labels.codexUser }}</span></div>
      <div class="flex flex-wrap gap-1.5 max-[1180px]:hidden max-[760px]:col-start-2 max-[760px]:flex">
        <Badge v-for="componentType in ['skill', 'mcp', 'app'] as const" :key="componentType" v-show="plugin.components.some((component) => component.type === componentType)">
          {{ componentType.toUpperCase() }} {{ plugin.components.filter((component) => component.type === componentType).length }}
        </Badge>
      </div>
      <div class="flex items-center justify-end gap-2 max-[760px]:col-start-2 max-[760px]:justify-start max-[760px]:[&_[data-slot=button]]:min-h-11">
        <Button v-if="context === 'installed'" as-child><RouterLink :to="`/plugins/${plugin.id}`">{{ copy.actions.manage }}</RouterLink></Button>
        <Button
          :variant="plugin.status === 'permission-review' || !plugin.installed ? 'primary' : 'default'"
          :aria-label="!plugin.installed ? copy.actions.reviewInstallAria(plugin.name) : operationLabel(plugin)"
          @click="emit('operation', operationFor(plugin), plugin)"
        >
          <ShieldAlert v-if="plugin.status === 'permission-review'" class="size-4" aria-hidden="true" />
          <Package v-else-if="!plugin.installed" class="size-4" aria-hidden="true" />
          {{ operationLabel(plugin) }}
        </Button>
      </div>
    </article>
  </section>
</template>
