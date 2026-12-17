import type { components, paths } from "@/api/generated";

type SkillListOperation = NonNullable<paths["/skills"]["get"]>;
type SkillDetailOperation = NonNullable<paths["/skills/{skillId}"]["get"]>;
type SkillScanOperation = NonNullable<paths["/skills/scan"]["post"]>;
type SkillListQuery = NonNullable<SkillListOperation["parameters"]["query"]>;

export type SkillListView = NonNullable<SkillListQuery["view"]>;
export type SkillScanDto = SkillListOperation["responses"][200]["content"]["application/json"];
export type SkillDetailDto = SkillDetailOperation["responses"][200]["content"]["application/json"];
export type SkillScanRequestDto = NonNullable<SkillScanOperation["requestBody"]>["content"]["application/json"];
export type SkillSourceUpdateRequestDto = components["schemas"]["SkillSourceUpdateRequest"];
export type SkillSummaryDto = components["schemas"]["SkillSummary"];
export type SkillSourceDto = components["schemas"]["SkillSource"];
export type SkillProvenanceDto = components["schemas"]["SkillProvenance"];
export type SkillBindingDto = components["schemas"]["SkillBinding"];
export type PhysicalLocationDto = components["schemas"]["PhysicalLocation"];
export type SkillDiscoveryObservationDto = components["schemas"]["SkillDiscoveryObservation"];
export type SkillDiagnosticDto = components["schemas"]["SkillDiagnostic"];

export interface SkillSourceModel {
  id: SkillSourceDto["id"];
  kind: SkillSourceDto["kind"];
  name: SkillSourceDto["name"];
  pluginId?: SkillSourceDto["pluginId"];
  repositoryId?: SkillSourceDto["repositoryId"];
  repositoryLabel?: SkillSourceDto["repositoryLabel"];
  repositoryUrl?: SkillSourceDto["repositoryUrl"];
}

export interface SkillProvenanceModel {
  kind: SkillProvenanceDto["kind"];
  repositoryId?: SkillProvenanceDto["repositoryId"];
  repositoryLabel?: SkillProvenanceDto["repositoryLabel"];
  repositoryUrl?: SkillProvenanceDto["repositoryUrl"];
  revision?: SkillProvenanceDto["revision"];
  sourcePath?: SkillProvenanceDto["sourcePath"];
  sourceUrl?: SkillProvenanceDto["sourceUrl"];
  evidenceKind?: SkillProvenanceDto["evidenceKind"];
}

export interface SkillBindingModel {
  harness: SkillBindingDto["harness"];
  scope: SkillBindingDto["scope"];
  bindingState: SkillBindingDto["bindingState"];
  availabilityState: SkillBindingDto["availabilityState"];
  targetPath: SkillBindingDto["targetPath"];
  observationIds: readonly string[];
}

export interface SkillSummaryModel {
  id: SkillSummaryDto["id"];
  name: SkillSummaryDto["name"];
  description: SkillSummaryDto["description"];
  version?: SkillSummaryDto["version"];
  workflowState: SkillSummaryDto["workflowState"];
  managementState: SkillSummaryDto["managementState"];
  availabilityState: SkillSummaryDto["availabilityState"];
  sourceId: SkillSummaryDto["sourceId"];
  originPluginId?: SkillSummaryDto["originPluginId"];
  contentHash: SkillSummaryDto["contentHash"];
  upstreamState?: SkillSummaryDto["upstreamState"];
  customizationState?: SkillSummaryDto["customizationState"];
  baseContentHash?: SkillSummaryDto["baseContentHash"];
  upstreamRevision?: SkillSummaryDto["upstreamRevision"];
  provenance?: SkillProvenanceModel;
  customGroup?: SkillSummaryDto["customGroup"];
  bindings: readonly SkillBindingModel[];
}

export interface PhysicalLocationModel {
  id: PhysicalLocationDto["id"];
  path: PhysicalLocationDto["path"];
  realPath?: PhysicalLocationDto["realPath"];
  entryType: PhysicalLocationDto["entryType"];
  contentHash: PhysicalLocationDto["contentHash"];
}

export interface SkillDiscoveryObservationModel {
  id: SkillDiscoveryObservationDto["id"];
  physicalLocationId: SkillDiscoveryObservationDto["physicalLocationId"];
  harness?: SkillDiscoveryObservationDto["harness"];
  scope: SkillDiscoveryObservationDto["scope"];
  relation: SkillDiscoveryObservationDto["relation"];
}

export interface SkillDiagnosticModel {
  code: SkillDiagnosticDto["code"];
  severity: SkillDiagnosticDto["severity"];
  message: SkillDiagnosticDto["message"];
  recoverable: SkillDiagnosticDto["recoverable"];
  path?: SkillDiagnosticDto["path"];
  physicalLocationId?: SkillDiagnosticDto["physicalLocationId"];
  observationId?: SkillDiagnosticDto["observationId"];
  skillId?: SkillDiagnosticDto["skillId"];
  harness?: SkillDiagnosticDto["harness"];
}

export interface SkillSourceGroupModel {
  source: SkillSourceModel;
  skills: readonly SkillSummaryModel[];
}

export interface SkillScanModel {
  snapshotId: SkillScanDto["snapshotId"];
  scannedAt: SkillScanDto["scannedAt"];
  catalogMatchPending?: SkillScanDto["catalogMatchPending"];
  sourceGroups: readonly SkillSourceGroupModel[];
  diagnostics: readonly SkillDiagnosticModel[];
}

export interface SkillDetailModel extends SkillSummaryModel {
  source: SkillSourceModel;
  document: SkillDetailDto["document"];
  physicalLocations: readonly PhysicalLocationModel[];
  discoveryObservations: readonly SkillDiscoveryObservationModel[];
  diagnostics: readonly SkillDiagnosticModel[];
}
