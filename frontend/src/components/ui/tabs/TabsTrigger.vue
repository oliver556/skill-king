<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { TabsTrigger, type TabsTriggerProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<TabsTriggerProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template>
  <TabsTrigger v-bind="props" :class="cn('inline-flex min-h-8 items-center justify-center whitespace-nowrap rounded-[var(--radius-sm)] border border-transparent !bg-transparent px-3 text-xs font-[650] text-[var(--muted)] outline-none hover:!bg-[var(--panel-2)] hover:text-[var(--ink)] focus-visible:shadow-[var(--ring)] data-[state=active]:border-[var(--border)] data-[state=active]:!bg-[var(--panel-3)] data-[state=active]:text-[var(--ink)]', props.class)"><slot /></TabsTrigger>
</template>
