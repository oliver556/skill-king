<script setup lang="ts">
import { computed, nextTick, shallowRef, useTemplateRef, watch } from "vue";
import { Check, Copy, Terminal } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useToolOperationStream } from "../composables/useToolOperationStream";
import { useToolsCopy } from "../i18n";
import type { ToolAction, ToolOperationStatus } from "../types";

interface Props {
  open: boolean;
  operationId: string | null;
  toolName: string;
  action: ToolAction;
  initialStatus?: ToolOperationStatus;
}

const props = withDefaults(defineProps<Props>(), { initialStatus: "queued" });
const emit = defineEmits<{ "update:open": [open: boolean] }>();
const copy = useToolsCopy();
const copied = shallowRef(false);
const terminal = useTemplateRef<HTMLElement>("terminal");
const { chunks, output, status, disconnect } = useToolOperationStream(
  () => props.operationId,
  () => props.open,
  () => props.initialStatus,
);

const title = computed(() => `${copy.value.actions[props.action]} ${props.toolName}`);

watch(chunks, async () => {
  await nextTick();
  if (terminal.value) terminal.value.scrollTop = terminal.value.scrollHeight;
});

async function copyOutput() {
  await navigator.clipboard.writeText(output.value);
  copied.value = true;
  window.setTimeout(() => { copied.value = false; }, 1200);
}

function setOpen(open: boolean) {
  if (!open) {
    disconnect();
    copied.value = false;
  }
  emit("update:open", open);
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="title"
    :close-label="copy.live.closeLabel"
    size="xl"
    class="h-[min(720px,calc(100dvh-48px))]"
    content-class="grid min-h-0 bg-[#080b10] !p-0"
    footer-class="justify-end"
    @update:open="setOpen"
  >
    <template #header>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2.5">
          <Terminal class="size-[18px] text-[var(--accent)]" aria-hidden="true" />
          <h2 class="text-lg leading-[1.2] font-[760] text-[var(--ink)]">{{ title }}</h2>
          <Badge :variant="status === 'failed' ? 'warning' : status === 'succeeded' ? 'success' : 'default'">{{ copy.status[status] }}</Badge>
          <span v-if="status === 'queued' || status === 'running' || status === 'awaiting_authorization' || status === 'verifying'" class="flex items-center gap-1.5 text-xs text-[var(--success)]"><span class="size-1.5 animate-pulse rounded-full bg-current" />{{ copy.live.live }}</span>
        </div>
        <div class="mt-2 font-[var(--font-mono)] text-xs text-[var(--muted)]">Operation {{ operationId }}</div>
      </div>
    </template>

    <div ref="terminal" class="min-h-0 overflow-auto p-5 font-[var(--font-mono)] text-[12px] leading-[1.7] text-[#d6deeb] max-[680px]:p-4" role="log" :aria-label="copy.live.outputLabel">
      <div v-if="chunks.length === 0" class="text-[#718096]">{{ copy.live.waiting }}</div>
      <span v-for="chunk in chunks" :key="chunk.id" class="whitespace-pre-wrap break-words" :class="chunk.stream === 'stderr' ? 'text-[var(--warning)]' : ''">{{ chunk.data }}</span>
    </div>

    <template #footer>
      <Button :disabled="!output" @click="copyOutput">
        <Check v-if="copied" class="size-4" aria-hidden="true" />
        <Copy v-else class="size-4" aria-hidden="true" />
        {{ copied ? copy.live.copied : copy.live.copy }}
      </Button>
      <Button @click="setOpen(false)">{{ copy.live.close }}</Button>
    </template>
  </AppDialog>
</template>
