<script setup lang="ts">
import ToolEntityRow from "./ToolEntityRow.vue";
import type { ToolAction, ToolRowView } from "../types";

defineProps<{ tools: readonly ToolRowView[] }>();
const emit = defineEmits<{ action: [action: ToolAction | "manage", tool: ToolRowView] }>();
</script>

<template>
  <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]">
    <ToolEntityRow v-for="tool in tools" :key="tool.definition.id" :tool="tool" @action="emit('action', $event, tool)" />
  </section>
</template>
