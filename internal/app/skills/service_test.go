package skills

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
	_ "modernc.org/sqlite"
)

type serviceTestExecutor struct {
	result PlanApplyResult
	err    error
	planID string
}

type serviceTestCatalogMatcher struct {
	match   CatalogMatch
	started chan struct{}
	release chan struct{}
}

func (matcher serviceTestCatalogMatcher) Match(_ context.Context, inputs []CatalogMatchInput) (map[string]CatalogMatch, error) {
	if matcher.started != nil {
		close(matcher.started)
	}
	if matcher.release != nil {
		<-matcher.release
	}
	matches := make(map[string]CatalogMatch, len(inputs))
	for _, input := range inputs {
		matches[input.ID] = matcher.match
	}
	return matches, nil
}

func (executor *serviceTestExecutor) Apply(
	_ context.Context,
	planID string,
) (PlanApplyResult, error) {
	executor.planID = planID
	return executor.result, executor.err
}

func TestServiceListLazilyScansUserScopeAndFiltersViews(t *testing.T) {
	paths := testServicePaths(t)
	managedPath := filepath.Join(paths.SharedSkillsDir, "managed")
	candidatePath := filepath.Join(paths.HomeDir, ".agents", "skills", "candidate")
	repoRoot := filepath.Join(t.TempDir(), "repo")
	writeTestFile(t, filepath.Join(managedPath, "SKILL.md"), "---\nname: managed\n---\n")
	writeTestFile(t, filepath.Join(candidatePath, "SKILL.md"), "---\nname: candidate\n---\n")
	writeTestFile(t, filepath.Join(repoRoot, ".agents", "skills", "repo-only", "SKILL.md"), "---\nname: repo-only\n---\n")
	saveServiceManifest(t, paths, []store.ManagedSkill{{
		ID:            "managed-id",
		Name:          "managed",
		CanonicalPath: managedPath,
		ContentHash:   "fixture-hash",
	}})

	service := NewService(paths)
	managed, err := service.List(ListViewManaged)
	if err != nil {
		t.Fatalf("List(managed) error = %v", err)
	}
	assertSnapshotSkills(t, managed, map[string]domain.WorkflowState{
		"managed": domain.WorkflowStateInUse,
	})

	if err := os.RemoveAll(candidatePath); err != nil {
		t.Fatalf("RemoveAll(candidate) error = %v", err)
	}
	review, err := service.List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	assertSnapshotSkills(t, review, map[string]domain.WorkflowState{
		"candidate": domain.WorkflowStateNeedsReview,
	})
	if review.ID != managed.ID {
		t.Fatalf("lazy lists used different snapshots: %q != %q", review.ID, managed.ID)
	}
}

func TestServiceGroupsUnknownSkillsUsingSilentCatalogMatches(t *testing.T) {
	paths := testServicePaths(t)
	firstPath := filepath.Join(paths.HomeDir, ".agents", "skills", "caveman")
	secondPath := filepath.Join(paths.HomeDir, ".agents", "skills", "caveman-help")
	writeTestFile(t, filepath.Join(firstPath, "SKILL.md"), "---\nname: caveman\n---\n")
	writeTestFile(t, filepath.Join(secondPath, "SKILL.md"), "---\nname: caveman-help\n---\n")

	started := make(chan struct{})
	release := make(chan struct{})
	service := NewServiceWithOptions(paths, ServiceOptions{CatalogMatcher: serviceTestCatalogMatcher{
		match: CatalogMatch{
			RepositoryID: "github:juliusbrussee/caveman", RepositoryLabel: "juliusbrussee/caveman",
			RepositoryURL: "https://github.com/juliusbrussee/caveman",
		},
		started: started,
		release: release,
	}})

	review, err := service.List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	if len(review.SourceGroups) != 2 {
		t.Fatalf("initial SourceGroups = %#v, want local scan before remote matching", review.SourceGroups)
	}
	if !review.CatalogMatchPending {
		t.Fatal("initial CatalogMatchPending = false, want background match pending")
	}
	<-started
	close(release)
	var enriched ScanSnapshot
	for range 100 {
		time.Sleep(10 * time.Millisecond)
		enriched, err = service.List(ListViewReview)
		if err == nil && len(enriched.SourceGroups) == 1 {
			break
		}
	}
	if len(enriched.SourceGroups) != 1 || len(enriched.SourceGroups[0].Skills) != 2 {
		t.Fatalf("enriched SourceGroups = %#v, want one repository group with two Skills", enriched.SourceGroups)
	}
	if enriched.CatalogMatchPending {
		t.Fatal("enriched CatalogMatchPending = true, want completed match")
	}
	group := enriched.SourceGroups[0]
	if group.Source.RepositoryLabel != "juliusbrussee/caveman" ||
		group.Source.RepositoryURL != "https://github.com/juliusbrussee/caveman" {
		t.Fatalf("group.Source = %#v", group.Source)
	}
}

func TestServiceListContinuesWhenManagedCanonicalDirectoryWasRemoved(t *testing.T) {
	paths := testServicePaths(t)
	removedPath := filepath.Join(paths.SharedSkillsDir, "ai-commerce-video")
	writeTestFile(t, filepath.Join(removedPath, "SKILL.md"), "---\nname: ai-commerce-video\n---\n")
	saveServiceManifest(t, paths, []store.ManagedSkill{{
		ID:            "removed-id",
		Name:          "ai-commerce-video",
		CanonicalPath: removedPath,
		ContentHash:   "sha256:removed",
	}})
	if err := os.RemoveAll(removedPath); err != nil {
		t.Fatalf("RemoveAll(removed) error = %v", err)
	}
	writeTestFile(t, filepath.Join(paths.SharedSkillsDir, "video-cover", "SKILL.md"), "---\nname: video-cover\n---\n")
	writeTestFile(t, filepath.Join(paths.SharedSkillsDir, "video-edit", "SKILL.md"), "---\nname: video-edit\n---\n")

	review, err := NewService(paths).List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	assertSnapshotSkills(t, review, map[string]domain.WorkflowState{
		"video-cover": domain.WorkflowStateNeedsReview,
		"video-edit":  domain.WorkflowStateNeedsReview,
	})
}

func TestServiceDetailUsesCurrentSnapshot(t *testing.T) {
	paths := testServicePaths(t)
	candidatePath := filepath.Join(paths.HomeDir, ".agents", "skills", "candidate")
	writeTestFile(t, filepath.Join(candidatePath, "SKILL.md"), "---\nname: candidate\ndescription: current\n---\nbody\n")

	service := NewService(paths)
	review, err := service.List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	id := review.SourceGroups[0].Skills[0].ID

	if err := os.RemoveAll(candidatePath); err != nil {
		t.Fatalf("RemoveAll(candidate) error = %v", err)
	}
	detail, err := service.Detail(id)
	if err != nil {
		t.Fatalf("Detail(%q) error = %v", id, err)
	}
	if detail.Name != "candidate" || detail.Description != "current" {
		t.Fatalf("Detail(%q) = %#v", id, detail)
	}
	if _, err := service.Detail("missing"); err != ErrSkillNotFound {
		t.Fatalf("Detail(missing) error = %v, want ErrSkillNotFound", err)
	}
}

func TestCloneSkillPreservesBindingValues(t *testing.T) {
	want := domain.SkillBinding{
		Harness:           domain.HarnessCodex,
		Scope:             domain.ScopeUser,
		AvailabilityState: domain.AvailabilityStateDirect,
		BindingState:      domain.BindingStateDirectEnabled,
		TargetPath:        "/home/test/.agents/skills/reviewer",
		ObservationIDs:    []string{"observation-1"},
	}

	got := cloneSkill(domain.SkillAsset{Bindings: []domain.SkillBinding{want}})
	if len(got.Bindings) != 1 || got.Bindings[0].Harness != want.Harness ||
		got.Bindings[0].Scope != want.Scope || got.Bindings[0].BindingState != want.BindingState ||
		got.Bindings[0].AvailabilityState != want.AvailabilityState ||
		got.Bindings[0].TargetPath != want.TargetPath ||
		len(got.Bindings[0].ObservationIDs) != 1 || got.Bindings[0].ObservationIDs[0] != "observation-1" {
		t.Fatalf("cloneSkill() bindings = %#v, want %#v", got.Bindings, []domain.SkillBinding{want})
	}
	got.Bindings[0].ObservationIDs[0] = "changed"
	if want.ObservationIDs[0] != "observation-1" {
		t.Fatal("cloneSkill() shared ObservationIDs backing array")
	}
}

func TestServiceScanReloadsManifestWithoutScanningProjectSkills(t *testing.T) {
	paths := testServicePaths(t)
	canonicalPath := filepath.Join(paths.SharedSkillsDir, "canonical")
	repoRoot := filepath.Join(t.TempDir(), "repo")
	cwd := filepath.Join(repoRoot, "nested")
	writeTestFile(t, filepath.Join(canonicalPath, "SKILL.md"), "---\nname: canonical\n---\n")
	writeTestFile(t, filepath.Join(cwd, ".agents", "skills", "repo-skill", "SKILL.md"), "---\nname: repo-skill\n---\n")

	service := NewService(paths)
	first, err := service.Scan(nil)
	if err != nil {
		t.Fatalf("Scan(nil) error = %v", err)
	}
	assertSnapshotSkills(t, first, map[string]domain.WorkflowState{
		"canonical": domain.WorkflowStateNeedsReview,
	})

	saveServiceManifest(t, paths, []store.ManagedSkill{{
		ID:            "canonical-id",
		Name:          "canonical",
		CanonicalPath: canonicalPath,
		ContentHash:   "fixture-hash",
	}})
	project, err := platform.NewProjectContext(repoRoot, cwd)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	createProjectPolicyRoots(t, project)
	second, err := service.Scan(&project)
	if err != nil {
		t.Fatalf("Scan(project) error = %v", err)
	}
	assertSnapshotSkills(t, second, map[string]domain.WorkflowState{
		"canonical": domain.WorkflowStateInUse,
	})
	if second.ID == first.ID {
		t.Fatal("Scan() did not replace the current snapshot")
	}
}

func TestManifestPolicyUsesOnlyDirectUserRoots(t *testing.T) {
	paths := testServicePaths(t)
	repoRoot := filepath.Join(t.TempDir(), "repo")
	cwd := filepath.Join(repoRoot, "nested")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll(cwd) error = %v", err)
	}
	project, err := platform.NewProjectContext(repoRoot, cwd)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}

	got := manifestPolicy(paths, &project)
	wantRoots := []string{
		filepath.Join(paths.HomeDir, ".agents", "skills"),
		filepath.Join(paths.HomeDir, ".claude", "skills"),
		filepath.Join(paths.HomeDir, ".cursor", "skills"),
		filepath.Join(paths.HomeDir, ".gemini", "config", "skills"),
	}
	sort.Strings(wantRoots)
	if got.SharedSkillsRoot != paths.SharedSkillsDir {
		t.Fatalf("SharedSkillsRoot = %q, want %q", got.SharedSkillsRoot, paths.SharedSkillsDir)
	}
	if !reflect.DeepEqual(got.AllowedBindingRoots, wantRoots) {
		t.Fatalf("AllowedBindingRoots = %#v, want %#v", got.AllowedBindingRoots, wantRoots)
	}
}

func TestServiceRejectsManifestCanonicalPathOutsideSharedRoot(t *testing.T) {
	paths := testServicePaths(t)
	outside := filepath.Join(t.TempDir(), "outside")
	writeTestFile(t, filepath.Join(outside, "SKILL.md"), "---\nname: outside\n---\n")
	saveServiceManifest(t, paths, []store.ManagedSkill{{
		ID:            "outside-id",
		Name:          "outside",
		CanonicalPath: outside,
		ContentHash:   "fixture-hash",
	}})

	_, err := NewService(paths).List(ListViewManaged)
	if err == nil || !strings.Contains(err.Error(), "canonical path must be a child of shared skills root") {
		t.Fatalf("List(managed) error = %v", err)
	}
}

func TestServiceScanRejectsInvalidProjectContext(t *testing.T) {
	service := NewService(testServicePaths(t))
	_, err := service.Scan(&platform.ProjectContext{RepoRoot: "relative", CWD: "relative/sub"})
	if err == nil {
		t.Fatal("Scan(relative project) error = nil")
	}
}

func TestServiceRejectsNewRepoBindingPlan(t *testing.T) {
	paths := testServicePaths(t)
	canonicalPath := filepath.Join(paths.SharedSkillsDir, "reviewer")
	writeTestFile(t, filepath.Join(canonicalPath, "SKILL.md"), "---\nname: reviewer\n---\n")
	contentHash := ParseSkillDirectory(canonicalPath).ContentHash
	saveServiceManifest(t, paths, []store.ManagedSkill{{
		ID:            "reviewer-id",
		Name:          "reviewer",
		CanonicalPath: canonicalPath,
		ContentHash:   contentHash,
	}})

	repoRoot := filepath.Join(t.TempDir(), "repo")
	cwd := filepath.Join(repoRoot, "packages", "app")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll(cwd) error = %v", err)
	}
	project, err := platform.NewProjectContext(repoRoot, cwd)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	service := NewService(paths)
	userSnapshot, err := service.Scan(nil)
	if err != nil {
		t.Fatalf("Scan(nil) error = %v", err)
	}
	asset, ok := skillByID(userSnapshot, "reviewer-id")
	if !ok {
		t.Fatalf("user snapshot missing managed skill: %#v", userSnapshot.SourceGroups)
	}
	_, err = service.CreatePlan(PlanRequest{
		Kind:                domain.PlanKindBind,
		SkillID:             asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		Project:             &project,
		ExpectedContentHash: asset.ContentHash,
	})
	if !errors.Is(err, ErrInvalidBindingRequest) {
		t.Fatalf("CreatePlan(repo bind) error = %v, want ErrInvalidBindingRequest", err)
	}
}

func TestServiceCreateUserPlanRescansWithoutProjectContext(t *testing.T) {
	paths := testServicePaths(t)
	candidatePath := filepath.Join(paths.HomeDir, ".agents", "skills", "candidate")
	writeTestFile(t, filepath.Join(candidatePath, "SKILL.md"), "---\nname: candidate\n---\n")
	repoRoot := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repoRoot, 0o755); err != nil {
		t.Fatalf("MkdirAll(repo) error = %v", err)
	}
	project, err := platform.NewProjectContext(repoRoot, repoRoot)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	createProjectPolicyRoots(t, project)
	writeTestFile(
		t,
		filepath.Join(project.RepoRoot, ".agents", "skills", "repo-only", "SKILL.md"),
		"---\nname: repo-only\n---\n",
	)

	service := NewService(paths)
	repoSnapshot, err := service.Scan(&project)
	if err != nil {
		t.Fatalf("Scan(project) error = %v", err)
	}
	var asset domain.SkillAsset
	for _, group := range repoSnapshot.SourceGroups {
		for _, candidate := range group.Skills {
			if candidate.Name == "candidate" {
				asset = candidate
			}
		}
	}
	if asset.ID == "" {
		t.Fatalf("repo snapshot missing candidate: %#v", repoSnapshot.SourceGroups)
	}
	plan, err := service.CreatePlan(PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             asset.ID,
		ExpectedContentHash: asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt) error = %v", err)
	}
	if plan.ProjectContext != nil || service.ProjectContext() != nil {
		t.Fatalf("USER Plan contexts = %#v, %#v; want nil", plan.ProjectContext, service.ProjectContext())
	}
}

func TestServicePluginOwnershipOptionsUseInjectedHomeContracts(t *testing.T) {
	home := filepath.Join(t.TempDir(), "fixture-home")
	paths := platform.Paths{
		HomeDir:                home,
		PluginPackagesDir:      filepath.Join(t.TempDir(), "packages"),
		PluginInstallationsDir: filepath.Join(t.TempDir(), "installations"),
	}

	got := pluginOwnershipOptions(paths)
	want := PluginOwnershipOptions{
		InstallationsDir:      paths.PluginInstallationsDir,
		PluginPackagesRoot:    paths.PluginPackagesDir,
		CodexCacheRoot:        filepath.Join(home, ".codex", "plugins", "cache"),
		ClaudeCacheRoot:       filepath.Join(home, ".claude", "plugins", "cache"),
		ClaudeMarketplaceFile: filepath.Join(home, ".claude", "plugins", "known_marketplaces.json"),
		CursorPluginRoot:      filepath.Join(home, ".cursor", "plugins"),
	}
	if got != want {
		t.Fatalf("pluginOwnershipOptions() = %#v, want %#v", got, want)
	}
}

func TestServiceCachedPluginDoesNotBecomeInstalledSkill(t *testing.T) {
	paths := testServicePaths(t)
	pluginRoot := filepath.Join(paths.HomeDir, ".codex", "plugins", "cache", "source", "cached", "v1")
	writeTestFile(t, filepath.Join(pluginRoot, ".codex-plugin", "plugin.json"), `{"name":"cached","skills":"skills"}`)
	writeTestFile(t, filepath.Join(pluginRoot, "skills", "cached-skill", "SKILL.md"), "---\nname: cached-skill\n---\n")

	snapshot, err := NewService(paths).Scan(nil)
	if err != nil {
		t.Fatalf("Scan(nil) error = %v", err)
	}
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			if skill.Name == "cached-skill" {
				t.Fatalf("cached plugin skill appeared as installed: %#v", skill)
			}
		}
	}
}

func TestServiceSupportsConcurrentScanListAndDetail(t *testing.T) {
	paths := testServicePaths(t)
	writeTestFile(t, filepath.Join(paths.HomeDir, ".agents", "skills", "candidate", "SKILL.md"), "---\nname: candidate\n---\n")
	service := NewService(paths)
	snapshot, err := service.List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	id := snapshot.SourceGroups[0].Skills[0].ID

	var wait sync.WaitGroup
	errors := make(chan error, 30)
	for range 10 {
		wait.Add(3)
		go func() {
			defer wait.Done()
			_, err := service.Scan(nil)
			errors <- err
		}()
		go func() {
			defer wait.Done()
			_, err := service.List(ListViewReview)
			errors <- err
		}()
		go func() {
			defer wait.Done()
			_, err := service.Detail(id)
			errors <- err
		}()
	}
	wait.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Errorf("concurrent service call error = %v", err)
		}
	}
}

func TestServiceCreatesLoadsAndAppliesPlansThroughInjectedDependencies(t *testing.T) {
	paths := testServicePaths(t)
	candidatePath := filepath.Join(paths.HomeDir, ".agents", "skills", "candidate")
	writeTestFile(t, filepath.Join(candidatePath, "SKILL.md"), "---\nname: candidate\n---\nbody\n")

	executor := &serviceTestExecutor{}
	service := NewServiceWithOptions(paths, ServiceOptions{
		PlanStore: store.NewPlanStore(paths.PlanDir),
		Executor:  executor,
		Now: func() time.Time {
			return time.Date(2026, time.July, 15, 8, 0, 0, 0, time.UTC)
		},
	})
	review, err := service.List(ListViewReview)
	if err != nil {
		t.Fatalf("List(review) error = %v", err)
	}
	asset := review.SourceGroups[0].Skills[0]
	plan, err := service.CreatePlan(PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             asset.ID,
		ExpectedContentHash: asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt) error = %v", err)
	}
	if plan.ID == "" || plan.SkillID != asset.ID || !plan.CanApply {
		t.Fatalf("CreatePlan(adopt) = %#v", plan)
	}
	if _, err := os.Stat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Plan creation changed target %q: %v", plan.TargetPath, err)
	}
	loaded, err := service.GetPlan(plan.ID)
	if err != nil {
		t.Fatalf("GetPlan(%q) error = %v", plan.ID, err)
	}
	if !reflect.DeepEqual(loaded, plan) {
		t.Fatalf("GetPlan(%q) = %#v, want %#v", plan.ID, loaded, plan)
	}

	completedAt := time.Date(2026, time.July, 15, 8, 1, 0, 0, time.UTC)
	executor.result = PlanApplyResult{
		Operation: domain.Operation{
			ID:          "operation-1",
			PlanID:      plan.ID,
			SkillID:     asset.ID,
			Kind:        domain.PlanKindAdopt,
			Status:      domain.OperationStatusSucceeded,
			StartedAt:   completedAt.Add(-time.Second),
			CompletedAt: &completedAt,
			Events:      []domain.OperationEvent{},
		},
		Snapshot: review,
	}
	result, err := service.ApplyPlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(%q) error = %v", plan.ID, err)
	}
	if executor.planID != plan.ID || result.Operation.ID != "operation-1" {
		t.Fatalf("ApplyPlan result = %#v, executor plan ID = %q", result, executor.planID)
	}
}

func TestServiceQueriesAuditStoreWithFiltersAndCursor(t *testing.T) {
	paths := testServicePaths(t)
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	base := time.Date(2026, time.July, 15, 9, 0, 0, 0, time.UTC)
	for index, operation := range []domain.Operation{
		{
			ID: "operation-1", PlanID: "plan-a", SkillID: "skill-a",
			Kind: domain.PlanKindAdopt, Status: domain.OperationStatusSucceeded,
			StartedAt: base, Events: []domain.OperationEvent{},
		},
		{
			ID: "operation-2", PlanID: "plan-b", SkillID: "skill-b",
			Kind: domain.PlanKindBind, Status: domain.OperationStatusFailed,
			StartedAt: base.Add(time.Minute), Events: []domain.OperationEvent{},
		},
		{
			ID: "operation-3", PlanID: "plan-a", SkillID: "skill-a",
			Kind: domain.PlanKindUnbind, Status: domain.OperationStatusSucceeded,
			StartedAt: base.Add(2 * time.Minute), Events: []domain.OperationEvent{},
		},
	} {
		if err := auditStore.StartOperation(context.Background(), operation); err != nil {
			t.Fatalf("StartOperation(%d) error = %v", index, err)
		}
	}

	service := NewServiceWithOptions(paths, ServiceOptions{AuditStore: auditStore})
	page, err := service.ListOperations(context.Background(), OperationQuery{
		PlanID: "plan-a",
		Status: domain.OperationStatusSucceeded,
		Limit:  1,
	})
	if err != nil {
		t.Fatalf("ListOperations() error = %v", err)
	}
	if len(page.Operations) != 1 || page.Operations[0].ID != "operation-3" || page.NextCursor == "" {
		t.Fatalf("first operation page = %#v", page)
	}
	next, err := service.ListOperations(context.Background(), OperationQuery{
		PlanID: "plan-a",
		Status: domain.OperationStatusSucceeded,
		Limit:  1,
		Cursor: page.NextCursor,
	})
	if err != nil {
		t.Fatalf("ListOperations(next) error = %v", err)
	}
	if len(next.Operations) != 1 || next.Operations[0].ID != "operation-1" || next.NextCursor != "" {
		t.Fatalf("second operation page = %#v", next)
	}
	got, err := service.GetOperation(context.Background(), "operation-2")
	if err != nil || got.ID != "operation-2" {
		t.Fatalf("GetOperation(operation-2) = %#v, %v", got, err)
	}
	_, err = service.ListOperations(context.Background(), OperationQuery{Cursor: "missing"})
	if !errors.Is(err, ErrInvalidOperationCursor) {
		t.Fatalf("ListOperations(missing cursor) error = %v, want ErrInvalidOperationCursor", err)
	}
}

func testServicePaths(t *testing.T) platform.Paths {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	paths := platform.Paths{
		HomeDir:                home,
		DataDir:                data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
	}
	for _, root := range []string{
		paths.SharedSkillsDir,
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	} {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", root, err)
		}
	}
	return paths
}

func createProjectPolicyRoots(t *testing.T, project platform.ProjectContext) {
	t.Helper()
	for _, layer := range []string{project.RepoRoot, project.CWD} {
		for _, directory := range []string{".agents", ".claude", ".cursor"} {
			root := filepath.Join(layer, directory, "skills")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatalf("MkdirAll(%q) error = %v", root, err)
			}
		}
	}
}

func saveServiceManifest(t *testing.T, paths platform.Paths, skills []store.ManagedSkill) {
	t.Helper()
	err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills:        skills,
		Bindings:      []store.ManagedBinding{},
	})
	if err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
}

func assertSnapshotSkills(t *testing.T, snapshot ScanSnapshot, want map[string]domain.WorkflowState) {
	t.Helper()
	got := map[string]domain.WorkflowState{}
	for _, group := range snapshot.SourceGroups {
		if len(group.Skills) == 0 {
			t.Errorf("snapshot contains empty source group %#v", group.Source)
		}
		for _, skill := range group.Skills {
			got[skill.Name] = skill.WorkflowState
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("snapshot skills = %#v, want %#v", got, want)
	}
}
