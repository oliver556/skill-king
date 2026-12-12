package httpserver

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/httpserver/openapi"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
	_ "modernc.org/sqlite"
)

type httpTestExecutor struct {
	result appskills.PlanApplyResult
	err    error
	planID string
}

func (executor *httpTestExecutor) Apply(
	_ context.Context,
	planID string,
) (appskills.PlanApplyResult, error) {
	executor.planID = planID
	return executor.result, executor.err
}

func TestSkillRoutesReturnServiceUnavailableWithoutInjectedService(t *testing.T) {
	router := NewRouter("")
	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/skills"},
		{method: http.MethodGet, path: "/api/skills/missing"},
		{method: http.MethodPost, path: "/api/skills/scan"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/adopt"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/edit"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/delete"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/copy"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/update"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/bind"},
		{method: http.MethodPost, path: "/api/skills/missing/plans/unbind"},
		{method: http.MethodGet, path: "/api/plans/missing"},
		{method: http.MethodPost, path: "/api/plans/missing/apply"},
		{method: http.MethodGet, path: "/api/operations"},
		{method: http.MethodGet, path: "/api/operations/missing"},
	}
	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, nil))
			assertAPIError(t, recorder, http.StatusServiceUnavailable, "service_unavailable")
		})
	}
}

func TestListSkillsUsesGeneratedDTOAndFiltersViews(t *testing.T) {
	service := newHTTPFixtureService(t)
	router := NewRouterWithService("", service)

	managed := requestSkillList(t, router, "/api/skills")
	assertSkillResponseNames(t, managed, []string{"managed"})
	if managed.SourceGroups[0].Skills[0].WorkflowState != openapi.InUse {
		t.Fatalf("managed workflowState = %q", managed.SourceGroups[0].Skills[0].WorkflowState)
	}

	review := requestSkillList(t, router, "/api/skills?view=review")
	assertSkillResponseNames(t, review, []string{"candidate"})
	if review.SourceGroups[0].Skills[0].WorkflowState != openapi.NeedsReview {
		t.Fatalf("review workflowState = %q", review.SourceGroups[0].Skills[0].WorkflowState)
	}
	if review.SnapshotId != managed.SnapshotId {
		t.Fatalf("list snapshot IDs differ: %q != %q", review.SnapshotId, managed.SnapshotId)
	}
}

func TestListSkillsRejectsInvalidViewWithErrorEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouterWithService("", newHTTPFixtureService(t)).ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/api/skills?view=other", nil),
	)
	assertAPIError(t, recorder, http.StatusBadRequest, "invalid_parameter")
}

func TestGetSkillReturnsCurrentDetailAndNotFoundEnvelope(t *testing.T) {
	router := NewRouterWithService("", newHTTPFixtureService(t))
	review := requestSkillList(t, router, "/api/skills?view=review")
	id := review.SourceGroups[0].Skills[0].Id

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/skills/"+id, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("detail status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var detail openapi.SkillDetail
	if err := json.NewDecoder(recorder.Body).Decode(&detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.Id != id || detail.Name != "candidate" || detail.Document.Raw == "" {
		t.Fatalf("detail = %#v", detail)
	}
	if len(detail.PhysicalLocations) == 0 || len(detail.DiscoveryObservations) == 0 || len(detail.Bindings) == 0 {
		t.Fatalf("detail omitted scan data: %#v", detail)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/skills/missing", nil))
	assertAPIError(t, recorder, http.StatusNotFound, "not_found")
}

func TestSkillResponsesExposeRepositoryProvenance(t *testing.T) {
	skill := domain.SkillAsset{
		ID:                "skill-id",
		Name:              "repository-skill",
		Description:       "Repository-backed skill.",
		WorkflowState:     domain.WorkflowStateInUse,
		ManagementState:   domain.ManagementStateManaged,
		AvailabilityState: domain.AvailabilityStateDirect,
		ContentHash:       "sha256:repository-skill",
		Source: domain.SkillSource{
			ID:              "github:owner/repository",
			Kind:            domain.SkillSourceKindExternal,
			Name:            "owner/repository",
			Path:            "/private/local/repository",
			RepositoryID:    "github:owner/repository",
			RepositoryLabel: "owner/repository",
			RepositoryURL:   "https://github.com/owner/repository",
		},
		Provenance: domain.SkillProvenance{
			Kind:            domain.ProvenanceKindGitHub,
			RepositoryID:    "github:owner/repository",
			RepositoryLabel: "owner/repository",
			RepositoryURL:   "https://github.com/owner/repository",
			Revision:        "main",
			SourcePath:      "skills/repository-skill",
			SourceURL:       "https://github.com/owner/repository/tree/main/skills/repository-skill",
			EvidenceKind:    domain.SourceEvidenceGitRemote,
		},
		Bindings: []domain.SkillBinding{},
	}

	listPayload := struct {
		SourceGroups []struct {
			Source map[string]any   `json:"source"`
			Skills []map[string]any `json:"skills"`
		} `json:"sourceGroups"`
	}{}
	listResponse := scanResponse(appskills.ScanSnapshot{
		ID: "snapshot-id",
		SourceGroups: []appskills.SourceGroup{{
			Source: skill.Source,
			Skills: []domain.SkillAsset{skill},
		}},
	})
	decodeContractJSON(t, listResponse, &listPayload)
	if len(listPayload.SourceGroups) != 1 || len(listPayload.SourceGroups[0].Skills) != 1 {
		t.Fatalf("list response = %#v", listPayload)
	}
	assertRepositorySourceContract(t, listPayload.SourceGroups[0].Source)
	assertSkillProvenanceContract(t, listPayload.SourceGroups[0].Skills[0])

	detailPayload := map[string]any{}
	decodeContractJSON(t, skillDetail(skill), &detailPayload)
	assertRepositorySourceContract(t, detailPayload["source"].(map[string]any))
	assertSkillProvenanceContract(t, detailPayload)

	withoutProvenance := map[string]any{}
	skill.Provenance = domain.SkillProvenance{}
	decodeContractJSON(t, skillSummary(skill), &withoutProvenance)
	if _, ok := withoutProvenance["provenance"]; ok {
		t.Fatalf("empty provenance must be omitted: %#v", withoutProvenance["provenance"])
	}
}

func TestSkillDetailExposesManagedLifecycleState(t *testing.T) {
	detail := skillDetail(domain.SkillAsset{
		ID:                 "managed-id",
		Name:               "managed",
		ManagementState:    domain.ManagementStateManaged,
		OriginPluginID:     "plugin-one",
		UpstreamState:      domain.SkillUpstreamTracked,
		CustomizationState: domain.SkillCustomizationModified,
		BaseContentHash:    "sha256:base",
		UpstreamRevision:   "revision-v2",
		Bindings:           []domain.SkillBinding{},
		Diagnostics:        []domain.SkillDiagnostic{},
	})
	if detail.UpstreamState == nil || *detail.UpstreamState != openapi.Tracked ||
		detail.CustomizationState == nil || *detail.CustomizationState != openapi.SkillCustomizationStateModified ||
		detail.BaseContentHash == nil || *detail.BaseContentHash != "sha256:base" ||
		detail.UpstreamRevision == nil || *detail.UpstreamRevision != "revision-v2" ||
		detail.OriginPluginId == nil || *detail.OriginPluginId != "plugin-one" {
		t.Fatalf("detail lifecycle = %#v", detail)
	}
}

func decodeContractJSON(t *testing.T, value any, target any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
}

func assertRepositorySourceContract(t *testing.T, source map[string]any) {
	t.Helper()
	want := map[string]string{
		"repositoryId":    "github:owner/repository",
		"repositoryLabel": "owner/repository",
		"repositoryUrl":   "https://github.com/owner/repository",
	}
	for field, value := range want {
		if source[field] != value {
			t.Fatalf("source[%q] = %#v, want %q; source = %#v", field, source[field], value, source)
		}
	}
	if _, ok := source["path"]; ok {
		t.Fatalf("source exposes local path: %#v", source)
	}
}

func assertSkillProvenanceContract(t *testing.T, skill map[string]any) {
	t.Helper()
	provenance, ok := skill["provenance"].(map[string]any)
	if !ok {
		t.Fatalf("skill provenance = %#v", skill["provenance"])
	}
	want := map[string]string{
		"kind":            "github",
		"repositoryId":    "github:owner/repository",
		"repositoryLabel": "owner/repository",
		"repositoryUrl":   "https://github.com/owner/repository",
		"revision":        "main",
		"sourcePath":      "skills/repository-skill",
		"sourceUrl":       "https://github.com/owner/repository/tree/main/skills/repository-skill",
		"evidenceKind":    "git_remote",
	}
	for field, value := range want {
		if provenance[field] != value {
			t.Fatalf("provenance[%q] = %#v, want %q; provenance = %#v", field, provenance[field], value, provenance)
		}
	}
}

func TestScanSkillsAcceptsOnlyUserScopeRequests(t *testing.T) {
	router := NewRouterWithService("", newHTTPFixtureService(t))
	repoRoot := filepath.Join(t.TempDir(), "repo")
	cwd := filepath.Join(repoRoot, "nested")
	writeTestFile(t, filepath.Join(cwd, ".agents", "skills", "repo-skill", "SKILL.md"), "---\nname: repo-skill\n---\n")

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "malformed JSON", body: `{`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "null JSON", body: `null`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{
			name:       "unknown JSON field",
			body:       `{"unexpected":true}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_json",
		},
		{
			name:       "project context",
			body:       `{"projectContext":{"repoRoot":` + quoteJSON(t, repoRoot) + `,"cwd":` + quoteJSON(t, cwd) + `}}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_json",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/skills/scan", bytes.NewBufferString(test.body))
			router.ServeHTTP(recorder, request)
			assertAPIError(t, recorder, test.wantStatus, test.wantCode)
		})
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodPost, "/api/skills/scan", bytes.NewBufferString(`{}`)),
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("user scan status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response openapi.SkillScanResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode scan response: %v", err)
	}
	assertResponseOmitsSkill(t, response, "repo-skill")
}

func TestScanSkillsAcceptsEmptyBodyAsUserScan(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouterWithService("", newHTTPFixtureService(t)).ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodPost, "/api/skills/scan", nil),
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response openapi.SkillScanResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

func TestOverviewUsesRealSkillCountsWhenServiceExists(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouterWithService("", newHTTPFixtureService(t)).ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/api/overview", nil),
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response openapi.OverviewResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if response.Summary.Skills.Total != 2 || response.Summary.Skills.InUse != 1 || response.Summary.Skills.NeedsReview != 1 {
		t.Fatalf("skill counts = %#v", response.Summary.Skills)
	}
	if response.Queues[0].Count != 1 {
		t.Fatalf("skill review queue = %#v", response.Queues[0])
	}
}

func TestPlanRoutesCreateAndLoadCompleteDTOsWithoutApplying(t *testing.T) {
	fixture := newHTTPPlanFixture(t)
	router := NewRouterWithService("", fixture.service)
	review := requestSkillList(t, router, "/api/skills?view=review")
	candidate := review.SourceGroups[0].Skills[0]

	body := `{"expectedContentHash":` + quoteJSON(t, candidate.ContentHash) + `}`
	recorder := httptest.NewRecorder()
	router.ServeHTTP(
		recorder,
		httptest.NewRequest(
			http.MethodPost,
			"/api/skills/"+candidate.Id+"/plans/adopt",
			bytes.NewBufferString(body),
		),
	)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("adopt status = %d, want %d: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	plan := decodePlanResponse(t, recorder)
	if plan.Id == "" || plan.SkillId != candidate.Id || plan.Kind != openapi.SkillPlanKindAdopt || !plan.CanApply {
		t.Fatalf("adopt plan = %#v", plan)
	}
	if plan.SnapshotId != review.SnapshotId || plan.PlanHash == "" || plan.ExpectedContentHash != candidate.ContentHash {
		t.Fatalf("adopt plan omitted identity fields: %#v", plan)
	}
	if len(plan.Actions) != 2 || plan.Actions[0].Order != 0 || plan.Actions[0].Kind != "copy_directory" ||
		plan.Actions[1].Order != 1 || plan.Actions[1].Kind != "replace_directory_with_symlink" {
		t.Fatalf("adopt actions = %#v", plan.Actions)
	}
	if plan.CreatedAt.IsZero() || plan.ExpiresAt.IsZero() || plan.AppliedAt != nil {
		t.Fatalf("adopt timestamps = %#v", plan)
	}
	if _, err := os.Stat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("creating Plan changed target %q: %v", plan.TargetPath, err)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/plans/"+plan.Id, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("get plan status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	loaded := decodePlanResponse(t, recorder)
	if loaded.Id != plan.Id || loaded.PlanHash != plan.PlanHash || len(loaded.Risks) == 0 {
		t.Fatalf("loaded plan = %#v, created = %#v", loaded, plan)
	}

	managed := requestSkillList(t, router, "/api/skills").SourceGroups[0].Skills[0]
	deleteBody := `{"expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`
	deleteRecorder := httptest.NewRecorder()
	router.ServeHTTP(
		deleteRecorder,
		httptest.NewRequest(http.MethodPost, "/api/skills/"+managed.Id+"/plans/delete", bytes.NewBufferString(deleteBody)),
	)
	if deleteRecorder.Code != http.StatusCreated {
		t.Fatalf("delete status = %d, want %d: %s", deleteRecorder.Code, http.StatusCreated, deleteRecorder.Body.String())
	}
	deletePlan := decodePlanResponse(t, deleteRecorder)
	if deletePlan.Kind != openapi.SkillPlanKindDelete || !deletePlan.CanApply || deletePlan.Actions[len(deletePlan.Actions)-1].Kind != "delete_directory" {
		t.Fatalf("delete plan = %#v", deletePlan)
	}

	for _, kind := range []string{"bind", "unbind"} {
		t.Run(kind, func(t *testing.T) {
			body := `{"harness":"codex","scope":"user","expectedContentHash":` +
				quoteJSON(t, managed.ContentHash) + `}`
			recorder := httptest.NewRecorder()
			router.ServeHTTP(
				recorder,
				httptest.NewRequest(
					http.MethodPost,
					"/api/skills/"+managed.Id+"/plans/"+kind,
					bytes.NewBufferString(body),
				),
			)
			if recorder.Code != http.StatusCreated {
				t.Fatalf("%s status = %d, want %d: %s", kind, recorder.Code, http.StatusCreated, recorder.Body.String())
			}
			plan := decodePlanResponse(t, recorder)
			if plan.Harness == nil || *plan.Harness != openapi.Codex ||
				plan.Scope == nil || *plan.Scope != openapi.WritableSkillScopeUser {
				t.Fatalf("%s plan binding fields = %#v", kind, plan)
			}
		})
	}
}

func TestPlanRoutesValidateBodiesAndMapPlanningErrors(t *testing.T) {
	fixture := newHTTPPlanFixture(t)
	router := NewRouterWithService("", fixture.service)
	review := requestSkillList(t, router, "/api/skills?view=review")
	candidate := review.SourceGroups[0].Skills[0]
	managed := requestSkillList(t, router, "/api/skills").SourceGroups[0].Skills[0]

	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "malformed", path: candidate.Id + "/plans/adopt", body: `{`, wantStatus: 400, wantCode: "invalid_json"},
		{name: "null", path: candidate.Id + "/plans/adopt", body: `null`, wantStatus: 400, wantCode: "invalid_json"},
		{name: "unknown field", path: candidate.Id + "/plans/adopt", body: `{"other":true}`, wantStatus: 400, wantCode: "invalid_json"},
		{name: "missing hash", path: candidate.Id + "/plans/adopt", body: `{}`, wantStatus: 400, wantCode: "invalid_request"},
		{name: "stale hash", path: candidate.Id + "/plans/adopt", body: `{"expectedContentHash":"stale"}`, wantStatus: 422, wantCode: "stale_content"},
		{name: "removed source field", path: candidate.Id + "/plans/adopt", body: `{"expectedContentHash":` + quoteJSON(t, candidate.ContentHash) + `,"exactSourceUrl":"https://github.com/obra/superpowers"}`, wantStatus: 400, wantCode: "invalid_json"},
		{name: "missing skill", path: "missing/plans/adopt", body: `{"expectedContentHash":"hash"}`, wantStatus: 404, wantCode: "not_found"},
		{name: "delete candidate skill", path: candidate.Id + "/plans/delete", body: `{"expectedContentHash":` + quoteJSON(t, candidate.ContentHash) + `}`, wantStatus: 409, wantCode: "plan_conflict"},
		{
			name: "adopt managed skill", path: managed.Id + "/plans/adopt",
			body:       `{"expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`,
			wantStatus: 409, wantCode: "plan_conflict",
		},
		{name: "unknown harness", path: managed.Id + "/plans/bind", body: `{"harness":"other","scope":"user","expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`, wantStatus: 400, wantCode: "invalid_request"},
		{name: "invalid scope", path: managed.Id + "/plans/bind", body: `{"harness":"codex","scope":"plugin","expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`, wantStatus: 400, wantCode: "invalid_request"},
		{name: "repo bind", path: managed.Id + "/plans/bind", body: `{"harness":"codex","scope":"repo","expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`, wantStatus: 400, wantCode: "invalid_request"},
		{
			name: "bind candidate skill", path: candidate.Id + "/plans/bind",
			body: `{"harness":"codex","scope":"user","expectedContentHash":` +
				quoteJSON(t, candidate.ContentHash) + `}`,
			wantStatus: 409, wantCode: "plan_conflict",
		},
		{
			name: "unbind candidate skill", path: candidate.Id + "/plans/unbind",
			body: `{"harness":"codex","scope":"user","expectedContentHash":` +
				quoteJSON(t, candidate.ContentHash) + `}`,
			wantStatus: 409, wantCode: "plan_conflict",
		},
		{
			name: "update without upstream", path: managed.Id + "/plans/update",
			body:       `{"strategy":"merge","expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`,
			wantStatus: 409, wantCode: "plan_conflict",
		},
		{
			name: "deferred harness", path: managed.Id + "/plans/bind",
			body: `{"harness":"openclaw","scope":"user","expectedContentHash":` +
				quoteJSON(t, managed.ContentHash) + `}`,
			wantStatus: 422, wantCode: "invalid_plan",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(
				recorder,
				httptest.NewRequest(http.MethodPost, "/api/skills/"+test.path, bytes.NewBufferString(test.body)),
			)
			assertAPIError(t, recorder, test.wantStatus, test.wantCode)
		})
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/plans/missing", nil))
	assertAPIError(t, recorder, http.StatusNotFound, "not_found")

	conflictPath := filepath.Join(fixture.paths.HomeDir, ".claude", "skills", "managed")
	writeTestFile(t, filepath.Join(conflictPath, "SKILL.md"), "---\nname: foreign\n---\n")
	body := `{"harness":"claude_code","scope":"user","expectedContentHash":` + quoteJSON(t, managed.ContentHash) + `}`
	recorder = httptest.NewRecorder()
	router.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodPost, "/api/skills/"+managed.Id+"/plans/bind", bytes.NewBufferString(body)),
	)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("conflict plan status = %d, want %d: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	conflict := decodePlanResponse(t, recorder)
	if conflict.CanApply || len(conflict.Conflicts) != 1 || conflict.Conflicts[0].Code != "target_not_symlink" {
		t.Fatalf("conflict plan = %#v", conflict)
	}
}

func TestWritePlanErrorMapsInvalidSkillDocument(t *testing.T) {
	recorder := httptest.NewRecorder()
	writePlanError(recorder, fmt.Errorf("%w: broken frontmatter", appskills.ErrInvalidSkillDocument))
	assertAPIError(t, recorder, http.StatusUnprocessableEntity, "invalid_skill_document")
}

func TestWritePlanErrorMapsInvalidUpstreamTransition(t *testing.T) {
	recorder := httptest.NewRecorder()
	writePlanError(recorder, fmt.Errorf("%w: detached merge", appskills.ErrInvalidUpstreamTransition))
	assertAPIError(t, recorder, http.StatusConflict, "plan_conflict")
}

func TestApplyPlanMapsSuccessAndDomainFailures(t *testing.T) {
	fixture := newHTTPPlanFixture(t)
	router := NewRouterWithService("", fixture.service)
	domainSnapshot, err := fixture.service.List(appskills.ListViewManaged)
	if err != nil {
		t.Fatalf("List(managed) error = %v", err)
	}
	snapshot := scanResponse(domainSnapshot)
	skill, err := fixture.service.Detail(snapshot.SourceGroups[0].Skills[0].Id)
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	completedAt := time.Date(2026, time.July, 15, 10, 0, 0, 0, time.UTC)
	fixture.executor.result = appskills.PlanApplyResult{
		Operation: domain.Operation{
			ID: "operation-ok", PlanID: "plan-ok", SkillID: skill.ID,
			Kind: domain.PlanKindBind, Status: domain.OperationStatusSucceeded,
			StartedAt: completedAt.Add(-time.Second), CompletedAt: &completedAt,
			Events: []domain.OperationEvent{},
		},
		Snapshot: domainSnapshot,
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/plans/plan-ok/apply", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("apply status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response openapi.SkillPlanApplyResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode apply response: %v", err)
	}
	if response.OperationId != "operation-ok" || response.PlanId != "plan-ok" || !response.Applied || response.RolledBack {
		t.Fatalf("apply response = %#v", response)
	}
	if response.Skill == nil || response.Skill.Id != skill.ID || response.Snapshot.SnapshotId != snapshot.SnapshotId {
		t.Fatalf("apply response omitted mapped DTOs: %#v", response)
	}

	fixture.executor.result = appskills.PlanApplyResult{}
	for _, test := range []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "not found", err: store.ErrPlanNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "conflict", err: appskills.ErrPlanCannotApply, wantStatus: 409, wantCode: "plan_conflict"},
		{name: "unprocessable", err: appskills.ErrApplySourceStale, wantStatus: 422, wantCode: "plan_precondition_failed"},
		{name: "binding not owned", err: appskills.ErrApplyBindingNotOwned, wantStatus: 422, wantCode: "plan_precondition_failed"},
		{name: "locked", err: store.ErrApplyLocked, wantStatus: 423, wantCode: "operation_locked"},
		{name: "internal", err: errors.New("boom"), wantStatus: 500, wantCode: "apply_failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture.executor.err = test.err
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/plans/plan/apply", nil))
			assertAPIError(t, recorder, test.wantStatus, test.wantCode)
		})
	}

	fixture.executor.result = appskills.PlanApplyResult{
		Operation: domain.Operation{ID: "operation-failed"},
	}
	fixture.executor.err = errors.New("mutation failed")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/plans/plan/apply", nil))
	failureBody := append([]byte(nil), recorder.Body.Bytes()...)
	assertAPIError(t, recorder, http.StatusInternalServerError, "apply_failed")
	var failure struct {
		openapi.ErrorResponse
		OperationID *string `json:"operationId"`
	}
	if err := json.Unmarshal(failureBody, &failure); err != nil {
		t.Fatalf("decode apply failure: %v", err)
	}
	if failure.OperationID == nil || *failure.OperationID != "operation-failed" {
		t.Fatalf("apply failure operationId = %#v", failure.OperationID)
	}
	if failure.Error.Detail == nil ||
		!strings.Contains(*failure.Error.Detail, "operationId=operation-failed") {
		t.Fatalf("apply failure detail = %#v", failure.Error.Detail)
	}
}

func TestOperationRoutesFilterValidateAndMapAuditDTOs(t *testing.T) {
	fixture := newHTTPPlanFixture(t)
	completedAt := time.Date(2026, time.July, 15, 11, 1, 0, 0, time.UTC)
	operation := domain.Operation{
		ID: "operation-1", PlanID: "plan-1", SkillID: "skill-1",
		Kind: domain.PlanKindAdopt, Status: domain.OperationStatusFailed, RolledBack: true,
		StartedAt: completedAt.Add(-time.Minute), CompletedAt: &completedAt,
		Failure: &domain.OperationFailure{Error: domain.OperationError{Code: "apply_failed", Message: "failed", Detail: "detail"}},
		Events: []domain.OperationEvent{{
			ID: "event-1", OperationID: "operation-1", Kind: "rollback",
			Message: "restored", Succeeded: true, OccurredAt: completedAt, Path: fixture.paths.SharedSkillsDir,
		}},
	}
	if err := fixture.auditStore.StartOperation(context.Background(), operation); err != nil {
		t.Fatalf("StartOperation() error = %v", err)
	}
	router := NewRouterWithService("", fixture.service)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/operations?planId=plan-1&skillId=skill-1&status=failed&limit=1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("list operations status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var list openapi.OperationListResponse
	if err := json.NewDecoder(recorder.Body).Decode(&list); err != nil {
		t.Fatalf("decode operation list: %v", err)
	}
	if len(list.Operations) != 1 || list.Operations[0].Id != operation.ID || len(list.Operations[0].Events) != 1 {
		t.Fatalf("operation list = %#v", list)
	}
	if list.Operations[0].Failure == nil || list.Operations[0].Failure.Error.Detail == nil {
		t.Fatalf("operation failure omitted: %#v", list.Operations[0])
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/operations/operation-1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("get operation status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var got openapi.Operation
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode operation: %v", err)
	}
	if got.Id != operation.ID || got.Events[0].Path == nil || *got.Events[0].Path != fixture.paths.SharedSkillsDir {
		t.Fatalf("operation = %#v", got)
	}

	for _, path := range []string{
		"/api/operations?status=other",
		"/api/operations?limit=0",
		"/api/operations?limit=201",
		"/api/operations?cursor=missing",
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		assertAPIError(t, recorder, http.StatusBadRequest, "invalid_parameter")
	}
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/operations/missing", nil))
	assertAPIError(t, recorder, http.StatusNotFound, "not_found")
}

type planResponse struct {
	Id                  string                      `json:"id"`
	SkillId             string                      `json:"skillId"`
	Kind                openapi.SkillPlanKind       `json:"kind"`
	Status              openapi.SkillPlanStatus     `json:"status"`
	SnapshotId          string                      `json:"snapshotId"`
	PlanHash            string                      `json:"planHash"`
	Harness             *openapi.HarnessKind        `json:"harness,omitempty"`
	Scope               *openapi.WritableSkillScope `json:"scope,omitempty"`
	SourcePath          string                      `json:"sourcePath"`
	TargetPath          string                      `json:"targetPath"`
	ExpectedContentHash string                      `json:"expectedContentHash"`
	Risks               []string                    `json:"risks"`
	Conflicts           []openapi.SkillPlanConflict `json:"conflicts"`
	Actions             []openapi.SkillPlanAction   `json:"actions"`
	CanApply            bool                        `json:"canApply"`
	CreatedAt           time.Time                   `json:"createdAt"`
	ExpiresAt           time.Time                   `json:"expiresAt"`
	AppliedAt           *time.Time                  `json:"appliedAt,omitempty"`
}

func decodePlanResponse(t *testing.T, recorder *httptest.ResponseRecorder) planResponse {
	t.Helper()
	var response planResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode Plan response: %v", err)
	}
	return response
}

type httpPlanFixture struct {
	paths      platform.Paths
	service    *appskills.Service
	executor   *httpTestExecutor
	auditStore *store.AuditStore
}

func newHTTPPlanFixture(t *testing.T) httpPlanFixture {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	paths := platform.Paths{
		HomeDir: home, DataDir: data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
	}
	for _, directory := range []string{
		paths.SharedSkillsDir,
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", directory, err)
		}
	}
	managedPath := filepath.Join(paths.SharedSkillsDir, "managed")
	bindingPath := filepath.Join(home, ".agents", "skills", "managed")
	writeTestFile(t, filepath.Join(managedPath, "SKILL.md"), "---\nname: managed\n---\nbody\n")
	writeTestFile(t, filepath.Join(home, ".claude", "skills", "candidate", "SKILL.md"), "---\nname: candidate\n---\nbody\n")
	if err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID: "managed-id", Name: "managed", CanonicalPath: managedPath, ContentHash: "manifest-hash",
		}},
		Bindings: []store.ManagedBinding{{
			Harness: domain.HarnessCodex, Scope: domain.ScopeUser,
			Path: bindingPath, SourcePath: managedPath,
		}},
	}); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	db, err := sql.Open("sqlite", paths.DatabaseFile)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	executor := &httpTestExecutor{}
	service := appskills.NewServiceWithOptions(paths, appskills.ServiceOptions{
		PlanStore:  store.NewPlanStore(paths.PlanDir),
		AuditStore: auditStore,
		Executor:   executor,
	})
	if _, err := service.Scan(nil); err != nil {
		t.Fatalf("initial Scan(nil) error = %v", err)
	}
	if err := os.Symlink(managedPath, bindingPath); err != nil {
		t.Fatalf("Symlink(%q, %q) error = %v", managedPath, bindingPath, err)
	}
	return httpPlanFixture{paths: paths, service: service, executor: executor, auditStore: auditStore}
}

func newHTTPFixtureService(t *testing.T) *appskills.Service {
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
	managedPath := filepath.Join(paths.SharedSkillsDir, "managed")
	writeTestFile(t, filepath.Join(managedPath, "SKILL.md"), "---\nname: managed\ndescription: managed skill\n---\n")
	writeTestFile(
		t,
		filepath.Join(home, ".agents", "skills", "candidate", "SKILL.md"),
		"---\nname: candidate\ndescription: candidate skill\nversion: 1.0.0\n---\nbody\n",
	)
	err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "managed-id",
			Name:          "managed",
			CanonicalPath: managedPath,
			ContentHash:   "fixture-hash",
		}},
		Bindings: []store.ManagedBinding{},
	})
	if err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	return appskills.NewService(paths)
}

func requestSkillList(t *testing.T, router http.Handler, path string) openapi.SkillScanResponse {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d: %s", path, recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response openapi.SkillScanResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode GET %s: %v", path, err)
	}
	return response
}

func assertSkillResponseNames(t *testing.T, response openapi.SkillScanResponse, want []string) {
	t.Helper()
	got := []string{}
	for _, group := range response.SourceGroups {
		if len(group.Skills) == 0 {
			t.Errorf("response contains empty source group %#v", group.Source)
		}
		for _, skill := range group.Skills {
			got = append(got, skill.Name)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("skill names = %#v, want %#v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("skill names = %#v, want %#v", got, want)
		}
	}
}

func assertResponseContainsSkill(t *testing.T, response openapi.SkillScanResponse, name string) {
	t.Helper()
	for _, group := range response.SourceGroups {
		for _, skill := range group.Skills {
			if skill.Name == name {
				return
			}
		}
	}
	t.Fatalf("response does not contain skill %q: %#v", name, response.SourceGroups)
}

func assertResponseOmitsSkill(t *testing.T, response openapi.SkillScanResponse, name string) {
	t.Helper()
	for _, group := range response.SourceGroups {
		for _, skill := range group.Skills {
			if skill.Name == name {
				t.Fatalf("response contains excluded skill %q", name)
			}
		}
	}
}

func assertAPIError(t *testing.T, recorder *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, status, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type = %q", recorder.Header().Get("Content-Type"))
	}
	var response openapi.ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if response.Error.Code != code || response.Error.Message == "" {
		t.Fatalf("error response = %#v", response)
	}
}

func quoteJSON(t *testing.T, value string) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("Marshal(%q) error = %v", value, err)
	}
	return string(encoded)
}
