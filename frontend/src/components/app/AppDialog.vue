<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { X } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
} from "@/components/ui/dialog";
import { cn } from "@/lib/utils";
import AppDialogContent from "./AppDialogContent.vue";

type AppDialogSize = "sm" | "md" | "lg" | "xl" | "fullscreen";

interface Props {
  open: boolean;
  title: string;
  description?: string;
  closeLabel?: string;
  class?: HTMLAttributes["class"];
  headerClass?: HTMLAttributes["class"];
  contentClass?: HTMLAttributes["class"];
  footerClass?: HTMLAttributes["class"];
  overlayClass?: HTMLAttributes["class"];
  size?: AppDialogSize;
}

const props = withDefaults(defineProps<Props>(), {
  class: undefined,
  closeLabel: "Close",
  contentClass: undefined,
  description: undefined,
  footerClass: undefined,
  headerClass: undefined,
  overlayClass: undefined,
  size: "md",
});

const sizeClasses: Record<AppDialogSize, string> = {
  sm: "w-[min(560px,calc(100vw-32px))]",
  md: "w-[min(620px,calc(100vw-32px))]",
  lg: "w-[min(1120px,calc(100vw-48px))] max-[760px]:w-[calc(100vw-24px)] max-[760px]:max-h-[calc(100dvh-24px)]",
  xl: "h-[min(780px,calc(100dvh-48px))] w-[min(1180px,calc(100vw-80px))] max-h-[calc(100dvh-48px)] max-[860px]:h-[calc(100dvh-24px)] max-[860px]:w-[calc(100vw-24px)] max-[860px]:max-h-[calc(100dvh-24px)]",
  fullscreen: "h-[calc(100dvh-32px)] w-[calc(100vw-32px)] max-h-[calc(100dvh-32px)]",
};

const emit = defineEmits<{
  "update:open": [open: boolean];
}>();
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <DialogOverlay :class="overlayClass" />
      <DialogContent
        v-bind="description ? {} : { 'aria-describedby': undefined }"
        :class="cn(
          'grid max-h-[calc(100dvh-48px)] grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border-strong)] bg-[color-mix(in_srgb,var(--panel)_98%,transparent)] shadow-[0_28px_80px_rgba(3,7,13,.48),inset_0_1px_0_color-mix(in_srgb,var(--ink)_5%,transparent)] max-[680px]:max-h-[calc(100dvh-24px)]',
          sizeClasses[size],
          props.class,
        )"
      >
        <template v-if="$slots.header">
          <DialogTitle class="sr-only">{{ title }}</DialogTitle>
          <DialogDescription v-if="description" class="sr-only">{{ description }}</DialogDescription>
        </template>
        <header
          data-slot="app-dialog-header"
          :class="cn('flex justify-between gap-5 border-b border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_58%,transparent)] px-5 py-3.5 max-[680px]:p-4', description ? 'items-start' : 'items-center', headerClass)"
        >
          <slot name="header">
            <div class="min-w-0">
              <DialogTitle class="m-0 text-lg leading-[1.25] font-[760] text-[var(--ink)]">{{ title }}</DialogTitle>
              <DialogDescription v-if="description" class="mt-[7px] max-w-[76ch] text-[13px] leading-[1.55] text-[var(--muted)] [text-wrap:pretty]">{{ description }}</DialogDescription>
            </div>
          </slot>
          <DialogClose as-child>
            <Button size="icon" class="shrink-0 text-[var(--muted)]" :aria-label="closeLabel">
              <X class="size-4" aria-hidden="true" />
            </Button>
          </DialogClose>
        </header>

        <AppDialogContent :class="contentClass">
          <slot />
        </AppDialogContent>

        <footer
          v-if="$slots.footer"
          data-slot="app-dialog-footer"
          :class="cn('flex items-center justify-end gap-2 border-t border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_48%,transparent)] px-5 py-3.5 max-[680px]:flex-wrap max-[680px]:px-4 max-[680px]:py-3 max-[680px]:[&_[data-slot=button]]:min-h-11', footerClass)"
        >
          <slot name="footer" />
        </footer>
      </DialogContent>
    </DialogPortal>
  </Dialog>
</template>
