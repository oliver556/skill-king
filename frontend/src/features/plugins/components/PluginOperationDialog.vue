<script setup lang="ts">
import { computed } from "vue";
import { CheckCircle2, FileJson2, PackageCheck, ShieldCheck } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginRecord } from "../types";

interface Props {
  open: boolean;
  mode: PluginOperation | null;
  plugin: PluginRecord | null;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  confirm: [mode: PluginOperation, plugin: PluginRecord];
  "update:open": [open: boolean];
}>();

const copy = usePluginCopy();

const title = computed(() => {
  if (!props.plugin || !props.mode) return copy.value.page.title;
  if (props.mode === "install") return copy.value.operation.installTitle(props.plugin.name);
  if (props.mode === "permissions") return copy.value.operation.permissionsTitle(props.plugin.name);
  if (props.mode === "update") return copy.value.operation.updateTitle(props.plugin.name);
  if (props.mode === "detach") return copy.value.operation.detachTitle(props.plugin.name);
  return copy.value.operation.repairTitle(props.plugin.name);
});

const description = computed(() => {
  if (props.mode === "install") return copy.value.operation.installDescription;
  if (props.mode === "permissions") return copy.value.operation.permissionsDescription;
  if (props.mode === "update") return copy.value.operation.updateDescription;
  if (props.mode === "detach") return copy.value.operation.detachDescription;
  return copy.value.operation.repairDescription;
});

const confirmLabel = computed(() => {
  if (props.mode === "install") return copy.value.operation.installConfirm;
  if (props.mode === "permissions") return copy.value.operation.permissionsConfirm;
  if (props.mode === "update") return copy.value.operation.updateConfirm;
  if (props.mode === "detach") return copy.value.operation.detachConfirm;
  return copy.value.operation.repairConfirm;
});

function confirm() {
  if (!props.plugin || !props.mode) return;
  emit("confirm", props.mode, props.plugin);
  emit("update:open", false);
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="title"
    :description="description"
    :close-label="copy.actions.close"
    size="lg"
    content-class="p-5 max-[680px]:p-4"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="plugin" class="grid grid-cols-[minmax(0,1.2fr)_minmax(280px,.8fr)] gap-5 max-[760px]:grid-cols-1">
      <div class="grid content-start gap-5">
        <section>
          <h3 class="text-xs font-bold tracking-[.08em] text-[var(--muted)] uppercase">{{ mode === 'install' ? copy.operation.packageSource : copy.operation.componentList }}</h3>
          <div v-if="mode === 'install'" class="mt-3 divide-y divide-[var(--border)]">
            <div class="flex items-center justify-between gap-4 py-2.5 text-xs"><span class="text-[var(--muted)]">{{ copy.labels.source }}</span><strong>{{ plugin.source }}</strong></div>
            <div class="flex items-center justify-between gap-4 py-2.5 text-xs"><span class="text-[var(--muted)]">{{ copy.labels.format }}</span><strong>Codex Plugin</strong></div>
            <div class="flex items-center justify-between gap-4 py-2.5 text-xs"><span class="text-[var(--muted)]">{{ copy.labels.checksum }}</span><strong>{{ plugin.checksum }}</strong></div>
          </div>
          <div v-else class="mt-3 grid gap-2">
            <div v-for="component in plugin.components.slice(0, 5)" :key="component.id" class="grid min-h-[50px] grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-2.5 border-b border-[var(--border)] py-2 last:border-b-0">
              <div class="grid size-8 place-items-center rounded-lg border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[10px] font-bold text-[var(--accent)]">{{ component.type.slice(0, 2).toUpperCase() }}</div>
              <div><strong class="block text-[13px]">{{ component.name }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ component.detail }}</span></div>
              <Badge>{{ copy.labels.ownership }}</Badge>
            </div>
          </div>
        </section>

        <section class="border-t border-[var(--border)] pt-4">
          <h3 class="text-xs font-bold tracking-[.08em] text-[var(--muted)] uppercase">{{ copy.operation.permissions }}</h3>
          <div class="mt-3 grid gap-2">
            <div v-for="permission in plugin.permissions" :key="permission.kind" class="grid min-h-[54px] grid-cols-[32px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-2.5">
              <ShieldCheck class="size-4 justify-self-center text-[var(--accent)]" aria-hidden="true" />
              <div><strong class="block text-[13px]">{{ permission.title }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ permission.description }}</span></div>
              <Badge :variant="permission.isNew ? 'warning' : 'success'">{{ permission.isNew ? copy.operation.newPermission : copy.operation.required }}</Badge>
            </div>
          </div>
        </section>
      </div>

      <aside class="grid content-start gap-5">
        <section v-if="mode === 'install'">
          <h3 class="text-xs font-bold tracking-[.08em] text-[var(--muted)] uppercase">{{ copy.operation.manifest }}</h3>
          <pre class="mt-3 max-h-[220px] overflow-auto whitespace-pre-wrap break-all rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--bg)] p-3.5 font-[var(--font-mono)] text-[11px] leading-[1.65] text-[var(--muted)]">{
  "name": "{{ plugin.name }}",
  "version": "{{ plugin.version }}",
  "components": {{ plugin.components.length }},
  "target": "codex"
}</pre>
        </section>

        <section class="border-t border-[var(--border)] pt-4 first:border-t-0 first:pt-0">
          <h3 class="text-xs font-bold tracking-[.08em] text-[var(--muted)] uppercase">{{ copy.operation.managedOwnership }}</h3>
          <div class="mt-3 grid gap-2 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3.5">
            <div class="flex items-start gap-2.5"><PackageCheck class="mt-0.5 size-4 shrink-0 text-[var(--accent)]" aria-hidden="true" /><p class="text-xs leading-relaxed text-[var(--muted)]">{{ mode === 'detach' ? copy.operation.independentCopy : copy.operation.ownershipCopy }}</p></div>
            <div v-if="mode === 'update'" class="flex items-start gap-2.5 border-t border-[var(--border)] pt-3"><CheckCircle2 class="mt-0.5 size-4 shrink-0 text-[var(--warning)]" aria-hidden="true" /><p class="text-xs leading-relaxed text-[var(--muted)]"><strong class="block text-[var(--warning)]">{{ copy.operation.rollback }}</strong>{{ copy.operation.rollbackCopy }}</p></div>
            <div v-if="mode === 'repair'" class="flex items-start gap-2.5 border-t border-[var(--border)] pt-3"><FileJson2 class="mt-0.5 size-4 shrink-0 text-[var(--accent)]" aria-hidden="true" /><p class="text-xs leading-relaxed text-[var(--muted)]">{{ copy.operation.repairCopy }}</p></div>
          </div>
        </section>
      </aside>
    </div>

    <template #footer>
      <Button @click="emit('update:open', false)">{{ copy.actions.cancel }}</Button>
      <Button variant="primary" @click="confirm">{{ confirmLabel }}</Button>
    </template>
  </AppDialog>
</template>
