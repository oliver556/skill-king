<script setup lang="ts">
defineProps<{ title: string; description: string }>();
</script>

<template>
  <header class="flex items-end justify-between gap-4 max-[760px]:flex-col max-[760px]:items-stretch">
    <div>
      <h2 class="text-lg font-[760] text-[var(--ink)] [text-wrap:balance]">{{ title }}</h2>
      <p class="mt-1 max-w-[74ch] text-xs leading-relaxed text-[var(--muted)] [text-wrap:pretty]">{{ description }}</p>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2 max-[760px]:[&_[data-slot=button]]:min-h-11"><slot name="actions" /></div>
  </header>
</template>
