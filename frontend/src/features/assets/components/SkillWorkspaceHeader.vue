<script setup lang="ts">
import { useCommonCopy } from "@/i18n";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { useAssetsCopy } from "../i18n";
import type { SkillWorkspaceState } from "../types";

interface Props {
  state: SkillWorkspaceState;
  skillCount: number;
  partialCount: number;
  sourceCount: number;
  managedCount: number;
  reviewCount: number;
}

defineProps<Props>();

const emit = defineEmits<{
  setState: [state: SkillWorkspaceState];
  importFolder: [];
}>();

const common = useCommonCopy();
const copy = useAssetsCopy();
</script>

<template>
  <header class="mb-[18px] flex items-end justify-between gap-5 max-[680px]:mb-[19px] max-[680px]:flex-col max-[680px]:items-stretch">
    <div class="min-w-0">
      <h1 class="text-2xl leading-[1.08] font-[760] text-[var(--ink)] [text-wrap:balance]">{{ copy.skillWorkspace.title }}</h1>
      <p class="mt-2 max-w-[72ch] text-sm text-[var(--muted)] [text-wrap:pretty]">{{ copy.skillWorkspace.description }}</p>
      <div class="mt-2.5 flex flex-wrap gap-1.5">
        <template v-if="state === 'in-use'">
          <Badge variant="success">{{ copy.skillWorkspace.stats.inUse(skillCount) }}</Badge>
          <Badge variant="warning">{{ copy.skillWorkspace.stats.partial(partialCount) }}</Badge>
          <Badge>{{ copy.skillWorkspace.stats.sources(sourceCount) }}</Badge>
        </template>
        <template v-else>
          <Badge variant="warning">{{ copy.skillWorkspace.stats.waiting(skillCount) }}</Badge>
          <Badge>{{ copy.skillWorkspace.stats.sources(sourceCount) }}</Badge>
        </template>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2.5 max-[680px]:justify-between max-[680px]:[&_[data-slot=button]]:min-h-11">
      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]" :aria-label="copy.skillWorkspace.title">
        <Button
          variant="ghost"
          size="sm"
          class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-11"
          :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': state === 'in-use' }"
          type="button"
          :aria-pressed="state === 'in-use'"
          @click="emit('setState', 'in-use')"
        >
          {{ common.state.inUse }} <span class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ managedCount }}</span>
        </Button>
        <Button
          variant="ghost"
          size="sm"
          class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)] max-[680px]:min-h-11"
          :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': state === 'review' }"
          type="button"
          :aria-pressed="state === 'review'"
          @click="emit('setState', 'review')"
        >
          {{ common.state.needsReview }} <span class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">{{ reviewCount }}</span>
        </Button>
      </div>
      <Button variant="primary" @click="emit('importFolder')">
        {{ common.actions.importFolder }}
      </Button>
    </div>
  </header>
</template>
