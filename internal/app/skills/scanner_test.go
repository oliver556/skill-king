// TC-007: 多 Harness 资产只读扫描、Plugin 优先归属与冲突识别
package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

func TestScanDiscoversRealDirectoryCandidate(t *testing.T) {
	home := t.TempDir()
	skillPath := filepath.Join(home, ".agents", "skills", "alpha")
	writeSkill(t, skillPath, "alpha", "first skill", "1.0.0")
	now := time.Date(2026, time.July, 15, 10, 0, 0, 0, time.UTC)

	snapshot := Scan(ScanOptions{
		Paths:    platform.Paths{HomeDir: home, SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills")},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Now:      func() time.Time { return now },
	})

	if snapshot.ScannedAt != now {
		t.Fatalf("ScannedAt = %v, want %v", snapshot.ScannedAt, now)
	}
	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1; diagnostics = %#v", len(assets), snapshot.Diagnostics)
	}
	asset := assets[0]
	realPath, err := filepath.EvalSymlinks(skillPath)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	wantIDHash := sha256.Sum256([]byte(filepath.Clean(realPath)))
	wantID := hex.EncodeToString(wantIDHash[:])
	if asset.ID != wantID {
		t.Fatalf("asset.ID = %q, want %q", asset.ID, wantID)
	}
	if asset.Name != "alpha" || asset.Description != "first skill" || asset.Version != "1.0.0" {
		t.Fatalf("parsed asset = %#v", asset)
	}
	if asset.ManagementState != domain.ManagementStateCandidate || asset.WorkflowState != domain.WorkflowStateNeedsReview {
		t.Fatalf("states = (%q, %q), want candidate/needs_review", asset.ManagementState, asset.WorkflowState)
	}
	if asset.AvailabilityState != domain.AvailabilityStateDirect {
		t.Fatalf("AvailabilityState = %q, want direct", asset.AvailabilityState)
	}
	if len(asset.Bindings) != 6 {
		t.Fatalf("bindings = %d, want 6", len(asset.Bindings))
	}
}

func TestScanExposesPendingMarketplaceSkillForReviewWithoutHarnessAvailability(t *testing.T) {
	base := t.TempDir()
	shared := filepath.Join(base, "shared", "skills")
	skillPath := filepath.Join(shared, "reviewer")
	writeSkill(t, skillPath, "reviewer", "Review code safely.", "1.0.0")
	parsed := ParseSkillDirectory(skillPath)
	identity := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh", CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository: "acme/skills", Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64),
	}
	provenance := domain.SkillProvenance{
		Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/skills", RepositoryLabel: "acme/skills",
		RepositoryURL: "https://github.com/acme/skills", Revision: identity.Revision, SourcePath: identity.SourcePath,
	}
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion, Skills: []store.ManagedSkill{}, Bindings: []store.ManagedBinding{},
		PendingMarketplaceSkills: []store.PendingMarketplaceSkill{{
			ID: "pending-reviewer", Name: "reviewer", Path: skillPath, ContentHash: parsed.ContentHash,
			Provenance: provenance, Marketplace: identity,
		}},
	}

	assets := flattenAssets(Scan(ScanOptions{
		Paths: platform.Paths{HomeDir: filepath.Join(base, "home"), SharedSkillsDir: shared}, Manifest: manifest,
	}))
	if len(assets) != 1 {
		t.Fatalf("assets = %#v", assets)
	}
	asset := assets[0]
	if asset.ID != "pending-reviewer" || asset.WorkflowState != domain.WorkflowStateNeedsReview ||
		asset.ManagementState != domain.ManagementStateCandidate || asset.AvailabilityState != domain.AvailabilityStateNone {
		t.Fatalf("pending asset = %#v", asset)
	}
	if asset.Marketplace == nil || *asset.Marketplace != identity {
		t.Fatalf("marketplace identity = %#v", asset.Marketplace)
	}
	for _, binding := range asset.Bindings {
		if binding.BindingState == domain.BindingStateDirectEnabled || binding.BindingState == domain.BindingStatePluginProvided {
			t.Fatalf("binding = %#v, want not enabled", binding)
		}
	}
}

func TestScanExposesManagedMarketplaceSkillWithoutHarnessAvailability(t *testing.T) {
	base := t.TempDir()
	shared := filepath.Join(base, "shared", "skills")
	skillPath := filepath.Join(shared, "reviewer")
	writeSkill(t, skillPath, "reviewer", "Review code safely.", "1.0.0")
	parsed := ParseSkillDirectory(skillPath)
	identity := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh", CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository: "acme/skills", Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64),
	}
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID: "managed-reviewer", Name: "reviewer", CanonicalPath: skillPath, ContentHash: parsed.ContentHash,
			Marketplace: &identity,
		}},
		Bindings: []store.ManagedBinding{},
	}

	assets := flattenAssets(Scan(ScanOptions{
		Paths: platform.Paths{HomeDir: filepath.Join(base, "home"), SharedSkillsDir: shared}, Manifest: manifest,
	}))
	if len(assets) != 1 {
		t.Fatalf("assets = %#v", assets)
	}
	asset := assets[0]
	if asset.ID != "managed-reviewer" || asset.WorkflowState != domain.WorkflowStateInUse ||
		asset.ManagementState != domain.ManagementStateManaged || asset.AvailabilityState != domain.AvailabilityStateNone {
		t.Fatalf("managed marketplace asset = %#v", asset)
	}
	if asset.Marketplace == nil || *asset.Marketplace != identity {
		t.Fatalf("marketplace identity = %#v", asset.Marketplace)
	}
	for _, binding := range asset.Bindings {
		if binding.BindingState == domain.BindingStateDirectEnabled || binding.BindingState == domain.BindingStatePluginProvided ||
			binding.AvailabilityState != domain.AvailabilityStateNone {
			t.Fatalf("binding = %#v, want disabled and unavailable", binding)
		}
	}
}

func TestScanRejectsDirectoryWithoutRootSkillDocument(t *testing.T) {
	home := t.TempDir()
	systemRoot := filepath.Join(home, ".codex", "skills", ".system")
	writeSkill(t, filepath.Join(systemRoot, "skill-creator"), "skill-creator", "system skill", "")

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	if assets := flattenAssets(snapshot); len(assets) != 0 {
		t.Fatalf("assets = %#v, want no candidate for container directory", assets)
	}
	assertDiagnosticCode(t, snapshot.Diagnostics, "skill_document_missing")
}

func TestScanMergesCorrectSymlinkObservationsByRealPath(t *testing.T) {
	home := t.TempDir()
	external := filepath.Join(t.TempDir(), "shared-alpha")
	writeSkill(t, external, "alpha", "linked skill", "")
	link := filepath.Join(home, ".agents", "skills", "alpha")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink(external, link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1", len(assets))
	}
	asset := assets[0]
	if len(asset.PhysicalLocations) != 1 {
		t.Fatalf("physical locations = %d, want 1", len(asset.PhysicalLocations))
	}
	if asset.PhysicalLocations[0].EntryType != domain.EntryTypeSymlink {
		t.Fatalf("entry type = %q, want symlink", asset.PhysicalLocations[0].EntryType)
	}
	wantRelations := map[domain.HarnessKind]domain.LocationRelation{
		domain.HarnessCodex:    domain.LocationRelationDirect,
		domain.HarnessCursor:   domain.LocationRelationCompatible,
		domain.HarnessOpenCode: domain.LocationRelationCompatible,
	}
	for _, observation := range asset.DiscoveryObservations {
		if want, ok := wantRelations[observation.Harness]; ok && observation.Relation == want {
			delete(wantRelations, observation.Harness)
		}
	}
	if len(wantRelations) != 0 {
		t.Fatalf("missing discovery observations: %#v; got %#v", wantRelations, asset.DiscoveryObservations)
	}
	codex := bindingFor(t, asset, domain.HarnessCodex)
	if codex.BindingState != domain.BindingStateDisabled {
		t.Fatalf("Codex BindingState = %q, want disabled", codex.BindingState)
	}
	if codex.TargetPath != link {
		t.Fatalf("Codex TargetPath = %q, want %q", codex.TargetPath, link)
	}
	cursor := bindingFor(t, asset, domain.HarnessCursor)
	if cursor.AvailabilityState != domain.AvailabilityStateIndirect {
		t.Fatalf("Cursor availability = %q, want indirect", cursor.AvailabilityState)
	}
}

func TestCandidateExternalSymlinkIsAvailableButNotEnabled(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	external := filepath.Join(base, "external", "grill-me")
	writeSkill(t, external, "grill-me", "external candidate", "")
	makeSymlink(t, external, filepath.Join(home, ".agents", "skills", "grill-me"))

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1", len(assets))
	}
	asset := assets[0]
	if asset.ManagementState != domain.ManagementStateCandidate {
		t.Fatalf("ManagementState = %q, want candidate", asset.ManagementState)
	}
	codex := bindingFor(t, asset, domain.HarnessCodex)
	if codex.AvailabilityState != domain.AvailabilityStateDirect {
		t.Fatalf("Codex AvailabilityState = %q, want direct", codex.AvailabilityState)
	}
	if codex.BindingState != domain.BindingStateDisabled {
		t.Fatalf("Codex BindingState = %q, want disabled", codex.BindingState)
	}
	cursor := bindingFor(t, asset, domain.HarnessCursor)
	if cursor.AvailabilityState != domain.AvailabilityStateIndirect {
		t.Fatalf("Cursor AvailabilityState = %q, want indirect", cursor.AvailabilityState)
	}
	enabled := 0
	for _, binding := range asset.Bindings {
		if binding.BindingState == domain.BindingStateDirectEnabled {
			enabled++
		}
	}
	if enabled != 0 || len(asset.Bindings) != 6 {
		t.Fatalf("enabled coverage = %d/%d, want 0/6; bindings = %#v", enabled, len(asset.Bindings), asset.Bindings)
	}
}

func TestCandidateAcrossExternalManagerRootsIsAvailableOnFourHarnesses(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	external := filepath.Join(base, "external", "caveman")
	writeSkill(t, external, "caveman", "external candidate", "")
	makeSymlink(t, external, filepath.Join(home, ".codex", "skills", "caveman"))
	makeSymlink(t, external, filepath.Join(home, ".claude", "skills", "caveman"))
	makeSymlink(t, external, filepath.Join(home, ".cursor", "skills", "caveman"))
	makeSymlink(t, external, filepath.Join(home, ".config", "opencode", "skills", "caveman"))

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1", len(assets))
	}
	asset := assets[0]
	for _, harnessKind := range []domain.HarnessKind{
		domain.HarnessCodex,
		domain.HarnessClaudeCode,
		domain.HarnessCursor,
		domain.HarnessOpenCode,
	} {
		binding := bindingFor(t, asset, harnessKind)
		if binding.AvailabilityState == domain.AvailabilityStateNone {
			t.Fatalf("%s availability = none, want external discovery evidence", harnessKind)
		}
		if binding.BindingState == domain.BindingStateDirectEnabled {
			t.Fatalf("%s binding = direct_enabled without Skill King ownership", harnessKind)
		}
	}
	if binding := bindingFor(t, asset, domain.HarnessOpenClaw); binding.AvailabilityState != domain.AvailabilityStateNone {
		t.Fatalf("OpenClaw availability = %q, want none", binding.AvailabilityState)
	}
}

func TestScanKeepsOnePhysicalLocationPerEntryPath(t *testing.T) {
	home := t.TempDir()
	external := filepath.Join(t.TempDir(), "shared-alpha")
	writeSkill(t, external, "alpha", "linked twice", "")
	agentsLink := filepath.Join(home, ".agents", "skills", "alpha")
	claudeLink := filepath.Join(home, ".claude", "skills", "alpha")
	makeSymlink(t, external, agentsLink)
	makeSymlink(t, external, claudeLink)

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want one realPath asset", len(assets))
	}
	asset := assets[0]
	if len(asset.PhysicalLocations) != 2 {
		t.Fatalf("physical locations = %#v, want two entry paths", asset.PhysicalLocations)
	}
	locationIDs := map[string]string{}
	for _, location := range asset.PhysicalLocations {
		locationIDs[location.Path] = location.ID
	}
	if locationIDs[agentsLink] == "" || locationIDs[claudeLink] == "" {
		t.Fatalf("location paths = %#v, want %q and %q", locationIDs, agentsLink, claudeLink)
	}
	for _, observation := range asset.DiscoveryObservations {
		wantLocationID := ""
		switch observation.Harness {
		case domain.HarnessCodex:
			wantLocationID = locationIDs[agentsLink]
		case domain.HarnessClaudeCode:
			wantLocationID = locationIDs[claudeLink]
		case domain.HarnessCursor:
			if observation.PhysicalLocationID != locationIDs[agentsLink] &&
				observation.PhysicalLocationID != locationIDs[claudeLink] {
				t.Fatalf("Cursor observation location = %q, want either symlink location", observation.PhysicalLocationID)
			}
			continue
		case domain.HarnessOpenCode:
			if observation.PhysicalLocationID != locationIDs[agentsLink] &&
				observation.PhysicalLocationID != locationIDs[claudeLink] {
				t.Fatalf("OpenCode observation location = %q, want either symlink location", observation.PhysicalLocationID)
			}
			continue
		case domain.HarnessAntigravity:
			wantLocationID = locationIDs[agentsLink]
		}
		if observation.PhysicalLocationID != wantLocationID {
			t.Fatalf("%s observation location = %q, want %q", observation.Harness, observation.PhysicalLocationID, wantLocationID)
		}
	}
}

func TestScanAppliesInstalledPluginOwnershipBeforeHarnessDiscovery(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	installations := filepath.Join(base, "installations")
	packageRoot := filepath.Join(base, "packages", "demo")
	componentPath := filepath.Join(packageRoot, "skills", "plugin-skill")
	writeSkill(t, componentPath, "plugin-skill", "owned by plugin", "2.0.0")
	if err := os.MkdirAll(installations, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	manifest := map[string]any{
		"installationId": "install-1",
		"pluginId":       "demo-plugin",
		"version":        "2.0.0",
		"harness":        domain.HarnessCodex,
		"scope":          domain.ScopeUser,
		"packageRoot":    packageRoot,
		"manifestPath":   ".codex-plugin/plugin.json",
		"components": []map[string]string{{
			"type": "skill",
			"path": filepath.Join("skills", "plugin-skill"),
		}},
	}
	writeJSON(t, filepath.Join(installations, "install-1.json"), manifest)
	ownership := BuildPluginOwnershipSnapshot(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: filepath.Join(base, "packages"),
	})

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest:  store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Ownership: ownership,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1; diagnostics = %#v", len(assets), snapshot.Diagnostics)
	}
	asset := assets[0]
	owner, ok := ownership.ActiveOwner(componentPath)
	if !ok {
		t.Fatal("installed component has no active owner")
	}
	wantID := "install-1:" + filepath.ToSlash(owner.Path)
	if asset.ID != wantID {
		t.Fatalf("asset.ID = %q, want %q", asset.ID, wantID)
	}
	if asset.ManagementState != domain.ManagementStatePluginComponent || asset.WorkflowState != domain.WorkflowStateInUse {
		t.Fatalf("states = (%q, %q), want plugin_component/in_use", asset.ManagementState, asset.WorkflowState)
	}
	if asset.Source.Kind != domain.SkillSourceKindPlugin || asset.Source.PluginID != "demo-plugin" {
		t.Fatalf("source = %#v, want demo-plugin source", asset.Source)
	}
	wantObservationRelations := map[domain.LocationRelation]int{
		domain.LocationRelationPluginOwned: 1,
		domain.LocationRelationDirect:      1,
	}
	for _, observation := range asset.DiscoveryObservations {
		if _, ok := wantObservationRelations[observation.Relation]; ok &&
			observation.Harness == domain.HarnessCodex && observation.Scope == domain.ScopeUser {
			wantObservationRelations[observation.Relation]--
		}
	}
	for relation, remaining := range wantObservationRelations {
		if remaining != 0 {
			t.Fatalf("plugin observation %q remaining = %d; got %#v", relation, remaining, asset.DiscoveryObservations)
		}
	}
	if asset.AvailabilityState != domain.AvailabilityStateDirect {
		t.Fatalf("AvailabilityState = %q, want direct", asset.AvailabilityState)
	}
	for _, binding := range asset.Bindings {
		want := domain.BindingStateDisabled
		if binding.Harness == domain.HarnessCodex && binding.Scope == domain.ScopeUser {
			want = domain.BindingStatePluginProvided
		}
		if binding.Harness == domain.HarnessOpenCode || binding.Harness == domain.HarnessOpenClaw {
			want = domain.BindingStateDeferred
		}
		if binding.BindingState != want {
			t.Fatalf("%s/%s BindingState = %q, want %q", binding.Harness, binding.Scope, binding.BindingState, want)
		}
	}
}

func TestInstalledPluginDirectoryInHarnessRootIsPluginProvided(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	packageRoot := filepath.Join(home, ".agents")
	componentPath := filepath.Join(packageRoot, "skills", "plugin-skill")
	writeSkill(t, componentPath, "plugin-skill", "direct plugin", "")
	installations := filepath.Join(base, "installations")
	writeJSON(t, filepath.Join(installations, "direct.json"), map[string]any{
		"installationId": "direct-install",
		"pluginId":       "direct-plugin",
		"harness":        domain.HarnessCodex,
		"scope":          domain.ScopeUser,
		"packageRoot":    packageRoot,
		"manifestPath":   ".codex-plugin/plugin.json",
		"components": []map[string]string{{
			"type": "skill",
			"path": filepath.Join("skills", "plugin-skill"),
		}},
	})
	ownership := BuildPluginOwnershipSnapshot(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: home,
	})

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest:  store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Ownership: ownership,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1", len(assets))
	}
	asset := assets[0]
	if asset.AvailabilityState != domain.AvailabilityStateDirect {
		t.Fatalf("AvailabilityState = %q, want direct", asset.AvailabilityState)
	}
	binding := bindingFor(t, asset, domain.HarnessCodex)
	if binding.BindingState != domain.BindingStatePluginProvided {
		t.Fatalf("BindingState = %q, want plugin_provided", binding.BindingState)
	}
}

func TestPluginProvidedBindingIsLimitedToOwnerScope(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	project, err := platform.NewProjectContext(repo, repo)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	packageRoot := filepath.Join(base, "package")
	componentPath := filepath.Join(packageRoot, "skills", "repo-plugin")
	writeSkill(t, componentPath, "repo-plugin", "repo plugin", "")
	installations := filepath.Join(base, "installations")
	writeJSON(t, filepath.Join(installations, "repo.json"), map[string]any{
		"installationId": "repo-install",
		"pluginId":       "repo-plugin",
		"harness":        domain.HarnessCodex,
		"scope":          domain.ScopeRepo,
		"packageRoot":    packageRoot,
		"manifestPath":   ".codex-plugin/plugin.json",
		"components": []map[string]string{{
			"type": "skill",
			"path": filepath.Join("skills", "repo-plugin"),
		}},
	})
	ownership := BuildPluginOwnershipSnapshot(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: base,
	})
	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         filepath.Join(base, "home"),
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Project:   &project,
		Manifest:  store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Ownership: ownership,
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 {
		t.Fatalf("assets = %d, want 1", len(assets))
	}
	asset := assets[0]
	for _, binding := range asset.Bindings {
		isOwnerBinding := binding.Harness == domain.HarnessCodex && binding.Scope == domain.ScopeRepo
		if isOwnerBinding && binding.BindingState != domain.BindingStatePluginProvided {
			t.Fatalf("owner binding state = %q, want plugin_provided", binding.BindingState)
		}
		if !isOwnerBinding && binding.BindingState == domain.BindingStatePluginProvided {
			t.Fatalf("non-owner %s/%s binding is plugin_provided", binding.Harness, binding.Scope)
		}
	}
}

func TestScanContinuesAfterInvalidEntriesAndBrokenLinks(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".agents", "skills")
	writeSkill(t, filepath.Join(root, "valid"), "valid", "valid", "")
	invalid := filepath.Join(root, "invalid")
	if err := os.MkdirAll(invalid, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(invalid, "SKILL.md"), []byte("not frontmatter\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "plain-file"), []byte("invalid entry"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), filepath.Join(root, "broken")); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	if assets := flattenAssets(snapshot); len(assets) != 1 {
		t.Fatalf("assets = %d, want only the valid Skill directory", len(assets))
	}
	wantCodes := map[string]int{
		"skill_frontmatter_invalid": 1,
		"skill_entry_invalid":       1,
		"skill_symlink_broken":      1,
	}
	for _, diagnostic := range snapshot.Diagnostics {
		if _, ok := wantCodes[diagnostic.Code]; ok {
			wantCodes[diagnostic.Code]--
		}
	}
	for code, remaining := range wantCodes {
		if remaining != 0 {
			t.Fatalf("diagnostic %q remaining count = %d; got %#v", code, remaining, snapshot.Diagnostics)
		}
	}
}

func TestScanIncludesCallerSuppliedOwnershipDiagnostics(t *testing.T) {
	ownershipDiagnostic := domain.SkillDiagnostic{
		Code:        "plugin_contract_unpublished",
		Severity:    domain.DiagnosticSeverityInfo,
		Message:     "Cursor contract unavailable",
		Recoverable: true,
		Harness:     domain.HarnessCursor,
	}
	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         t.TempDir(),
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Ownership: PluginOwnershipSnapshot{
			Diagnostics: []domain.SkillDiagnostic{ownershipDiagnostic},
		},
	})

	if len(snapshot.Diagnostics) != 1 || snapshot.Diagnostics[0] != ownershipDiagnostic {
		t.Fatalf("Diagnostics = %#v, want ownership diagnostic", snapshot.Diagnostics)
	}
}

func TestScanWithoutProjectIgnoresProcessCWDAndUsesUserScope(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	writeSkill(t, filepath.Join(home, ".agents", "skills", "user-skill"), "user-skill", "user", "")
	project := filepath.Join(base, "repo")
	writeSkill(t, filepath.Join(project, ".agents", "skills", "repo-skill"), "repo-skill", "repo", "")
	previousCWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(project); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(previousCWD) })

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	assets := flattenAssets(snapshot)
	if len(assets) != 1 || assets[0].Name != "user-skill" {
		t.Fatalf("assets = %#v, want only USER skill", assets)
	}
	for _, binding := range assets[0].Bindings {
		if binding.Scope != domain.ScopeUser {
			t.Fatalf("%s binding scope = %q, want user", binding.Harness, binding.Scope)
		}
	}
}

func TestScanSnapshotIsDeterministicAndReadOnly(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	writeSkill(t, filepath.Join(home, ".claude", "skills", "zeta"), "zeta", "z", "")
	writeSkill(t, filepath.Join(home, ".agents", "skills", "alpha"), "alpha", "a", "")
	paths := platform.Paths{
		HomeDir:         home,
		SharedSkillsDir: filepath.Join(base, "shared", "skills"),
	}
	before, diagnostics := hashSkillDirectory(home)
	if len(diagnostics) != 0 {
		t.Fatalf("pre-scan fingerprint diagnostics = %#v", diagnostics)
	}
	fixed := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	options := ScanOptions{
		Paths:    paths,
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
		Now:      func() time.Time { return fixed },
	}

	first := Scan(options)
	second := Scan(options)
	after, diagnostics := hashSkillDirectory(home)
	if len(diagnostics) != 0 {
		t.Fatalf("post-scan fingerprint diagnostics = %#v", diagnostics)
	}
	if before != after {
		t.Fatalf("filesystem fingerprint changed: before %q, after %q", before, after)
	}
	if first.ID == "" || !reflect.DeepEqual(first, second) {
		t.Fatalf("snapshots differ:\nfirst = %#v\nsecond = %#v", first, second)
	}
}

func TestScanReportsUnreadablePhysicalRootOnce(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".claude", "skills")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Chmod(root, 0); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
	if _, err := os.ReadDir(root); err == nil {
		t.Skip("current user can read mode-000 directories")
	}

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{
			HomeDir:         home,
			SharedSkillsDir: filepath.Join(t.TempDir(), "shared", "skills"),
		},
		Manifest: store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion},
	})

	count := 0
	for _, diagnostic := range snapshot.Diagnostics {
		if diagnostic.Code == "skill_root_unreadable" && diagnostic.Path == root {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("unreadable root diagnostics = %d, want 1; got %#v", count, snapshot.Diagnostics)
	}
}

func writeSkill(t *testing.T, dir, name, description, version string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", dir, err)
	}
	raw := "---\nname: " + name + "\ndescription: " + description + "\nversion: " + version + "\n---\nBody\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(raw), 0o644); err != nil {
		t.Fatalf("WriteFile(SKILL.md) error = %v", err)
	}
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func flattenAssets(snapshot ScanSnapshot) []domain.SkillAsset {
	assets := []domain.SkillAsset{}
	for _, group := range snapshot.SourceGroups {
		assets = append(assets, group.Skills...)
	}
	return assets
}

func bindingFor(t *testing.T, asset domain.SkillAsset, harness domain.HarnessKind) domain.SkillBinding {
	t.Helper()
	for _, binding := range asset.Bindings {
		if binding.Harness == harness {
			return binding
		}
	}
	t.Fatalf("binding for %q not found", harness)
	return domain.SkillBinding{}
}
