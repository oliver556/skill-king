package skills

import (
	"errors"
	"path/filepath"
	"reflect"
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
		StagedPath: stagedPath,
		Identity:   identity,
		Targets: []domain.SkillBindingTarget{
			{Harness: domain.HarnessCodex, Scope: domain.ScopeUser},
			{Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser},
		},
		IntentExpiresAt: now.Add(5 * time.Minute),
	}
	return options, request, parsed
}

func TestCreateMarketplaceInstallPlanBuildsCanonicalAndBindingActions(t *testing.T) {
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
	if !reflect.DeepEqual(plan.BindingTargets, request.Targets) {
		t.Fatalf("BindingTargets = %#v", plan.BindingTargets)
	}
	if len(plan.Actions) != 3 || plan.Actions[0].Kind != "copy_directory" || plan.Actions[1].Kind != "create_symlink" || plan.Actions[2].Kind != "create_symlink" {
		t.Fatalf("Actions = %#v", plan.Actions)
	}
	if plan.Actions[1].TargetPath != filepath.Join(options.Paths.HomeDir, ".agents", "skills", "reviewer") ||
		plan.Actions[2].TargetPath != filepath.Join(options.Paths.HomeDir, ".claude", "skills", "reviewer") {
		t.Fatalf("binding actions = %#v", plan.Actions[1:])
	}
	if !plan.ExpiresAt.Equal(request.IntentExpiresAt) {
		t.Fatalf("ExpiresAt = %s, want %s", plan.ExpiresAt, request.IntentExpiresAt)
	}
	stored, err := options.PlanStore.Load(plan.ID)
	if err != nil || stored.PlanHash != plan.PlanHash {
		t.Fatalf("stored plan = %#v, %v", stored, err)
	}
}

func TestCreateMarketplaceInstallPlanReportsNameAndDeferredHarnessConflicts(t *testing.T) {
	options, request, _ := marketplaceInstallFixture(t)
	options.Manifest.Skills = []store.ManagedSkill{{
		ID: "other", Name: "reviewer", CanonicalPath: filepath.Join(options.Paths.SharedSkillsDir, "other"), ContentHash: "other-hash",
	}}
	request.Targets = append(request.Targets, domain.SkillBindingTarget{Harness: domain.HarnessOpenCode, Scope: domain.ScopeUser})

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
	if !codes["managed_name_conflict"] || !codes["harness_deferred"] {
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

func TestCreateMarketplaceInstallPlanRejectsDuplicateTargets(t *testing.T) {
	options, request, _ := marketplaceInstallFixture(t)
	request.Targets = append(request.Targets, request.Targets[0])
	if _, err := CreateMarketplaceInstallPlan(options, request); !errors.Is(err, ErrInvalidMarketplaceInstall) {
		t.Fatalf("error = %v", err)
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
	}
	if err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), manifest); err != nil {
		t.Fatal(err)
	}
	service := NewService(paths)

	if id, found, err := service.FindMarketplaceInstallation(MarketplaceInstallLookup{CatalogSource: "skills.sh", CatalogItemID: exact.CatalogItemID}); err != nil || !found || id != "exact" {
		t.Fatalf("exact lookup = %q, %t, %v", id, found, err)
	}
	if id, found, err := service.FindMarketplaceInstallation(MarketplaceInstallLookup{Repository: "acme/legacy", SourcePath: "skills/legacy"}); err != nil || !found || id != "legacy" {
		t.Fatalf("legacy lookup = %q, %t, %v", id, found, err)
	}
	if id, found, err := service.FindMarketplaceInstallation(MarketplaceInstallLookup{Repository: "other/repo", SourcePath: "skills/legacy"}); err != nil || found || id != "" {
		t.Fatalf("name-only lookup = %q, %t, %v", id, found, err)
	}
}
