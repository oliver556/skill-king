import { fetchJson } from "@/api/client";

import type { ClientListResponse } from "./types";

export function listClients(): Promise<ClientListResponse> {
  return fetchJson("/clients");
}

export function scanClients(): Promise<ClientListResponse> {
  return fetchJson("/clients/scan", { method: "POST" });
}
