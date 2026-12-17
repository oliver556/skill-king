import { useQuery } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { getDoctorReport, getHealth, getSettings } from "./api";

export function useAppSettingsQuery() {
  return useQuery({
    queryKey: queryKeys.settings.detail(),
    queryFn: getSettings,
  });
}

export function useDoctorQuery() {
  return useQuery({
    queryKey: queryKeys.doctor.report(),
    queryFn: getDoctorReport,
  });
}

export function useHealthQuery() {
  return useQuery({
    queryKey: queryKeys.health.all,
    queryFn: getHealth,
  });
}
