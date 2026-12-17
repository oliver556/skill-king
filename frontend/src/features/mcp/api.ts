import { fetchJson } from "@/api/client";

export interface MCPIssue {
  harness: string;
  configPath: string;
  reason: string;
  currentCommand?: string;
  suggestedCommand?: string;
}

export interface MCPServerItem {
  id: string;
  name: string;
  transport: "stdio" | "http";
  command?: string;
  args?: string[];
  url?: string;
  sourceType?: "builtin" | "external_app" | "local_tool" | "global_cli" | "npx_cache" | "remote" | "user";
  sourceLabel?: string;
  sourceDetail?: string;
  configPaths?: Record<string, string>;
  maskedEnv?: Record<string, string>;
  bindings: Record<string, boolean>;
  health: "healthy" | "broken_path" | "drift";
  healthNote: string;
  issues: MCPIssue[];
}

export interface MCPListResponse {
  servers: MCPServerItem[];
  summary: { total: number; healthy: number; issues: number };
}

export interface UpsertMCPRequest {
  name: string;
  transport: "stdio" | "http";
  command: string;
  args: string[];
  url: string;
  env: Record<string, string>;
  targets: Record<string, boolean>;
}

export function listMCPServers(): Promise<MCPListResponse> {
  return fetchJson("/mcp/servers");
}

export function upsertMCPServer(payload: UpsertMCPRequest): Promise<MCPListResponse> {
  return fetchJson("/mcp/servers", { method: "POST", body: JSON.stringify(payload) });
}

export function fixMCPServer(id: string, harness: string): Promise<MCPListResponse> {
  return fetchJson(`/mcp/servers/${encodeURIComponent(id)}/fix`, {
    method: "POST",
    body: JSON.stringify({ harness }),
  });
}

export function deleteMCPServer(id: string, skipBackup = false): Promise<MCPListResponse> {
  const query = skipBackup ? "?backup=false" : "";
  return fetchJson(`/mcp/servers/${encodeURIComponent(id)}${query}`, {
    method: "DELETE",
  });
}
