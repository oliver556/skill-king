<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { DialogContent as RekaDialogContent, type DialogContentEmits, type DialogContentProps, useForwardPropsEmits } from "reka-ui";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<DialogContentProps & { class?: HTMLAttributes["class"] }>(), {
  class: undefined,
});
const emits = defineEmits<DialogContentEmits>();
const forwarded = useForwardPropsEmits(props, emits);
</script>

<template>
  <RekaDialogContent
    data-slot="dialog-content"
    v-bind="forwarded"
    :class="cn('fixed top-1/2 left-1/2 z-[91] -translate-x-1/2 -translate-y-1/2 outline-none', props.class)"
  >
    <slot />
  </RekaDialogContent>
</template>
