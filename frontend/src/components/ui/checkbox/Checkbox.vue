<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { Check } from "lucide-vue-next";
import { CheckboxIndicator, CheckboxRoot } from "reka-ui";

import { cn } from "@/lib/utils";

interface Props {
  disabled?: boolean;
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), {
  class: undefined,
  disabled: false,
});
const model = defineModel<boolean>({ default: false });
</script>

<template>
  <CheckboxRoot
    v-model="model"
    data-slot="checkbox"
    :disabled="disabled"
    :class="cn(
      'peer inline-flex size-[18px] shrink-0 items-center justify-center rounded-[3px] border border-[var(--border-strong)] bg-[var(--panel-2)] text-white outline-none focus-visible:shadow-[var(--ring)] data-[state=checked]:border-[var(--accent)] data-[state=checked]:bg-[var(--accent)] disabled:cursor-not-allowed disabled:opacity-50',
      props.class,
    )"
  >
    <CheckboxIndicator class="inline-flex items-center justify-center">
      <Check class="size-3.5" aria-hidden="true" />
    </CheckboxIndicator>
  </CheckboxRoot>
</template>
