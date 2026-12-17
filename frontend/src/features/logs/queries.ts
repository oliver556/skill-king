import { useQuery } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import { getToolOperation, listApplicationLogs, listPluginOperations, listSkillOperations, listToolOperations } from "./api";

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
