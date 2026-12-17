import type {
  PhysicalLocationModel,
  SkillBindingModel,
  SkillDetailModel,
  SkillDiscoveryObservationModel,
  SkillSourceModel,
  SkillSummaryModel,
} from "./skills/types";

export type SkillWorkspaceState = "in-use" | "review";
export type SkillLayout = "list" | "card";
export type SkillGrouping = "none" | "source";
export type SkillStatusFilter = "all" | "enabled" | "partial" | "disabled";
export type SkillPlatformFilter = "all" | SkillHarness;
export type SkillSort = "coverage" | "recent" | "name";
export type SkillBadgeTone = "default" | "accent" | "warning";
export type SkillSourceAction = "plugin";
export type SkillBindingVisualState = "enabled" | "external" | "available" | "unavailable";

export type SkillHarness = SkillBindingModel["harness"];

export interface SkillBinding {
  harness: SkillHarness;
  scope: SkillBindingModel["scope"];
  bindingState: SkillBindingModel["bindingState"];
  availabilityState: SkillBindingModel["availabilityState"];
  targetPath: SkillBindingModel["targetPath"];
}

export type SkillWritableScope = Extract<SkillBinding["scope"], "user" | "repo">;

interface SkillBindingRequestBase {
  harness: SkillHarness;
}

export type SkillBindingRequest = SkillBindingRequestBase & ({
  kind: "bind";
  scope: "user";
} | {
  kind: "unbind";
  scope: SkillWritableScope;
});

export interface SkillDetailSection {
  title: string;
  body?: string;
  items?: readonly string[];
}

export interface SkillRecord {
  id: string;
  name: string;
  description: string;
  sourceId: string;
  sourceName: string;
  sourceKind?: SkillSourceModel["kind"];
  repositoryLabel?: string;
  repositoryUrl?: string;
  provenance?: SkillSummaryModel["provenance"];
  customGroup?: SkillSummaryModel["customGroup"];
  managementState: SkillSummaryModel["managementState"];
  contentHash: SkillSummaryModel["contentHash"];
  upstreamState?: SkillSummaryModel["upstreamState"];
  customizationState?: SkillSummaryModel["customizationState"];
  baseContentHash?: SkillSummaryModel["baseContentHash"];
  upstreamRevision?: SkillSummaryModel["upstreamRevision"];
  badge: string;
  badgeTone: SkillBadgeTone;
  version?: string;
  harnesses: readonly SkillHarness[];
  availabilityState?: SkillSummaryModel["availabilityState"];
  bindings?: readonly SkillBinding[];
  updatedRank: number;
  detailSections?: readonly SkillDetailSection[];
  originPluginId?: string;
  document?: SkillDetailModel["document"];
  physicalLocations?: readonly PhysicalLocationModel[];
  discoveryObservations?: readonly SkillDiscoveryObservationModel[];
}

export interface SkillSource {
  id: string;
  kind: SkillSourceModel["kind"];
  name: string;
  repositoryLabel?: string;
  repositoryUrl?: string;
  badgeTone: SkillBadgeTone;
  action?: SkillSourceAction;
  pluginId?: string;
  skills: readonly SkillRecord[];
}

export const skillHarnesses: readonly { id: SkillHarness }[] = [
  { id: "codex" },
  { id: "claude_code" },
  { id: "cursor" },
  { id: "opencode" },
  { id: "openclaw" },
  { id: "antigravity" },
];
