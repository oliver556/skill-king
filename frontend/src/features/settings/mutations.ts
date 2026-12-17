import { useMutation, useQueryClient } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { runDoctor, updateSettings } from "./api";
import type { AppSettingsUpdateRequest } from "./types";

export function useUpdateSettingsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (payload: AppSettingsUpdateRequest) => updateSettings(payload),
    onSuccess: async (updated) => {
      client.setQueryData(queryKeys.settings.detail(), updated);
      await Promise.all([
        client.invalidateQueries({ queryKey: queryKeys.tools.settings() }),
        client.invalidateQueries({ queryKey: queryKeys.doctor.report() }),
      ]);
    },
  });
}

export function useRunDoctorMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => runDoctor(),
    onSuccess: (report) => {
      client.setQueryData(queryKeys.doctor.report(), report);
    },
  });
}
