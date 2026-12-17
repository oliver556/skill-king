import { fetchJson } from "@/api/client";

export interface HookItem {
  id: string;
  harness: string;
  harnessLabel: string;
  group: string;
  source: string;
  configPath: string;
  scriptPath?: string;
  events: string[];
  command: string;
  status: "healthy" | "zombie" | "disabled";
  reason?: string;
  removable: boolean;
}

export interface HooksSummary {
  total: number;
  healthy: number;
  zombie: number;
  disabled: number;
}

export interface HooksListResponse {
  items: HookItem[];
  summary: HooksSummary;
}

export interface CleanHooksResponse {
  cleanedIds: string[];
  backupDir?: string;
  snapshot: HooksListResponse;
}

export function listHooks(): Promise<HooksListResponse> {
  return fetchJson("/hooks");
}

export function cleanHooks(ids: string[] = [], backup = false): Promise<CleanHooksResponse> {
  return fetchJson("/hooks/clean", {
    method: "POST",
    body: JSON.stringify({ ids, backup }),
  });
}
