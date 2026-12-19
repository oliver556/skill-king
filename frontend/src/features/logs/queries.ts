import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import {
  applyRollbackPlan,
  createRollbackPlan,
  getSkillOperation,
  getToolOperation,
  listApplicationLogs,
  listPluginOperations,
  listSkillOperations,
  listToolOperations,
} from "./api";

export function useApplicationLogsQuery() {
  return useQuery({ queryKey: queryKeys.logs.application(), queryFn: () => listApplicationLogs(200) });
}

export function useToolOperationsQuery() {
  return useQuery({ queryKey: queryKeys.logs.operations(), queryFn: listToolOperations });
}

export function useSkillOperationsQuery() {
  return useQuery({ queryKey: [...queryKeys.logs.operations(), "skills"] as const, queryFn: () => listSkillOperations(50) });
}

export function usePluginOperationsQuery() {
  return useQuery({ queryKey: [...queryKeys.logs.operations(), "plugins"] as const, queryFn: listPluginOperations });
}

export function useToolOperationDetailQuery(id: MaybeRefOrGetter<string | null>) {
  const operationId = computed(() => toValue(id));
  return useQuery({
    queryKey: computed(() => queryKeys.toolOperations.detail(operationId.value ?? "")),
    queryFn: () => getToolOperation(operationId.value!),
    enabled: computed(() => operationId.value !== null),
  });
}

export function useSkillOperationDetailQuery(id: MaybeRefOrGetter<string | null>) {
  const operationId = computed(() => toValue(id));
  return useQuery({
    queryKey: computed(() => queryKeys.operations.detail(operationId.value ?? "")),
    queryFn: () => getSkillOperation(operationId.value!),
    enabled: computed(() => operationId.value !== null),
  });
}

export function useCreateRollbackPlanMutation() {
  return useMutation({
    mutationFn: (operationId: string) => createRollbackPlan(operationId),
  });
}

export function useApplyRollbackPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (planId: string) => applyRollbackPlan(planId),
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.logs.operations() }),
        queryClient.invalidateQueries({ queryKey: queryKeys.operations.all }),
        queryClient.invalidateQueries({ queryKey: queryKeys.skills.all }),
        queryClient.invalidateQueries({ queryKey: queryKeys.overview.all }),
        queryClient.invalidateQueries({ queryKey: queryKeys.plugins.all }),
        queryClient.invalidateQueries({ queryKey: queryKeys.mcp.all }),
        queryClient.invalidateQueries({ queryKey: queryKeys.plans.all }),
      ]);
    },
  });
}
