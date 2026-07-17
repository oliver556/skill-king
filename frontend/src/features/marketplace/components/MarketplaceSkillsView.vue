<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useRouter } from "vue-router";

import { useApplyPlanMutation } from "@/features/assets/skills/mutations";
import { useMarketplaceCopy } from "../i18n";
import {
  useCreateMarketplaceInstallIntentMutation,
  useCreateMarketplaceInstallPlanMutation,
  useMarketplaceSkillsQuery,
} from "../queries";
import { sortMarketplaceSkills } from "../presentation";
import type { MarketplaceLayout, MarketplaceSort } from "../types";
import MarketplaceControls from "./MarketplaceControls.vue";
import MarketplaceSkillDialog from "./MarketplaceSkillDialog.vue";
import MarketplaceSkillList from "./MarketplaceSkillList.vue";

const liveQuery = shallowRef("");
const submittedQuery = shallowRef("");
const layout = shallowRef<MarketplaceLayout>("list");
const sort = shallowRef<MarketplaceSort>("popular");
const selectedSkillId = shallowRef<string | null>(null);
const installingItemId = shallowRef<string | null>(null);
const installError = shallowRef("");
const router = useRouter();
const copy = useMarketplaceCopy();
const skillsQuery = useMarketplaceSkillsQuery(submittedQuery);
const intentMutation = useCreateMarketplaceInstallIntentMutation();
const planMutation = useCreateMarketplaceInstallPlanMutation();
const applyMutation = useApplyPlanMutation();

watch(liveQuery, (value, _previous, onCleanup) => {
  const query = value.trim();
  if (query.length < 2) {
    submittedQuery.value = "";
    return;
  }
  const timer = window.setTimeout(() => { submittedQuery.value = query; }, 300);
  onCleanup(() => window.clearTimeout(timer));
});

const visibleSkills = computed(() => {
  return sortMarketplaceSkills(skillsQuery.data.value?.items ?? [], sort.value);
});

async function startInstall(itemId: string) {
  if (installingItemId.value) return;
  selectedSkillId.value = null;
  installingItemId.value = itemId;
  installError.value = "";
  try {
    const intent = await intentMutation.mutateAsync(itemId);
    if (intent.localSkillId) {
      openLocal(intent.localSkillId, intent.localSkillState === "needs_review" ? "needs_review" : "in_use");
      return;
    }
    const plan = await planMutation.mutateAsync({ intentId: intent.intent.id, request: {} });
    if (!plan.canApply) {
      throw new Error(plan.conflicts.map((conflict) => conflict.message).join("; ") || copy.value.actions.installFailed);
    }
    await applyMutation.mutateAsync(plan.id);
    openLocal(plan.skillId, "in_use");
  } catch (error) {
    installError.value = error instanceof Error && error.message ? error.message : copy.value.actions.installFailed;
  } finally {
    installingItemId.value = null;
  }
}

function openLocal(localSkillId: string, state: "in_use" | "needs_review" = "in_use") {
  selectedSkillId.value = null;
  void router.push({
    path: "/assets",
    query: { kind: "skills", state: state === "needs_review" ? "review" : "in-use", skillId: localSkillId },
  });
}
</script>

<template>
  <div class="grid gap-3.5">
    <MarketplaceControls v-model:search="liveQuery" v-model:layout="layout" v-model:sort="sort" :result-count="visibleSkills.length" />
    <div v-if="installError" class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-sm text-[var(--ink)]" role="alert">{{ installError }}</div>
    <MarketplaceSkillList
      :items="visibleSkills"
      :layout="layout"
      :pending="skillsQuery.isPending.value"
      :error="skillsQuery.isError.value"
      :installing-item-id="installingItemId"
      :cache-status="skillsQuery.data.value?.cacheStatus"
      :fetched-at="skillsQuery.data.value?.fetchedAt"
      @retry="skillsQuery.refetch()"
      @select="selectedSkillId = $event"
      @install="startInstall"
      @open-local="openLocal"
    />
    <MarketplaceSkillDialog
      :open="selectedSkillId !== null"
      :skill-id="selectedSkillId"
      @close="selectedSkillId = null"
      @install="startInstall"
      @open-local="openLocal"
    />
  </div>
</template>
