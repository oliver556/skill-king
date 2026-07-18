package domain

import (
	"encoding/json"
	"testing"
)

func TestReduceBindingStateCoversEveryState(t *testing.T) {
	tests := []struct {
		name   string
		states []BindingState
		want   BindingState
	}{
		{name: "direct enabled", states: []BindingState{BindingStateDirectEnabled}, want: BindingStateDirectEnabled},
		{name: "disabled when empty", want: BindingStateDisabled},
		{name: "disabled observation", states: []BindingState{BindingStateDisabled}, want: BindingStateDisabled},
		{name: "drifted", states: []BindingState{BindingStateDrifted}, want: BindingStateDrifted},
		{name: "conflict", states: []BindingState{BindingStateConflict}, want: BindingStateConflict},
		{name: "plugin provided", states: []BindingState{BindingStatePluginProvided}, want: BindingStatePluginProvided},
		{name: "deferred", states: []BindingState{BindingStateDeferred}, want: BindingStateDeferred},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReduceBindingState(tt.states...); got != tt.want {
				t.Fatalf("ReduceBindingState(%v) = %q, want %q", tt.states, got, tt.want)
			}
		})
	}
}

func TestReduceAvailabilityStateUsesDiscoveryRelations(t *testing.T) {
	direct := DiscoveryObservation{ID: "observation-direct", Harness: HarnessCodex, Relation: LocationRelationDirect}
	compatible := DiscoveryObservation{ID: "observation-compatible", Harness: HarnessCursor, Relation: LocationRelationCompatible}
	canonical := DiscoveryObservation{ID: "observation-canonical", Relation: LocationRelationCanonical}
	pluginOwned := DiscoveryObservation{ID: "observation-plugin", Relation: LocationRelationPluginOwned}

	tests := []struct {
		name         string
		observations []DiscoveryObservation
		want         AvailabilityState
	}{
		{name: "none without discovery", want: AvailabilityStateNone},
		{name: "direct discovery", observations: []DiscoveryObservation{direct}, want: AvailabilityStateDirect},
		{name: "compatible discovery", observations: []DiscoveryObservation{compatible}, want: AvailabilityStateIndirect},
		{name: "direct wins compatible", observations: []DiscoveryObservation{compatible, direct}, want: AvailabilityStateDirect},
		{name: "canonical is not harness availability", observations: []DiscoveryObservation{canonical}, want: AvailabilityStateNone},
		{name: "plugin ownership is not harness availability", observations: []DiscoveryObservation{pluginOwned}, want: AvailabilityStateNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReduceAvailabilityState(tt.observations...); got != tt.want {
				t.Fatalf("ReduceAvailabilityState(%v) = %q, want %q", tt.observations, got, tt.want)
			}
		})
	}

	if got := ReduceAvailabilityState(direct, compatible); got != AvailabilityStateDirect {
		t.Fatalf("ReduceAvailabilityState must be order independent: got %q, want %q", got, AvailabilityStateDirect)
	}
	if canonical.Harness != "" || pluginOwned.Harness != "" {
		t.Fatal("canonical and plugin ownership observations must allow an empty harness")
	}
}

func TestReduceBindingStatePrioritizesRiskThenOwnership(t *testing.T) {
	tests := []struct {
		name   string
		states []BindingState
		want   BindingState
	}{
		{
			name: "conflict overrides every lower priority state",
			states: []BindingState{
				BindingStateDisabled,
				BindingStateDirectEnabled,
				BindingStateDeferred,
				BindingStatePluginProvided,
				BindingStateDrifted,
				BindingStateConflict,
			},
			want: BindingStateConflict,
		},
		{
			name: "drift overrides ownership and enablement",
			states: []BindingState{
				BindingStateDirectEnabled,
				BindingStateDeferred,
				BindingStatePluginProvided,
				BindingStateDrifted,
			},
			want: BindingStateDrifted,
		},
		{
			name: "plugin ownership overrides deferred and enablement",
			states: []BindingState{
				BindingStateDirectEnabled,
				BindingStateDeferred,
				BindingStatePluginProvided,
			},
			want: BindingStatePluginProvided,
		},
		{
			name:   "deferred capability overrides binding enablement",
			states: []BindingState{BindingStateDirectEnabled, BindingStateDeferred},
			want:   BindingStateDeferred,
		},
		{
			name:   "direct binding overrides disabled",
			states: []BindingState{BindingStateDisabled, BindingStateDirectEnabled},
			want:   BindingStateDirectEnabled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReduceBindingState(tt.states...)
			if got != tt.want {
				t.Fatalf("ReduceBindingState(%v) = %q, want %q", tt.states, got, tt.want)
			}

			reversed := append([]BindingState(nil), tt.states...)
			for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
				reversed[left], reversed[right] = reversed[right], reversed[left]
			}
			if got := ReduceBindingState(reversed...); got != tt.want {
				t.Fatalf("ReduceBindingState(%v) = %q after reversing, want %q", reversed, got, tt.want)
			}
		})
	}
}

func TestSkillProvenanceKnownRepository(t *testing.T) {
	tests := []struct {
		name       string
		provenance SkillProvenance
		want       bool
	}{
		{
			name: "known repository",
			provenance: SkillProvenance{
				Kind:          ProvenanceKindGitHub,
				RepositoryID:  "github:mattpocock/skills",
				RepositoryURL: "https://github.com/mattpocock/skills",
			},
			want: true,
		},
		{
			name: "missing repository ID",
			provenance: SkillProvenance{
				Kind:          ProvenanceKindGitHub,
				RepositoryURL: "https://github.com/mattpocock/skills",
			},
		},
		{
			name: "missing repository URL",
			provenance: SkillProvenance{
				Kind:         ProvenanceKindGitHub,
				RepositoryID: "github:mattpocock/skills",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.provenance.KnownRepository(); got != tt.want {
				t.Fatalf("KnownRepository() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestSkillAssetJSONOmitsZeroProvenanceAndEmitsNonZeroProvenance(t *testing.T) {
	tests := []struct {
		name       string
		provenance SkillProvenance
		want       bool
	}{
		{name: "zero provenance is omitted"},
		{
			name: "non-zero provenance is emitted",
			provenance: SkillProvenance{
				Kind:          ProvenanceKindGitHub,
				RepositoryID:  "github:mattpocock/skills",
				RepositoryURL: "https://github.com/mattpocock/skills",
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(SkillAsset{Provenance: tt.provenance})
			if err != nil {
				t.Fatal(err)
			}

			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			_, got := fields["provenance"]
			if got != tt.want {
				t.Fatalf("marshaled SkillAsset has provenance = %t, want %t: %s", got, tt.want, encoded)
			}
			if tt.want {
				var gotProvenance SkillProvenance
				if err := json.Unmarshal(fields["provenance"], &gotProvenance); err != nil {
					t.Fatal(err)
				}
				if gotProvenance != tt.provenance {
					t.Fatalf("marshaled provenance = %#v, want %#v", gotProvenance, tt.provenance)
				}
			}
		})
	}
}

func TestDomainEnumWireValues(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "codex harness", got: string(HarnessCodex), want: "codex"},
		{name: "claude code harness", got: string(HarnessClaudeCode), want: "claude_code"},
		{name: "cursor harness", got: string(HarnessCursor), want: "cursor"},
		{name: "opencode harness", got: string(HarnessOpenCode), want: "opencode"},
		{name: "openclaw harness", got: string(HarnessOpenClaw), want: "openclaw"},
		{name: "user scope", got: string(ScopeUser), want: "user"},
		{name: "repo scope", got: string(ScopeRepo), want: "repo"},
		{name: "admin scope", got: string(ScopeAdmin), want: "admin"},
		{name: "system scope", got: string(ScopeSystem), want: "system"},
		{name: "direct relation", got: string(LocationRelationDirect), want: "direct"},
		{name: "compatible relation", got: string(LocationRelationCompatible), want: "compatible"},
		{name: "canonical relation", got: string(LocationRelationCanonical), want: "canonical"},
		{name: "plugin owned relation", got: string(LocationRelationPluginOwned), want: "plugin_owned"},
		{name: "directory entry", got: string(EntryTypeDirectory), want: "directory"},
		{name: "symlink entry", got: string(EntryTypeSymlink), want: "symlink"},
		{name: "broken symlink entry", got: string(EntryTypeBrokenSymlink), want: "broken_symlink"},
		{name: "in use workflow", got: string(WorkflowStateInUse), want: "in_use"},
		{name: "needs review workflow", got: string(WorkflowStateNeedsReview), want: "needs_review"},
		{name: "ignored workflow", got: string(WorkflowStateIgnored), want: "ignored"},
		{name: "managed asset", got: string(ManagementStateManaged), want: "managed"},
		{name: "candidate asset", got: string(ManagementStateCandidate), want: "candidate"},
		{name: "plugin component asset", got: string(ManagementStatePluginComponent), want: "plugin_component"},
		{name: "direct availability", got: string(AvailabilityStateDirect), want: "direct"},
		{name: "indirect availability", got: string(AvailabilityStateIndirect), want: "indirect"},
		{name: "no availability", got: string(AvailabilityStateNone), want: "none"},
		{name: "canonical source", got: string(SkillSourceKindCanonical), want: "canonical"},
		{name: "external source", got: string(SkillSourceKindExternal), want: "external"},
		{name: "plugin source", got: string(SkillSourceKindPlugin), want: "plugin"},
		{name: "github provenance", got: string(ProvenanceKindGitHub), want: "github"},
		{name: "git provenance", got: string(ProvenanceKindGit), want: "git"},
		{name: "plugin provenance", got: string(ProvenanceKindPlugin), want: "plugin"},
		{name: "local unknown provenance", got: string(ProvenanceKindLocalUnknown), want: "local_unknown"},
		{name: "skill metadata evidence", got: string(SourceEvidenceSkillMetadata), want: "skill_metadata"},
		{name: "git remote evidence", got: string(SourceEvidenceGitRemote), want: "git_remote"},
		{name: "plugin manifest evidence", got: string(SourceEvidencePluginManifest), want: "plugin_manifest"},
		{name: "manager metadata evidence", got: string(SourceEvidenceManagerMetadata), want: "manager_metadata"},
		{name: "skill king manifest evidence", got: string(SourceEvidenceSkillKingManifest), want: "skill_king_manifest"},
		{name: "catalog match evidence", got: string(SourceEvidenceCatalogMatch), want: "catalog_match"},
		{name: "info diagnostic", got: string(DiagnosticSeverityInfo), want: "info"},
		{name: "warning diagnostic", got: string(DiagnosticSeverityWarning), want: "warning"},
		{name: "error diagnostic", got: string(DiagnosticSeverityError), want: "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("wire value = %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestDomainModelsComposeWithoutFilesystemState(t *testing.T) {
	location := PhysicalLocation{
		ID:          "location-1",
		Path:        "/home/user/.agents/skills/example",
		RealPath:    "/data/shared/skills/example",
		EntryType:   EntryTypeSymlink,
		ContentHash: "sha256:location",
	}
	observation := DiscoveryObservation{
		ID:                 "observation-1",
		PhysicalLocationID: location.ID,
		Harness:            HarnessCodex,
		Scope:              ScopeUser,
		Relation:           LocationRelationDirect,
	}
	source := SkillSource{
		ID:       "source-1",
		Kind:     SkillSourceKindCanonical,
		Name:     "Shared skills",
		Path:     "/data/shared/skills/example",
		PluginID: "",
	}
	document := SkillDocument{
		Path:   "/data/shared/skills/example/SKILL.md",
		Raw:    "---\nname: example\n---\n",
		Parsed: true,
	}
	diagnostic := SkillDiagnostic{
		Code:               "foreign_symlink",
		Severity:           DiagnosticSeverityWarning,
		Message:            "target points to another source",
		Recoverable:        true,
		Path:               location.Path,
		PhysicalLocationID: location.ID,
		ObservationID:      observation.ID,
		SkillID:            "skill-1",
		Harness:            HarnessCodex,
	}
	binding := SkillBinding{
		Harness:           HarnessCodex,
		Scope:             ScopeUser,
		AvailabilityState: AvailabilityStateDirect,
		BindingState:      BindingStateDirectEnabled,
		TargetPath:        location.Path,
		ObservationIDs:    []string{observation.ID},
	}
	asset := SkillAsset{
		ID:                    "skill-1",
		Name:                  "example",
		Description:           "Example skill",
		Version:               "1.0.0",
		WorkflowState:         WorkflowStateInUse,
		ManagementState:       ManagementStateManaged,
		AvailabilityState:     AvailabilityStateDirect,
		ContentHash:           "sha256:location",
		Source:                source,
		Document:              document,
		PhysicalLocations:     []PhysicalLocation{location},
		DiscoveryObservations: []DiscoveryObservation{observation},
		Diagnostics:           []SkillDiagnostic{diagnostic},
		Bindings:              []SkillBinding{binding},
	}

	if asset.PhysicalLocations[0] != location || asset.DiscoveryObservations[0] != observation {
		t.Fatal("SkillAsset did not retain physical locations and discovery observations")
	}
	if asset.Source != source || asset.Document != document || asset.Diagnostics[0] != diagnostic {
		t.Fatal("SkillAsset did not retain source, document, and diagnostics")
	}
	if asset.Bindings[0].TargetPath != location.Path || asset.Bindings[0].ObservationIDs[0] != observation.ID {
		t.Fatal("SkillBinding did not retain target path and contributing observations")
	}
}
