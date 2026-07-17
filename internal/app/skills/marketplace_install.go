package skills

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

var ErrInvalidMarketplaceInstall = errors.New("invalid marketplace install")

type MarketplaceInstalledError struct {
	SkillID string
}

func (err *MarketplaceInstalledError) Error() string {
	return fmt.Sprintf("marketplace Skill is already installed as %s", err.SkillID)
}

type MarketplaceInstallPlanRequest struct {
	StagedPath      string
	Identity        domain.MarketplaceIdentity
	Targets         []domain.SkillBindingTarget
	Project         *platform.ProjectContext
	IntentExpiresAt time.Time
}

type MarketplaceInstallLookup struct {
	CatalogSource string
	CatalogItemID string
	Repository    string
	SourcePath    string
}

func (service *Service) FindMarketplaceInstallation(lookup MarketplaceInstallLookup) (string, bool, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	manifest, err := store.LoadAssetManifest(filepath.Join(service.paths.ManifestDir, "assets.json"))
	if err != nil {
		return "", false, err
	}
	for _, managed := range manifest.Skills {
		if managed.Marketplace != nil && lookup.CatalogSource != "" && lookup.CatalogItemID != "" &&
			managed.Marketplace.CatalogSource == lookup.CatalogSource && managed.Marketplace.CatalogItemID == lookup.CatalogItemID {
			return managed.ID, true, nil
		}
	}
	if lookup.Repository == "" || lookup.SourcePath == "" {
		return "", false, nil
	}
	for _, managed := range manifest.Skills {
		if managed.Marketplace != nil || managed.Provenance == nil {
			continue
		}
		if canonicalRepositoryID(managed.Provenance.RepositoryID) == canonicalRepositoryID("github:"+lookup.Repository) &&
			canonicalProvenanceSourcePath(managed.Provenance.SourcePath) == canonicalProvenanceSourcePath(lookup.SourcePath) {
			return managed.ID, true, nil
		}
	}
	return "", false, nil
}

func CreateMarketplaceInstallPlan(options PlanOptions, request MarketplaceInstallPlanRequest) (domain.Plan, error) {
	if !request.Identity.Valid() || !filepath.IsAbs(request.StagedPath) ||
		!pathIsWithin(options.Paths.PlanDir, request.StagedPath) {
		return domain.Plan{}, ErrInvalidMarketplaceInstall
	}
	now := time.Now
	if options.Now != nil {
		now = options.Now
	}
	if !now().Before(request.IntentExpiresAt) {
		return domain.Plan{}, fmt.Errorf("%w: install intent expired", ErrInvalidMarketplaceInstall)
	}
	parsed := ParseSkillDirectory(request.StagedPath)
	if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 {
		return domain.Plan{}, fmt.Errorf("%w: invalid staged Skill", ErrInvalidMarketplaceInstall)
	}
	if err := validateSkillName(parsed.Name); err != nil {
		return domain.Plan{}, err
	}
	marketplaceHash, err := store.HashMarketplaceSkillDirectory(request.StagedPath)
	if err != nil || marketplaceHash != request.Identity.ContentHash {
		return domain.Plan{}, fmt.Errorf("%w: staged marketplace hash changed", ErrInvalidMarketplaceInstall)
	}
	for _, managed := range options.Manifest.Skills {
		if managed.Marketplace != nil &&
			managed.Marketplace.CatalogSource == request.Identity.CatalogSource &&
			managed.Marketplace.CatalogItemID == request.Identity.CatalogItemID {
			return domain.Plan{}, &MarketplaceInstalledError{SkillID: managed.ID}
		}
	}
	if !filepath.IsAbs(options.Paths.SharedSkillsDir) {
		return domain.Plan{}, fmt.Errorf("%w: shared skills directory must be absolute", ErrInvalidMarketplaceInstall)
	}
	targetPath := filepath.Join(options.Paths.SharedSkillsDir, parsed.Name)
	conflicts := inspectCanonicalTarget(targetPath)
	for _, managed := range options.Manifest.Skills {
		if managed.Name == parsed.Name || filepath.Clean(managed.CanonicalPath) == filepath.Clean(targetPath) {
			conflicts = append(conflicts, domain.PlanConflict{
				Code: "managed_name_conflict", Message: "managed Skill name belongs to a different source", Path: targetPath,
			})
			break
		}
	}
	seenTargets := make(map[domain.SkillBindingTarget]struct{}, len(request.Targets))
	for _, target := range request.Targets {
		if !target.Valid() {
			return domain.Plan{}, fmt.Errorf("%w: invalid binding target", ErrInvalidMarketplaceInstall)
		}
		if _, exists := seenTargets[target]; exists {
			return domain.Plan{}, fmt.Errorf("%w: duplicate binding target", ErrInvalidMarketplaceInstall)
		}
		seenTargets[target] = struct{}{}
	}
	skillID, err := randomID()
	if err != nil {
		return domain.Plan{}, err
	}
	copyAction, err := newPlanAction(0, "copy_directory", "Copy marketplace Skill into canonical inventory", request.StagedPath, targetPath, parsed.ContentHash)
	if err != nil {
		return domain.Plan{}, err
	}
	actions := []domain.PlanAction{copyAction}
	risks := []string{"writes a new canonical Skill directory"}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	for _, target := range request.Targets {
		project, projectErr := marketplaceTargetProject(target, request.Project)
		if projectErr != nil {
			return domain.Plan{}, projectErr
		}
		roots, capability, known := registry.SkillRoots(target.Harness, options.Paths, project)
		if !known || capability != harness.CapabilityAvailable {
			conflicts = append(conflicts, domain.PlanConflict{
				Code: "harness_deferred", Message: "binding support for this Harness is unavailable", Path: targetPath,
			})
			continue
		}
		root, ok := selectedDirectRoot(roots, target.Scope)
		if !ok {
			conflicts = append(conflicts, domain.PlanConflict{
				Code: "harness_target_unavailable", Message: "Harness has no writable direct Skill root", Path: targetPath,
			})
			continue
		}
		bindingPath := filepath.Join(root.Path, parsed.Name)
		actionKind, targetRisks, targetConflicts := inspectBindTarget(targetPath, bindingPath)
		conflicts = append(conflicts, targetConflicts...)
		risks = append(risks, targetRisks...)
		action, actionErr := newPlanAction(len(actions), actionKind, "Bind canonical Skill to Harness", targetPath, bindingPath, parsed.ContentHash)
		if actionErr != nil {
			return domain.Plan{}, actionErr
		}
		actions = append(actions, action)
	}
	planRequest := PlanRequest{
		Kind: domain.PlanKindMarketplaceInstall, SkillID: skillID,
		ExpectedContentHash: parsed.ContentHash,
		provenance: domain.SkillProvenance{
			Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:" + request.Identity.Repository,
			RepositoryLabel: request.Identity.Repository, RepositoryURL: "https://github.com/" + request.Identity.Repository,
			Revision: request.Identity.Revision, SourcePath: request.Identity.SourcePath,
			SourceURL:    "https://github.com/" + request.Identity.Repository + "/tree/" + request.Identity.Revision + "/" + request.Identity.SourcePath,
			EvidenceKind: domain.SourceEvidenceManagerMetadata,
		},
	}
	plan, err := newDraftPlan(options, planRequest, request.StagedPath, targetPath, risks, conflicts, actions)
	if err != nil {
		return domain.Plan{}, err
	}
	identity := request.Identity
	plan.Marketplace = &identity
	plan.BindingTargets = append([]domain.SkillBindingTarget{}, request.Targets...)
	if request.Project != nil {
		validated, projectErr := platform.NewProjectContext(request.Project.RepoRoot, request.Project.CWD)
		if projectErr != nil {
			return domain.Plan{}, fmt.Errorf("%w: invalid project context", ErrInvalidMarketplaceInstall)
		}
		plan.ProjectContext = &domain.ProjectContext{RepoRoot: validated.RepoRoot, CWD: validated.CWD}
	}
	if request.IntentExpiresAt.Before(plan.ExpiresAt) {
		plan.ExpiresAt = request.IntentExpiresAt
	}
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func marketplaceTargetProject(target domain.SkillBindingTarget, project *platform.ProjectContext) (*platform.ProjectContext, error) {
	if target.Scope == domain.ScopeUser {
		return nil, nil
	}
	if project == nil {
		return nil, fmt.Errorf("%w: repo target requires project context", ErrInvalidMarketplaceInstall)
	}
	validated, err := platform.NewProjectContext(project.RepoRoot, project.CWD)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid project context", ErrInvalidMarketplaceInstall)
	}
	return &validated, nil
}
