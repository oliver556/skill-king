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
    customGroup: skill.customGroup,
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
    kind: source.kind,
    name: source.name,
    repositoryLabel: source.repositoryLabel,
    repositoryUrl: source.repositoryUrl,
    badgeTone: sourceBadgeTone(source),
    action: sourceAction(source),
    pluginId: source.pluginId,
    skills,
  };
}

const harnessDisplayNames: Record<string, string> = {
  codex: "Codex",
  claude_code: "Claude Code",
  cursor: "Cursor",
  opencode: "OpenCode",
  openclaw: "OpenClaw",
  antigravity: "Antigravity",
};

function presentationSource(source: SkillSourceModel, skill: SkillSummaryModel): SkillSourceModel {
  if (source.kind === "canonical" || skill.managementState === "managed") {
    const customGroup = skill.customGroup?.trim();
    if (customGroup) {
      return {
        id: `custom_group:${customGroup}`,
        kind: "canonical",
        name: customGroup,
      };
    }

    const provenance = skill.provenance;
    if (skill.originPluginId) {
      return {
        id: `plugin:${skill.originPluginId}`,
        kind: "plugin",
        name: skill.originPluginId,
        pluginId: skill.originPluginId,
        repositoryId: provenance?.repositoryId,
        repositoryLabel: provenance?.repositoryLabel,
        repositoryUrl: provenance?.repositoryUrl,
      };
    }

    const repositoryIdentity = provenance?.repositoryId ?? provenance?.repositoryUrl;
    if (repositoryIdentity) {
      return {
        id: repositoryIdentity,
        kind: "external",
        name: provenance?.repositoryLabel ?? provenance?.repositoryUrl ?? source.name,
        repositoryId: provenance?.repositoryId,
        repositoryLabel: provenance?.repositoryLabel,
        repositoryUrl: provenance?.repositoryUrl,
      };
    }

    return {
      ...source,
      id: "local_custom",
      kind: "canonical",
      name: "本地自定义",
    };
  }

  const hasKnownRepo = Boolean(
    skill.provenance?.repositoryId || skill.provenance?.repositoryUrl || source.repositoryUrl,
  );
  if (source.kind === "external" && !hasKnownRepo) {
    const primaryBinding =
      skill.bindings.find((b) => b.availabilityState === "direct" || isBindingEnabled(b)) ??
      skill.bindings.find((b) => b.availabilityState === "indirect");
    if (primaryBinding) {
      const label = harnessDisplayNames[primaryBinding.harness] ?? primaryBinding.harness;
      return {
        id: `discovered_harness:${primaryBinding.harness}`,
        kind: "external",
        name: label,
      };
    }
    return {
      id: "discovered_unknown",
      kind: "external",
      name: "未识别来源",
    };
  }

  return source;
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
  const grouped = new Map<string, { source: SkillSourceModel; skills: SkillRecord[] }>();

  for (const group of scan.sourceGroups) {
    for (const skill of group.skills) {
      const source = presentationSource(group.source, skill);
      const existing = grouped.get(source.id);
      if (existing) {
        existing.skills.push(mapSkillRecord(skill, existing.source, updatedRank--));
      } else {
        grouped.set(source.id, {
          source,
          skills: [mapSkillRecord(skill, source, updatedRank--)],
        });
      }
    }
  }

  return [...grouped.values()].map((group) => mapSource(group.source, group.skills));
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
