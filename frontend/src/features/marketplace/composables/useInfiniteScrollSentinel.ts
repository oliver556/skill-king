import { onBeforeUnmount, toValue, watch, type MaybeRefOrGetter, type Ref } from "vue";

interface InfiniteScrollSentinelOptions {
  target: Ref<HTMLElement | null>;
  enabled: MaybeRefOrGetter<boolean>;
  onIntersect: () => void;
  rootMargin?: string;
}

export function useInfiniteScrollSentinel(options: InfiniteScrollSentinelOptions) {
  let observer: IntersectionObserver | undefined;

  function stop() {
    observer?.disconnect();
    observer = undefined;
  }

  watch(
    [options.target, () => toValue(options.enabled)],
    ([target, enabled]) => {
      stop();
      if (!target || !enabled || typeof IntersectionObserver === "undefined") return;
      observer = new IntersectionObserver((entries) => {
        if (entries.some((entry) => entry.isIntersecting) && toValue(options.enabled)) {
          options.onIntersect();
        }
      }, { rootMargin: options.rootMargin ?? "240px" });
      observer.observe(target);
    },
    { immediate: true, flush: "post" },
  );

  onBeforeUnmount(stop);
}
