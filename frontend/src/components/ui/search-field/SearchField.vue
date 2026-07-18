<script setup lang="ts">
import { Search } from "lucide-vue-next";
import type { HTMLAttributes } from "vue";

import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

interface Props {
  class?: HTMLAttributes["class"];
  label: string;
  placeholder?: string;
}

const props = withDefaults(defineProps<Props>(), {
  class: undefined,
  placeholder: undefined,
});
const model = defineModel<string>({ required: true });
</script>

<template>
  <label
    v-bind="$attrs"
    data-slot="search-field"
    :class="cn(
      'grid min-h-[42px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-2.5 focus-within:shadow-[var(--ring)]',
      props.class,
    )"
  >
    <Search class="size-4 text-[var(--muted)]" aria-hidden="true" />
    <Input
      v-model="model"
      class="min-h-0 min-w-0 rounded-none border-0 bg-transparent p-0 shadow-none placeholder:text-[var(--subtle)] focus:border-transparent! focus:shadow-none!"
      :placeholder="props.placeholder"
      :aria-label="props.label"
    />
  </label>
</template>
