import { fetchJson } from "@/api/client";

export interface RuleItem {
  id: string;
  scope: "base" | "harness";
  harness?: string;
  order?: number;
  title: string;
  summary: string;
  body: string;
  targets: Record<string, boolean>;
  updatedAt?: string;
}

export interface DiscoveredRuleBlock {
  id: string;
  title: string;
  status: "synced" | "conflict" | "local_only";
  matchedRuleId?: string;
  localText: string;
  baseText?: string;
}

export interface RuleTargetStatus {
  id: string;
  label: string;
  path: string;
  exists: boolean;
  status: "synced" | "drift" | "unmanaged" | "missing";
  needsSync: boolean;
  customOrder?: boolean;
  effectiveOrder?: string[];
  note: string;
  activeRuleCount: number;
  discoveredBlocks: DiscoveredRuleBlock[];
}

export interface RulesSnapshot {
  rules: RuleItem[];
  targets: RuleTargetStatus[];
}

export interface DiffLine {
  type: "meta" | "add" | "del" | "ctx";
  text: string;
}

export interface TargetDiffPreview {
  targetId: string;
  label: string;
  path: string;
  status: string;
  backupPath: string;
  activeRuleCount: number;
  lines: DiffLine[];
}

export interface AdoptDecision {
  blockId: string;
  title: string;
  choice: "base" | "harness" | "use_base" | "ignore" | "discard";
  mergedText: string;
}

export function getRulesSnapshot(): Promise<RulesSnapshot> {
  return fetchJson("/rules");
}

export function saveRule(rule: Partial<RuleItem>): Promise<RuleItem> {
  return fetchJson("/rules", { method: "POST", body: JSON.stringify(rule) });
}

export function deleteRule(id: string): Promise<{ ok: boolean }> {
  return fetchJson(`/rules/${encodeURIComponent(id)}`, { method: "DELETE" });
}

export function reorderRules(scope: "base" | "harness", ids: string[]): Promise<RulesSnapshot> {
  return fetchJson("/rules/reorder", { method: "POST", body: JSON.stringify({ scope, ids }) });
}

export function setTargetRuleOrder(targetId: string, ids: string[]): Promise<RulesSnapshot> {
  return fetchJson(`/rules/targets/${encodeURIComponent(targetId)}/order`, {
    method: "POST",
    body: JSON.stringify({ ids }),
  });
}

export function adoptRuleBlocks(
  targetId: string,
  decisions: AdoptDecision[],
  skipBackup = false,
): Promise<RulesSnapshot> {
  return fetchJson(`/rules/targets/${encodeURIComponent(targetId)}/adopt`, {
    method: "POST",
    body: JSON.stringify({ decisions, skipBackup }),
  });
}

export function previewRuleDiff(targetId: string): Promise<TargetDiffPreview> {
  return fetchJson(`/rules/targets/${encodeURIComponent(targetId)}/diff`);
}

export function syncRules(targetIds: string[] = []): Promise<{ syncedTargets: string[]; backupDir: string }> {
  return fetchJson("/rules/sync", { method: "POST", body: JSON.stringify({ targetIds }) });
}
