<script setup lang="ts">
import type { HTMLAttributes } from "vue";

import { cn } from "@/lib/utils";

interface Props {
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), { class: undefined });
</script>

<template>
  <div
    data-slot="skeleton"
    aria-hidden="true"
    :class="cn('animate-pulse rounded-[var(--radius-sm)] bg-[linear-gradient(90deg,var(--panel-2),var(--panel-3),var(--panel-2))] bg-[length:220%_100%] motion-reduce:animate-none', props.class)"
  />
</template>
