package marketplace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
)

type fakeInstallPlanner struct {
	plan    domain.Plan
	localID string
	found   bool
	err     error
	request appskills.MarketplaceInstallPlanRequest
	lookups []appskills.MarketplaceInstallLookup
}

func (planner *fakeInstallPlanner) CreateMarketplaceInstallPlan(request appskills.MarketplaceInstallPlanRequest) (domain.Plan, error) {
	planner.request = request
	return planner.plan, planner.err
}

func (planner *fakeInstallPlanner) FindMarketplaceInstallation(lookup appskills.MarketplaceInstallLookup) (string, bool, error) {
	planner.lookups = append(planner.lookups, lookup)
	return planner.localID, planner.found, planner.err
}

type fakeInstallResolver struct {
	resolved   ResolvedSkill
	stagedPath string
	err        error
	stageCalls int
}

func (resolver *fakeInstallResolver) Resolve(context.Context, CatalogItem) (ResolvedSkill, error) {
	return resolver.resolved, resolver.err
}

func (resolver *fakeInstallResolver) Stage(_ context.Context, _ CatalogItem, root string) (ResolvedSkill, string, error) {
	resolver.stageCalls++
	if resolver.err != nil {
		return ResolvedSkill{}, "", resolver.err
	}
	if resolver.stagedPath == "" {
		resolver.stagedPath = filepath.Join(root, ".staged-test")
		if err := os.MkdirAll(resolver.stagedPath, 0o700); err != nil {
			return ResolvedSkill{}, "", err
		}
	}
	return resolver.resolved, resolver.stagedPath, nil
}

func TestServiceCreatesFreshInstallIntentWithEligibleTargets(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{
		Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64), ResolutionStatus: ResolutionResolved,
	}
	planner := &fakeInstallPlanner{}
	resolver := &fakeInstallResolver{resolved: resolved}
	paths := platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")}
	service := NewServiceWithInstall(
		&fakeCatalog{item: item}, resolver, NewCache(t.TempDir()),
		InstallServiceOptions{Paths: paths, Planner: planner, Registry: harness.NewRegistry(), Intents: NewIntentStore(IntentStoreOptions{Now: func() time.Time { return now }})},
	)

	response, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if response.Intent.CatalogItemID != item.ID || response.Intent.ExpiresAt != now.Add(15*time.Minute) {
		t.Fatalf("response = %#v", response)
	}
	if len(response.Targets) != 3 {
		t.Fatalf("targets = %#v, want Codex, Claude Code, Cursor", response.Targets)
	}
	for _, target := range response.Targets {
		if target.Scope != domain.ScopeUser || !target.Default {
			t.Fatalf("target = %#v", target)
		}
	}
}

func TestServiceRevalidatesIntentAndStagesPlan(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{
		Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64), ResolutionStatus: ResolutionResolved,
	}
	planner := &fakeInstallPlanner{plan: domain.Plan{ID: "plan-1", Kind: domain.PlanKindMarketplaceInstall}}
	resolver := &fakeInstallResolver{resolved: resolved}
	paths := platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")}
	service := NewServiceWithInstall(
		&fakeCatalog{item: item}, resolver, NewCache(t.TempDir()),
		InstallServiceOptions{Paths: paths, Planner: planner, Registry: harness.NewRegistry(), Intents: NewIntentStore(IntentStoreOptions{Now: func() time.Time { return now }})},
	)
	intent, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	targets := []domain.SkillBindingTarget{{Harness: domain.HarnessCodex, Scope: domain.ScopeUser}}

	plan, err := service.CreateInstallPlan(context.Background(), intent.Intent.ID, InstallPlanRequest{Targets: targets})
	if err != nil {
		t.Fatal(err)
	}
	if plan.ID != "plan-1" || resolver.stageCalls != 1 {
		t.Fatalf("plan = %#v, stageCalls = %d", plan, resolver.stageCalls)
	}
	if planner.request.Identity != intent.Intent.MarketplaceIdentity || planner.request.StagedPath != resolver.stagedPath ||
		planner.request.IntentExpiresAt != intent.Intent.ExpiresAt {
		t.Fatalf("planner request = %#v", planner.request)
	}
}

func TestServiceInvalidatesIntentAndRemovesStageWhenSourceChanges(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer", ContentHash: "sha256:" + strings.Repeat("b", 64)}
	resolver := &fakeInstallResolver{resolved: resolved}
	paths := platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")}
	intents := NewIntentStore(IntentStoreOptions{Now: func() time.Time { return now }})
	service := NewServiceWithInstall(&fakeCatalog{item: item}, resolver, NewCache(t.TempDir()), InstallServiceOptions{
		Paths: paths, Planner: &fakeInstallPlanner{}, Registry: harness.NewRegistry(), Intents: intents,
	})
	response, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	resolver.resolved.Revision = strings.Repeat("c", 40)

	if _, err := service.CreateInstallPlan(context.Background(), response.Intent.ID, InstallPlanRequest{}); !errors.Is(err, ErrInstallSourceChanged) {
		t.Fatalf("CreateInstallPlan() error = %v", err)
	}
	if _, err := intents.Load(response.Intent.ID); !errors.Is(err, ErrInstallIntentNotFound) {
		t.Fatalf("Load() error = %v", err)
	}
	if _, err := os.Stat(resolver.stagedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging Stat() error = %v", err)
	}
}

func TestServiceDecoratesCatalogAndDetailWithInstalledState(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer", ContentHash: "sha256:" + strings.Repeat("b", 64)}
	planner := &fakeInstallPlanner{localID: "local-reviewer", found: true}
	catalog := &fakeCatalog{item: item, popular: CatalogPage{Items: []CatalogItem{item}, FetchedAt: now, CacheStatus: CacheFresh}}
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	service := NewServiceWithInstall(catalog, &fakeInstallResolver{resolved: resolved}, cache, InstallServiceOptions{
		Paths:   platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")},
		Planner: planner, Registry: harness.NewRegistry(),
	})

	page, err := service.Popular(context.Background(), PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].InstallationStatus != InstallationInstalled || page.Items[0].LocalSkillID != "local-reviewer" {
		t.Fatalf("page item = %#v", page.Items[0])
	}
	detail, err := service.Detail(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Item.InstallationStatus != InstallationInstalled || detail.Item.LocalSkillID != "local-reviewer" {
		t.Fatalf("detail item = %#v", detail.Item)
	}
	if len(planner.lookups) != 2 || planner.lookups[0].SourcePath != "" || planner.lookups[1].SourcePath != resolved.SourcePath {
		t.Fatalf("lookups = %#v", planner.lookups)
	}
}
