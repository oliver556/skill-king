<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { TabsContent, type TabsContentProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<TabsContentProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template>
  <TabsContent v-bind="props" :class="cn('mt-4 min-w-0 outline-none focus-visible:shadow-[var(--ring)]', props.class)"><slot /></TabsContent>
</template>
