<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { DialogOverlay as RekaDialogOverlay, type DialogOverlayProps } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<DialogOverlayProps & { class?: HTMLAttributes["class"] }>(), {
  class: undefined,
});
</script>

<template>
  <RekaDialogOverlay
    data-slot="dialog-overlay"
    v-bind="props"
    :class="cn('fixed inset-0 z-[90] bg-[rgb(4_8_14/66%)] backdrop-blur-[8px]', props.class)"
  />
</template>
