<script setup lang="ts">
import { RefreshCw } from "lucide-vue-next";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import type { ToolListResponse } from "../types";

defineProps<{ summary: ToolListResponse["summary"]; scanning: boolean }>();
const emit = defineEmits<{ scan: [] }>();
const copy = useToolsCopy();
</script>

<template>
  <header class="flex items-end justify-between gap-4 max-[680px]:items-start">
    <div><h1 class="text-2xl leading-[1.08] font-[760]">{{ copy.title }}</h1><p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)]">{{ copy.description }}</p><div class="mt-3 flex flex-wrap gap-2"><Badge variant="success">{{ copy.detected(summary.detected) }}</Badge><Badge variant="warning">{{ copy.updates(summary.updatesAvailable) }}</Badge><Badge>{{ copy.missing(summary.notInstalled) }}</Badge></div></div>
    <Button :disabled="scanning" @click="emit('scan')"><RefreshCw class="size-4" :class="{ 'animate-spin': scanning }" aria-hidden="true" />{{ copy.rescan }}</Button>
  </header>
</template>
