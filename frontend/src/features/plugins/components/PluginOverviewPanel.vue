<script setup lang="ts">
import { computed } from "vue";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginComponentRecord, PluginOperation, PluginRecord } from "../types";
import PluginComponentsPanel from "./PluginComponentsPanel.vue";
import PluginMetricGrid from "./PluginMetricGrid.vue";
import PluginTargetsPanel from "./PluginTargetsPanel.vue";

const props = defineProps<{ plugin: PluginRecord }>();

const emit = defineEmits<{
  operation: [mode: PluginOperation, component?: PluginComponentRecord];
}>();

const copy = usePluginCopy();
const metrics = computed(() => [
  { value: props.plugin.version, label: copy.value.labels.currentVersion },
  { value: props.plugin.components.length, label: copy.value.labels.managedComponents },
  { value: props.plugin.detailRecord ? 1 : 0, label: copy.value.labels.installations },
  { value: props.plugin.permissions.length, label: copy.value.labels.declaredPermissions },
]);
</script>

<template>
  <div class="grid gap-4">
    <PluginMetricGrid :metrics="metrics" />
    <div class="grid grid-cols-[minmax(0,1.35fr)_minmax(300px,.65fr)] items-start gap-4 max-[1080px]:grid-cols-1">
      <div class="grid gap-4">
        <PluginComponentsPanel :components="plugin.components" @detach="emit('operation', 'detach', $event)" />
        <PluginTargetsPanel :targets="plugin.targets" />
      </div>
      <aside class="grid gap-4">
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <h2 class="text-[15px] font-[760]">{{ copy.labels.packageInfo }}</h2>
          <div class="mt-3 divide-y divide-[var(--border)]">
            <div v-for="item in [[copy.labels.format, 'Codex Plugin'], [copy.labels.source, plugin.source], [copy.labels.version, plugin.version], [copy.labels.checksum, plugin.checksum]]" :key="item[0]" class="flex items-center justify-between gap-4 py-3 text-xs">
              <span class="text-[var(--muted)]">{{ item[0] }}</span><strong class="text-right">{{ item[1] }}</strong>
            </div>
          </div>
          <pre class="mt-3 whitespace-pre-wrap break-all rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--bg)] p-3 font-[var(--font-mono)] text-[11px] leading-relaxed text-[var(--muted)]">{{ plugin.path }}
└── .codex-plugin/plugin.json</pre>
        </section>
        <section class="rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] p-[18px]">
          <div class="flex items-center justify-between gap-3"><h2 class="text-[15px] font-[760]">{{ copy.labels.permissions }}</h2><Button @click="emit('operation', 'permissions')">{{ copy.actions.reviewPermissions }}</Button></div>
          <div class="mt-3 grid gap-2">
            <div v-for="permission in plugin.permissions" :key="permission.kind" class="flex items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3">
              <div><strong class="block text-[13px]">{{ permission.title }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ permission.description }}</span></div><Badge variant="success">{{ copy.labels.compatible }}</Badge>
            </div>
          </div>
        </section>
      </aside>
    </div>
  </div>
</template>
