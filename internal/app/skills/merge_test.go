package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

func TestScanMergesManifestCanonicalAndDirectDiscovery(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	canonical := filepath.Join(base, "data", "shared", "skills", "managed-skill")
	writeSkill(t, canonical, "managed-skill", "managed", "1.2.3")
	target := filepath.Join(home, ".agents", "skills", "managed-skill")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink(canonical, target); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:             "managed-1",
			Name:           "managed-skill",
			CanonicalPath:  canonical,
			OriginPluginID: "plugin-one",
		}},
		Bindings: []store.ManagedBinding{{
			Harness:    domain.HarnessCodex,
			Scope:      domain.ScopeUser,
			Path:       target,
			SourcePath: canonical,
		}},
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Dir(canonical),
		},
		Manifest: manifest,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1; diagnostics = %#v", len(assets), snapshot.Diagnostics)
	}
	asset := assets[0]
	if asset.ID != "managed-1" {
		t.Fatalf("asset.ID = %q, want managed-1", asset.ID)
	}
	if asset.ManagementState != domain.ManagementStateManaged || asset.WorkflowState != domain.WorkflowStateInUse {
		t.Fatalf("states = (%q, %q), want managed/in_use", asset.ManagementState, asset.WorkflowState)
	}
	if asset.Source.Kind != domain.SkillSourceKindCanonical {
		t.Fatalf("Source.Kind = %q, want canonical", asset.Source.Kind)
	}
	if asset.OriginPluginID != "plugin-one" {
		t.Fatalf("OriginPluginID = %q, want plugin-one", asset.OriginPluginID)
	}
	if len(asset.PhysicalLocations) != 2 {
		t.Fatalf("physical locations = %d, want canonical directory and Harness symlink", len(asset.PhysicalLocations))
	}
	wantRelations := map[domain.LocationRelation]bool{
		domain.LocationRelationCanonical: false,
		domain.LocationRelationDirect:    false,
	}
	for _, observation := range asset.DiscoveryObservations {
		if _, ok := wantRelations[observation.Relation]; ok {
			wantRelations[observation.Relation] = true
		}
	}
	for relation, found := range wantRelations {
		if !found {
			t.Fatalf("missing %q observation: %#v", relation, asset.DiscoveryObservations)
		}
	}
	if binding := bindingFor(t, asset, domain.HarnessCodex); binding.BindingState != domain.BindingStateDirectEnabled {
		t.Fatalf("Codex BindingState = %q, want direct_enabled", binding.BindingState)
	}
}

func TestScanTreatsLegacyManagedRepositorySkillAsTracked(t *testing.T) {
	base := t.TempDir()
	canonical := filepath.Join(base, "shared", "skills", "managed-skill")
	writeSkill(t, canonical, "managed-skill", "managed", "1.2.3")
	parsed := ParseSkillDirectory(canonical)
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "managed-1",
			Name:          "managed-skill",
			CanonicalPath: canonical,
			ContentHash:   parsed.ContentHash,
			Provenance: &domain.SkillProvenance{
				Kind:          domain.ProvenanceKindGitHub,
				RepositoryID:  "github:acme/skills",
				RepositoryURL: "https://github.com/acme/skills",
				Revision:      "main",
				SourcePath:    "skills/managed-skill",
			},
		}},
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         filepath.Join(base, "home"),
			SharedSkillsDir: filepath.Dir(canonical),
		},
		Manifest: manifest,
	})
	asset := assetByID(t, snapshot, "managed-1")
	if asset.UpstreamState != domain.SkillUpstreamTracked {
		t.Fatalf("UpstreamState = %q, want tracked", asset.UpstreamState)
	}
	if asset.CustomizationState != domain.SkillCustomizationClean {
		t.Fatalf("CustomizationState = %q, want clean", asset.CustomizationState)
	}
}

func TestManagedCatalogMatchRemainsDetached(t *testing.T) {
	provenance := domain.SkillProvenance{
		Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/skills",
		RepositoryURL: "https://github.com/acme/skills", EvidenceKind: domain.SourceEvidenceCatalogMatch,
	}
	if got := managedUpstreamState(store.ManagedSkill{}, provenance); got != domain.SkillUpstreamDetached {
		t.Fatalf("managedUpstreamState() = %q, want detached", got)
	}
}

func TestManagedRepositorySkillKeepsExplicitDetachedState(t *testing.T) {
	managed := store.ManagedSkill{UpstreamState: domain.SkillUpstreamDetached}
	provenance := domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGitHub,
		RepositoryID:  "github:acme/skills",
		RepositoryURL: "https://github.com/acme/skills",
	}

	if got := managedUpstreamState(managed, provenance); got != domain.SkillUpstreamDetached {
		t.Fatalf("managedUpstreamState() = %q, want detached", got)
	}
}

func TestUnknownExternalCopyDoesNotInheritManagedOwnership(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	shared := filepath.Join(base, "data", "shared", "skills")
	canonical := filepath.Join(shared, "managed-skill")
	external := filepath.Join(home, ".claude", "skills", "managed-skill")
	writeSkill(t, canonical, "managed-skill", "same content", "1")
	writeSkill(t, external, "managed-skill", "same content", "1")
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "managed-1",
			Name:          "managed-skill",
			CanonicalPath: canonical,
		}},
	}

	snapshot := Scan(ScanOptions{
		Paths:    platform.Paths{HomeDir: home, SharedSkillsDir: shared},
		Manifest: manifest,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 2 {
		t.Fatalf("assets = %#v, want managed and candidate", assets)
	}
	managed := assetByID(t, snapshot, "managed-1")
	if len(managed.PhysicalLocations) != 1 {
		t.Fatalf("managed physical locations = %#v, want canonical only", managed.PhysicalLocations)
	}
	var candidate domain.SkillAsset
	for _, asset := range assets {
		if asset.ManagementState == domain.ManagementStateCandidate {
			candidate = asset
		}
	}
	if candidate.ID == "" || candidate.Source.Kind != domain.SkillSourceKindExternal {
		t.Fatalf("candidate = %#v, want independent external asset", candidate)
	}
	binding := bindingFor(t, candidate, domain.HarnessClaudeCode)
	if binding.AvailabilityState != domain.AvailabilityStateDirect ||
		binding.BindingState == domain.BindingStateDirectEnabled {
		t.Fatalf("Claude binding = %#v, want externally available without managed enablement", binding)
	}
}

func TestMatchingRepositoryCandidateInheritsManagedOwnership(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	canonicalRepository := filepath.Join(base, "canonical-repository")
	externalRepository := filepath.Join(base, "external-repository")
	writeGitRepositoryMetadata(t, canonicalRepository, "git@github.com:Acme/Skills.git", "main")
	writeGitRepositoryMetadata(t, externalRepository, "https://github.com/acme/skills.git", "main")
	canonical := filepath.Join(canonicalRepository, "skills", "managed-skill")
	external := filepath.Join(externalRepository, "skills", "managed-skill")
	writeSkill(t, canonical, "managed-skill", "same content", "1")
	writeSkill(t, external, "managed-skill", "same content", "1")
	makeSymlink(t, external, filepath.Join(home, ".claude", "skills", "managed-skill"))

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{HomeDir: home, SharedSkillsDir: filepath.Dir(canonical)},
		Manifest: store.AssetManifest{
			SchemaVersion: store.AssetManifestSchemaVersion,
			Skills: []store.ManagedSkill{{
				ID:            "managed-1",
				Name:          "managed-skill",
				CanonicalPath: canonical,
				Provenance: &domain.SkillProvenance{
					Kind:          domain.ProvenanceKindGitHub,
					RepositoryID:  "github:Acme/Skills",
					RepositoryURL: "https://github.com/Acme/Skills",
					Revision:      "main",
					SourcePath:    "skills/managed-skill",
				},
			}},
		},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %#v, want one managed asset", assets)
	}
	managed := assets[0]
	if managed.ID != "managed-1" || managed.ManagementState != domain.ManagementStateManaged {
		t.Fatalf("asset = %#v, want managed-1", managed)
	}
	if managed.Provenance.RepositoryID != "github:Acme/Skills" || len(managed.PhysicalLocations) != 2 {
		t.Fatalf("managed provenance/locations = %#v / %#v", managed.Provenance, managed.PhysicalLocations)
	}
}

func TestDifferentRepositoryCandidateDoesNotInheritManagedOwnershipOrSource(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	canonicalRepository := filepath.Join(base, "canonical-repository")
	externalRepository := filepath.Join(base, "external-repository")
	writeGitRepositoryMetadata(t, canonicalRepository, "https://github.com/acme/managed.git", "main")
	writeGitRepositoryMetadata(t, externalRepository, "https://github.com/other/managed.git", "main")
	canonical := filepath.Join(canonicalRepository, "skills", "managed-skill")
	external := filepath.Join(externalRepository, "skills", "managed-skill")
	writeSkill(t, canonical, "managed-skill", "same content", "1")
	writeSkill(t, external, "managed-skill", "same content", "1")
	makeSymlink(t, external, filepath.Join(home, ".agents", "skills", "managed-skill"))

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{HomeDir: home, SharedSkillsDir: filepath.Dir(canonical)},
		Manifest: store.AssetManifest{
			SchemaVersion: store.AssetManifestSchemaVersion,
			Skills: []store.ManagedSkill{{
				ID:            "managed-1",
				Name:          "managed-skill",
				CanonicalPath: canonical,
			}},
		},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 2 {
		t.Fatalf("assets = %#v, want managed and external candidate", assets)
	}
	managed := assetByID(t, snapshot, "managed-1")
	if len(managed.PhysicalLocations) != 1 {
		t.Fatalf("managed locations = %#v, want canonical only", managed.PhysicalLocations)
	}
	var candidate domain.SkillAsset
	for _, asset := range assets {
		if asset.ManagementState == domain.ManagementStateCandidate {
			candidate = asset
		}
	}
	if candidate.Provenance.RepositoryID != "github:other/managed" ||
		candidate.Source.RepositoryID != "github:other/managed" ||
		candidate.Source.Kind != domain.SkillSourceKindExternal {
		t.Fatalf("candidate ownership/source = %#v", candidate)
	}
}

func TestManagedBindingStates(t *testing.T) {
	tests := []struct {
		name          string
		withBinding   bool
		prepareTarget func(*testing.T, string, string)
		want          domain.BindingState
	}{
		{
			name: "missing target is disabled",
			want: domain.BindingStateDisabled,
		},
		{
			name:        "managed target redirected is drifted",
			withBinding: true,
			prepareTarget: func(t *testing.T, target, _ string) {
				foreign := filepath.Join(t.TempDir(), "foreign")
				writeSkill(t, foreign, "foreign", "foreign", "")
				makeSymlink(t, foreign, target)
			},
			want: domain.BindingStateDrifted,
		},
		{
			name: "real directory is conflict",
			prepareTarget: func(t *testing.T, target, _ string) {
				writeSkill(t, target, "occupant", "occupant", "")
			},
			want: domain.BindingStateConflict,
		},
		{
			name: "foreign unmanaged symlink is conflict",
			prepareTarget: func(t *testing.T, target, _ string) {
				foreign := filepath.Join(t.TempDir(), "foreign")
				writeSkill(t, foreign, "foreign", "foreign", "")
				makeSymlink(t, foreign, target)
			},
			want: domain.BindingStateConflict,
		},
		{
			name: "broken unmanaged symlink is conflict",
			prepareTarget: func(t *testing.T, target, _ string) {
				makeSymlink(t, filepath.Join(t.TempDir(), "missing"), target)
			},
			want: domain.BindingStateConflict,
		},
		{
			name:        "claimed same source symlink is directly enabled",
			withBinding: true,
			prepareTarget: func(t *testing.T, target, canonical string) {
				makeSymlink(t, canonical, target)
			},
			want: domain.BindingStateDirectEnabled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			home := filepath.Join(base, "home")
			canonical := filepath.Join(base, "shared", "skills", "managed")
			writeSkill(t, canonical, "managed", "managed", "")
			target := filepath.Join(home, ".agents", "skills", "managed")
			if tt.prepareTarget != nil {
				tt.prepareTarget(t, target, canonical)
			}
			manifest := store.AssetManifest{
				SchemaVersion: store.AssetManifestSchemaVersion,
				Skills: []store.ManagedSkill{{
					ID:            "managed",
					Name:          "managed",
					CanonicalPath: canonical,
				}},
			}
			if tt.withBinding {
				manifest.Bindings = []store.ManagedBinding{{
					Harness:    domain.HarnessCodex,
					Scope:      domain.ScopeUser,
					Path:       target,
					SourcePath: canonical,
				}}
			}

			snapshot := Scan(ScanOptions{
				Paths:    platform.Paths{HomeDir: home, SharedSkillsDir: filepath.Dir(canonical)},
				Manifest: manifest,
			})
			managed := assetByID(t, snapshot, "managed")
			binding := bindingFor(t, managed, domain.HarnessCodex)
			if binding.BindingState != tt.want {
				t.Fatalf("BindingState = %q, want %q", binding.BindingState, tt.want)
			}
			if binding.TargetPath != target {
				t.Fatalf("TargetPath = %q, want %q", binding.TargetPath, target)
			}
		})
	}
}

func TestMergeKeepsSameNameAndHashAsDistinctAssets(t *testing.T) {
	base := t.TempDir()
	shared := filepath.Join(base, "shared", "skills")
	first := filepath.Join(shared, "first-location")
	second := filepath.Join(shared, "second-location")
	writeSkill(t, first, "duplicate-name", "same content", "1")
	writeSkill(t, second, "duplicate-name", "same content", "1")
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{
			{ID: "managed-a", Name: "duplicate-name", CanonicalPath: first},
			{ID: "managed-b", Name: "duplicate-name", CanonicalPath: second},
		},
	}

	snapshot := Scan(ScanOptions{
		Paths:    platform.Paths{HomeDir: filepath.Join(base, "home"), SharedSkillsDir: shared},
		Manifest: manifest,
	})

	if len(snapshot.SourceGroups) != 1 {
		t.Fatalf("source groups = %d, want one canonical group", len(snapshot.SourceGroups))
	}
	assets := snapshot.SourceGroups[0].Skills
	if len(assets) != 2 {
		t.Fatalf("assets = %d, want 2", len(assets))
	}
	if assets[0].ID == assets[1].ID {
		t.Fatalf("asset IDs merged: %q", assets[0].ID)
	}
	if assets[0].Name != assets[1].Name || assets[0].ContentHash != assets[1].ContentHash {
		t.Fatalf("fixture must have same name/hash: %#v %#v", assets[0], assets[1])
	}
}

func TestAmbiguousManagedContentDoesNotAbsorbCandidateAndIsDeterministic(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	shared := filepath.Join(base, "shared", "skills")
	first := filepath.Join(shared, "first-location")
	second := filepath.Join(shared, "second-location")
	candidatePath := filepath.Join(home, ".agents", "skills", "candidate-location")
	writeSkill(t, first, "duplicate-name", "same content", "1")
	writeSkill(t, second, "duplicate-name", "same content", "1")
	writeSkill(t, candidatePath, "duplicate-name", "same content", "1")
	firstManaged := store.ManagedSkill{ID: "managed-a", Name: "duplicate-name", CanonicalPath: first}
	secondManaged := store.ManagedSkill{ID: "managed-b", Name: "duplicate-name", CanonicalPath: second}

	scan := func(skills []store.ManagedSkill) ScanSnapshot {
		return Scan(ScanOptions{
			Paths: platform.Paths{HomeDir: home, SharedSkillsDir: shared},
			Manifest: store.AssetManifest{
				SchemaVersion: store.AssetManifestSchemaVersion,
				Skills:        skills,
			},
		})
	}
	firstSnapshot := scan([]store.ManagedSkill{firstManaged, secondManaged})
	secondSnapshot := scan([]store.ManagedSkill{secondManaged, firstManaged})
	thirdSnapshot := scan([]store.ManagedSkill{firstManaged, secondManaged})

	if firstSnapshot.ID != secondSnapshot.ID || firstSnapshot.ID != thirdSnapshot.ID {
		t.Fatalf("snapshot IDs differ by order/repetition: %q %q %q", firstSnapshot.ID, secondSnapshot.ID, thirdSnapshot.ID)
	}
	assets := flattenAssets(firstSnapshot)
	if len(assets) != 3 {
		t.Fatalf("assets = %#v, want two managed and one candidate", assets)
	}
	managedCount := 0
	candidateCount := 0
	for _, asset := range assets {
		switch asset.ManagementState {
		case domain.ManagementStateManaged:
			managedCount++
		case domain.ManagementStateCandidate:
			candidateCount++
			if asset.Source.Kind != domain.SkillSourceKindExternal {
				t.Fatalf("candidate source = %#v, want external", asset.Source)
			}
		}
	}
	if managedCount != 2 || candidateCount != 1 {
		t.Fatalf("state counts = managed %d, candidate %d", managedCount, candidateCount)
	}
	conflicts := 0
	for _, diagnostic := range firstSnapshot.Diagnostics {
		if diagnostic.Code == "managed_identity_conflict" {
			conflicts++
		}
	}
	if conflicts != 1 {
		t.Fatalf("managed identity conflicts = %d, want 1; diagnostics = %#v", conflicts, firstSnapshot.Diagnostics)
	}
}

func TestScanIncludesUnregisteredCanonicalOrphan(t *testing.T) {
	base := t.TempDir()
	shared := filepath.Join(base, "shared", "skills")
	managedPath := filepath.Join(shared, "managed")
	orphanPath := filepath.Join(shared, "orphan")
	writeSkill(t, managedPath, "managed", "managed", "")
	writeSkill(t, orphanPath, "orphan", "orphan", "")
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "managed-id",
			Name:          "managed",
			CanonicalPath: managedPath,
		}},
	}

	snapshot := Scan(ScanOptions{
		Paths:    platform.Paths{HomeDir: filepath.Join(base, "home"), SharedSkillsDir: shared},
		Manifest: manifest,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 2 {
		t.Fatalf("assets = %d, want managed and orphan; diagnostics = %#v", len(assets), snapshot.Diagnostics)
	}
	realOrphan, err := filepath.EvalSymlinks(orphanPath)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	orphanIDHash := sha256.Sum256([]byte(filepath.Clean(realOrphan)))
	orphan := assetByID(t, snapshot, hex.EncodeToString(orphanIDHash[:]))
	if orphan.WorkflowState != domain.WorkflowStateNeedsReview || orphan.ManagementState != domain.ManagementStateCandidate {
		t.Fatalf("orphan states = (%q, %q), want needs_review/candidate", orphan.WorkflowState, orphan.ManagementState)
	}
	if orphan.Source.Kind != domain.SkillSourceKindCanonical {
		t.Fatalf("orphan source kind = %q, want canonical", orphan.Source.Kind)
	}
	foundDiagnostic := false
	for _, diagnostic := range snapshot.Diagnostics {
		if diagnostic.Code == "canonical_skill_unregistered" && diagnostic.Path == orphanPath {
			foundDiagnostic = true
		}
	}
	if !foundDiagnostic {
		t.Fatalf("canonical orphan diagnostic missing: %#v", snapshot.Diagnostics)
	}
}

func TestScanBuildsOnlyUserBindingsWhenProjectContextIsProvided(t *testing.T) {
	base := t.TempDir()
	repoRoot := filepath.Join(base, "repo")
	cwd := filepath.Join(repoRoot, "services", "api")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	project, err := platform.NewProjectContext(repoRoot, cwd)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	canonical := filepath.Join(base, "shared", "skills", "managed")
	writeSkill(t, canonical, "managed", "managed", "")
	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         filepath.Join(base, "home"),
			SharedSkillsDir: filepath.Dir(canonical),
		},
		Project: &project,
		Manifest: store.AssetManifest{
			SchemaVersion: store.AssetManifestSchemaVersion,
			Skills: []store.ManagedSkill{{
				ID:            "managed",
				Name:          "managed",
				CanonicalPath: canonical,
			}},
		},
	})

	asset := assetByID(t, snapshot, "managed")
	if len(asset.Bindings) != 5 {
		t.Fatalf("bindings = %d, want 5 USER bindings; got %#v", len(asset.Bindings), asset.Bindings)
	}
	for _, binding := range asset.Bindings {
		if binding.Scope != domain.ScopeUser {
			t.Fatalf("binding scope = %q, want USER: %#v", binding.Scope, binding)
		}
	}
}

func TestScanGroupsCandidatesByRepository(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	repositoryRoot := filepath.Join(base, "checkout")
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = git@github.com:mattpocock/skills.git
`)
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
	for _, name := range []string{"grill-me", "grill-with-docs"} {
		source := filepath.Join(repositoryRoot, "skills", name)
		writeSkill(t, source, name, name, "")
		makeSymlink(t, source, filepath.Join(home, ".agents", "skills", name))
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	if len(snapshot.SourceGroups) != 1 {
		t.Fatalf("source groups = %d, want 1; groups = %#v", len(snapshot.SourceGroups), snapshot.SourceGroups)
	}
	group := snapshot.SourceGroups[0]
	if group.Source.RepositoryID != "github:mattpocock/skills" ||
		group.Source.RepositoryLabel != "mattpocock/skills" ||
		group.Source.RepositoryURL != "https://github.com/mattpocock/skills" {
		t.Fatalf("group source = %#v", group.Source)
	}
	if group.Source.Path != "" {
		t.Fatalf("repository group Source.Path = %q, want empty", group.Source.Path)
	}
	if len(group.Skills) != 2 {
		t.Fatalf("group skills = %d, want 2", len(group.Skills))
	}
	wantSourceURLs := map[string]string{
		"grill-me":        "https://github.com/mattpocock/skills/tree/main/skills/grill-me",
		"grill-with-docs": "https://github.com/mattpocock/skills/tree/main/skills/grill-with-docs",
	}
	realPaths := map[string]struct{}{}
	for _, asset := range group.Skills {
		want, ok := wantSourceURLs[asset.Name]
		if !ok {
			t.Fatalf("unexpected asset %q", asset.Name)
		}
		if asset.Provenance.SourceURL != want {
			t.Fatalf("%s SourceURL = %q, want %q", asset.Name, asset.Provenance.SourceURL, want)
		}
		if asset.Source.Path != "" {
			t.Fatalf("%s Source.Path = %q, want empty", asset.Name, asset.Source.Path)
		}
		if len(asset.PhysicalLocations) != 1 || asset.PhysicalLocations[0].RealPath == "" {
			t.Fatalf("%s physical locations = %#v", asset.Name, asset.PhysicalLocations)
		}
		realPaths[asset.PhysicalLocations[0].RealPath] = struct{}{}
		delete(wantSourceURLs, asset.Name)
	}
	if len(wantSourceURLs) != 0 {
		t.Fatalf("missing assets = %#v", wantSourceURLs)
	}
	if len(realPaths) != 2 {
		t.Fatalf("physical real paths = %#v, want two distinct paths", realPaths)
	}
}

func TestGitHubRepositoryGroupingIsCaseInsensitiveAndPreservesDisplayValues(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	fixtures := []struct {
		name       string
		remote     string
		repository string
	}{
		{name: "first", remote: "https://github.com/Acme/Repo.git", repository: "github:Acme/Repo"},
		{name: "second", remote: "https://github.com/aCmE/rEpO.git", repository: "github:aCmE/rEpO"},
	}
	wantRepositories := map[string]bool{}
	for _, fixture := range fixtures {
		repositoryRoot := filepath.Join(base, fixture.name+"-checkout")
		writeGitRepositoryMetadata(t, repositoryRoot, fixture.remote, "main")
		source := filepath.Join(repositoryRoot, "skills", fixture.name)
		writeSkill(t, source, fixture.name, fixture.name, "")
		makeSymlink(t, source, filepath.Join(home, ".agents", "skills", fixture.name))
		wantRepositories[fixture.repository] = true
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	if len(snapshot.SourceGroups) != 1 {
		t.Fatalf("source groups = %#v, want one case-insensitive GitHub group", snapshot.SourceGroups)
	}
	group := snapshot.SourceGroups[0]
	if group.Source.ID != "github:acme/repo" || group.Source.RepositoryID != "github:acme/repo" {
		t.Fatalf("group source identity = %#v, want canonical GitHub repository ID", group.Source)
	}
	if group.Source.Path != "" || len(group.Skills) != 2 {
		t.Fatalf("group = %#v", group)
	}
	displayPreserved := false
	for _, asset := range group.Skills {
		if asset.Source.RepositoryID != asset.Provenance.RepositoryID ||
			asset.Source.RepositoryLabel != asset.Provenance.RepositoryLabel ||
			asset.Source.RepositoryURL != asset.Provenance.RepositoryURL {
			t.Fatalf("display fields changed: source = %#v, provenance = %#v", asset.Source, asset.Provenance)
		}
		if !wantRepositories[asset.Source.RepositoryID] {
			t.Fatalf("asset RepositoryID = %q, want preserved input casing", asset.Source.RepositoryID)
		}
		if group.Source.RepositoryLabel == asset.Source.RepositoryLabel &&
			group.Source.RepositoryURL == asset.Source.RepositoryURL {
			displayPreserved = true
		}
	}
	if !displayPreserved {
		t.Fatalf("group display fields = %#v, want values preserved from a member", group.Source)
	}
}

func TestGitHubRepositoryGroupSourceIDIsCanonicalAcrossMembershipChanges(t *testing.T) {
	base := t.TempDir()
	fixtures := map[string]struct {
		remote string
		source string
	}{
		"first":  {remote: "https://github.com/Acme/Repo.git"},
		"second": {remote: "https://github.com/aCmE/rEpO.git"},
	}
	for name, fixture := range fixtures {
		repositoryRoot := filepath.Join(base, name+"-checkout")
		writeGitRepositoryMetadata(t, repositoryRoot, fixture.remote, "main")
		fixture.source = filepath.Join(repositoryRoot, "skills", name)
		writeSkill(t, fixture.source, name, name, "")
		fixtures[name] = fixture
	}

	tests := []struct {
		name    string
		members []string
	}{
		{name: "first only", members: []string{"first"}},
		{name: "second only", members: []string{"second"}},
		{name: "both", members: []string{"first", "second"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			for _, name := range tt.members {
				makeSymlink(t, fixtures[name].source, filepath.Join(home, ".agents", "skills", name))
			}
			snapshot := Scan(ScanOptions{
				Paths: platform.Paths{
					HomeDir:         home,
					SharedSkillsDir: filepath.Join(base, "shared", "skills"),
				},
				Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
			})

			if len(snapshot.SourceGroups) != 1 {
				t.Fatalf("source groups = %#v, want one", snapshot.SourceGroups)
			}
			group := snapshot.SourceGroups[0]
			if group.Source.ID != "github:acme/repo" ||
				group.Source.RepositoryID != "github:acme/repo" {
				t.Fatalf("group source identity = %#v, want canonical GitHub repository ID", group.Source)
			}
			if len(group.Skills) != len(tt.members) {
				t.Fatalf("group skills = %d, want %d", len(group.Skills), len(tt.members))
			}
		})
	}
}

func makeSymlink(t *testing.T, source, target string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink(source, target); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
}

func writeGitRepositoryMetadata(t *testing.T, root, remote, revision string) {
	t.Helper()
	writeProvenanceTestFile(t, filepath.Join(root, ".git", "config"), `[remote "origin"]
	url = `+remote+`
`)
	writeProvenanceTestFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/"+revision+"\n")
}

func assetByID(t *testing.T, snapshot ScanSnapshot, id string) domain.SkillAsset {
	t.Helper()
	for _, asset := range flattenAssets(snapshot) {
		if asset.ID == id {
			return asset
		}
	}
	t.Fatalf("asset %q not found", id)
	return domain.SkillAsset{}
}
