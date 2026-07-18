<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";

const props = defineProps<{
  name: string;
  repository: string;
  size?: "sm" | "md";
}>();
const emit = defineEmits<{ settled: [] }>();

const failed = shallowRef(false);
const owner = computed(() => props.repository.split("/", 1)[0] ?? "");
const source = computed(() => `https://github.com/${encodeURIComponent(owner.value)}.png?size=80`);

watch(() => props.repository, () => { failed.value = false; });

function handleError() {
  failed.value = true;
  emit("settled");
}
</script>

<template>
  <div
    class="grid shrink-0 place-items-center overflow-hidden rounded-[7px] border border-[var(--border)] bg-[var(--panel-3)]"
    :class="size === 'sm' ? 'size-10' : 'size-12'"
  >
    <img
      v-if="!failed"
      class="size-full object-cover"
      :src="source"
      :alt="`${name} logo`"
      loading="lazy"
      referrerpolicy="no-referrer"
      @load="emit('settled')"
      @error="handleError"
    />
    <span v-else role="img" :aria-label="`${name} logo`" class="font-[var(--font-mono)] text-[11px] font-extrabold text-[var(--accent-2)]">SK</span>
  </div>
</template>
