<script setup lang="ts">
import { computed } from "vue";
import { Box, Database, Settings } from "lucide-vue-next";
import { usePluginCopy } from "../i18n";
import type { PluginRecord } from "../types";

const props = defineProps<{ plugin: PluginRecord }>();
const copy = usePluginCopy();
const steps = computed(() => [
  { id: "marketplace", label: copy.value.detailView.marketplacePackage, description: copy.value.detailView.marketplacePackageDescription, value: props.plugin.sourcePath, icon: Database },
  ...(props.plugin.runtimePath ? [{ id: "runtime", label: copy.value.detailView.codexInstalledCopy, description: copy.value.detailView.codexInstalledCopyDescription, value: props.plugin.runtimePath, icon: Box }] : []),
  { id: "config", label: copy.value.detailView.codexConfiguration, description: copy.value.detailView.codexConfigurationDescription, value: `${props.plugin.selector} · ${props.plugin.enabledState}`, icon: Settings },
]);
</script>

<template>
  <section class="border-t border-[var(--border)] pt-4">
    <h2 class="text-sm font-[760]">{{ copy.detailView.registrationChain }}</h2>
    <p class="mt-1 text-xs text-[var(--muted)]">{{ copy.detailView.registrationChainDescription }}</p>
    <ol data-slot="plugin-registration-steps" class="mt-4 list-none divide-y divide-[var(--border)] border-y border-[var(--border)] p-0">
      <li v-for="(step, index) in steps" :key="step.id" data-slot="plugin-registration-step" class="grid grid-cols-[minmax(250px,320px)_minmax(0,1fr)] items-center gap-4 py-3 max-[720px]:grid-cols-1 max-[720px]:items-stretch">
        <div class="flex min-w-0 items-start gap-3">
          <span class="grid size-8 shrink-0 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)]"><component :is="step.icon" class="size-4" aria-hidden="true" /></span>
          <div class="min-w-0">
            <div class="flex items-center gap-2"><span class="font-[var(--font-mono)] text-[10px] text-[var(--subtle)]">{{ index + 1 }}</span><strong class="text-xs">{{ step.label }}</strong></div>
            <p class="mt-1 text-[11px] leading-4 text-[var(--muted)]">{{ step.description }}</p>
          </div>
        </div>
        <code class="min-w-0 break-all bg-[var(--panel-2)] px-3 py-2 text-[11px] max-[720px]:ml-11">{{ step.value }}</code>
      </li>
    </ol>
  </section>
</template>
