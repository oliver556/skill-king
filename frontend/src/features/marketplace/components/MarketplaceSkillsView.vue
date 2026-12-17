<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useRouter } from "vue-router";

import { useApplyPlanMutation } from "@/features/assets/skills/mutations";
import { useMarketplaceCopy } from "../i18n";
import {
  useCreateMarketplaceInstallIntentMutation,
  useCreateMarketplaceInstallPlanMutation,
  flattenMarketplaceSkillPages,
  useMarketplaceSkillsQuery,
} from "../queries";
import { sortMarketplaceSkills } from "../presentation";
import type { MarketplaceLayout, MarketplaceSort } from "../types";
import MarketplaceControls from "./MarketplaceControls.vue";
import MarketplaceSkillDialog from "./MarketplaceSkillDialog.vue";
import MarketplaceSkillList from "./MarketplaceSkillList.vue";
import MarketplaceLoadMore from "./MarketplaceLoadMore.vue";

const liveQuery = shallowRef("");
const submittedQuery = shallowRef("");
const layout = shallowRef<MarketplaceLayout>("card");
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

const marketplacePages = computed(() => skillsQuery.data.value?.pages ?? []);
const marketplaceItems = computed(() => flattenMarketplaceSkillPages(marketplacePages.value));
const latestPage = computed(() => marketplacePages.value.at(-1));
const visibleSkills = computed(() => {
  return sortMarketplaceSkills(marketplaceItems.value, sort.value);
});

async function loadMore() {
  if (!skillsQuery.hasNextPage.value || skillsQuery.isFetchingNextPage.value) return;
  await skillsQuery.fetchNextPage();
}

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
    if (!plan.skillId) throw new Error(copy.value.actions.installFailed);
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
    <div v-if="installError" class="fixed right-6 bottom-6 z-[110] max-w-[min(420px,calc(100vw-32px))] rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-3 text-sm text-[var(--ink)] shadow-[0_18px_46px_rgba(3,7,13,.34)] max-[680px]:right-3 max-[680px]:bottom-3" role="alert" aria-live="assertive">{{ installError }}</div>
    <MarketplaceSkillDialog
      v-if="selectedSkillId !== null"
      :inline="true"
      :open="true"
      :skill-id="selectedSkillId"
      @close="selectedSkillId = null"
      @install="startInstall"
      @open-local="openLocal"
    />
    <template v-else>
    <MarketplaceControls v-model:search="liveQuery" v-model:layout="layout" v-model:sort="sort" />
    <MarketplaceSkillList
      :items="visibleSkills"
      :layout="layout"
      :pending="skillsQuery.isPending.value"
      :error="skillsQuery.isError.value && visibleSkills.length === 0"
      :installing-item-id="installingItemId"
      :cache-status="latestPage?.cacheStatus"
      :fetched-at="latestPage?.fetchedAt"
      @retry="skillsQuery.refetch()"
      @select="selectedSkillId = $event"
      @install="startInstall"
      @open-local="openLocal"
    />
    <MarketplaceLoadMore
      :has-more="skillsQuery.hasNextPage.value"
      :loading="skillsQuery.isFetchingNextPage.value"
      :error="skillsQuery.isFetchNextPageError.value"
      @load-more="loadMore"
    />
    </template>
  </div>
</template>
