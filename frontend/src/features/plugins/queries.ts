import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import { applyPluginPlan, createPluginPlan, getPlugin, listPluginOperations, listPlugins, scanPlugins } from "./api";
import { mapPluginSnapshot, mapPluginSummary } from "./mappers";
import type { PluginOperation } from "./types";

export function usePluginsQuery() {
  return useQuery({ queryKey: queryKeys.plugins.list(), queryFn: async () => mapPluginSnapshot(await listPlugins()) });
}

export function usePluginDetailQuery(id: MaybeRefOrGetter<string | null | undefined>) {
  const pluginId = computed(() => toValue(id) ?? "");
  return useQuery({
    queryKey: computed(() => queryKeys.plugins.detail(pluginId.value)),
    queryFn: async () => mapPluginSummary(await getPlugin(pluginId.value)),
    enabled: computed(() => pluginId.value.length > 0),
  });
}

export function usePluginOperationsQuery() {
  return useQuery({ queryKey: queryKeys.plugins.operations(), queryFn: listPluginOperations });
}

async function invalidatePluginData(queryClient: ReturnType<typeof useQueryClient>) {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.plugins.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.plans.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.operations.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.skills.all }),
  ]);
}

export function useScanPluginsMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => mapPluginSnapshot(await scanPlugins()),
    onSuccess: () => invalidatePluginData(queryClient),
  });
}

export function useCreatePluginPlanMutation() {
  return useMutation({
    mutationFn: ({ id, action, expectedContentHash }: { id: string; action: PluginOperation; expectedContentHash: string }) =>
      createPluginPlan(id, action, expectedContentHash),
  });
}

export function useApplyPluginPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: applyPluginPlan,
    onSettled: () => invalidatePluginData(queryClient),
  });
}
