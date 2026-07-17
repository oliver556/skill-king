<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { DialogDescription as RekaDialogDescription, type DialogDescriptionProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<DialogDescriptionProps & { class?: HTMLAttributes["class"] }>(), {
  class: undefined,
});
</script>

<template>
  <RekaDialogDescription data-slot="dialog-description" v-bind="props" :class="cn(props.class)">
    <slot />
  </RekaDialogDescription>
</template>
