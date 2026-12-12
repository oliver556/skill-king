<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { ChevronDown } from "lucide-vue-next";

import { Button } from "@/components/ui/button";

interface Props {
  contentId: string;
  collapsed: boolean;
  expandLabel: string;
  collapseLabel: string;
  showHeader?: boolean;
  contentClass?: HTMLAttributes["class"];
}

withDefaults(defineProps<Props>(), { showHeader: true, contentClass: undefined });
defineEmits<{ toggle: [] }>();
defineSlots<{
  leading(): unknown;
  main(): unknown;
  actions(): unknown;
  default(): unknown;
}>();
</script>

<template>
  <section data-slot="collapsible-source-group" :class="showHeader ? 'overflow-hidden rounded-[var(--radius-lg)] border border-[var(--skill-group-line)] bg-[var(--skill-group)]' : 'contents'">
    <header v-if="showHeader" class="relative grid min-h-[76px] cursor-pointer grid-cols-[42px_minmax(0,1fr)_auto] items-center gap-3 bg-[var(--skill-group-head)] px-3.5 py-3 pr-14 max-[680px]:grid-cols-[38px_minmax(0,1fr)]" :class="{ 'border-b border-[var(--skill-group-divider)]': !collapsed }">
      <Button variant="ghost" class="group absolute inset-0 z-0 h-auto w-full cursor-pointer rounded-[var(--radius-lg)] p-0 hover:translate-y-0 hover:bg-transparent" :aria-expanded="!collapsed" :aria-controls="contentId" :aria-label="collapsed ? expandLabel : collapseLabel" @click="$emit('toggle')">
        <ChevronDown data-slot="source-accordion-icon" class="absolute top-1/2 right-4 size-4 -translate-y-1/2 text-[var(--muted)] transition-[transform,color] duration-150 group-hover:text-[var(--ink)]" :class="{ 'rotate-180': !collapsed }" aria-hidden="true" />
      </Button>
      <div class="pointer-events-none relative z-10"><slot name="leading" /></div>
      <div class="pointer-events-none relative z-10 min-w-0"><slot name="main" /></div>
      <div v-if="$slots.actions" class="pointer-events-none relative z-10 flex items-center gap-2 max-[680px]:col-span-full max-[680px]:flex-wrap max-[680px]:justify-start"><slot name="actions" /></div>
    </header>
    <div :id="contentId" v-show="!collapsed || !showHeader" :class="!showHeader ? 'contents' : contentClass"><slot /></div>
  </section>
</template>
