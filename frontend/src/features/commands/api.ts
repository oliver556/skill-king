import { fetchJson } from "@/api/client";

export interface CommandItem {
  name: string;
  slash: string;
  description: string;
  body: string;
  targets: Record<string, boolean>;
  paths: Record<string, string>;
  inSync: boolean;
  updatedAt?: string;
}

export interface CommandsSummary {
  total: number;
  synced: number;
  drifted: number;
}

export interface CommandsListResponse {
  items: CommandItem[];
  summary: CommandsSummary;
}

export function listCommands(): Promise<CommandsListResponse> {
  return fetchJson("/commands");
}

export function saveCommand(payload: {
  name: string;
  body: string;
  targets: Record<string, boolean>;
}): Promise<CommandsListResponse> {
  return fetchJson("/commands", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function deleteCommand(name: string, skipBackup = false): Promise<CommandsListResponse> {
  const query = skipBackup ? "?backup=false" : "";
  return fetchJson(`/commands/${encodeURIComponent(name)}${query}`, { method: "DELETE" });
}
