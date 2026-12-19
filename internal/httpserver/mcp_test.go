package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type fakeMCPService struct {
	listResp   appmcp.MCPListResponse
	listErr    error
	scanResp   appmcp.MCPListResponse
	scanErr    error
	getResp    appmcp.MCPServerItem
	getErr     error
	planResp   domain.Plan
	planErr    error
	applyResp  appmcp.ApplyResult
	applyErr   error
	probeResp  appmcp.MCPProbeResult
	probeErr   error
	secList    appmcp.MCPSecretListResponse
	secListErr error
	secPut     appmcp.MCPSecretMeta
	secPutErr  error
	secDel     appmcp.DeleteMCPSecretResponse
	secDelErr  error
	upsertResp appmcp.MCPListResponse
	upsertErr  error
	fixResp    appmcp.MCPListResponse
	fixErr     error
	deleteResp appmcp.MCPListResponse
	deleteErr  error

	listCalls      int
	scanCalls      int
	getCalls       int
	lastGetID      string
	planCalls      int
	lastPlanServer string
	upsertCalls    int
	lastUpsert     appmcp.UpsertServerRequest
	fixCalls       int
	lastFixID      string
	lastFixHarness string
	deleteCalls    int
	lastDeleteID   string
	lastSkipBackup bool
}

func (f *fakeMCPService) List(context.Context) (appmcp.MCPListResponse, error) {
	f.listCalls++
	return f.listResp, f.listErr
}

func (f *fakeMCPService) Scan(context.Context) (appmcp.MCPListResponse, error) {
	f.scanCalls++
	return f.scanResp, f.scanErr
}

func (f *fakeMCPService) Get(_ context.Context, id string) (appmcp.MCPServerItem, error) {
	f.getCalls++
	f.lastGetID = id
	return f.getResp, f.getErr
}

func (f *fakeMCPService) CreateAdoptPlan(_ context.Context, id string, _ appmcp.AdoptPlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateUpsertPlan(_ context.Context, req appmcp.UpsertServerRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = req.Name
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateBindPlan(_ context.Context, id string, _ appmcp.BindPlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateUnbindPlan(_ context.Context, id string, _ appmcp.UnbindPlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateSyncPlan(_ context.Context, id string, _ appmcp.SyncPlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateFixPlan(_ context.Context, id string, _ appmcp.FixPlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) CreateDeletePlan(_ context.Context, id string, _ appmcp.DeletePlanRequest) (domain.Plan, error) {
	f.planCalls++
	f.lastPlanServer = id
	return f.planResp, f.planErr
}

func (f *fakeMCPService) GetPlan(id string) (domain.Plan, error) {
	if f.planResp.ID != "" && f.planResp.ID == id {
		return f.planResp, nil
	}
	return domain.Plan{}, store.ErrPlanNotFound
}

func (f *fakeMCPService) ApplyPlan(context.Context, string) (appmcp.ApplyResult, error) {
	return f.applyResp, f.applyErr
}

func (f *fakeMCPService) ProbeServer(context.Context, string, appmcp.MCPProbeRequest) (appmcp.MCPProbeResult, error) {
	return f.probeResp, f.probeErr
}

func (f *fakeMCPService) ListSecrets(context.Context) (appmcp.MCPSecretListResponse, error) {
	return f.secList, f.secListErr
}

func (f *fakeMCPService) PutSecret(context.Context, string, appmcp.PutMCPSecretRequest) (appmcp.MCPSecretMeta, error) {
	return f.secPut, f.secPutErr
}

func (f *fakeMCPService) DeleteSecret(context.Context, string) (appmcp.DeleteMCPSecretResponse, error) {
	return f.secDel, f.secDelErr
}

func (f *fakeMCPService) UpsertServer(_ context.Context, req appmcp.UpsertServerRequest) (appmcp.MCPListResponse, error) {
	f.upsertCalls++
	f.lastUpsert = req
	return f.upsertResp, f.upsertErr
}

func (f *fakeMCPService) FixIssue(_ context.Context, id, harness string) (appmcp.MCPListResponse, error) {
	f.fixCalls++
	f.lastFixID = id
	f.lastFixHarness = harness
	return f.fixResp, f.fixErr
}

func (f *fakeMCPService) DeleteServer(_ context.Context, id string, skipBackup bool) (appmcp.MCPListResponse, error) {
	f.deleteCalls++
	f.lastDeleteID = id
	f.lastSkipBackup = skipBackup
	return f.deleteResp, f.deleteErr
}

func newMCPRouter(svc MCPService) http.Handler {
	return newRouterWithAllServicesAndGovernance("", nil, nil, nil, nil, nil, nil, nil, svc, nil, nil)
}

func decodeErrorCode(t *testing.T, body []byte) (string, string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to decode error JSON %q: %v", string(body), err)
	}
	return payload.Error.Code, payload.Error.Message
}

func TestMCPRoutesServiceUnavailable(t *testing.T) {
	router := newMCPRouter(nil)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "list", method: http.MethodGet, target: "/api/mcp/servers"},
		{name: "scan", method: http.MethodPost, target: "/api/mcp/servers/scan"},
		{name: "get", method: http.MethodGet, target: "/api/mcp/servers/demo"},
		{name: "upsert", method: http.MethodPost, target: "/api/mcp/servers", body: `{"name":"demo"}`},
		{name: "upsert-plan", method: http.MethodPost, target: "/api/mcp/plans/upsert", body: `{"name":"demo","transport":"stdio","command":"demo"}`},
		{name: "adopt-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/adopt", body: `{}`},
		{name: "bind-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/bind", body: `{"harnesses":["codex"]}`},
		{name: "unbind-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/unbind", body: `{"harnesses":["codex"]}`},
		{name: "sync-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/sync", body: `{"direction":"push_canonical"}`},
		{name: "fix-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/fix", body: `{}`},
		{name: "delete-plan", method: http.MethodPost, target: "/api/mcp/servers/demo/plans/delete", body: `{}`},
		{name: "probe", method: http.MethodPost, target: "/api/mcp/servers/demo/probe", body: `{}`},
		{name: "secrets-list", method: http.MethodGet, target: "/api/mcp/secrets"},
		{name: "secrets-put", method: http.MethodPut, target: "/api/mcp/secrets/MY_KEY", body: `{"value":"abc"}`},
		{name: "secrets-delete", method: http.MethodDelete, target: "/api/mcp/secrets/MY_KEY"},
		{name: "fix", method: http.MethodPost, target: "/api/mcp/servers/demo/fix", body: `{"harness":"codex"}`},
		{name: "delete", method: http.MethodDelete, target: "/api/mcp/servers/demo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "service_unavailable" {
				t.Fatalf("error.code = %q, want service_unavailable", code)
			}
		})
	}
}

func TestMCPListScanAndGetRoutes(t *testing.T) {
	svc := &fakeMCPService{
		listResp: appmcp.MCPListResponse{
			Servers: []appmcp.MCPServerItem{{
				ID:              "filesystem",
				Name:            "filesystem",
				Transport:       "stdio",
				Command:         "npx",
				Args:            []string{"-y", "@modelcontextprotocol/server-filesystem"},
				ManagementState: appmcp.ManagementManaged,
				OwnershipClass:  appmcp.OwnershipPortable,
				Health:          "healthy",
				Bindings:        map[string]bool{"codex": true},
				HarnessStates:   map[string]string{"codex": appmcp.BindingSynced},
				Issues:          []appmcp.MCPIssue{},
			}},
			Summary: appmcp.MCPSummary{Total: 1, Healthy: 1, Managed: 1},
		},
		scanResp: appmcp.MCPListResponse{
			Summary: appmcp.MCPSummary{Total: 1, Healthy: 1, Managed: 1},
		},
		getResp: appmcp.MCPServerItem{ID: "filesystem", Name: "filesystem", Transport: "stdio"},
	}

	// GET /api/mcp/servers
	rec := httptest.NewRecorder()
	newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/servers", nil))
	if rec.Code != http.StatusOK || svc.listCalls != 1 {
		t.Fatalf("list status=%d calls=%d body=%s", rec.Code, svc.listCalls, rec.Body.String())
	}

	// POST /api/mcp/servers/scan
	rec = httptest.NewRecorder()
	newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/mcp/servers/scan", nil))
	if rec.Code != http.StatusOK || svc.scanCalls != 1 {
		t.Fatalf("scan status=%d calls=%d body=%s", rec.Code, svc.scanCalls, rec.Body.String())
	}

	// GET /api/mcp/servers/{id} -> 200
	rec = httptest.NewRecorder()
	newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/servers/filesystem", nil))
	if rec.Code != http.StatusOK || svc.lastGetID != "filesystem" {
		t.Fatalf("get status=%d id=%q body=%s", rec.Code, svc.lastGetID, rec.Body.String())
	}

	// GET /api/mcp/servers/{id} -> 404
	svc.getErr = appmcp.ErrServerNotFound
	rec = httptest.NewRecorder()
	newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/servers/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get missing status=%d want 404; body=%s", rec.Code, rec.Body.String())
	}
}

func TestMCPPlanRoutesAndErrorStatusMapping(t *testing.T) {
	errorCases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "not found -> 404", err: appmcp.ErrServerNotFound, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "external readonly -> 409", err: appmcp.ErrExternalReadonly, wantStatus: http.StatusConflict, wantCode: "mcp_external_readonly"},
		{name: "adopt conflict -> 409", err: appmcp.ErrAdoptConflict, wantStatus: http.StatusConflict, wantCode: "mcp_adopt_conflict"},
		{name: "not adopted -> 409", err: appmcp.ErrNotManaged, wantStatus: http.StatusConflict, wantCode: "mcp_not_adopted"},
		{name: "missing secret -> 409", err: appmcp.ErrMissingSecret, wantStatus: http.StatusConflict, wantCode: "missing_secret"},
		{name: "opencode jsonc -> 409", err: appmcp.ErrOpenCodeJSONC, wantStatus: http.StatusConflict, wantCode: "opencode_jsonc_migration_required"},
		{name: "backup required -> 400", err: appmcp.ErrBackupRequired, wantStatus: http.StatusBadRequest, wantCode: "backup_required"},
		{name: "invalid request -> 400", err: appmcp.ErrInvalidRequest, wantStatus: http.StatusBadRequest, wantCode: "invalid_request"},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeMCPService{planErr: tc.err}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/demo/plans/adopt", strings.NewReader(`{}`))
			newMCPRouter(svc).ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != tc.wantCode {
				t.Fatalf("code=%q want=%q", code, tc.wantCode)
			}
		})
	}
}

func TestMCPUpsertRoute(t *testing.T) {
	svc := &fakeMCPService{
		upsertResp: appmcp.MCPListResponse{
			Servers: []appmcp.MCPServerItem{{ID: "github", Name: "github", Transport: "http", URL: "https://mcp.example.com"}},
			Summary: appmcp.MCPSummary{Total: 1, Healthy: 1},
		},
	}
	payload := `{"name":"github","transport":"http","url":"https://mcp.example.com","env":{"TOKEN":"abc"},"targets":{"codex":true,"claude":false}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers", strings.NewReader(payload))
	newMCPRouter(svc).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || svc.upsertCalls != 1 {
		t.Fatalf("status=%d calls=%d body=%s", rec.Code, svc.upsertCalls, rec.Body.String())
	}
	if !reflect.DeepEqual(svc.lastUpsert.Targets, map[string]bool{"codex": true, "claude": false}) {
		t.Fatalf("targets = %+v", svc.lastUpsert.Targets)
	}
}

func TestMCPDeleteRouteForbidsSkipBackup(t *testing.T) {
	t.Run("default creates backup and succeeds", func(t *testing.T) {
		svc := &fakeMCPService{
			deleteResp: appmcp.MCPListResponse{Servers: []appmcp.MCPServerItem{}, Summary: appmcp.MCPSummary{}},
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/mcp/servers/demo-mcp", nil)
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || svc.deleteCalls != 1 || svc.lastSkipBackup {
			t.Fatalf("status=%d calls=%d skipBackup=%v body=%s", rec.Code, svc.deleteCalls, svc.lastSkipBackup, rec.Body.String())
		}
	})

	for _, query := range []string{"?backup=false", "?skipBackup=true"} {
		t.Run("rejects "+query, func(t *testing.T) {
			svc := &fakeMCPService{}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/api/mcp/servers/demo-mcp"+query, nil)
			newMCPRouter(svc).ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("query=%s status=%d want 400; body=%s", query, rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "backup_required" {
				t.Fatalf("code=%q want backup_required", code)
			}
			if svc.deleteCalls != 0 {
				t.Fatalf("expected service not called when skipBackup attempted, got %d calls", svc.deleteCalls)
			}
		})
	}
}

// End-to-end HTTP test: MCP Adopt+Bind Plan -> Apply -> SQLite Audit -> F-11 Manual Rollback Plan -> Apply -> Byte-for-byte restore!
func TestMCPPlanApplyAndF11ManualRollbackEndToEnd(t *testing.T) {
	home := t.TempDir()
	dataDir := t.TempDir()

	paths := platform.Paths{
		HomeDir:           home,
		DataDir:           dataDir,
		SharedSkillsDir:   filepath.Join(dataDir, "shared", "skills"),
		SharedMCPDir:      filepath.Join(dataDir, "shared", "mcp"),
		MCPRegistryFile:   filepath.Join(dataDir, "shared", "mcp", "mcp_registry.json"),
		SkillSnapshotsDir: filepath.Join(dataDir, "snapshots", "skills"),
		ManifestDir:       filepath.Join(dataDir, "manifests"),
		PlanDir:           filepath.Join(dataDir, "manifests", "plans"),
		BackupDir:         filepath.Join(dataDir, "backups"),
		DatabaseFile:      filepath.Join(dataDir, "skill-king.db"),
	}

	codexPath := filepath.Join(home, ".codex", "config.toml")
	geminiPath := filepath.Join(home, ".gemini", "settings.json")
	_ = os.MkdirAll(filepath.Dir(codexPath), 0o755)
	_ = os.MkdirAll(filepath.Dir(geminiPath), 0o755)
	originalCodex := "# user comment\n[mcp_servers.rea]\ncommand = \"npx\"\nargs = [\"-y\", \"rea-mcp\"]\n"
	originalGemini := "{\n  \"theme\": \"GitHub\"\n}\n"
	_ = os.WriteFile(codexPath, []byte(originalCodex), 0o600)
	_ = os.WriteFile(geminiPath, []byte(originalGemini), 0o600)

	db, err := store.OpenSQLite(paths.DatabaseFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		t.Fatal(err)
	}
	planStore := store.NewPlanStore(paths.PlanDir)
	applyLock := store.NewApplyLock(filepath.Join(dataDir, "runtime", "apply.lock"))
	backupStore := store.NewBackupStoreWithAllowedFiles(
		paths.BackupDir,
		[]string{paths.SharedSkillsDir, paths.SharedMCPDir, paths.ManifestDir, paths.SkillSnapshotsDir},
		platform.MCPAllowedConfigFiles(home),
	)

	mcpSvc := appmcp.NewServiceWithOptions(appmcp.ServiceOptions{
		HomeDir:     home,
		DataDir:     dataDir,
		PlanStore:   planStore,
		BackupStore: backupStore,
		AuditStore:  auditStore,
		ApplyLock:   applyLock,
		LookPath:    func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
	})

	var skillSvc *appskills.Service
	execFunc := func(ctx context.Context, planID string) (appskills.PlanApplyResult, error) {
		executor := appskills.NewApplyExecutor(appskills.ApplyOptions{
			Paths:       paths,
			Registry:    harness.NewRegistry(),
			PlanStore:   planStore,
			BackupStore: backupStore,
			AuditStore:  auditStore,
			Lock:        applyLock,
			Rescan:      func(context.Context) (appskills.ScanSnapshot, error) { return skillSvc.Scan(nil) },
		})
		return executor.Apply(ctx, planID)
	}
	skillSvc = appskills.NewServiceWithOptions(paths, appskills.ServiceOptions{
		PlanStore:   planStore,
		BackupStore: backupStore,
		AuditStore:  auditStore,
		Executor:    applyExecutorFunc(execFunc),
	})

	router := newRouterWithAllServicesAndGovernance("", skillSvc, nil, nil, nil, nil, nil, nil, mcpSvc, nil, nil)

	// 1. POST /api/mcp/servers/rea/plans/adopt (bind to gemini)
	adoptRec := httptest.NewRecorder()
	adoptReq := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/rea/plans/adopt", strings.NewReader(`{"sourceHarness":"codex","bindTargets":["gemini"]}`))
	router.ServeHTTP(adoptRec, adoptReq)
	if adoptRec.Code != http.StatusCreated {
		t.Fatalf("adopt plan status=%d body=%s", adoptRec.Code, adoptRec.Body.String())
	}
	var adoptPlan struct {
		ID  string `json:"id"`
		Mcp struct {
			ServerID  string `json:"serverId"`
			FileDiffs []any  `json:"fileDiffs"`
		} `json:"mcp"`
	}
	if err := json.Unmarshal(adoptRec.Body.Bytes(), &adoptPlan); err != nil {
		t.Fatal(err)
	}
	if adoptPlan.ID == "" || adoptPlan.Mcp.ServerID != "rea" || len(adoptPlan.Mcp.FileDiffs) < 2 {
		t.Fatalf("unexpected adoptPlan: %+v", adoptPlan)
	}

	// 2. POST /api/plans/{planId}/apply
	applyRec := httptest.NewRecorder()
	router.ServeHTTP(applyRec, httptest.NewRequest(http.MethodPost, "/api/plans/"+adoptPlan.ID+"/apply", nil))
	if applyRec.Code != http.StatusOK {
		t.Fatalf("apply plan status=%d body=%s", applyRec.Code, applyRec.Body.String())
	}
	var applyResp struct {
		OperationID string `json:"operationId"`
		Applied     bool   `json:"applied"`
	}
	_ = json.Unmarshal(applyRec.Body.Bytes(), &applyResp)
	if !applyResp.Applied || applyResp.OperationID == "" {
		t.Fatalf("applyResp = %+v", applyResp)
	}

	// Verify gemini now has rea
	geminiAfter, _ := os.ReadFile(geminiPath)
	if !strings.Contains(string(geminiAfter), `"rea"`) || !strings.Contains(string(geminiAfter), `"GitHub"`) {
		t.Fatalf("gemini after apply = %s", string(geminiAfter))
	}

	// 3. Verify GET /api/operations shows MCP operation with canRollback=true and mcpServerId="rea"
	opsRec := httptest.NewRecorder()
	router.ServeHTTP(opsRec, httptest.NewRequest(http.MethodGet, "/api/operations", nil))
	if opsRec.Code != http.StatusOK {
		t.Fatalf("operations status=%d body=%s", opsRec.Code, opsRec.Body.String())
	}
	if !strings.Contains(opsRec.Body.String(), `"mcpServerId":"rea"`) || !strings.Contains(opsRec.Body.String(), `"canRollback":true`) {
		t.Fatalf("operations body missing mcpServerId/canRollback: %s", opsRec.Body.String())
	}

	// 4. Create F-11 Rollback Plan: POST /api/operations/{operationId}/plans/rollback
	rbPlanRec := httptest.NewRecorder()
	router.ServeHTTP(rbPlanRec, httptest.NewRequest(http.MethodPost, "/api/operations/"+applyResp.OperationID+"/plans/rollback", nil))
	if rbPlanRec.Code != http.StatusCreated {
		t.Fatalf("rollback plan status=%d body=%s", rbPlanRec.Code, rbPlanRec.Body.String())
	}
	var rbPlan struct {
		ID       string `json:"id"`
		CanApply bool   `json:"canApply"`
	}
	_ = json.Unmarshal(rbPlanRec.Body.Bytes(), &rbPlan)
	if !rbPlan.CanApply || rbPlan.ID == "" {
		t.Fatalf("rbPlan = %+v", rbPlan)
	}

	// 5. Apply Rollback Plan: POST /api/plans/{rbPlanId}/apply
	rbApplyRec := httptest.NewRecorder()
	router.ServeHTTP(rbApplyRec, httptest.NewRequest(http.MethodPost, "/api/plans/"+rbPlan.ID+"/apply", nil))
	if rbApplyRec.Code != http.StatusOK {
		t.Fatalf("rollback apply status=%d body=%s", rbApplyRec.Code, rbApplyRec.Body.String())
	}

	// 6. Verify gemini settings.json is restored byte-for-byte & mcp_registry.json removed (did not exist before)!
	geminiRestored, _ := os.ReadFile(geminiPath)
	if string(geminiRestored) != originalGemini {
		t.Fatalf("gemini after rollback = %q, want %q", string(geminiRestored), originalGemini)
	}
	if _, err := os.Stat(paths.MCPRegistryFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected mcp_registry.json removed on rollback, stat err = %v", err)
	}
}

type applyExecutorFunc func(context.Context, string) (appskills.PlanApplyResult, error)

func (f applyExecutorFunc) Apply(ctx context.Context, planID string) (appskills.PlanApplyResult, error) {
	return f(ctx, planID)
}

func TestMCPPhase2ProbeAndSecretsHTTPStatusMapping(t *testing.T) {
	svc := &fakeMCPService{
		probeResp: appmcp.MCPProbeResult{ServerID: "rea", OK: true, Reachable: true, Status: appmcp.ProbeStatusOK, ToolCount: 2, Tools: []appmcp.MCPToolSummary{{Name: "t1"}}},
		secList:   appmcp.MCPSecretListResponse{VaultPath: "/tmp/mcp_secrets.json", PermissionsOK: true, Secrets: []appmcp.MCPSecretMeta{{Name: "API_KEY", ReferencedBy: []string{"rea"}}}},
		secPut:    appmcp.MCPSecretMeta{Name: "API_KEY", ReferencedBy: []string{}},
		secDel:    appmcp.DeleteMCPSecretResponse{Deleted: true, Name: "API_KEY"},
	}
	router := newMCPRouter(svc)

	// POST /api/mcp/servers/rea/probe -> 200
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/mcp/servers/rea/probe", strings.NewReader(`{"timeoutMs":3000}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("probe status=%d body=%s", rec.Code, rec.Body.String())
	}

	// GET /api/mcp/secrets -> 200
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/secrets", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"API_KEY"`) {
		t.Fatalf("list secrets status=%d body=%s", rec.Code, rec.Body.String())
	}

	// PUT /api/mcp/secrets/API_KEY -> 200
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/mcp/secrets/API_KEY", strings.NewReader(`{"value":"secret_val","description":"desc"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("put secret status=%d body=%s", rec.Code, rec.Body.String())
	}

	// DELETE /api/mcp/secrets/API_KEY when in use -> 409 secret_in_use
	svc.secDelErr = &appmcp.SecretInUseError{Name: "API_KEY", ReferencedBy: []string{"rea"}}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/mcp/secrets/API_KEY", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete in-use secret status=%d want 409 body=%s", rec.Code, rec.Body.String())
	}
	code, _ := decodeErrorCode(t, rec.Body.Bytes())
	if code != "secret_in_use" {
		t.Fatalf("error code=%q want secret_in_use", code)
	}

	// DELETE /api/mcp/secrets/MISSING -> 404
	svc.secDelErr = appmcp.ErrSecretNotFound
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/mcp/secrets/MISSING", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete missing secret status=%d want 404 body=%s", rec.Code, rec.Body.String())
	}
}

func TestMCPApplyPlanErrorCodeMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "plan expired", err: appmcp.ErrPlanExpired, wantStatus: http.StatusConflict, wantCode: "plan_expired"},
		{name: "external readonly", err: appmcp.ErrExternalReadonly, wantStatus: http.StatusConflict, wantCode: "mcp_external_readonly"},
		{name: "not adopted", err: appmcp.ErrNotManaged, wantStatus: http.StatusConflict, wantCode: "mcp_not_adopted"},
		{name: "missing secret", err: appmcp.ErrMissingSecret, wantStatus: http.StatusConflict, wantCode: "missing_secret"},
		{name: "opencode jsonc", err: appmcp.ErrOpenCodeJSONC, wantStatus: http.StatusConflict, wantCode: "opencode_jsonc_migration_required"},
		{name: "backup required", err: appmcp.ErrBackupRequired, wantStatus: http.StatusBadRequest, wantCode: "backup_required"},
		{name: "plan conflict", err: appmcp.ErrPlanCannotApply, wantStatus: http.StatusConflict, wantCode: "plan_conflict"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeMCPService{
				planResp: domain.Plan{ID: "mcp-plan-1", Kind: domain.PlanKindMCPAdopt, MCPServerID: "rea"},
				applyErr: tc.err,
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/plans/mcp-plan-1/apply", nil)
			newMCPRouter(svc).ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != tc.wantCode {
				t.Fatalf("code=%q want=%q body=%s", code, tc.wantCode, rec.Body.String())
			}
		})
	}
}
