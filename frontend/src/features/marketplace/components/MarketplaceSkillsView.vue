<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useRouter } from "vue-router";

import { useMarketplaceSkillsQuery } from "../queries";
import { sortMarketplaceSkills } from "../presentation";
import type { MarketplaceLayout, MarketplaceSort } from "../types";
import MarketplaceControls from "./MarketplaceControls.vue";
import MarketplaceInstallDialog from "./MarketplaceInstallDialog.vue";
import MarketplaceSkillDialog from "./MarketplaceSkillDialog.vue";
import MarketplaceSkillList from "./MarketplaceSkillList.vue";

const liveQuery = shallowRef("");
const submittedQuery = shallowRef("");
const layout = shallowRef<MarketplaceLayout>("list");
const sort = shallowRef<MarketplaceSort>("popular");
const selectedSkillId = shallowRef<string | null>(null);
const installItemId = shallowRef<string | null>(null);
const router = useRouter();
const skillsQuery = useMarketplaceSkillsQuery(submittedQuery);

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

function startInstall(itemId: string) {
  selectedSkillId.value = null;
  installItemId.value = itemId;
}

function openLocal(localSkillId: string) {
  selectedSkillId.value = null;
  installItemId.value = null;
  void router.push({
    path: "/assets",
    query: { kind: "skills", state: "in-use", skillId: localSkillId },
  });
}
</script>

<template>
  <div class="grid gap-3.5">
    <MarketplaceControls v-model:search="liveQuery" v-model:layout="layout" v-model:sort="sort" :result-count="visibleSkills.length" />
    <MarketplaceSkillList
      :items="visibleSkills"
      :layout="layout"
      :pending="skillsQuery.isPending.value"
      :error="skillsQuery.isError.value"
      :cache-status="skillsQuery.data.value?.cacheStatus"
      :fetched-at="skillsQuery.data.value?.fetchedAt"
      @retry="skillsQuery.refetch()"
      @select="selectedSkillId = $event"
      @open-local="openLocal"
    />
    <MarketplaceSkillDialog
      :open="selectedSkillId !== null"
      :skill-id="selectedSkillId"
      @close="selectedSkillId = null"
      @install="startInstall"
      @open-local="openLocal"
    />
    <MarketplaceInstallDialog
      :open="installItemId !== null"
      :item-id="installItemId"
      @close="installItemId = null"
      @installed="openLocal"
    />
  </div>
</template>
