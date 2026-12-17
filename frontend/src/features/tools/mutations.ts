import { useMutation, useQueryClient } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { startToolAction, updateToolSettings } from "./api";
import type { ToolAction, ToolId, ToolSettingsUpdateRequest } from "./types";

export interface ToolActionVariables {
  id: ToolId;
  action: ToolAction;
  version?: string;
  channel?: string;
  forceOfficialRegistry?: boolean;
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
      variables.forceOfficialRegistry,
    ),
    onSuccess: async () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.tools.all }),
      client.invalidateQueries({ queryKey: queryKeys.clients.all }),
      client.invalidateQueries({ queryKey: queryKeys.toolOperations.all }),
      client.invalidateQueries({ queryKey: queryKeys.overview.all }),
    ]),
  });
}

export function useUpdateToolSettingsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (payload: ToolSettingsUpdateRequest) => updateToolSettings(payload),
    onSuccess: async () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.tools.settings() }),
      client.invalidateQueries({ queryKey: queryKeys.tools.all }),
    ]),
  });
}
