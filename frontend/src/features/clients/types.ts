import type { components } from "@/api/generated";

export type ClientId = components["schemas"]["HarnessKind"];
export type ClientListResponse = components["schemas"]["ClientListResponse"];
export type ClientSnapshot = components["schemas"]["ClientSnapshot"];
export type ClientPresence = Readonly<Record<ClientId, boolean>>;

export const emptyClientPresence: ClientPresence = {
  codex: false,
  claude_code: false,
  cursor: false,
  opencode: false,
  openclaw: false,
  antigravity: false,
};

export function clientPresenceFromList(list: ClientListResponse | undefined): ClientPresence {
  const presence = { ...emptyClientPresence };
  for (const client of list?.clients ?? []) presence[client.id] = client.installed;
  return presence;
}
