<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { LoaderCircle } from "lucide-vue-next";
import { Primitive, type PrimitiveProps } from "reka-ui";

import { cn } from "@/lib/utils";

type ButtonVariant = "default" | "primary" | "secondary" | "outline" | "ghost" | "destructive" | "link";
type ButtonSize = "default" | "sm" | "lg" | "icon";

interface Props extends PrimitiveProps {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  disabled?: boolean;
  type?: "button" | "submit" | "reset";
  class?: HTMLAttributes["class"];
}

const props = withDefaults(defineProps<Props>(), {
  as: "button",
  class: undefined,
  variant: "default",
  size: "default",
  type: "button",
});

const variantClasses: Record<ButtonVariant, string> = {
  default: "border-[var(--border)] bg-[var(--panel)] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] hover:shadow-[var(--shadow-soft)]",
  primary: "border-[var(--accent-line)] bg-[var(--panel)] bg-[linear-gradient(180deg,color-mix(in_srgb,var(--accent)_20%,var(--panel)),var(--accent-soft))] text-[var(--accent-2)] hover:border-[var(--accent)]",
  secondary: "border-[var(--border)] bg-[var(--panel-2)] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-3)]",
  outline: "border-[var(--border)] bg-transparent text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]",
  ghost: "border-transparent bg-transparent text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)]",
  destructive: "border-[var(--destructive-line)] bg-[var(--destructive-soft)] text-[var(--destructive)] hover:border-[var(--destructive)] hover:bg-[color-mix(in_srgb,var(--destructive)_14%,var(--panel))]",
  link: "border-transparent bg-transparent px-0 text-[var(--accent)] underline-offset-4 hover:underline",
};

const sizeClasses: Record<ButtonSize, string> = {
  default: "min-h-[38px] px-3.5",
  sm: "min-h-8 px-2.5 text-xs",
  lg: "min-h-11 px-5",
  icon: "size-[38px] shrink-0 p-0",
};
</script>

<template>
  <Primitive
    data-slot="button"
    :data-variant="variant"
    :as="as"
    :as-child="asChild"
    :type="as === 'button' ? type : undefined"
    :disabled="disabled || loading"
    :aria-busy="loading ? 'true' : undefined"
    :class="cn(
      'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-[var(--radius-sm)] border text-[13px] font-[650] transition-[transform,background,border-color,box-shadow] duration-150 hover:-translate-y-px focus-visible:outline-none focus-visible:shadow-[var(--ring)] disabled:pointer-events-none disabled:opacity-50',
      variantClasses[variant],
      sizeClasses[size],
      props.class,
    )"
  >
    <LoaderCircle v-if="loading" class="size-4 animate-spin" aria-hidden="true" />
    <slot />
  </Primitive>
</template>
