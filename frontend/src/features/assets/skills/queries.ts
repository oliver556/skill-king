import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import { getSkill, listSkills, scanSkills } from "./api";
import { mapSkillDetail, mapSkillScan } from "./mappers";
import type { SkillListView, SkillScanModel } from "./types";

export function catalogMatchRefetchInterval(data: Pick<SkillScanModel, "catalogMatchPending"> | undefined) {
  return data?.catalogMatchPending ? 1_500 : false;
}

export function useSkillsQuery(view: MaybeRefOrGetter<SkillListView>) {
  const resolvedView = computed(() => toValue(view));
  return useQuery({
    queryKey: computed(() => queryKeys.skills.list(resolvedView.value)),
    queryFn: async () => mapSkillScan(await listSkills(resolvedView.value)),
    refetchInterval: (query) => catalogMatchRefetchInterval(query.state.data),
  });
}

export function useSkillDetailQuery(id: MaybeRefOrGetter<string | null | undefined>) {
  const skillId = computed(() => toValue(id) ?? "");
  return useQuery({
    queryKey: computed(() => queryKeys.skills.detail(skillId.value)),
    queryFn: async () => mapSkillDetail(await getSkill(skillId.value)),
    enabled: computed(() => skillId.value.length > 0),
  });
}

export function useScanSkillsMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => mapSkillScan(await scanSkills()),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.skills.lists() });
    },
  });
}
