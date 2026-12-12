package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appplugins "github.com/oliver556/skill-king/internal/app/plugins"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
)

type pluginServiceStub struct {
	snapshot   appplugins.Snapshot
	plugin     appplugins.Plugin
	plan       domain.Plan
	operations []domain.Operation
	applied    bool
	applyErr   error
}

func (stub *pluginServiceStub) List(context.Context) (appplugins.Snapshot, error) {
	return stub.snapshot, nil
}
func (stub *pluginServiceStub) Scan(context.Context) (appplugins.Snapshot, error) {
	return stub.snapshot, nil
}
func (stub *pluginServiceStub) Get(context.Context, string) (appplugins.Plugin, error) {
	return stub.plugin, nil
}
func (stub *pluginServiceStub) CreatePlan(_ context.Context, request appplugins.PlanRequest) (domain.Plan, error) {
	stub.plan.PluginID = request.PluginID
	stub.plan.Kind = request.Kind
	return stub.plan, nil
}
func (stub *pluginServiceStub) GetPlan(string) (domain.Plan, error) { return stub.plan, nil }
func (stub *pluginServiceStub) ApplyPlan(context.Context, string) (appplugins.ApplyResult, error) {
	stub.applied = true
	completed := time.Now()
	result := appplugins.ApplyResult{Operation: domain.Operation{
		ID: "operation-1", PlanID: stub.plan.ID, PluginID: stub.plan.PluginID,
		Kind: stub.plan.Kind, Status: domain.OperationStatusSucceeded, CompletedAt: &completed,
	}}
	return result, stub.applyErr
}

func TestPluginApplyReportsRunningCodexDesktop(t *testing.T) {
	stub := pluginHTTPStub()
	stub.applyErr = pluginadapter.ErrCodexDesktopRunning
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/plans/plugin-plan/apply", nil)
	NewRouterWithPluginService("", stub).ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), `"code":"plugin_host_running"`) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
func (stub *pluginServiceStub) ListOperations(context.Context) ([]domain.Operation, error) {
	return stub.operations, nil
}

func TestPluginListRouteReturnsRealSnapshot(t *testing.T) {
	stub := pluginHTTPStub()
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/plugins", nil)
	NewRouterWithPluginService("", stub).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var payload appplugins.Snapshot
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Plugins) != 1 || payload.Plugins[0].Name != "demo" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestPluginLifecyclePlanRoutesUseExpectedHash(t *testing.T) {
	for action, kind := range map[string]domain.PlanKind{
		"enable":    domain.PlanKindPluginEnable,
		"disable":   domain.PlanKindPluginDisable,
		"update":    domain.PlanKindPluginUpdate,
		"uninstall": domain.PlanKindPluginUninstall,
	} {
		stub := pluginHTTPStub()
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/plugins/codex:community:demo/plans/"+action, strings.NewReader(`{"expectedContentHash":"sha256:demo"}`))
		request.Header.Set("Content-Type", "application/json")
		NewRouterWithPluginService("", stub).ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("%s status = %d, body = %s", action, response.Code, response.Body.String())
		}
		if stub.plan.PluginID != "codex:community:demo" || stub.plan.Kind != kind {
			t.Fatalf("%s plan = %+v", action, stub.plan)
		}
		if strings.Contains(response.Body.String(), `"skillId"`) || !strings.Contains(response.Body.String(), `"pluginId":"codex:community:demo"`) {
			t.Fatalf("%s Plugin Plan identity = %s", action, response.Body.String())
		}
	}
}

func TestPluginOperationResponseOmitsEmptySkillID(t *testing.T) {
	stub := pluginHTTPStub()
	stub.operations = []domain.Operation{{
		ID: "operation-1", PlanID: "plugin-plan", PluginID: stub.plugin.ID,
		Kind: domain.PlanKindPluginEnable, Status: domain.OperationStatusSucceeded,
		StartedAt: time.Now(), Events: []domain.OperationEvent{},
	}}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/plugin-operations", nil)
	NewRouterWithPluginService("", stub).ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), `"skillId"`) || !strings.Contains(response.Body.String(), `"pluginId":"codex:community:demo"`) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestSharedApplyRouteDispatchesPluginPlan(t *testing.T) {
	stub := pluginHTTPStub()
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/plans/plugin-plan/apply", nil)
	NewRouterWithPluginService("", stub).ServeHTTP(response, request)
	if response.Code != http.StatusOK || !stub.applied {
		t.Fatalf("status = %d, applied = %t, body = %s", response.Code, stub.applied, response.Body.String())
	}
}

func pluginHTTPStub() *pluginServiceStub {
	plugin := appplugins.Plugin{
		ID: "codex:community:demo", Selector: "demo@community", Name: "demo", InstalledVersion: "1.0.0",
		ContentHash: "sha256:demo", Components: []domain.PluginComponent{}, Diagnostics: []appplugins.Diagnostic{},
	}
	plan := domain.Plan{
		ID: "plugin-plan", PluginID: plugin.ID, Kind: domain.PlanKindPluginEnable,
		Status: domain.PlanStatusDraft, Risks: []string{}, Conflicts: []domain.PlanConflict{},
		Actions: []domain.PlanAction{}, CanApply: true, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute),
	}
	return &pluginServiceStub{
		snapshot: appplugins.Snapshot{Plugins: []appplugins.Plugin{plugin}, Diagnostics: []appplugins.Diagnostic{}},
		plugin:   plugin, plan: plan,
	}
}
