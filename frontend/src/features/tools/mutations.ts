import { useMutation, useQueryClient } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { startToolAction } from "./api";
import type { ToolAction, ToolId } from "./types";

export interface ToolActionVariables {
  id: ToolId;
  action: ToolAction;
  version?: string;
  channel?: string;
}

export function useToolActionMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: ToolActionVariables) => startToolAction(
      variables.id,
      variables.action,
      crypto.randomUUID(),
      variables.version,
      variables.channel,
    ),
    onSuccess: async () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.tools.all }),
      client.invalidateQueries({ queryKey: queryKeys.clients.all }),
      client.invalidateQueries({ queryKey: queryKeys.toolOperations.all }),
      client.invalidateQueries({ queryKey: queryKeys.overview.all }),
    ]),
  });
}
