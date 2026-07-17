<script setup lang="ts">
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogOverlay, AlertDialogPortal, AlertDialogTitle } from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import type { ToolRowView } from "../types";

const props = defineProps<{ open: boolean; tool: ToolRowView | null }>();
const emit = defineEmits<{ "update:open": [open: boolean]; confirm: [tool: ToolRowView] }>();
const copy = useToolsCopy();
</script>

<template><AlertDialog :open="open" @update:open="emit('update:open', $event)"><AlertDialogPortal><AlertDialogOverlay /><AlertDialogContent class="grid w-[min(620px,calc(100vw-32px))] overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border-strong)] bg-[var(--panel)] shadow-[var(--shadow-soft)]"><header class="border-b border-[var(--border)] p-5"><AlertDialogTitle class="text-lg font-[760]">{{ copy.uninstallTitle(tool?.definition.name ?? '') }}</AlertDialogTitle><AlertDialogDescription class="mt-2 text-sm text-[var(--muted)]">{{ copy.uninstallDescription }}</AlertDialogDescription></header><div class="p-5 text-sm text-[var(--muted)]">{{ copy.uninstallRetention }}</div><footer class="flex justify-end gap-2 border-t border-[var(--border)] p-4"><AlertDialogCancel as-child><Button>{{ copy.cancel }}</Button></AlertDialogCancel><AlertDialogAction as-child><Button variant="destructive" @click="tool && emit('confirm', props.tool!)">{{ copy.confirmUninstall }}</Button></AlertDialogAction></footer></AlertDialogContent></AlertDialogPortal></AlertDialog></template>
