<script setup lang="ts">
import { Package, RefreshCw } from "lucide-vue-next";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import type { ToolListResponse, ToolSettingsResponse } from "../types";

const props = defineProps<{
  summary: ToolListResponse["summary"];
  scanning: boolean;
  settings?: ToolSettingsResponse | null;
}>();
const emit = defineEmits<{ scan: []; openSettings: [] }>();
const copy = useToolsCopy();
</script>

<template>
  <header class="flex items-end justify-between gap-4 max-[680px]:flex-col max-[680px]:items-start">
    <div>
      <h1 class="text-2xl leading-[1.08] font-[760]">{{ copy.title }}</h1>
      <p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)]">{{ copy.description }}</p>
      <div class="mt-3 flex flex-wrap gap-2">
        <Badge variant="success">{{ copy.detected(summary.detected) }}</Badge>
        <Badge variant="warning">{{ copy.updates(summary.updatesAvailable) }}</Badge>
        <Badge>{{ copy.missing(summary.notInstalled) }}</Badge>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button type="button" :title="props.settings?.effectiveNpmRegistry" @click="emit('openSettings')">
        <Package class="size-4" aria-hidden="true" />
        {{ copy.configureSource }}: {{ copy.settings.shortModes[props.settings?.npmRegistryMode ?? 'official'] }}
      </Button>
      <Button :disabled="scanning" @click="emit('scan')">
        <RefreshCw class="size-4" :class="{ 'animate-spin': scanning }" aria-hidden="true" />
        {{ copy.rescan }}
      </Button>
    </div>
  </header>
</template>
