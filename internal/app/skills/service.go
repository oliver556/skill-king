package skills

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type ListView string

const (
	ListViewManaged ListView = "managed"
	ListViewReview  ListView = "review"
)

var (
	ErrInvalidListView        = errors.New("invalid skill list view")
	ErrSkillNotFound          = errors.New("skill not found")
	ErrPlanServiceUnavailable = errors.New("plan service unavailable")
	ErrAuditStoreUnavailable  = errors.New("audit store unavailable")
	ErrExecutorUnavailable    = errors.New("plan executor unavailable")
	ErrInvalidOperationQuery  = errors.New("invalid operation query")
	ErrInvalidOperationCursor = errors.New("invalid operation cursor")
)

type PlanExecutor interface {
	Apply(context.Context, string) (PlanApplyResult, error)
}

type ServiceOptions struct {
	PlanStore      *store.PlanStore
	AuditStore     *store.AuditStore
	BackupStore    *store.BackupStore
	Executor       PlanExecutor
	CatalogMatcher CatalogMatcher
	Now            func() time.Time
}

type OperationQuery struct {
	PlanID  string
	SkillID string
	Status  domain.OperationStatus
	Limit   int
	Cursor  string
}

type OperationPage struct {
	Operations []domain.Operation
	NextCursor string
}

type Service struct {
	mu                   sync.Mutex
	paths                platform.Paths
	current              *ScanSnapshot
	project              *platform.ProjectContext
	planStore            *store.PlanStore
	auditStore           *store.AuditStore
	backupStore          *store.BackupStore
	executor             PlanExecutor
	catalogMatcher       CatalogMatcher
	catalogMatchInFlight string
	now                  func() time.Time
}

func NewService(paths platform.Paths) *Service {
	return NewServiceWithOptions(paths, ServiceOptions{})
}

func NewServiceWithOptions(paths platform.Paths, options ServiceOptions) *Service {
	planStore := options.PlanStore
	if planStore == nil && paths.PlanDir != "" {
		planStore = store.NewPlanStore(paths.PlanDir)
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		paths:          paths,
		planStore:      planStore,
		auditStore:     options.AuditStore,
		backupStore:    options.BackupStore,
		executor:       options.Executor,
		catalogMatcher: options.CatalogMatcher,
		now:            now,
	}
}

func (service *Service) Scan(project *platform.ProjectContext) (ScanSnapshot, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	return service.scanLocked(project)
}

func (service *Service) List(view ListView) (ScanSnapshot, error) {
	if view == "" {
		view = ListViewManaged
	}
	if view != ListViewManaged && view != ListViewReview {
		return ScanSnapshot{}, fmt.Errorf("%w: %q", ErrInvalidListView, view)
	}

	service.mu.Lock()
	defer service.mu.Unlock()
	if service.current == nil {
		if _, err := service.scanLocked(nil); err != nil {
			return ScanSnapshot{}, err
		}
	}

	wantedState := domain.WorkflowStateInUse
	if view == ListViewReview {
		wantedState = domain.WorkflowStateNeedsReview
	}
	return filterSnapshot(*service.current, wantedState), nil
}

func (service *Service) Detail(skillID string) (domain.SkillAsset, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.current == nil {
		if _, err := service.scanLocked(nil); err != nil {
			return domain.SkillAsset{}, err
		}
	}

	var fallback *domain.SkillAsset
	for _, group := range service.current.SourceGroups {
		for _, skill := range group.Skills {
			if skill.ID == skillID {
				if skill.ManagementState == domain.ManagementStateManaged {
					return cloneSkill(skill), nil
				}
				if fallback == nil {
					copied := cloneSkill(skill)
					fallback = &copied
				}
			}
		}
	}
	if fallback != nil {
		return *fallback, nil
	}
	return domain.SkillAsset{}, ErrSkillNotFound
}

func (service *Service) ProjectContext() *platform.ProjectContext {
	service.mu.Lock()
	defer service.mu.Unlock()
	return cloneProjectContext(service.project)
}

func (service *Service) CreatePlan(request PlanRequest) (domain.Plan, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.planStore == nil {
		return domain.Plan{}, ErrPlanServiceUnavailable
	}
	requestedProject, err := planRequestProject(request)
	if err != nil {
		return domain.Plan{}, err
	}
	if service.current == nil || !sameProjectContext(service.project, requestedProject) {
		if _, err := service.scanLocked(requestedProject); err != nil {
			return domain.Plan{}, err
		}
	}
	request.Project = cloneProjectContext(requestedProject)
	manifest, err := store.LoadAssetManifest(filepath.Join(service.paths.ManifestDir, "assets.json"))
	if err != nil {
		return domain.Plan{}, err
	}
	return CreatePlan(PlanOptions{
		Snapshot:  cloneSnapshot(*service.current),
		Paths:     service.paths,
		Project:   cloneProjectContext(service.project),
		Registry:  harness.NewRegistry(),
		Manifest:  manifest,
		PlanStore: service.planStore,
		Now:       service.now,
	}, request)
}

func (service *Service) CreateMarketplaceInstallPlan(request MarketplaceInstallPlanRequest) (domain.Plan, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.planStore == nil {
		return domain.Plan{}, ErrPlanServiceUnavailable
	}
	if service.current == nil || !sameProjectContext(service.project, request.Project) {
		if _, err := service.scanLocked(request.Project); err != nil {
			return domain.Plan{}, err
		}
	}
	manifest, err := store.LoadAssetManifest(filepath.Join(service.paths.ManifestDir, "assets.json"))
	if err != nil {
		return domain.Plan{}, err
	}
	return CreateMarketplaceInstallPlan(PlanOptions{
		Snapshot:  cloneSnapshot(*service.current),
		Paths:     service.paths,
		Project:   cloneProjectContext(service.project),
		Registry:  harness.NewRegistry(),
		Manifest:  manifest,
		PlanStore: service.planStore,
		Now:       service.now,
	}, request)
}

func planRequestProject(request PlanRequest) (*platform.ProjectContext, error) {
	if request.Scope != domain.ScopeRepo || request.Project == nil {
		return nil, nil
	}
	project, err := platform.NewProjectContext(request.Project.RepoRoot, request.Project.CWD)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBindingRequest, err)
	}
	return &project, nil
}

func sameProjectContext(left, right *platform.ProjectContext) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.RepoRoot == right.RepoRoot && left.CWD == right.CWD
}

func (service *Service) GetPlan(planID string) (domain.Plan, error) {
	if service.planStore == nil {
		return domain.Plan{}, ErrPlanServiceUnavailable
	}
	return service.planStore.Load(planID)
}

func (service *Service) ApplyPlan(
	ctx context.Context,
	planID string,
) (PlanApplyResult, error) {
	if service.executor == nil {
		return PlanApplyResult{}, ErrExecutorUnavailable
	}
	return service.executor.Apply(ctx, planID)
}

func (service *Service) ListOperations(
	ctx context.Context,
	query OperationQuery,
) (OperationPage, error) {
	if service.auditStore == nil {
		return OperationPage{}, ErrAuditStoreUnavailable
	}
	limit := query.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 200 {
		return OperationPage{}, fmt.Errorf("%w: limit %d", ErrInvalidOperationQuery, limit)
	}
	operations, err := service.auditStore.ListOperations(ctx)
	if err != nil {
		return OperationPage{}, err
	}
	filtered := make([]domain.Operation, 0, len(operations))
	for _, operation := range operations {
		if query.PlanID != "" && operation.PlanID != query.PlanID {
			continue
		}
		if query.SkillID != "" && operation.SkillID != query.SkillID {
			continue
		}
		if query.Status != "" && operation.Status != query.Status {
			continue
		}
		filtered = append(filtered, operation)
	}
	start := 0
	if query.Cursor != "" {
		found := false
		for index, operation := range filtered {
			if operation.ID != query.Cursor {
				continue
			}
			start = index + 1
			found = true
			break
		}
		if !found {
			return OperationPage{}, fmt.Errorf("%w: %q", ErrInvalidOperationCursor, query.Cursor)
		}
	}
	end := min(start+limit, len(filtered))
	pageOps := append([]domain.Operation{}, filtered[start:end]...)
	for index := range pageOps {
		service.enrichOperationRollbackInfo(&pageOps[index])
	}
	page := OperationPage{
		Operations: pageOps,
	}
	if end < len(filtered) && end > start {
		page.NextCursor = filtered[end-1].ID
	}
	return page, nil
}

func (service *Service) GetOperation(
	ctx context.Context,
	operationID string,
) (domain.Operation, error) {
	if service.auditStore == nil {
		return domain.Operation{}, ErrAuditStoreUnavailable
	}
	operation, err := service.auditStore.GetOperation(ctx, operationID)
	if err != nil {
		return domain.Operation{}, err
	}
	service.enrichOperationRollbackInfo(&operation)
	return operation, nil
}

func (service *Service) scanLocked(project *platform.ProjectContext) (ScanSnapshot, error) {
	validatedProject := cloneProjectContext(project)
	if project != nil {
		validated, err := platform.NewProjectContext(project.RepoRoot, project.CWD)
		if err != nil {
			return ScanSnapshot{}, err
		}
		validatedProject = &validated
	}
	manifest, err := store.LoadAssetManifestWithPolicy(
		filepath.Join(service.paths.ManifestDir, "assets.json"),
		manifestPolicy(service.paths, validatedProject),
	)
	if err != nil {
		return ScanSnapshot{}, err
	}
	ownership := ScanPluginOwnership(pluginOwnershipOptions(service.paths))
	snapshot := Scan(ScanOptions{
		Paths:     service.paths,
		Project:   validatedProject,
		Manifest:  manifest,
		Ownership: ownership,
	})
	service.current = &snapshot
	service.project = cloneProjectContext(validatedProject)
	service.startCatalogMatchLocked(&snapshot)
	return cloneSnapshot(snapshot), nil
}

func (service *Service) startCatalogMatchLocked(snapshot *ScanSnapshot) {
	inputs := catalogMatchInputs(*snapshot)
	if service.catalogMatcher == nil || len(inputs) == 0 || service.catalogMatchInFlight == snapshot.ID {
		return
	}
	baseSnapshotID := snapshot.ID
	snapshot.CatalogMatchPending = true
	service.catalogMatchInFlight = baseSnapshotID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		matches, err := service.catalogMatcher.Match(ctx, inputs)

		service.mu.Lock()
		defer service.mu.Unlock()
		if service.catalogMatchInFlight == baseSnapshotID {
			service.catalogMatchInFlight = ""
		}
		if service.current == nil || service.current.ID != baseSnapshotID {
			return
		}
		service.current.CatalogMatchPending = false
		if err != nil {
			return
		}
		enriched := applyCatalogMatches(*service.current, matches)
		service.current = &enriched
	}()
}

func manifestPolicy(paths platform.Paths, project *platform.ProjectContext) store.ManifestPolicy {
	registry := harness.NewRegistry()
	uniqueRoots := map[string]struct{}{}
	for _, harnessKind := range registry.Harnesses() {
		roots, capability, ok := registry.SkillRoots(harnessKind, paths, project)
		if !ok || capability != harness.CapabilityAvailable {
			continue
		}
		for _, root := range roots {
			if root.Relation != domain.LocationRelationDirect {
				continue
			}
			isUserRoot := root.Scope == domain.ScopeUser
			isExplicitRepoRoot := project != nil && root.Scope == domain.ScopeRepo
			if !isUserRoot && !isExplicitRepoRoot {
				continue
			}
			uniqueRoots[root.Path] = struct{}{}
		}
	}

	allowedRoots := make([]string, 0, len(uniqueRoots))
	for root := range uniqueRoots {
		allowedRoots = append(allowedRoots, root)
	}
	sort.Strings(allowedRoots)
	return store.ManifestPolicy{
		SharedSkillsRoot:    paths.SharedSkillsDir,
		AllowedBindingRoots: allowedRoots,
	}
}

func pluginOwnershipOptions(paths platform.Paths) PluginOwnershipOptions {
	return PluginOwnershipOptions{
		InstallationsDir:      paths.PluginInstallationsDir,
		PluginPackagesRoot:    paths.PluginPackagesDir,
		CodexCacheRoot:        filepath.Join(paths.HomeDir, ".codex", "plugins", "cache"),
		ClaudeCacheRoot:       filepath.Join(paths.HomeDir, ".claude", "plugins", "cache"),
		ClaudeMarketplaceFile: filepath.Join(paths.HomeDir, ".claude", "plugins", "known_marketplaces.json"),
		CursorPluginRoot:      filepath.Join(paths.HomeDir, ".cursor", "plugins"),
	}
}

func filterSnapshot(snapshot ScanSnapshot, state domain.WorkflowState) ScanSnapshot {
	filtered := ScanSnapshot{
		ID:                  snapshot.ID,
		ScannedAt:           snapshot.ScannedAt,
		CatalogMatchPending: snapshot.CatalogMatchPending,
		SourceGroups:        []SourceGroup{},
		Diagnostics:         append([]domain.SkillDiagnostic{}, snapshot.Diagnostics...),
	}
	for _, group := range snapshot.SourceGroups {
		skills := []domain.SkillAsset{}
		for _, skill := range group.Skills {
			if skill.WorkflowState == state {
				skills = append(skills, cloneSkill(skill))
			}
		}
		if len(skills) == 0 {
			continue
		}
		filtered.SourceGroups = append(filtered.SourceGroups, SourceGroup{
			Source: group.Source,
			Skills: skills,
		})
	}
	return filtered
}

func cloneSnapshot(snapshot ScanSnapshot) ScanSnapshot {
	cloned := ScanSnapshot{
		ID:                  snapshot.ID,
		ScannedAt:           snapshot.ScannedAt,
		CatalogMatchPending: snapshot.CatalogMatchPending,
		SourceGroups:        make([]SourceGroup, 0, len(snapshot.SourceGroups)),
		Diagnostics:         append([]domain.SkillDiagnostic{}, snapshot.Diagnostics...),
	}
	for _, group := range snapshot.SourceGroups {
		skills := make([]domain.SkillAsset, 0, len(group.Skills))
		for _, skill := range group.Skills {
			skills = append(skills, cloneSkill(skill))
		}
		cloned.SourceGroups = append(cloned.SourceGroups, SourceGroup{
			Source: group.Source,
			Skills: skills,
		})
	}
	return cloned
}

func cloneSkill(skill domain.SkillAsset) domain.SkillAsset {
	skill.PhysicalLocations = append([]domain.PhysicalLocation{}, skill.PhysicalLocations...)
	skill.DiscoveryObservations = append([]domain.DiscoveryObservation{}, skill.DiscoveryObservations...)
	skill.Diagnostics = append([]domain.SkillDiagnostic{}, skill.Diagnostics...)
	bindings := make([]domain.SkillBinding, len(skill.Bindings))
	for index, binding := range skill.Bindings {
		binding.ObservationIDs = append([]string{}, binding.ObservationIDs...)
		bindings[index] = binding
	}
	skill.Bindings = bindings
	return skill
}

func cloneProjectContext(project *platform.ProjectContext) *platform.ProjectContext {
	if project == nil {
		return nil
	}
	cloned := *project
	return &cloned
}
