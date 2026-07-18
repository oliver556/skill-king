import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import {
  createMarketplaceInstallIntent,
  createMarketplaceInstallPlan,
  getMarketplaceSkill,
  listMarketplaceSkills,
} from "./api";
import type { MarketplaceInstallPlanRequestDto, MarketplaceSkillPageDto, MarketplaceSkillSummaryDto } from "./types";

function normalizeMarketplaceQuery(query: string): string {
  return query.trim().toLocaleLowerCase();
}

export function marketplacePageQueryKey(query: string) {
  return queryKeys.marketplace.page(normalizeMarketplaceQuery(query));
}

export function marketplaceDetailQueryKey(id: string) {
  return queryKeys.marketplace.detail(id);
}

export function useMarketplaceSkillsQuery(query: MaybeRefOrGetter<string>) {
  const submittedQuery = computed(() => toValue(query).trim());
  return useInfiniteQuery({
    queryKey: computed(() => marketplacePageQueryKey(submittedQuery.value)),
    initialPageParam: 0,
    queryFn: ({ pageParam }) => listMarketplaceSkills(submittedQuery.value, pageParam),
    getNextPageParam: (lastPage) => lastPage.hasMore ? lastPage.nextOffset ?? undefined : undefined,
  });
}

export function flattenMarketplaceSkillPages(pages: MarketplaceSkillPageDto[] | undefined): MarketplaceSkillSummaryDto[] {
  const items: MarketplaceSkillSummaryDto[] = [];
  const seen = new Set<string>();
  for (const page of pages ?? []) {
    for (const item of page.items) {
      if (seen.has(item.id)) continue;
      seen.add(item.id);
      items.push(item);
    }
  }
  return items;
}

export function useMarketplaceSkillDetailQuery(id: MaybeRefOrGetter<string | null | undefined>) {
  const itemID = computed(() => toValue(id) ?? "");
  return useQuery({
    queryKey: computed(() => marketplaceDetailQueryKey(itemID.value)),
    queryFn: () => getMarketplaceSkill(itemID.value),
    enabled: computed(() => itemID.value.length > 0),
  });
}

export function useCreateMarketplaceInstallIntentMutation() {
  return useMutation({ mutationFn: (itemId: string) => createMarketplaceInstallIntent(itemId) });
}

export function useCreateMarketplaceInstallPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ intentId, request }: { intentId: string; request: MarketplaceInstallPlanRequestDto }) =>
      createMarketplaceInstallPlan(intentId, request),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.plans.all }),
  });
}
