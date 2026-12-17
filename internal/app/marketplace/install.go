// REQ-014: Skill 商城单次获取 InstallIntent 事务安装
package marketplace

import (
	"context"
	"errors"
	"fmt"
	"os"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
)

var (
	ErrInstallUnavailable   = errors.New("marketplace installation unavailable")
	ErrInstallSourceChanged = errors.New("marketplace install source changed")
)

type InstallPlanner interface {
	CreateMarketplaceInstallPlan(appskills.MarketplaceInstallPlanRequest) (domain.Plan, error)
	FindMarketplaceInstallation(appskills.MarketplaceInstallLookup) (appskills.MarketplaceInstallation, bool, error)
}

type InstallSourceResolver interface {
	SourceResolver
	Stage(context.Context, CatalogItem, string) (ResolvedSkill, string, error)
}

type InstallServiceOptions struct {
	Paths    platform.Paths
	Planner  InstallPlanner
	Registry harness.Registry
	Intents  *IntentStore
}

type installService struct {
	paths    platform.Paths
	planner  InstallPlanner
	registry harness.Registry
	intents  *IntentStore
}

type InstallTarget struct {
	Harness domain.HarnessKind `json:"harness"`
	Scope   domain.Scope       `json:"scope"`
	Default bool               `json:"default"`
}

type InstallIntentResponse struct {
	Intent          InstallIntent        `json:"intent"`
	LocalSkillID    string               `json:"localSkillId,omitempty"`
	LocalSkillState domain.WorkflowState `json:"localSkillState,omitempty"`
}

type InstallPlanRequest struct{}

func NewServiceWithInstall(catalog CatalogAdapter, resolver SourceResolver, cache *Cache, options InstallServiceOptions) *Service {
	intents := options.Intents
	if intents == nil {
		intents = NewIntentStore(IntentStoreOptions{})
	}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	return &Service{
		catalog: catalog, resolver: resolver, cache: cache,
		install: &installService{paths: options.Paths, planner: options.Planner, registry: registry, intents: intents},
	}
}

func (service *Service) CreateInstallIntent(ctx context.Context, itemID string) (InstallIntentResponse, error) {
	if service.install == nil || service.install.planner == nil {
		return InstallIntentResponse{}, ErrInstallUnavailable
	}
	item, err := service.findCatalogItem(ctx, itemID)
	if err != nil {
		return InstallIntentResponse{}, err
	}
	resolver, ok := service.resolver.(InstallSourceResolver)
	if !ok {
		return InstallIntentResponse{}, ErrInstallUnavailable
	}
	resolved, stagedPath, err := resolver.Stage(ctx, item, service.install.paths.PlanDir)
	if err != nil {
		return InstallIntentResponse{}, err
	}
	identity := marketplaceIdentity(item, resolved)
	if !identity.Valid() {
		_ = os.RemoveAll(stagedPath)
		return InstallIntentResponse{}, fmt.Errorf("%w: invalid resolved identity", ErrInstallSourceChanged)
	}
	intent, err := service.install.intents.CreateStaged(identity, stagedPath)
	if err != nil {
		_ = os.RemoveAll(stagedPath)
		return InstallIntentResponse{}, err
	}
	installation, found, err := service.install.planner.FindMarketplaceInstallation(appskills.MarketplaceInstallLookup{
		CatalogSource: identity.CatalogSource, CatalogItemID: identity.CatalogItemID,
		Repository: identity.Repository, SourcePath: identity.SourcePath,
	})
	if err != nil {
		service.install.intents.Invalidate(intent.ID)
		return InstallIntentResponse{}, err
	}
	response := InstallIntentResponse{Intent: intent}
	if found {
		response.LocalSkillID = installation.SkillID
		response.LocalSkillState = installation.WorkflowState
		service.install.intents.Invalidate(intent.ID)
	}
	return response, nil
}

func (service *Service) CreateInstallPlan(_ context.Context, intentID string, _ InstallPlanRequest) (domain.Plan, error) {
	if service.install == nil || service.install.planner == nil {
		return domain.Plan{}, ErrInstallUnavailable
	}
	intent, err := service.install.intents.Take(intentID)
	if err != nil {
		return domain.Plan{}, err
	}
	stagedPath := intent.stagedPath
	plan, err := service.install.planner.CreateMarketplaceInstallPlan(appskills.MarketplaceInstallPlanRequest{
		StagedPath: stagedPath, Identity: intent.MarketplaceIdentity,
		IntentExpiresAt: intent.ExpiresAt,
	})
	if err != nil {
		_ = os.RemoveAll(stagedPath)
		return domain.Plan{}, err
	}
	return plan, nil
}

func (service *Service) installTargets() []InstallTarget {
	targets := make([]InstallTarget, 0)
	for _, harnessKind := range service.install.registry.Harnesses() {
		roots, capability, known := service.install.registry.SkillRoots(harnessKind, service.install.paths, nil)
		if !known || capability != harness.CapabilityAvailable {
			continue
		}
		if _, ok := directUserRoot(roots); ok {
			targets = append(targets, InstallTarget{Harness: harnessKind, Scope: domain.ScopeUser, Default: true})
		}
	}
	return targets
}

func directUserRoot(roots []harness.Root) (harness.Root, bool) {
	for _, root := range roots {
		if root.Scope == domain.ScopeUser && root.Relation == domain.LocationRelationDirect && root.Writable {
			return root, true
		}
	}
	return harness.Root{}, false
}

func marketplaceIdentity(item CatalogItem, resolved ResolvedSkill) domain.MarketplaceIdentity {
	return domain.MarketplaceIdentity{
		CatalogSource: item.CatalogSource, CatalogItemID: item.ID, Repository: resolved.Repository,
		Revision: resolved.Revision, SourcePath: resolved.SourcePath, ContentHash: resolved.ContentHash,
	}
}
