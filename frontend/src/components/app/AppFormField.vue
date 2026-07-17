<script setup lang="ts">
import { computed, useId } from "vue";

interface Props {
  label: string;
  hint?: string;
  error?: string;
  controlId?: string;
}

const props = withDefaults(defineProps<Props>(), {
  controlId: undefined,
  error: undefined,
  hint: undefined,
});

const generatedId = useId();
const id = computed(() => props.controlId ?? `field-${generatedId}`);
const messageId = computed(() => (props.hint || props.error ? `${id.value}-message` : undefined));
</script>

<template>
  <div data-slot="app-form-field" class="grid gap-2">
    <label :for="id" class="text-[13px] font-[680] text-[var(--ink)]">{{ label }}</label>
    <slot :control-id="id" :described-by="messageId" :invalid="Boolean(error)" />
    <p v-if="error || hint" :id="messageId" class="mt-0.5 text-xs" :class="error ? 'text-[var(--destructive)]' : 'text-[var(--muted)]'">
      {{ error || hint }}
    </p>
  </div>
</template>
