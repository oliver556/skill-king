<script setup lang="ts">
import { Trash2, TriangleAlert } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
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
import { useAssetsCopy } from "../i18n";
import type { SkillRecord } from "../types";

withDefaults(defineProps<{ open: boolean; skill: SkillRecord; pending?: boolean }>(), {
  pending: false,
});

const emit = defineEmits<{
  confirm: [skill: SkillRecord, options?: { skipBackup?: boolean }];
  "update:open": [open: boolean];
}>();

const copy = useAssetsCopy();
</script>

<template>
  <AlertDialog :open="open" @update:open="emit('update:open', $event)">
    <AlertDialogPortal>
      <AlertDialogOverlay />
      <AlertDialogContent class="grid w-[min(480px,calc(100vw-32px))] gap-0 overflow-hidden rounded-[var(--radius-lg)] border border-[var(--destructive-line)] bg-[var(--panel)] shadow-[0_28px_80px_rgb(3_7_13/48%)]">
        <div class="grid gap-4 p-5 max-[560px]:p-4">
          <div class="flex items-start gap-3">
            <span class="grid size-9 shrink-0 place-items-center rounded-[var(--radius-sm)] bg-[var(--destructive-soft)] text-[var(--destructive)]"><TriangleAlert class="size-5" aria-hidden="true" /></span>
            <div class="min-w-0">
              <AlertDialogTitle class="text-lg leading-[1.25] font-[760] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.deleteTitle(skill.name) }}</AlertDialogTitle>
              <AlertDialogDescription class="mt-1.5 text-[13px] leading-[1.55] text-[var(--muted)]">{{ copy.skillWorkspace.dialog.deleteBindings(skill.harnesses.length) }}</AlertDialogDescription>
            </div>
          </div>
          <p class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-[13px] leading-[1.55] text-[var(--muted)]">{{ copy.skillWorkspace.dialog.deletePreservesExternal }}</p>
        </div>
        <div class="flex flex-wrap justify-end gap-2 border-t border-[var(--border)] px-5 py-3.5 max-[560px]:px-4 max-[560px]:[&_[data-slot=button]]:flex-1">
          <AlertDialogCancel as-child><Button :disabled="pending">{{ copy.skillWorkspace.dialog.cancel }}</Button></AlertDialogCancel>
          <Button variant="outline" :disabled="pending" @click="emit('confirm', skill, { skipBackup: false })">备份并删除</Button>
          <AlertDialogAction as-child><Button variant="destructive" :loading="pending" @click="emit('confirm', skill, { skipBackup: true })"><Trash2 class="size-4" aria-hidden="true" />直接删除（不备份）</Button></AlertDialogAction>
        </div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialog>
</template>
