<template>
  <div class="mx-auto grid w-full min-w-0 grid-cols-[minmax(0,1fr)] gap-6">
    <SkillWorkspace
      v-if="kind === 'skills'"
      :state="state"
      :import-requested="importRequested"
      :requested-skill-id="requestedSkillId"
      @set-state="setState"
      @close-import="closeImport"
      @clear-requested-skill="clearRequestedSkill"
    />

    <McpWorkspace v-else-if="kind === 'mcp'" />
    <CommandsWorkspace v-else-if="kind === 'slash-commands'" />

    <template v-else>
      <section class="grid min-h-[116px] grid-cols-[minmax(0,1fr)_auto] items-center gap-[18px] rounded-[var(--radius-lg)] border border-[var(--border)] bg-[linear-gradient(135deg,color-mix(in_srgb,var(--accent-soft)_54%,transparent),transparent_46%),color-mix(in_srgb,var(--panel)_94%,transparent)] px-5 py-[18px] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_5%,transparent)] max-[680px]:grid-cols-1">
      <div>
          <h1 class="mt-[7px] text-2xl leading-[1.08] font-[760] tracking-[-.03em] text-[var(--ink)] [text-wrap:balance]">{{ activeAsset.label }}</h1>
          <p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)] [text-wrap:pretty]">{{ copy.empty.notStartedCopy(activeAsset.label) }}</p>
      </div>
      <div class="grid justify-items-end gap-2.5 max-[680px]:justify-items-start">
        <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-[3px]">
          <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)]" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': state === 'in-use' }" @click="setState('in-use')">{{ common.state.inUse }}</Button>
          <Button variant="ghost" size="sm" class="min-h-8 border-transparent bg-transparent px-[11px] text-xs text-[var(--muted)]" :class="{ 'bg-[var(--panel-3)] text-[var(--ink)] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_8%,transparent)]': state === 'review' }" @click="setState('review')">{{ common.state.needsReview }}</Button>
        </div>
      </div>
      </section>

      <section class="grid min-h-[360px] justify-items-center gap-3.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-[18px] py-[42px] text-center">
        <div class="grid size-[58px] place-items-center rounded-[15px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-xl font-extrabold text-[var(--accent)]">{{ activeAsset.short }}</div>
        <div class="text-lg font-[760] tracking-[-.02em]">{{ copy.empty.notStartedTitle(activeAsset.label) }}</div>
        <p class="max-w-[52ch] text-[var(--muted)]">{{ copy.empty.notStartedCopy(activeAsset.label) }}</p>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";

import { useCommonCopy } from "@/i18n";
import { Button } from "@/components/ui/button";

import CommandsWorkspace from "@/features/commands/components/CommandsWorkspace.vue";
import McpWorkspace from "@/features/mcp/components/McpWorkspace.vue";
import SkillWorkspace from "../components/SkillWorkspace.vue";
import { useAssetsCopy } from "../i18n";
import type { SkillWorkspaceState } from "../types";

const route = useRoute();
const router = useRouter();
const assetKinds = ["skills", "slash-commands", "mcp"] as const;
const copy = useAssetsCopy();
const common = useCommonCopy();

type AssetKind = (typeof assetKinds)[number];
type AssetState = SkillWorkspaceState;

const assetOptions = computed(() => [
  { kind: "skills", label: copy.value.assets.skills, short: "SK" },
  { kind: "slash-commands", label: copy.value.assets.slashCommands, short: "/" },
  { kind: "mcp", label: copy.value.assets.mcp, short: "MC" },
] as const);
const kind = computed<AssetKind>(() => {
  const value = route.query.kind;
  return assetKinds.includes(value as AssetKind) ? (value as AssetKind) : "skills";
});
const state = computed<AssetState>(() => (route.query.state === "review" ? "review" : "in-use"));
const importRequested = computed(() => route.query.dialog === "import");
const requestedSkillId = computed(() => typeof route.query.skillId === "string" ? route.query.skillId : undefined);
const activeAsset = computed(() => assetOptions.value.find((asset) => asset.kind === kind.value) ?? assetOptions.value[0]);

function setState(nextState: AssetState) {
  router.push({ path: "/assets", query: { kind: kind.value, state: nextState } });
}

function closeImport() {
  router.replace({ path: "/assets", query: { kind: kind.value, state: state.value } });
}

function clearRequestedSkill() {
  router.replace({ path: "/assets", query: { kind: kind.value, state: state.value } });
}
</script>
