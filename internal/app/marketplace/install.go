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
	FindMarketplaceInstallation(appskills.MarketplaceInstallLookup) (string, bool, error)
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
	Intent       InstallIntent   `json:"intent"`
	Targets      []InstallTarget `json:"targets"`
	LocalSkillID string          `json:"localSkillId,omitempty"`
}

type InstallPlanRequest struct {
	Targets []domain.SkillBindingTarget `json:"targets"`
}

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
	item, err := service.catalog.FindItem(ctx, itemID)
	if err != nil {
		return InstallIntentResponse{}, err
	}
	resolved, err := service.resolver.Resolve(ctx, item)
	if err != nil {
		return InstallIntentResponse{}, err
	}
	identity := marketplaceIdentity(item, resolved)
	if !identity.Valid() {
		return InstallIntentResponse{}, fmt.Errorf("%w: invalid resolved identity", ErrInstallSourceChanged)
	}
	intent, err := service.install.intents.Create(identity)
	if err != nil {
		return InstallIntentResponse{}, err
	}
	localID, found, err := service.install.planner.FindMarketplaceInstallation(appskills.MarketplaceInstallLookup{
		CatalogSource: identity.CatalogSource, CatalogItemID: identity.CatalogItemID,
		Repository: identity.Repository, SourcePath: identity.SourcePath,
	})
	if err != nil {
		service.install.intents.Invalidate(intent.ID)
		return InstallIntentResponse{}, err
	}
	response := InstallIntentResponse{Intent: intent, Targets: service.installTargets()}
	if found {
		response.LocalSkillID = localID
	}
	return response, nil
}

func (service *Service) CreateInstallPlan(ctx context.Context, intentID string, request InstallPlanRequest) (domain.Plan, error) {
	if service.install == nil || service.install.planner == nil {
		return domain.Plan{}, ErrInstallUnavailable
	}
	resolver, ok := service.resolver.(InstallSourceResolver)
	if !ok {
		return domain.Plan{}, ErrInstallUnavailable
	}
	intent, err := service.install.intents.Load(intentID)
	if err != nil {
		return domain.Plan{}, err
	}
	item, err := service.catalog.FindItem(ctx, intent.CatalogItemID)
	if err != nil {
		return domain.Plan{}, err
	}
	resolved, stagedPath, err := resolver.Stage(ctx, item, service.install.paths.PlanDir)
	if err != nil {
		return domain.Plan{}, err
	}
	identity := marketplaceIdentity(item, resolved)
	if identity != intent.MarketplaceIdentity {
		service.install.intents.Invalidate(intent.ID)
		_ = os.RemoveAll(stagedPath)
		return domain.Plan{}, ErrInstallSourceChanged
	}
	plan, err := service.install.planner.CreateMarketplaceInstallPlan(appskills.MarketplaceInstallPlanRequest{
		StagedPath: stagedPath, Identity: identity, Targets: append([]domain.SkillBindingTarget{}, request.Targets...),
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

type InstallValidator struct {
	catalog  CatalogAdapter
	resolver SourceResolver
}

func NewInstallValidator(catalog CatalogAdapter, resolver SourceResolver) *InstallValidator {
	return &InstallValidator{catalog: catalog, resolver: resolver}
}

func (validator *InstallValidator) ValidateMarketplacePlan(ctx context.Context, identity domain.MarketplaceIdentity) error {
	item, err := validator.catalog.FindItem(ctx, identity.CatalogItemID)
	if err != nil {
		return err
	}
	resolved, err := validator.resolver.Resolve(ctx, item)
	if err != nil {
		return err
	}
	if marketplaceIdentity(item, resolved) != identity {
		return appskills.ErrApplySourceStale
	}
	return nil
}
