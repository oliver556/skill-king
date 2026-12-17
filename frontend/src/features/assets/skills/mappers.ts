import type {
  PhysicalLocationDto,
  PhysicalLocationModel,
  SkillBindingDto,
  SkillBindingModel,
  SkillDetailDto,
  SkillDetailModel,
  SkillDiagnosticDto,
  SkillDiagnosticModel,
  SkillDiscoveryObservationDto,
  SkillDiscoveryObservationModel,
  SkillScanDto,
  SkillScanModel,
  SkillProvenanceDto,
  SkillProvenanceModel,
  SkillSourceDto,
  SkillSourceModel,
  SkillSummaryDto,
  SkillSummaryModel,
} from "./types";

export function mapSkillSource(dto: SkillSourceDto): SkillSourceModel {
  return {
    id: dto.id,
    kind: dto.kind,
    name: dto.name,
    pluginId: dto.pluginId,
    repositoryId: dto.repositoryId,
    repositoryLabel: dto.repositoryLabel,
    repositoryUrl: dto.repositoryUrl,
  };
}

export function mapSkillProvenance(dto: SkillProvenanceDto): SkillProvenanceModel {
  return {
    kind: dto.kind,
    repositoryId: dto.repositoryId,
    repositoryLabel: dto.repositoryLabel,
    repositoryUrl: dto.repositoryUrl,
    revision: dto.revision,
    sourcePath: dto.sourcePath,
    sourceUrl: dto.sourceUrl,
    evidenceKind: dto.evidenceKind,
  };
}

export function mapSkillBinding(dto: SkillBindingDto): SkillBindingModel {
  return {
    harness: dto.harness,
    scope: dto.scope,
    bindingState: dto.bindingState,
    availabilityState: dto.availabilityState,
    targetPath: dto.targetPath,
    observationIds: [...dto.observationIds],
  };
}

export function mapSkillSummary(dto: SkillSummaryDto): SkillSummaryModel {
  return {
    id: dto.id,
    name: dto.name,
    description: dto.description,
    version: dto.version,
    workflowState: dto.workflowState,
    managementState: dto.managementState,
    availabilityState: dto.availabilityState,
    sourceId: dto.sourceId,
    originPluginId: dto.originPluginId,
    contentHash: dto.contentHash,
    upstreamState: dto.upstreamState,
    customizationState: dto.customizationState,
    baseContentHash: dto.baseContentHash,
    upstreamRevision: dto.upstreamRevision,
    provenance: dto.provenance ? mapSkillProvenance(dto.provenance) : undefined,
    customGroup: dto.customGroup,
    bindings: dto.bindings.map(mapSkillBinding),
  };
}

function mapPhysicalLocation(dto: PhysicalLocationDto): PhysicalLocationModel {
  return {
    id: dto.id,
    path: dto.path,
    realPath: dto.realPath,
    entryType: dto.entryType,
    contentHash: dto.contentHash,
  };
}

function mapDiscoveryObservation(dto: SkillDiscoveryObservationDto): SkillDiscoveryObservationModel {
  return {
    id: dto.id,
    physicalLocationId: dto.physicalLocationId,
    harness: dto.harness,
    scope: dto.scope,
    relation: dto.relation,
  };
}

function mapDiagnostic(dto: SkillDiagnosticDto): SkillDiagnosticModel {
  return {
    code: dto.code,
    severity: dto.severity,
    message: dto.message,
    recoverable: dto.recoverable,
    path: dto.path,
    physicalLocationId: dto.physicalLocationId,
    observationId: dto.observationId,
    skillId: dto.skillId,
    harness: dto.harness,
  };
}

export function mapSkillScan(dto: SkillScanDto): SkillScanModel {
  if (!Array.isArray(dto?.sourceGroups) || !Array.isArray(dto.diagnostics)) {
    throw new Error(
      "Skill API response is incompatible; verify the frontend is connected to the Skill King backend.",
    );
  }

  return {
    snapshotId: dto.snapshotId,
    scannedAt: dto.scannedAt,
    catalogMatchPending: dto.catalogMatchPending,
    sourceGroups: dto.sourceGroups.map((group) => ({
      source: mapSkillSource(group.source),
      skills: group.skills.map(mapSkillSummary),
    })),
    diagnostics: dto.diagnostics.map(mapDiagnostic),
  };
}

export function mapSkillDetail(dto: SkillDetailDto): SkillDetailModel {
  return {
    ...mapSkillSummary(dto),
    source: mapSkillSource(dto.source),
    document: { ...dto.document },
    physicalLocations: dto.physicalLocations.map(mapPhysicalLocation),
    discoveryObservations: dto.discoveryObservations.map(mapDiscoveryObservation),
    diagnostics: dto.diagnostics.map(mapDiagnostic),
  };
}
