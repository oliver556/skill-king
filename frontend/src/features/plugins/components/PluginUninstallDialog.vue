<script setup lang="ts">
import { X } from "lucide-vue-next";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { usePluginCopy } from "../i18n";
import type { PluginRecord } from "../types";

defineProps<{ open: boolean; plugin: PluginRecord }>();

const emit = defineEmits<{
  confirm: [plugin: PluginRecord];
  "update:open": [open: boolean];
}>();

const copy = usePluginCopy();
</script>

<template>
  <AlertDialog :open="open" @update:open="emit('update:open', $event)">
    <AlertDialogPortal>
      <AlertDialogOverlay />
      <AlertDialogContent class="grid w-[min(820px,calc(100vw-48px))] max-h-[calc(100dvh-48px)] grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border-strong)] bg-[var(--panel)] shadow-[0_28px_80px_rgb(3_7_13/48%)] max-[680px]:w-[calc(100vw-24px)] max-[680px]:max-h-[calc(100dvh-24px)]">
        <header class="flex items-start justify-between gap-5 border-b border-[var(--border)] bg-[var(--panel-2)] px-5 py-[18px] max-[680px]:p-4">
          <div>
            <AlertDialogTitle class="text-lg font-[760]">{{ copy.operation.uninstallTitle(plugin.name) }}</AlertDialogTitle>
            <AlertDialogDescription class="mt-2 max-w-[70ch] text-[13px] leading-relaxed text-[var(--muted)]">{{ copy.operation.uninstallDescription }}</AlertDialogDescription>
          </div>
          <AlertDialogCancel as-child><Button size="icon" :aria-label="copy.actions.close"><X class="size-4" aria-hidden="true" /></Button></AlertDialogCancel>
        </header>
        <div class="overflow-y-auto p-5 max-[680px]:p-4">
          <div class="grid gap-2">
            <div v-for="component in plugin.components" :key="component.id" class="flex min-h-[48px] items-center justify-between gap-3 border-b border-[var(--border)] py-2 last:border-b-0"><div><strong class="block text-[13px]">{{ component.name }}</strong><span class="mt-1 block text-[11px] text-[var(--muted)]">{{ component.detail }}</span></div><Badge variant="destructive">{{ copy.actions.uninstall }}</Badge></div>
          </div>
        </div>
        <footer class="flex items-center justify-end gap-2 border-t border-[var(--border)] bg-[var(--panel-2)] px-5 py-3.5 max-[680px]:px-4 max-[680px]:[&_[data-slot=button]]:min-h-11">
          <AlertDialogCancel as-child><Button>{{ copy.actions.cancel }}</Button></AlertDialogCancel>
          <AlertDialogAction as-child><Button variant="destructive" @click="emit('confirm', plugin)">{{ copy.operation.uninstallConfirm }}</Button></AlertDialogAction>
        </footer>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialog>
</template>
