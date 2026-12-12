<script setup lang="ts">
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { usePluginCopy } from "../i18n";
import type { PluginOperation, PluginOperationRecord, PluginRecord } from "../types";
import PluginRegistrationChain from "./PluginRegistrationChain.vue";

const props = defineProps<{ plugin: PluginRecord; operations?: readonly PluginOperationRecord[] }>();
const emit = defineEmits<{ operation: [mode: PluginOperation, plugin: PluginRecord] }>();
const copy = usePluginCopy();
function action(mode: PluginOperation) { emit("operation", mode, props.plugin); }
</script>

<template>
  <div class="mx-auto grid max-w-[1360px] gap-5">
    <header data-slot="plugin-detail-header" class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-x-5 gap-y-3 max-[760px]:grid-cols-1">
      <h1 class="min-w-0 text-2xl font-[760]">{{ plugin.name }}</h1>
      <div class="flex flex-wrap justify-end gap-2 max-[760px]:row-start-4 max-[760px]:justify-start max-[760px]:[&_[data-slot=button]]:min-h-11">
        <Button v-if="plugin.actions.includes('enable')" @click="action('enable')">{{ copy.actions.enable }}</Button>
        <Button v-if="plugin.actions.includes('disable')" @click="action('disable')">{{ copy.actions.disable }}</Button>
        <Button v-if="plugin.actions.includes('update')" @click="action('update')">{{ copy.actions.update }}</Button>
        <Button v-if="plugin.actions.includes('uninstall')" variant="destructive" @click="action('uninstall')">{{ copy.actions.uninstall }}</Button>
      </div>
      <p data-slot="plugin-detail-description" class="col-span-full line-clamp-2 text-sm leading-6 text-[var(--muted)] max-[760px]:col-span-1">{{ plugin.description }}</p>
      <div class="col-span-full flex flex-wrap gap-2 max-[760px]:col-span-1">
        <Badge variant="success">{{ copy.labels.installed }}</Badge>
        <Badge v-if="plugin.enabledState !== 'unknown'" :variant="plugin.enabledState === 'enabled' ? 'success' : 'warning'">{{ plugin.enabledState === 'enabled' ? copy.labels.enabled : copy.labels.notEnabled }}</Badge>
        <Badge v-if="plugin.updateState === 'update_available'" variant="warning">{{ copy.labels.updateAvailable }}</Badge>
        <Badge>{{ plugin.marketplaceName }}</Badge>
      </div>
    </header>

    <PluginRegistrationChain :plugin="plugin" />

    <Tabs default-value="overview">
      <TabsList>
        <TabsTrigger value="overview">{{ copy.detail.overview }}</TabsTrigger>
        <TabsTrigger value="components">{{ copy.detail.components }}</TabsTrigger>
        <TabsTrigger value="operations">{{ copy.detail.operations }}</TabsTrigger>
      </TabsList>
      <TabsContent value="overview">
        <section class="border-t border-[var(--border)] pt-4">
          <h2 class="text-sm font-[760]">{{ copy.labels.packageInfo }}</h2>
          <dl class="mt-3 divide-y divide-[var(--border)]">
            <div v-for="item in [[copy.labels.selector, plugin.selector], [copy.labels.version, plugin.installedVersion ?? plugin.availableVersion], ['Checksum', plugin.contentHash]]" :key="item[0]" class="grid grid-cols-[140px_minmax(0,1fr)] gap-4 py-3 text-xs">
              <dt class="text-[var(--muted)]">{{ item[0] }}</dt><dd class="break-all font-[var(--font-mono)]">{{ item[1] }}</dd>
            </div>
          </dl>
        </section>
        <section v-if="plugin.diagnostics.length" class="mt-5 border-t border-[var(--border)] pt-4">
          <h2 class="text-sm font-[760]">{{ copy.labels.diagnostics }}</h2>
          <div v-for="diagnostic in plugin.diagnostics" :key="diagnostic.code" class="mt-3 border-l-2 border-[var(--warning)] pl-3 text-xs"><strong>{{ diagnostic.message }}</strong><p v-if="diagnostic.detail" class="mt-1 text-[var(--muted)]">{{ diagnostic.detail }}</p></div>
        </section>
      </TabsContent>
      <TabsContent value="components">
        <section class="border-t border-[var(--border)] pt-4"><h2 class="text-sm font-[760]">{{ copy.detailView.pluginComponents }}</h2><div class="mt-3 divide-y divide-[var(--border)] border-y border-[var(--border)]"><div v-for="component in plugin.components" :key="component.id" class="grid grid-cols-[80px_minmax(150px,.7fr)_minmax(220px,1.3fr)] gap-3 py-3 text-xs"><Badge>{{ component.type.toUpperCase() }}</Badge><strong>{{ component.name }}</strong><span class="break-all font-[var(--font-mono)] text-[var(--muted)]">{{ component.relativePath }}</span></div><p v-if="plugin.components.length === 0" class="py-8 text-center text-xs text-[var(--muted)]">{{ copy.labels.noComponents }}</p></div></section>
      </TabsContent>
      <TabsContent value="operations">
        <section class="border-t border-[var(--border)] pt-4">
          <h2 class="text-sm font-[760]">{{ copy.detailView.operationHistory }}</h2>
          <div class="mt-3 divide-y divide-[var(--border)] border-y border-[var(--border)]">
            <article v-for="item in operations ?? []" :key="item.id" class="grid gap-3 py-4 text-xs">
              <div class="grid grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-3 max-[680px]:grid-cols-[minmax(0,1fr)_auto]">
                <strong>{{ item.kind }}</strong>
                <time class="text-[var(--muted)] max-[680px]:col-span-full max-[680px]:row-start-2">{{ item.startedAt }}</time>
                <Badge :variant="item.status === 'failed' ? 'warning' : 'success'">{{ item.status }}</Badge>
              </div>
              <div v-if="item.failure" class="border-l-2 border-[var(--destructive)] pl-3 text-[var(--destructive)]" role="alert">
                <strong>{{ item.failure.error.message }}</strong>
                <p v-if="item.failure.error.detail" class="mt-1 break-words">{{ item.failure.error.detail }}</p>
                <p v-if="item.rolledBack" class="mt-1">Rolled back</p>
              </div>
              <ol v-if="item.events.length" class="grid gap-2 border-l border-[var(--border)] pl-3">
                <li v-for="event in item.events" :key="event.id" class="grid grid-cols-[minmax(0,1fr)_auto] gap-2">
                  <span class="break-words" :class="event.kind === 'action_failed' ? 'text-[var(--destructive)]' : 'text-[var(--muted)]'">{{ event.message }}</span>
                  <code v-if="event.path" class="max-w-52 truncate text-[10px] text-[var(--subtle)]" :title="event.path">{{ event.path }}</code>
                </li>
              </ol>
            </article>
            <p v-if="(operations ?? []).length === 0" class="py-8 text-center text-xs text-[var(--muted)]">{{ copy.labels.noOperations }}</p>
          </div>
        </section>
      </TabsContent>
    </Tabs>
  </div>
</template>
