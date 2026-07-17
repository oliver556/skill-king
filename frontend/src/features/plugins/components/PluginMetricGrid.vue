<script setup lang="ts">
defineProps<{
  metrics: readonly { label: string; value: string | number }[];
}>();
</script>

<template>
  <section class="grid grid-cols-4 gap-2.5 max-[680px]:grid-cols-2">
    <div v-for="metric in metrics" :key="metric.label" class="min-h-[88px] rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-3.5">
      <strong class="block font-[var(--font-mono)] text-xl font-[760] tabular-nums">{{ metric.value }}</strong>
      <span class="mt-2 block text-xs text-[var(--muted)]">{{ metric.label }}</span>
    </div>
  </section>
</template>
