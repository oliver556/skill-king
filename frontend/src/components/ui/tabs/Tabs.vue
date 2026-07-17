<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { TabsRoot, type TabsRootEmits, type TabsRootProps, useForwardPropsEmits } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<TabsRootProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
const emit = defineEmits<TabsRootEmits>();
const forwarded = useForwardPropsEmits(props, emit);
</script>

<template>
  <TabsRoot v-bind="forwarded" :class="cn('min-w-0', props.class)"><slot /></TabsRoot>
</template>
