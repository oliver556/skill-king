<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { TabsList, type TabsListProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<TabsListProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template>
  <TabsList v-bind="props" :class="cn('flex min-w-max items-center gap-1.5', props.class)"><slot /></TabsList>
</template>
