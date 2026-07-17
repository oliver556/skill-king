<script setup lang="ts">
import { computed, type HTMLAttributes } from "vue";
import { Check, ChevronDown } from "lucide-vue-next";
import {
  SelectContent,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectPortal,
  SelectRoot,
  SelectTrigger,
  SelectValue,
  SelectViewport,
} from "reka-ui";

import { cn } from "@/lib/utils";
import type { SelectOption } from "./types";

defineOptions({ inheritAttrs: false });

interface Props {
  options: readonly SelectOption[];
  placeholder?: string;
  disabled?: boolean;
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), {
  class: undefined,
  placeholder: undefined,
});
const model = defineModel<string>();
const selectedLabel = computed(() => props.options.find((option) => option.value === model.value)?.label);
</script>

<template>
  <SelectRoot v-model="model" :disabled="disabled">
    <SelectTrigger
      v-bind="$attrs"
      data-slot="select-trigger"
      :class="cn(
        'flex min-h-[42px] w-full items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 text-left text-[13px] text-[var(--ink)] outline-none focus:border-[var(--border-strong)] focus:shadow-[var(--ring)] disabled:cursor-not-allowed disabled:opacity-50',
        props.class,
      )"
    >
      <SelectValue :placeholder="placeholder">{{ selectedLabel }}</SelectValue>
      <ChevronDown class="size-4 shrink-0 text-[var(--muted)]" aria-hidden="true" />
    </SelectTrigger>
    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="6"
        class="z-[120] min-w-[var(--reka-select-trigger-width)] overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border-strong)] bg-[var(--panel)] p-1 text-[var(--ink)] shadow-[0_18px_42px_rgb(0_0_0/32%)]"
      >
        <SelectViewport>
          <SelectItem
            v-for="option in options"
            :key="option.value"
            :value="option.value"
            :disabled="option.disabled"
            class="relative flex min-h-9 cursor-default select-none items-center rounded-md py-2 pr-8 pl-3 text-[13px] outline-none data-[highlighted]:bg-[var(--panel-2)] data-[disabled]:pointer-events-none data-[disabled]:opacity-50"
          >
            <SelectItemText>{{ option.label }}</SelectItemText>
            <SelectItemIndicator class="absolute right-2 inline-flex items-center justify-center">
              <Check class="size-4 text-[var(--accent)]" aria-hidden="true" />
            </SelectItemIndicator>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
