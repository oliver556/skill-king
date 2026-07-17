<script setup lang="ts">
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginRecord } from "../types";
import PluginPanelHeader from "./PluginPanelHeader.vue";

defineProps<{ plugin: PluginRecord }>();
const emit = defineEmits<{ permissions: [] }>();
const copy = usePluginCopy();
</script>

<template>
  <div class="grid gap-4">
    <PluginPanelHeader :title="copy.detail.configuration" :description="copy.detailView.configurationDescription">
      <template #actions><Button @click="emit('permissions')">{{ copy.actions.reviewPermissions }}</Button></template>
    </PluginPanelHeader>
    <div class="grid grid-cols-[minmax(0,1.25fr)_minmax(320px,.75fr)] items-start gap-4 max-[1080px]:grid-cols-1">
      <main class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detailView.installationConfiguration }}</h2><Badge>{{ copy.labels.codexUser }}</Badge></div>
          <div class="grid gap-2">
            <div v-for="field in plugin.detailRecord?.configuration ?? []" :key="field.id" class="grid min-h-[60px] grid-cols-[minmax(150px,.7fr)_minmax(200px,1.3fr)_auto] items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 max-[680px]:grid-cols-1">
              <div><strong class="block text-xs">{{ field.label }}</strong><span class="mt-1 block text-[10px] text-[var(--muted)]">{{ field.description }}</span></div>
              <code class="min-h-8 rounded-[var(--radius-xs)] border border-[var(--border)] bg-[var(--bg)] px-2.5 py-2 text-[11px] text-[var(--ink)]">{{ field.value }}</code>
              <Badge v-if="field.action">{{ field.action === 'change' ? copy.detailView.change : copy.detailView.check }}</Badge>
            </div>
          </div>
        </section>
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detailView.mcpAndSecrets }}</h2><Badge variant="success">{{ copy.detailView.configurationComplete }}</Badge></div>
          <div class="grid gap-2">
            <div v-for="item in [['sites-design-picker', 'HTTP transport · configuration projection matched', copy.labels.compatible], ['Environment variables', '0 declared · no additional Secret required', copy.detailView.configurationComplete], ['Install scripts', 'No preinstall or postinstall scripts declared', copy.detailView.none]]" :key="item[0]" class="flex min-h-[54px] items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3"><div><strong class="block text-xs">{{ item[0] }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ item[1] }}</span></div><Badge variant="success">{{ item[2] }}</Badge></div>
          </div>
        </section>
      </main>
      <aside class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <div class="mb-3 flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.detailView.declaredPermissions }}</h2><Badge variant="success">{{ copy.detailView.permissionsAllowed(plugin.permissions.length) }}</Badge></div>
          <div class="grid gap-2">
            <div v-for="permission in plugin.permissions" :key="permission.kind" class="grid min-h-[60px] grid-cols-[34px_minmax(0,1fr)_auto] items-center gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 max-[680px]:grid-cols-[34px_minmax(0,1fr)]">
              <div class="grid size-8 place-items-center rounded-lg border border-[var(--border)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">{{ permission.kind.slice(0, 1).toUpperCase() }}</div>
              <div><strong class="block text-xs">{{ permission.title }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ permission.description }}</span></div>
              <Badge variant="success" class="max-[680px]:col-start-2 max-[680px]:justify-self-start">{{ copy.labels.compatible }}</Badge>
            </div>
          </div>
        </section>
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]"><h2 class="text-[15px] font-[760]">{{ copy.detailView.securityStatus }}</h2><dl class="mt-3 divide-y divide-[var(--border)]"><div v-for="item in [[copy.detailView.networkPermission, copy.detailView.notDeclared], [copy.detailView.commandExecution, copy.detailView.notDeclared], [copy.detailView.permissionChanges, copy.detailView.noChanges], [copy.detailView.lastReviewed, 'Today 10:41']]" :key="item[0]" class="flex items-center justify-between gap-4 py-3 text-xs"><dt class="text-[var(--muted)]">{{ item[0] }}</dt><dd class="font-[700]">{{ item[1] }}</dd></div></dl></section>
      </aside>
    </div>
  </div>
</template>
