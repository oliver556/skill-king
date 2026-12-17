import { fetchJson } from "@/api/client";

export interface AssetSummary {
  total: number;
  inUse: number;
  needsReview: number;
}

export type OverviewQueueKind = "skill" | "slash_command" | "mcp" | "hook" | "rule" | "plugin" | "tool";

export interface OverviewServiceStatus {
  running: boolean;
  version: string;
  address?: string;
  port?: number;
  recentScanAt?: string;
  inventoryHealthy: boolean;
  degradedModules?: string[];
}

export interface OverviewResponse {
  summary: {
    skills: AssetSummary;
    slashCommands: AssetSummary;
    mcpServers: AssetSummary;
    harnessRoots: number;
    plugins?: AssetSummary;
    rules?: AssetSummary;
    hooks?: AssetSummary;
  };
  queues: Array<{
    kind: OverviewQueueKind;
    label: string;
    count: number;
    route: string;
    description?: string;
  }>;
  harnesses: Array<{
    id: string;
    label: string;
    enabled: boolean;
    detected: boolean;
  }>;
  serviceStatus?: OverviewServiceStatus;
}

export function getOverview(): Promise<OverviewResponse> {
  return fetchJson<OverviewResponse>("/overview");
}
