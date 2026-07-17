<script setup lang="ts">
import type { HTMLAttributes } from "vue";

import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

interface Props {
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), { class: undefined });
const model = defineModel<string>();
</script>

<template>
  <textarea
    v-bind="$attrs"
    v-model="model"
    data-slot="textarea"
    :class="cn(
      'flex min-h-[120px] w-full resize-y rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2.5 text-[13px] text-[var(--ink)] outline-none placeholder:text-[var(--subtle)] focus:border-[var(--border-strong)] focus:shadow-[var(--ring)] disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-[#d76666]',
      props.class,
    )"
  />
</template>
