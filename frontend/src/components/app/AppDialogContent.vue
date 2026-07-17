<script setup lang="ts">
import type { HTMLAttributes } from "vue";

import { cn } from "@/lib/utils";

const props = withDefaults(defineProps<{ class?: HTMLAttributes["class"] }>(), {
  class: undefined,
});
</script>

<template>
  <div
    data-slot="app-dialog-content"
    tabindex="0"
    :class="cn('min-h-0 overflow-y-auto p-5 max-[680px]:p-4', props.class)"
  >
    <slot />
  </div>
</template>
