import { fetchJson } from "@/api/client";

import type {
  AppSettingsResponse,
  AppSettingsUpdateRequest,
  DoctorReport,
  HealthResponse,
} from "./types";

export function getSettings(): Promise<AppSettingsResponse> {
  return fetchJson("/settings");
}

export function updateSettings(payload: AppSettingsUpdateRequest): Promise<AppSettingsResponse> {
  return fetchJson("/settings", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
}

export function getDoctorReport(): Promise<DoctorReport> {
  return fetchJson("/doctor");
}

export function runDoctor(): Promise<DoctorReport> {
  return fetchJson("/doctor/run", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({}),
  });
}

export function getHealth(): Promise<HealthResponse> {
  return fetchJson("/health");
}
