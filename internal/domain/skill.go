package domain

type HarnessKind string

const (
	HarnessCodex       HarnessKind = "codex"
	HarnessClaudeCode  HarnessKind = "claude_code"
	HarnessCursor      HarnessKind = "cursor"
	HarnessOpenCode    HarnessKind = "opencode"
	HarnessOpenClaw    HarnessKind = "openclaw"
	HarnessAntigravity HarnessKind = "antigravity"
)

type Scope string

const (
	ScopeUser   Scope = "user"
	ScopeRepo   Scope = "repo"
	ScopeAdmin  Scope = "admin"
	ScopeSystem Scope = "system"
)

type LocationRelation string

const (
	LocationRelationDirect      LocationRelation = "direct"
	LocationRelationCompatible  LocationRelation = "compatible"
	LocationRelationCanonical   LocationRelation = "canonical"
	LocationRelationPluginOwned LocationRelation = "plugin_owned"
)

type EntryType string

const (
	EntryTypeDirectory     EntryType = "directory"
	EntryTypeSymlink       EntryType = "symlink"
	EntryTypeBrokenSymlink EntryType = "broken_symlink"
)

type WorkflowState string

const (
	WorkflowStateInUse       WorkflowState = "in_use"
	WorkflowStateNeedsReview WorkflowState = "needs_review"
	WorkflowStateIgnored     WorkflowState = "ignored"
)

type ManagementState string

const (
	ManagementStateManaged         ManagementState = "managed"
	ManagementStateCandidate       ManagementState = "candidate"
	ManagementStatePluginComponent ManagementState = "plugin_component"
)

type AvailabilityState string

const (
	AvailabilityStateDirect   AvailabilityState = "direct"
	AvailabilityStateIndirect AvailabilityState = "indirect"
	AvailabilityStateNone     AvailabilityState = "none"
)

type BindingState string

const (
	BindingStateDirectEnabled  BindingState = "direct_enabled"
	BindingStateDisabled       BindingState = "disabled"
	BindingStateDrifted        BindingState = "drifted"
	BindingStateConflict       BindingState = "conflict"
	BindingStatePluginProvided BindingState = "plugin_provided"
	BindingStateDeferred       BindingState = "deferred"
)

type SkillSourceKind string

const (
	SkillSourceKindCanonical SkillSourceKind = "canonical"
	SkillSourceKindExternal  SkillSourceKind = "external"
	SkillSourceKindPlugin    SkillSourceKind = "plugin"
)

type ProvenanceKind string

const (
	ProvenanceKindGitHub       ProvenanceKind = "github"
	ProvenanceKindGit          ProvenanceKind = "git"
	ProvenanceKindPlugin       ProvenanceKind = "plugin"
	ProvenanceKindLocalCustom  ProvenanceKind = "local_custom"
	ProvenanceKindLocalUnknown ProvenanceKind = "local_unknown"
)

type SourceEvidenceKind string

const (
	SourceEvidenceSkillMetadata     SourceEvidenceKind = "skill_metadata"
	SourceEvidenceGitRemote         SourceEvidenceKind = "git_remote"
	SourceEvidencePluginManifest    SourceEvidenceKind = "plugin_manifest"
	SourceEvidenceManagerMetadata   SourceEvidenceKind = "manager_metadata"
	SourceEvidenceSkillKingManifest SourceEvidenceKind = "skill_king_manifest"
	SourceEvidenceCatalogMatch      SourceEvidenceKind = "catalog_match"
	SourceEvidenceUserBound         SourceEvidenceKind = "user_bound"
)

type DiagnosticSeverity string

const (
	DiagnosticSeverityInfo    DiagnosticSeverity = "info"
	DiagnosticSeverityWarning DiagnosticSeverity = "warning"
	DiagnosticSeverityError   DiagnosticSeverity = "error"
)

type PhysicalLocation struct {
	ID          string    `json:"id"`
	Path        string    `json:"path"`
	RealPath    string    `json:"realPath,omitempty"`
	EntryType   EntryType `json:"entryType"`
	ContentHash string    `json:"contentHash"`
}

type DiscoveryObservation struct {
	ID                 string           `json:"id"`
	PhysicalLocationID string           `json:"physicalLocationId"`
	Harness            HarnessKind      `json:"harness,omitempty"`
	Scope              Scope            `json:"scope"`
	Relation           LocationRelation `json:"relation"`
}

type SkillSource struct {
	ID              string          `json:"id"`
	Kind            SkillSourceKind `json:"kind"`
	Name            string          `json:"name"`
	Path            string          `json:"path"`
	PluginID        string          `json:"pluginId,omitempty"`
	RepositoryID    string          `json:"repositoryId,omitempty"`
	RepositoryLabel string          `json:"repositoryLabel,omitempty"`
	RepositoryURL   string          `json:"repositoryUrl,omitempty"`
}

type SkillProvenance struct {
	Kind            ProvenanceKind     `json:"kind,omitempty"`
	RepositoryID    string             `json:"repositoryId,omitempty"`
	RepositoryLabel string             `json:"repositoryLabel,omitempty"`
	RepositoryURL   string             `json:"repositoryUrl,omitempty"`
	Revision        string             `json:"revision,omitempty"`
	SourcePath      string             `json:"sourcePath,omitempty"`
	SourceURL       string             `json:"sourceUrl,omitempty"`
	EvidenceKind    SourceEvidenceKind `json:"evidenceKind,omitempty"`
}

func (provenance SkillProvenance) KnownRepository() bool {
	return provenance.RepositoryID != "" && provenance.RepositoryURL != ""
}

type SkillDocument struct {
	Path   string `json:"path"`
	Raw    string `json:"raw"`
	Parsed bool   `json:"parsed"`
}

type SkillUpstreamState string

const (
	SkillUpstreamTracked  SkillUpstreamState = "tracked"
	SkillUpstreamDetached SkillUpstreamState = "detached"
	SkillUpstreamNative   SkillUpstreamState = "native"
)

func (state SkillUpstreamState) Valid() bool {
	switch state {
	case SkillUpstreamTracked, SkillUpstreamDetached, SkillUpstreamNative:
		return true
	default:
		return false
	}
}

type SkillCustomizationState string

const (
	SkillCustomizationClean      SkillCustomizationState = "clean"
	SkillCustomizationModified   SkillCustomizationState = "modified"
	SkillCustomizationConflicted SkillCustomizationState = "conflicted"
)

func (state SkillCustomizationState) Valid() bool {
	switch state {
	case SkillCustomizationClean, SkillCustomizationModified, SkillCustomizationConflicted:
		return true
	default:
		return false
	}
}

type SkillDiagnostic struct {
	Code               string             `json:"code"`
	Severity           DiagnosticSeverity `json:"severity"`
	Message            string             `json:"message"`
	Recoverable        bool               `json:"recoverable"`
	Path               string             `json:"path,omitempty"`
	PhysicalLocationID string             `json:"physicalLocationId,omitempty"`
	ObservationID      string             `json:"observationId,omitempty"`
	SkillID            string             `json:"skillId,omitempty"`
	Harness            HarnessKind        `json:"harness,omitempty"`
}

type SkillBinding struct {
	Harness           HarnessKind       `json:"harness"`
	Scope             Scope             `json:"scope"`
	AvailabilityState AvailabilityState `json:"availabilityState"`
	BindingState      BindingState      `json:"bindingState"`
	TargetPath        string            `json:"targetPath"`
	ObservationIDs    []string          `json:"observationIds"`
}

type SkillAsset struct {
	ID                    string                  `json:"id"`
	Name                  string                  `json:"name"`
	Description           string                  `json:"description"`
	Version               string                  `json:"version"`
	WorkflowState         WorkflowState           `json:"workflowState"`
	ManagementState       ManagementState         `json:"managementState"`
	AvailabilityState     AvailabilityState       `json:"availabilityState"`
	ContentHash           string                  `json:"contentHash"`
	UpstreamState         SkillUpstreamState      `json:"upstreamState,omitempty"`
	CustomizationState    SkillCustomizationState `json:"customizationState,omitempty"`
	BaseContentHash       string                  `json:"baseContentHash,omitempty"`
	UpstreamRevision      string                  `json:"upstreamRevision,omitempty"`
	Source                SkillSource             `json:"source"`
	Provenance            SkillProvenance         `json:"provenance,omitzero"`
	Document              SkillDocument           `json:"document"`
	PhysicalLocations     []PhysicalLocation      `json:"physicalLocations"`
	DiscoveryObservations []DiscoveryObservation  `json:"discoveryObservations"`
	Diagnostics           []SkillDiagnostic       `json:"diagnostics"`
	Bindings              []SkillBinding          `json:"bindings"`
	Marketplace           *MarketplaceIdentity    `json:"marketplace,omitempty"`
	OriginPluginID        string                  `json:"originPluginId,omitempty"`
	CustomGroup           string                  `json:"customGroup,omitempty"`
}

func ReduceAvailabilityState(observations ...DiscoveryObservation) AvailabilityState {
	result := AvailabilityStateNone
	for _, observation := range observations {
		switch observation.Relation {
		case LocationRelationDirect:
			return AvailabilityStateDirect
		case LocationRelationCompatible:
			result = AvailabilityStateIndirect
		}
	}
	return result
}

// ReduceBindingState makes risk states win first, then lifecycle ownership,
// capability limits, and finally ordinary binding enablement.
func ReduceBindingState(states ...BindingState) BindingState {
	priority := map[BindingState]int{
		BindingStateDisabled:       0,
		BindingStateDirectEnabled:  1,
		BindingStateDeferred:       2,
		BindingStatePluginProvided: 3,
		BindingStateDrifted:        4,
		BindingStateConflict:       5,
	}

	result := BindingStateDisabled
	for _, state := range states {
		if priority[state] > priority[result] {
			result = state
		}
	}
	return result
}
