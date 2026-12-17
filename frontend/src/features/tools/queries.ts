import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import { getTool, getToolOperation, getToolSettings, listTools, scanTools } from "./api";
import type { ToolId } from "./types";

export function useToolsQuery() {
  return useQuery({ queryKey: queryKeys.tools.lists(), queryFn: listTools });
}

export function useToolSettingsQuery() {
  return useQuery({ queryKey: queryKeys.tools.settings(), queryFn: getToolSettings });
}

export function useToolDetailQuery(id: MaybeRefOrGetter<ToolId | null>) {
  const toolId = computed(() => toValue(id));
  return useQuery({
    queryKey: computed(() => queryKeys.tools.detail(toolId.value ?? "")),
    queryFn: () => getTool(toolId.value!),
    enabled: computed(() => toolId.value !== null),
  });
}

export function useToolOperationQuery(id: MaybeRefOrGetter<string | null>) {
  const operationId = computed(() => toValue(id));
  return useQuery({
    queryKey: computed(() => queryKeys.toolOperations.detail(operationId.value ?? "")),
    queryFn: () => getToolOperation(operationId.value!),
    enabled: computed(() => operationId.value !== null),
    refetchInterval: (query) => {
      const status = query.state.data?.status;
      const active = status === "queued" || status === "running" || status === "awaiting_authorization" || status === "verifying";
      return active ? (document.hidden ? 5000 : 1000) : false;
    },
  });
}

export function useScanToolsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => scanTools(true),
    onSuccess: async () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.tools.all }),
      client.invalidateQueries({ queryKey: queryKeys.clients.all }),
      client.invalidateQueries({ queryKey: queryKeys.overview.all }),
    ]),
  });
}
