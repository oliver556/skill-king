<script setup lang="ts">
import type { HTMLAttributes } from "vue";

import { cn } from "@/lib/utils";

type BadgeVariant = "default" | "success" | "warning" | "destructive";

interface Props {
  variant?: BadgeVariant;
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), {
  class: undefined,
  variant: "default",
});

const variants: Record<BadgeVariant, string> = {
  default: "border-[var(--border)] bg-[var(--panel-2)] text-[var(--muted)]",
  success: "border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent-2)]",
  warning: "border-[color-mix(in_srgb,var(--warning)_30%,var(--border))] bg-[var(--warning-soft)] text-[var(--warning)]",
  destructive: "border-[var(--destructive-line)] bg-[var(--destructive-soft)] text-[var(--destructive)]",
};
</script>

<template>
  <span
    data-slot="badge"
    :data-variant="variant"
    :class="cn('inline-flex min-h-6 items-center gap-1.5 whitespace-nowrap rounded-full border px-2 text-xs', variants[variant], props.class)"
  >
    <slot />
  </span>
</template>
