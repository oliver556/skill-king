import type {
  SkillBinding,
  SkillBadgeTone,
  SkillBindingVisualState,
  SkillHarness,
  SkillRecord,
  SkillSource,
  SkillSourceAction,
} from "../types";
import type {
  SkillBindingModel,
  SkillDetailModel,
  SkillScanModel,
  SkillSourceModel,
  SkillSummaryModel,
} from "./types";

function words(value: string): string {
  return value.replaceAll("_", " ").replace(/^./, (character) => character.toUpperCase());
}

function sourceMark(source: SkillSourceModel): string {
  if (source.kind === "canonical") return "SK";
  if (source.kind === "plugin") return "PL";
  const initials = source.name.match(/[A-Za-z0-9]+/g)?.map((part) => part[0]).join("") ?? "EX";
  return initials.slice(0, 3).toUpperCase();
}

function sourceAction(source: SkillSourceModel): SkillSourceAction | undefined {
  return source.kind === "plugin" && source.pluginId ? "plugin" : undefined;
}

function sourceBadgeTone(source: SkillSourceModel): SkillBadgeTone {
  return source.kind === "external" ? "warning" : "accent";
}

function skillBadgeTone(skill: SkillSummaryModel): SkillBadgeTone {
  return skill.managementState === "candidate" ? "warning" : "accent";
}

function mapBinding(binding: SkillBindingModel): SkillBinding {
  return {
    harness: binding.harness,
    scope: binding.scope,
    bindingState: binding.bindingState,
    availabilityState: binding.availabilityState,
    targetPath: binding.targetPath,
  };
}

function mapSkillRecord(
  skill: SkillSummaryModel,
  source: SkillSourceModel,
  updatedRank: number,
): SkillRecord {
  const bindings = skill.bindings.map(mapBinding);
  return {
    id: skill.id,
    name: skill.name,
    description: skill.description,
    sourceId: source.id,
    sourceName: source.name,
    sourceKind: source.kind,
    repositoryLabel: source.repositoryLabel ?? skill.provenance?.repositoryLabel,
    repositoryUrl: source.repositoryUrl ?? skill.provenance?.repositoryUrl,
    provenance: skill.provenance,
    managementState: skill.managementState,
    contentHash: skill.contentHash,
    upstreamState: skill.upstreamState,
    customizationState: skill.customizationState,
    baseContentHash: skill.baseContentHash,
    upstreamRevision: skill.upstreamRevision,
    badge: words(skill.managementState),
    badgeTone: skillBadgeTone(skill),
    version: skill.version,
    harnesses: skill.managementState === "candidate"
      ? []
      : [...new Set(bindings.filter(isBindingEnabled).map((binding) => binding.harness))],
    availabilityState: skill.availabilityState,
    bindings,
    updatedRank,
    originPluginId: skill.originPluginId,
  };
}

function mapSource(source: SkillSourceModel, skills: readonly SkillRecord[]): SkillSource {
  return {
    id: source.id,
    mark: sourceMark(source),
    name: source.name,
    repositoryLabel: source.repositoryLabel,
    repositoryUrl: source.repositoryUrl,
    badge: `${words(source.kind)} source`,
    badgeTone: sourceBadgeTone(source),
    action: sourceAction(source),
    pluginId: source.pluginId,
    skills,
  };
}

export function isBindingEnabled(binding: SkillBinding): boolean {
  return binding.bindingState === "direct_enabled" || binding.bindingState === "plugin_provided";
}

export function bindingVisualState(
  skill: SkillRecord,
  bindings: readonly SkillBinding[],
): SkillBindingVisualState {
  const available = bindings.some((binding) => binding.availabilityState !== "none");
  if (skill.managementState !== "candidate" && bindings.some(isBindingEnabled)) return "enabled";
  if (skill.managementState === "candidate" && available) return "external";
  return available ? "available" : "unavailable";
}

export function isSkillAvailableOn(skill: SkillRecord, harness: SkillHarness): boolean {
  return skill.bindings?.some(
    (binding) => binding.harness === harness && binding.availabilityState !== "none",
  ) ?? false;
}

export function skillBindingCoverage(skill: SkillRecord): { enabled: number; actionable: number } {
  const bindings = skill.bindings ?? [];
  const enabledHarnesses = new Set(
    skill.managementState === "candidate"
      ? []
      : bindings.filter(isBindingEnabled).map((binding) => binding.harness),
  );
  const actionableHarnesses = new Set(
    bindings
      .filter((binding) => binding.availabilityState !== "none" && binding.bindingState !== "deferred")
      .map((binding) => binding.harness),
  );
  return {
    enabled: enabledHarnesses.size,
    actionable: actionableHarnesses.size,
  };
}

export function mapSkillScanToSources(scan: SkillScanModel | undefined): readonly SkillSource[] {
  if (!scan) return [];
  let updatedRank = scan.sourceGroups.reduce((total, group) => total + group.skills.length, 0);
  return scan.sourceGroups.map((group) => {
    const skills = group.skills.map((skill) => mapSkillRecord(skill, group.source, updatedRank--));
    return mapSource(group.source, skills);
  });
}

export function mapSkillDetailToRecord(detail: SkillDetailModel): SkillRecord {
  return {
    ...mapSkillRecord(detail, detail.source, 0),
    document: detail.document,
    physicalLocations: detail.physicalLocations,
    discoveryObservations: detail.discoveryObservations,
  };
}

export function skillScanCount(scan: SkillScanModel | undefined): number {
  return scan?.sourceGroups.reduce((total, group) => total + group.skills.length, 0) ?? 0;
}
