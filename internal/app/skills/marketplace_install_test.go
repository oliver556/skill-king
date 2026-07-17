package skills

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/store"
)

func marketplaceInstallFixture(t *testing.T) (PlanOptions, MarketplaceInstallPlanRequest, ParsedSkill) {
	t.Helper()
	paths := testServicePaths(t)
	stagedPath := filepath.Join(paths.PlanDir, ".marketplace-reviewer")
	writeSkill(t, stagedPath, "reviewer", "Review code", "1.0.0")
	parsed := ParseSkillDirectory(stagedPath)
	marketplaceHash, err := store.HashMarketplaceSkillDirectory(stagedPath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.July, 17, 9, 0, 0, 0, time.UTC)
	identity := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh",
		CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository:    "acme/skills",
		Revision:      strings.Repeat("a", 40),
		SourcePath:    "skills/reviewer",
		ContentHash:   marketplaceHash,
	}
	options := PlanOptions{
		Snapshot:  ScanSnapshot{ID: "snapshot-1"},
		Paths:     paths,
		Registry:  harness.NewRegistry(),
		Manifest:  store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion, Skills: []store.ManagedSkill{}, Bindings: []store.ManagedBinding{}},
		PlanStore: store.NewPlanStore(paths.PlanDir),
		Now:       func() time.Time { return now },
	}
	request := MarketplaceInstallPlanRequest{
		StagedPath:      stagedPath,
		Identity:        identity,
		IntentExpiresAt: now.Add(5 * time.Minute),
	}
	return options, request, parsed
}

func TestCreateMarketplaceInstallPlanBuildsManagedCopyWithoutBindings(t *testing.T) {
	options, request, parsed := marketplaceInstallFixture(t)

	plan, err := CreateMarketplaceInstallPlan(options, request)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Kind != domain.PlanKindMarketplaceInstall || !plan.CanApply {
		t.Fatalf("plan state = %#v", plan)
	}
	if plan.TargetPath != filepath.Join(options.Paths.SharedSkillsDir, "reviewer") {
		t.Fatalf("TargetPath = %q", plan.TargetPath)
	}
	if plan.ExpectedContentHash != parsed.ContentHash || plan.Marketplace == nil || *plan.Marketplace != request.Identity {
		t.Fatalf("plan hashes = %#v", plan)
	}
	if len(plan.BindingTargets) != 0 {
		t.Fatalf("BindingTargets = %#v, want none", plan.BindingTargets)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "copy_directory" {
		t.Fatalf("Actions = %#v", plan.Actions)
	}
	if !plan.ExpiresAt.Equal(request.IntentExpiresAt) {
		t.Fatalf("ExpiresAt = %s, want %s", plan.ExpiresAt, request.IntentExpiresAt)
	}
	stored, err := options.PlanStore.Load(plan.ID)
	if err != nil || stored.PlanHash != plan.PlanHash {
		t.Fatalf("stored plan = %#v, %v", stored, err)
	}
}

func TestCreateMarketplaceInstallPlanReportsNameConflict(t *testing.T) {
	options, request, _ := marketplaceInstallFixture(t)
	options.Manifest.Skills = []store.ManagedSkill{{
		ID: "other", Name: "reviewer", CanonicalPath: filepath.Join(options.Paths.SharedSkillsDir, "other"), ContentHash: "other-hash",
	}}

	plan, err := CreateMarketplaceInstallPlan(options, request)
	if err != nil {
		t.Fatal(err)
	}
	if plan.CanApply {
		t.Fatalf("CanApply = true, conflicts = %#v", plan.Conflicts)
	}
	codes := map[string]bool{}
	for _, conflict := range plan.Conflicts {
		codes[conflict.Code] = true
	}
	if !codes["managed_name_conflict"] {
		t.Fatalf("conflicts = %#v", plan.Conflicts)
	}
}

func TestCreateMarketplaceInstallPlanReturnsExistingExactInstallation(t *testing.T) {
	options, request, _ := marketplaceInstallFixture(t)
	identity := request.Identity
	options.Manifest.Skills = []store.ManagedSkill{{
		ID: "installed-skill", Name: "reviewer", CanonicalPath: filepath.Join(options.Paths.SharedSkillsDir, "reviewer"),
		ContentHash: "canonical-hash", Marketplace: &identity,
	}}

	_, err := CreateMarketplaceInstallPlan(options, request)
	var installed *MarketplaceInstalledError
	if !errors.As(err, &installed) || installed.SkillID != "installed-skill" {
		t.Fatalf("error = %#v", err)
	}
}

func TestServiceCreatesMarketplaceInstallPlanFromCurrentManifest(t *testing.T) {
	options, request, _ := marketplaceInstallFixture(t)
	if err := store.SaveAssetManifest(filepath.Join(options.Paths.ManifestDir, "assets.json"), options.Manifest); err != nil {
		t.Fatal(err)
	}
	service := NewServiceWithOptions(options.Paths, ServiceOptions{
		PlanStore: options.PlanStore,
		Now:       options.Now,
	})

	plan, err := service.CreateMarketplaceInstallPlan(request)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Kind != domain.PlanKindMarketplaceInstall || plan.Marketplace == nil {
		t.Fatalf("plan = %#v", plan)
	}
}

func TestServiceFindsMarketplaceInstallationByExactIdentityThenLegacySource(t *testing.T) {
	paths := testServicePaths(t)
	exact := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh", CatalogItemID: "skillssh:acme/skills:reviewer", Repository: "acme/skills",
		Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer", ContentHash: "sha256:" + strings.Repeat("b", 64),
	}
	legacyProvenance := domain.SkillProvenance{
		Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/legacy", RepositoryURL: "https://github.com/acme/legacy",
		SourcePath: "skills/legacy",
	}
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{
			{ID: "exact", Name: "reviewer", CanonicalPath: filepath.Join(paths.SharedSkillsDir, "reviewer"), ContentHash: "hash", Marketplace: &exact},
			{ID: "legacy", Name: "same-name", CanonicalPath: filepath.Join(paths.SharedSkillsDir, "legacy"), ContentHash: "hash", Provenance: &legacyProvenance},
		},
		Bindings: []store.ManagedBinding{},
		PendingMarketplaceSkills: []store.PendingMarketplaceSkill{{
			ID: "pending", Name: "pending", Path: filepath.Join(paths.SharedSkillsDir, "pending"), ContentHash: "hash",
			Provenance: legacyProvenance, Marketplace: exact,
		}},
	}
	if err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), manifest); err != nil {
		t.Fatal(err)
	}
	service := NewService(paths)

	installation, found, err := service.FindMarketplaceInstallation(MarketplaceInstallLookup{CatalogSource: "skills.sh", CatalogItemID: exact.CatalogItemID})
	if err != nil || !found || installation.SkillID != "pending" || installation.WorkflowState != domain.WorkflowStateNeedsReview {
		t.Fatalf("exact lookup = %#v, %t, %v", installation, found, err)
	}
	installation, found, err = service.FindMarketplaceInstallation(MarketplaceInstallLookup{Repository: "acme/legacy", SourcePath: "skills/legacy"})
	if err != nil || !found || installation.SkillID != "legacy" || installation.WorkflowState != domain.WorkflowStateInUse {
		t.Fatalf("legacy lookup = %#v, %t, %v", installation, found, err)
	}
	installation, found, err = service.FindMarketplaceInstallation(MarketplaceInstallLookup{Repository: "other/repo", SourcePath: "skills/legacy"})
	if err != nil || found || installation.SkillID != "" {
		t.Fatalf("name-only lookup = %#v, %t, %v", installation, found, err)
	}
}
