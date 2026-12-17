// TC-021: Skill 商城单次获取 InstallIntent 事务安装与暂存清理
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
	plan         domain.Plan
	installation appskills.MarketplaceInstallation
	found        bool
	err          error
	request      appskills.MarketplaceInstallPlanRequest
	lookups      []appskills.MarketplaceInstallLookup
}

func (planner *fakeInstallPlanner) CreateMarketplaceInstallPlan(request appskills.MarketplaceInstallPlanRequest) (domain.Plan, error) {
	planner.request = request
	return planner.plan, planner.err
}

func (planner *fakeInstallPlanner) FindMarketplaceInstallation(lookup appskills.MarketplaceInstallLookup) (appskills.MarketplaceInstallation, bool, error) {
	planner.lookups = append(planner.lookups, lookup)
	return planner.installation, planner.found, planner.err
}

type fakeInstallResolver struct {
	resolved     ResolvedSkill
	stagedPath   string
	err          error
	resolveCalls int
	stageCalls   int
}

func (resolver *fakeInstallResolver) Resolve(context.Context, CatalogItem) (ResolvedSkill, error) {
	resolver.resolveCalls++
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

func TestServiceCreatesFreshInstallIntentWithoutHarnessTargets(t *testing.T) {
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
	if resolver.stageCalls != 1 || resolver.resolveCalls != 0 {
		t.Fatalf("resolver calls after Intent = stage %d, resolve %d; want stage 1, resolve 0", resolver.stageCalls, resolver.resolveCalls)
	}
}

func TestServiceStagesOnceAndReusesIntentArtifactForPlan(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{
		Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64), ResolutionStatus: ResolutionResolved,
	}
	planner := &fakeInstallPlanner{plan: domain.Plan{ID: "plan-1", Kind: domain.PlanKindMarketplaceInstall}}
	resolver := &fakeInstallResolver{resolved: resolved}
	paths := platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")}
	catalog := &fakeCatalog{item: item}
	service := NewServiceWithInstall(
		catalog, resolver, NewCache(t.TempDir()),
		InstallServiceOptions{Paths: paths, Planner: planner, Registry: harness.NewRegistry(), Intents: NewIntentStore(IntentStoreOptions{Now: func() time.Time { return now }})},
	)
	intent, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreateInstallPlan(context.Background(), intent.Intent.ID, InstallPlanRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.ID != "plan-1" || resolver.stageCalls != 1 || resolver.resolveCalls != 0 {
		t.Fatalf("plan = %#v, resolver calls = stage %d, resolve %d", plan, resolver.stageCalls, resolver.resolveCalls)
	}
	if catalog.findCalls != 1 {
		t.Fatalf("catalog FindItem calls = %d, want 1 across Intent and Plan", catalog.findCalls)
	}
	if planner.request.Identity != intent.Intent.MarketplaceIdentity || planner.request.StagedPath != resolver.stagedPath ||
		planner.request.IntentExpiresAt != intent.Intent.ExpiresAt {
		t.Fatalf("planner request = %#v", planner.request)
	}
}

func TestServiceReusesCachedCatalogItemAcrossInstallAttempts(t *testing.T) {
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer", SourcePathHint: "skills/reviewer"}
	resolved := ResolvedSkill{
		Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: item.SourcePathHint,
		ContentHash: "sha256:" + strings.Repeat("b", 64), ResolutionStatus: ResolutionResolved,
	}
	catalog := &fakeCatalog{item: item}
	resolver := &fakeInstallResolver{resolved: resolved}
	intents := NewIntentStore(IntentStoreOptions{})
	service := NewServiceWithInstall(
		catalog, resolver, NewCache(t.TempDir()),
		InstallServiceOptions{
			Paths:   platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")},
			Planner: &fakeInstallPlanner{}, Registry: harness.NewRegistry(), Intents: intents,
		},
	)

	first, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	intents.Invalidate(first.Intent.ID)
	second, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	intents.Invalidate(second.Intent.ID)
	if catalog.findCalls != 1 {
		t.Fatalf("catalog FindItem calls = %d, want 1", catalog.findCalls)
	}
}

func TestServiceCleansStagingWhenIntentFindsExistingInstallation(t *testing.T) {
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{
		Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64), ResolutionStatus: ResolutionResolved,
	}
	resolver := &fakeInstallResolver{resolved: resolved}
	intents := NewIntentStore(IntentStoreOptions{})
	service := NewServiceWithInstall(
		&fakeCatalog{item: item}, resolver, NewCache(t.TempDir()),
		InstallServiceOptions{
			Paths: platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")},
			Planner: &fakeInstallPlanner{
				installation: appskills.MarketplaceInstallation{SkillID: "local-reviewer", WorkflowState: domain.WorkflowStateInUse},
				found:        true,
			},
			Registry: harness.NewRegistry(), Intents: intents,
		},
	)

	response, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if response.LocalSkillID != "local-reviewer" {
		t.Fatalf("response = %#v", response)
	}
	if _, err := intents.Load(response.Intent.ID); !errors.Is(err, ErrInstallIntentNotFound) {
		t.Fatalf("Load() error = %v, want invalidated Intent", err)
	}
	if _, err := os.Stat(resolver.stagedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging Stat() error = %v", err)
	}
}

func TestServiceExpiresIntentAndRemovesItsStagedArtifact(t *testing.T) {
	now := time.Date(2026, time.July, 17, 10, 0, 0, 0, time.UTC)
	clock := now
	item := CatalogItem{ID: "skillssh:acme/skills:reviewer", CatalogSource: "skills.sh", Repository: "acme/skills", SkillID: "reviewer"}
	resolved := ResolvedSkill{Repository: item.Repository, Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer", ContentHash: "sha256:" + strings.Repeat("b", 64)}
	resolver := &fakeInstallResolver{resolved: resolved}
	paths := platform.Paths{HomeDir: t.TempDir(), PlanDir: filepath.Join(t.TempDir(), "plans")}
	intents := NewIntentStore(IntentStoreOptions{Now: func() time.Time { return clock }})
	service := NewServiceWithInstall(&fakeCatalog{item: item}, resolver, NewCache(t.TempDir()), InstallServiceOptions{
		Paths: paths, Planner: &fakeInstallPlanner{}, Registry: harness.NewRegistry(), Intents: intents,
	})
	response, err := service.CreateInstallIntent(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	clock = now.Add(16 * time.Minute)

	if _, err := service.CreateInstallPlan(context.Background(), response.Intent.ID, InstallPlanRequest{}); !errors.Is(err, ErrInstallIntentExpired) {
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
	planner := &fakeInstallPlanner{installation: appskills.MarketplaceInstallation{SkillID: "local-reviewer", WorkflowState: domain.WorkflowStateNeedsReview}, found: true}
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
	if page.Items[0].LocalSkillState != domain.WorkflowStateNeedsReview {
		t.Fatalf("local state = %q", page.Items[0].LocalSkillState)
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
