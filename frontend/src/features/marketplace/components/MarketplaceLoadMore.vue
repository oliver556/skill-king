<script setup lang="ts">
import { computed, shallowRef, useTemplateRef, watch } from "vue";

import { Button } from "@/components/ui/button";
import { useInfiniteScrollSentinel } from "../composables/useInfiniteScrollSentinel";
import { useMarketplaceCopy } from "../i18n";

interface Props {
  hasMore: boolean;
  loading: boolean;
  error: boolean;
}

const props = defineProps<Props>();
const emit = defineEmits<{ loadMore: [] }>();
const copy = useMarketplaceCopy();
const sentinel = useTemplateRef<HTMLElement>("sentinel");
const requested = shallowRef(false);
const autoLoadEnabled = computed(() => props.hasMore && !props.loading && !props.error);

watch(() => props.loading, (loading, previous) => {
  if (previous && !loading) requested.value = false;
});
watch(() => props.error, (error) => {
  if (error) requested.value = false;
});

function requestLoadMore(force = false) {
  if (!props.hasMore || props.loading || requested.value || (props.error && !force)) return;
  requested.value = true;
  emit("loadMore");
}

useInfiniteScrollSentinel({
  target: sentinel,
  enabled: autoLoadEnabled,
  onIntersect: requestLoadMore,
});
</script>

<template>
  <div v-if="hasMore" class="grid min-h-14 place-items-center gap-2 py-2">
    <div ref="sentinel" class="h-px w-full" aria-hidden="true" />
    <p v-if="error" class="text-xs text-[var(--destructive)]" role="alert">{{ copy.states.loadMoreFailed }}</p>
    <Button
      size="sm"
      :loading="loading"
      :aria-label="error ? copy.states.retryLoadMore : copy.states.loadMore"
      @click="requestLoadMore(true)"
    >
      {{ loading ? copy.states.loadingMore : error ? copy.states.retryLoadMore : copy.states.loadMore }}
    </Button>
  </div>
</template>
