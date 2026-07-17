import { fetchJson } from "@/api/client";

export interface AssetSummary {
  total: number;
  inUse: number;
  needsReview: number;
}

export interface OverviewResponse {
  summary: {
    skills: AssetSummary;
    slashCommands: AssetSummary;
    mcpServers: AssetSummary;
    harnessRoots: number;
  };
  queues: Array<{
    kind: "skill" | "slash_command" | "mcp";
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
}

export function getOverview(): Promise<OverviewResponse> {
  return fetchJson<OverviewResponse>("/overview");
}
