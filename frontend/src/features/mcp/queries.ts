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
  deleteMcpSecret,
  getMCPServer,
  listMCPServers,
  listMcpSecrets,
  probeMcpServer,
  scanMCPServers,
  upsertMcpSecret,
  type FixMCPServerRequest,
  type MCPAdoptPlanRequest,
  type MCPBindPlanRequest,
  type MCPDeletePlanRequest,
  type MCPListResponse,
  type MCPProbeRequest,
  type MCPServerItem,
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

export function useProbeMcpServerMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload?: MCPProbeRequest }) =>
      probeMcpServer(id, payload),
    onSuccess: async (result, variables) => {
      queryClient.setQueryData<MCPListResponse | undefined>(queryKeys.mcp.list(), (prev) => {
        if (!prev) return prev;
        return {
          ...prev,
          servers: prev.servers.map((srv) =>
            srv.id === variables.id
              ? {
                  ...srv,
                  lastProbe: result,
                  health: !result.ok && srv.health === "healthy" ? "probe_failed" : srv.health,
                }
              : srv,
          ),
        };
      });
      queryClient.setQueryData<MCPServerItem | undefined>(
        queryKeys.mcp.detail(variables.id),
        (prev) => (prev ? { ...prev, lastProbe: result } : prev),
      );
      await queryClient.invalidateQueries({ queryKey: queryKeys.mcp.details() });
    },
  });
}

export function useMcpSecretsQuery(enabled?: MaybeRefOrGetter<boolean>) {
  return useQuery({
    queryKey: queryKeys.mcp.secrets(),
    queryFn: listMcpSecrets,
    enabled: computed(() => (enabled === undefined ? true : Boolean(toValue(enabled)))),
  });
}

export function useUpsertMcpSecretMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      name,
      value,
      description,
    }: {
      name: string;
      value: string;
      description?: string;
    }) => upsertMcpSecret(name, value, description),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.mcp.secrets() }),
        queryClient.invalidateQueries({ queryKey: queryKeys.mcp.list() }),
      ]);
    },
  });
}

export function useDeleteMcpSecretMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (name: string) => deleteMcpSecret(name),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.mcp.secrets() }),
        queryClient.invalidateQueries({ queryKey: queryKeys.mcp.list() }),
      ]);
    },
  });
}
