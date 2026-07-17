<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { DialogTitle as RekaDialogTitle, type DialogTitleProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<DialogTitleProps & { class?: HTMLAttributes["class"] }>(), {
  class: undefined,
});
</script>

<template>
  <RekaDialogTitle data-slot="dialog-title" v-bind="props" :class="cn(props.class)">
    <slot />
  </RekaDialogTitle>
</template>
