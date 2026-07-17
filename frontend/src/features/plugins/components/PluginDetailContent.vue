<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import { usePluginCopy } from "../i18n";
import type { PluginComponentRecord, PluginOperation, PluginRecord } from "../types";
import PluginComponentsDetailPanel from "./PluginComponentsDetailPanel.vue";
import PluginConfigurationPanel from "./PluginConfigurationPanel.vue";
import PluginOperationsPanel from "./PluginOperationsPanel.vue";
import PluginOverviewPanel from "./PluginOverviewPanel.vue";
import PluginTargetsDetailPanel from "./PluginTargetsDetailPanel.vue";
import PluginVersionsPanel from "./PluginVersionsPanel.vue";

const props = defineProps<{ plugin: PluginRecord }>();

const emit = defineEmits<{
  operation: [mode: PluginOperation | "uninstall", plugin: PluginRecord, component?: PluginComponentRecord];
}>();

const copy = usePluginCopy();

function relayOperation(mode: PluginOperation, component?: PluginComponentRecord) {
  emit("operation", mode, props.plugin, component);
}
</script>

<template>
  <div class="mx-auto grid max-w-[1360px] gap-5">
    <header class="flex items-end justify-between gap-5 max-[760px]:flex-col max-[760px]:items-stretch">
      <div>
        <h1 class="text-2xl leading-[1.08] font-[760] text-[var(--ink)] [text-wrap:balance]">{{ plugin.name }}</h1>
        <p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)] [text-wrap:pretty]">{{ copy.detail.description }}</p>
        <div class="mt-3 flex flex-wrap items-center gap-2 text-xs text-[var(--muted)]"><span class="inline-flex items-center gap-2 font-[650] text-[var(--accent-2)]"><span class="size-[7px] rounded-full bg-[var(--accent)] shadow-[0_0_0_4px_var(--accent-soft)]"></span>{{ copy.labels.enabled }}</span><span class="text-[var(--subtle)]">·</span><span>{{ plugin.sourceTier === 'bundled' ? copy.labels.bundled : copy.labels.curated }}</span><span class="text-[var(--subtle)]">·</span><span>{{ copy.labels.codexUser }}</span></div>
      </div>
      <div class="flex flex-wrap items-center gap-2 max-[760px]:[&_[data-slot=button]]:min-h-11">
        <Button @click="emit('operation', 'update', plugin)">{{ copy.actions.checkUpdates }}</Button>
        <Button @click="emit('operation', 'repair', plugin)">{{ copy.actions.repair }}</Button>
        <Button variant="destructive" @click="emit('operation', 'uninstall', plugin)">{{ copy.actions.uninstall }}</Button>
      </div>
    </header>

    <Tabs default-value="overview">
      <div class="overflow-x-auto pb-0.5"><TabsList :aria-label="copy.page.title"><TabsTrigger value="overview">{{ copy.detail.overview }}</TabsTrigger><TabsTrigger value="components">{{ copy.detail.components }}</TabsTrigger><TabsTrigger value="targets">{{ copy.detail.targetTools }}</TabsTrigger><TabsTrigger value="configuration">{{ copy.detail.configuration }}</TabsTrigger><TabsTrigger value="versions">{{ copy.detail.versions }}</TabsTrigger><TabsTrigger value="operations">{{ copy.detail.operations }}</TabsTrigger></TabsList></div>

      <TabsContent value="overview"><PluginOverviewPanel :plugin="plugin" @operation="relayOperation" /></TabsContent>
      <TabsContent value="components"><PluginComponentsDetailPanel :plugin="plugin" @detach="relayOperation('detach', $event)" /></TabsContent>
      <TabsContent value="targets"><PluginTargetsDetailPanel :plugin="plugin" @repair="relayOperation('repair')" /></TabsContent>
      <TabsContent value="configuration"><PluginConfigurationPanel :plugin="plugin" @permissions="relayOperation('permissions')" /></TabsContent>
      <TabsContent value="versions"><PluginVersionsPanel :plugin="plugin" @update="relayOperation('update')" /></TabsContent>
      <TabsContent value="operations"><PluginOperationsPanel :plugin="plugin" /></TabsContent>
    </Tabs>
  </div>
</template>
