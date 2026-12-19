import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { queryKeys } from "@/api/queryKeys";

import {
  applyMCPPlan,
  createMCPAdoptPlan,
  createMCPBindPlan,
  createMCPDeletePlan,
  createMCPFixPlan,
  createMCPSyncPlan,
  createMCPUnbindPlan,
  createMCPUpsertPlan,
  getMCPServer,
  listMCPServers,
  scanMCPServers,
  type FixMCPServerRequest,
  type MCPAdoptPlanRequest,
  type MCPBindPlanRequest,
  type MCPDeletePlanRequest,
  type MCPSyncPlanRequest,
  type MCPUnbindPlanRequest,
  type UpsertMCPServerRequest,
} from "./api";

async function invalidateMCPData(queryClient: QueryClient) {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.mcp.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.operations.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.logs.operations() }),
    queryClient.invalidateQueries({ queryKey: queryKeys.overview.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.plans.all }),
  ]);
}

export function useMCPServersQuery() {
  return useQuery({
    queryKey: queryKeys.mcp.list(),
    queryFn: listMCPServers,
  });
}

export function useMCPServerDetailQuery(id: MaybeRefOrGetter<string | null>) {
  const serverId = computed(() => toValue(id));
  return useQuery({
    queryKey: computed(() => queryKeys.mcp.detail(serverId.value ?? "")),
    queryFn: () => getMCPServer(serverId.value!),
    enabled: computed(() => serverId.value !== null && serverId.value.length > 0),
  });
}

export function useScanMCPServersMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => scanMCPServers(),
    onSuccess: async (snapshot) => {
      queryClient.setQueryData(queryKeys.mcp.list(), snapshot);
      await queryClient.invalidateQueries({ queryKey: queryKeys.mcp.details() });
    },
  });
}

export function useCreateMCPUpsertPlanMutation() {
  return useMutation({
    mutationFn: (payload: UpsertMCPServerRequest) => createMCPUpsertPlan(payload),
  });
}

export function useCreateMCPAdoptPlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload?: MCPAdoptPlanRequest }) =>
      createMCPAdoptPlan(id, payload),
  });
}

export function useCreateMCPBindPlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: MCPBindPlanRequest }) =>
      createMCPBindPlan(id, payload),
  });
}

export function useCreateMCPUnbindPlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: MCPUnbindPlanRequest }) =>
      createMCPUnbindPlan(id, payload),
  });
}

export function useCreateMCPSyncPlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: MCPSyncPlanRequest }) =>
      createMCPSyncPlan(id, payload),
  });
}

export function useCreateMCPFixPlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload?: FixMCPServerRequest }) =>
      createMCPFixPlan(id, payload),
  });
}

export function useCreateMCPDeletePlanMutation() {
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload?: MCPDeletePlanRequest }) =>
      createMCPDeletePlan(id, payload),
  });
}

export function useApplyMCPPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (planId: string) => applyMCPPlan(planId),
    onSuccess: async (result) => {
      if (result.mcpSnapshot) {
        queryClient.setQueryData(queryKeys.mcp.list(), result.mcpSnapshot);
      }
      await invalidateMCPData(queryClient);
    },
  });
}
