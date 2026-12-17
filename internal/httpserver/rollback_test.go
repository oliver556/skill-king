package httpserver

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/httpserver/openapi"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type httpRollbackFixture struct {
	router    http.Handler
	service   *appskills.Service
	skillPath string
	skillID   string
}

func newHTTPRollbackFixture(t *testing.T) httpRollbackFixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks(TempDir) error = %v", err)
	}
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	paths := platform.Paths{
		HomeDir:                home,
		DataDir:                data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		SkillSnapshotsDir:      filepath.Join(data, "snapshots", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
	}
	for _, dir := range []string{
		paths.SharedSkillsDir,
		paths.SkillSnapshotsDir,
		paths.ManifestDir,
		paths.PlanDir,
		paths.BackupDir,
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", dir, err)
		}
	}

	skillPath := filepath.Join(paths.SharedSkillsDir, "demo")
	v1 := "---\nname: demo\ndescription: original v1\n---\n# Original v1\n"
	writeTestFile(t, filepath.Join(skillPath, "SKILL.md"), v1)
	parsed := appskills.ParseSkillDirectory(skillPath)
	skillID := "skill-demo-http"
	if err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            skillID,
			Name:          "demo",
			CanonicalPath: skillPath,
			ContentHash:   parsed.ContentHash,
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
	planStore := store.NewPlanStore(paths.PlanDir)
	backupStore := store.NewBackupStore(paths.BackupDir, []string{
		paths.SharedSkillsDir,
		paths.ManifestDir,
		paths.SkillSnapshotsDir,
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	})
	lock := store.NewApplyLock(filepath.Join(data, "runtime", "apply.lock"))

	var svc *appskills.Service
	executor := appskills.NewApplyExecutor(appskills.ApplyOptions{
		Paths:       paths,
		Registry:    harness.NewRegistry(),
		PlanStore:   planStore,
		BackupStore: backupStore,
		AuditStore:  auditStore,
		Lock:        lock,
		Rescan: func(context.Context) (appskills.ScanSnapshot, error) {
			return svc.Scan(nil)
		},
	})
	svc = appskills.NewServiceWithOptions(paths, appskills.ServiceOptions{
		PlanStore:   planStore,
		AuditStore:  auditStore,
		BackupStore: backupStore,
		Executor:    executor,
	})
	if _, err := svc.Scan(nil); err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	return httpRollbackFixture{
		router:    NewRouterWithService("", svc),
		service:   svc,
		skillPath: skillPath,
		skillID:   skillID,
	}
}

func (f httpRollbackFixture) applyEditOperation(t *testing.T, newDoc string, skipBackup bool) string {
	t.Helper()
	detail, err := f.service.Detail(f.skillID)
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	plan, err := f.service.CreatePlan(appskills.PlanRequest{
		Kind:                domain.PlanKindEdit,
		SkillID:             f.skillID,
		ExpectedContentHash: detail.ContentHash,
		DocumentRaw:         newDoc,
	})
	if err != nil {
		t.Fatalf("CreatePlan() error = %v", err)
	}
	ctx := context.Background()
	if skipBackup {
		ctx = appskills.WithSkipBackup(ctx, true)
	}
	result, err := f.service.ApplyPlan(ctx, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	return result.Operation.ID
}

func TestHTTPRollbackPlanAndApplyEndToEnd(t *testing.T) {
	f := newHTTPRollbackFixture(t)
	v2 := "---\nname: demo\ndescription: updated v2\n---\n# Updated v2\n"
	opID := f.applyEditOperation(t, v2, false)

	// 1. Create rollback plan
	req := httptest.NewRequest(http.MethodPost, "/api/operations/"+opID+"/plans/rollback", nil)
	res := httptest.NewRecorder()
	f.router.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST rollback plan status = %d, want 201: %s", res.Code, res.Body.String())
	}
	var plan openapi.SkillPlan
	if err := json.Unmarshal(res.Body.Bytes(), &plan); err != nil {
		t.Fatalf("decode rollback plan: %v", err)
	}
	if plan.Kind != openapi.SkillPlanKindRollback || !plan.CanApply || len(plan.Conflicts) != 0 {
		t.Fatalf("unexpected rollback plan: %#v", plan)
	}
	if plan.RollbackOperationId == nil || *plan.RollbackOperationId != opID {
		t.Fatalf("rollbackOperationId = %v, want %q", plan.RollbackOperationId, opID)
	}

	// 2. Apply rollback plan through existing /api/plans/{planId}/apply
	applyReq := httptest.NewRequest(http.MethodPost, "/api/plans/"+plan.Id+"/apply", nil)
	applyRes := httptest.NewRecorder()
	f.router.ServeHTTP(applyRes, applyReq)
	if applyRes.Code != http.StatusOK {
		t.Fatalf("POST apply rollback status = %d, want 200: %s", applyRes.Code, applyRes.Body.String())
	}
	var applyBody openapi.SkillPlanApplyResponse
	if err := json.Unmarshal(applyRes.Body.Bytes(), &applyBody); err != nil {
		t.Fatalf("decode apply response: %v", err)
	}
	if !applyBody.Applied || applyBody.OperationId == "" {
		t.Fatalf("unexpected apply response: %#v", applyBody)
	}

	// 3. Verify file restored to v1
	restored, err := os.ReadFile(filepath.Join(f.skillPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(restored), "# Original v1") {
		t.Fatalf("restored SKILL.md = %q, want Original v1", string(restored))
	}

	// 4. Verify GET /api/operations includes new rollback operation
	opsReq := httptest.NewRequest(http.MethodGet, "/api/operations", nil)
	opsRes := httptest.NewRecorder()
	f.router.ServeHTTP(opsRes, opsReq)
	if opsRes.Code != http.StatusOK {
		t.Fatalf("GET /api/operations status = %d, want 200", opsRes.Code)
	}
	var list openapi.OperationListResponse
	if err := json.Unmarshal(opsRes.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode operations: %v", err)
	}
	if len(list.Operations) < 2 || list.Operations[0].Kind != openapi.SkillPlanKindRollback {
		t.Fatalf("expected newest operation to be rollback, got %#v", list.Operations)
	}
}

func TestHTTPRollbackDetectsExternalModificationAndBlocksApply(t *testing.T) {
	f := newHTTPRollbackFixture(t)
	v2 := "---\nname: demo\ndescription: updated v2\n---\n# Updated v2\n"
	opID := f.applyEditOperation(t, v2, false)

	// External modification after operation
	v3 := "---\nname: demo\ndescription: external edit\n---\n# External v3\n"
	writeTestFile(t, filepath.Join(f.skillPath, "SKILL.md"), v3)

	req := httptest.NewRequest(http.MethodPost, "/api/operations/"+opID+"/plans/rollback", nil)
	res := httptest.NewRecorder()
	f.router.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", res.Code, res.Body.String())
	}
	var plan openapi.SkillPlan
	if err := json.Unmarshal(res.Body.Bytes(), &plan); err != nil {
		t.Fatalf("decode rollback plan: %v", err)
	}
	if plan.CanApply || len(plan.Conflicts) == 0 || plan.Conflicts[0].Code != "external_modification" {
		t.Fatalf("expected blocked plan with external_modification conflict, got %#v", plan)
	}

	applyReq := httptest.NewRequest(http.MethodPost, "/api/plans/"+plan.Id+"/apply", nil)
	applyRes := httptest.NewRecorder()
	f.router.ServeHTTP(applyRes, applyReq)
	if applyRes.Code != http.StatusConflict {
		t.Fatalf("apply conflicted rollback status = %d, want 409: %s", applyRes.Code, applyRes.Body.String())
	}
	current, err := os.ReadFile(filepath.Join(f.skillPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(current) != v3 {
		t.Fatalf("external content was overwritten: got %q, want %q", string(current), v3)
	}
}

func TestHTTPRollbackErrorMappings(t *testing.T) {
	t.Run("503 when skill service unavailable", func(t *testing.T) {
		router := NewRouter("")
		req := httptest.NewRequest(http.MethodPost, "/api/operations/op-1/plans/rollback", nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", res.Code)
		}
	})

	f := newHTTPRollbackFixture(t)

	t.Run("400 when JSON body is malformed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/operations/op-1/plans/rollback", bytes.NewBufferString(`{"unexpected":true}`))
		res := httptest.NewRecorder()
		f.router.ServeHTTP(res, req)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", res.Code, res.Body.String())
		}
	})

	t.Run("404 when operation does not exist", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/operations/missing-op/plans/rollback", bytes.NewBufferString(`{}`))
		res := httptest.NewRecorder()
		f.router.ServeHTTP(res, req)
		if res.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404: %s", res.Code, res.Body.String())
		}
	})

	t.Run("409 when operation has no backup", func(t *testing.T) {
		opID := f.applyEditOperation(t, "---\nname: demo\ndescription: no backup\n---\n# No backup\n", true)
		req := httptest.NewRequest(http.MethodPost, "/api/operations/"+opID+"/plans/rollback", nil)
		res := httptest.NewRecorder()
		f.router.ServeHTTP(res, req)
		if res.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409: %s", res.Code, res.Body.String())
		}
		var errResp openapi.ErrorResponse
		if err := json.Unmarshal(res.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if errResp.Error.Code != "backup_unavailable" {
			t.Fatalf("error code = %q, want backup_unavailable", errResp.Error.Code)
		}
	})
}
