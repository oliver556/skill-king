// TC-005, TC-006: 首页全资产真实聚合统计与单模块异常降级隔离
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
	"time"

	"github.com/oliver556/skill-king/internal/aitool"
	appcommands "github.com/oliver556/skill-king/internal/app/commands"
	apphooks "github.com/oliver556/skill-king/internal/app/hooks"
	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
	appplugins "github.com/oliver556/skill-king/internal/app/plugins"
	apprules "github.com/oliver556/skill-king/internal/app/rules"
	apptools "github.com/oliver556/skill-king/internal/app/tools"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/store"
	"github.com/oliver556/skill-king/internal/httpserver/openapi"
	"github.com/oliver556/skill-king/internal/version"
)

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouter("").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var got struct {
		OK          bool   `json:"ok"`
		Version     string `json:"version"`
		Service     string `json:"service"`
		APIRevision int    `json:"apiRevision"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Version != version.Version || got.Service != "skill-king" || got.APIRevision != 3 {
		t.Fatalf("health response = %#v", got)
	}
}

func TestOverview(t *testing.T) {
	var got openapi.OverviewResponse

	recorder := httptest.NewRecorder()
	NewRouter("").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	zeroCounts := openapi.AssetSummary{}
	if got.Summary.Skills != zeroCounts || got.Summary.SlashCommands != zeroCounts || got.Summary.McpServers != zeroCounts {
		t.Errorf("summary counts = %#v, want zero counts", got.Summary)
	}
	if got.Summary.Plugins == nil || *got.Summary.Plugins != zeroCounts {
		t.Errorf("summary.plugins = %#v, want zero counts", got.Summary.Plugins)
	}
	if got.Summary.Rules == nil || *got.Summary.Rules != zeroCounts {
		t.Errorf("summary.rules = %#v, want zero counts", got.Summary.Rules)
	}
	if got.Summary.Hooks == nil || *got.Summary.Hooks != zeroCounts {
		t.Errorf("summary.hooks = %#v, want zero counts", got.Summary.Hooks)
	}
	if got.Summary.HarnessRoots != 3 {
		t.Errorf("HarnessRoots = %d, want 3", got.Summary.HarnessRoots)
	}
	queueKinds := make([]string, len(got.Queues))
	for i, queue := range got.Queues {
		queueKinds[i] = string(queue.Kind)
		if queue.Count != 0 || queue.Route == "" || queue.Description == nil || *queue.Description == "" {
			t.Errorf("queue[%d] = %#v", i, queue)
		}
	}
	if want := []string{"skill", "slash_command", "mcp", "hook", "rule", "plugin", "tool"}; !reflect.DeepEqual(queueKinds, want) {
		t.Errorf("queue kinds = %#v, want %#v", queueKinds, want)
	}
	harnessIDs := make([]string, len(got.Harnesses))
	harnessDetected := make([]bool, len(got.Harnesses))
	for i, harness := range got.Harnesses {
		harnessIDs[i] = harness.Id
		harnessDetected[i] = harness.Detected
		if !harness.Enabled {
			t.Errorf("harness[%d] enabled = false", i)
		}
	}
	if want := []string{"codex", "claude_code", "cursor"}; !reflect.DeepEqual(harnessIDs, want) {
		t.Errorf("harness IDs = %#v, want %#v", harnessIDs, want)
	}
	if want := []bool{true, false, false}; !reflect.DeepEqual(harnessDetected, want) {
		t.Errorf("harness detection = %#v, want %#v", harnessDetected, want)
	}
	if got.ServiceStatus == nil {
		t.Fatalf("serviceStatus is nil")
	}
	if !got.ServiceStatus.Running || got.ServiceStatus.Version != version.Version || !got.ServiceStatus.InventoryHealthy {
		t.Errorf("serviceStatus = %#v", got.ServiceStatus)
	}
	if got.ServiceStatus.RecentScanAt == nil || got.ServiceStatus.RecentScanAt.IsZero() {
		t.Errorf("serviceStatus.recentScanAt = %#v, want non-zero timestamp", got.ServiceStatus.RecentScanAt)
	}
}

func TestOverviewAggregatesAllServices(t *testing.T) {
	scanTime := time.Date(2026, 7, 17, 14, 32, 0, 0, time.UTC)
	skillSvc := newHTTPFixtureService(t)
	toolSvc := &overviewStubToolService{
		list: apptools.ToolList{
			Tools: []domain.ToolSnapshot{
				{
					Definition:   domain.ToolDefinition{ID: domain.ToolCodex, Name: "Codex CLI"},
					InstallState: domain.ToolInstallInstalled,
					UpdateState:  domain.ToolUpdateUpToDate,
					DetectedAt:   scanTime,
				},
				{
					Definition:   domain.ToolDefinition{ID: domain.ToolClaudeCode, Name: "Claude Code CLI"},
					InstallState: domain.ToolInstallInstalled,
					UpdateState:  domain.ToolUpdateAvailable,
					DetectedAt:   scanTime.Add(2 * time.Minute),
				},
				{
					Definition:   domain.ToolDefinition{ID: domain.ToolCursor, Name: "Cursor"},
					InstallState: domain.ToolInstallNotInstalled,
					UpdateState:  domain.ToolUpdateUnknown,
				},
			},
			Summary: apptools.Summary{Detected: 2, UpdatesAvailable: 1, NotInstalled: 1},
		},
	}
	pluginSvc := &overviewStubPluginService{
		snapshot: appplugins.Snapshot{
			ScannedAt: scanTime.Add(1 * time.Minute),
			Plugins: []appplugins.Plugin{
				{
					ID:                "p1",
					InstallationState: domain.PluginInstallationInstalled,
					EnabledState:      domain.PluginEnabled,
					UpdateState:       domain.PluginUpdateAvailable,
					HealthState:       domain.PluginHealthHealthy,
				},
				{
					ID:                "p2",
					InstallationState: domain.PluginInstallationInstalled,
					EnabledState:      domain.PluginEnabled,
					UpdateState:       domain.PluginUpdateCurrent,
					HealthState:       domain.PluginHealthHealthy,
				},
				{
					ID:                "p3",
					InstallationState: domain.PluginInstallationInstalled,
					EnabledState:      domain.PluginDisabled,
					UpdateState:       domain.PluginUpdateCurrent,
					HealthState:       domain.PluginHealthBroken,
				},
			},
		},
	}
	mcpSvc := &overviewStubMCPService{
		list: appmcp.MCPListResponse{
			Summary: appmcp.MCPSummary{Total: 4, Healthy: 3, Issues: 1},
		},
	}
	cmdSvc := &overviewStubCommandsService{
		list: appcommands.CommandsListResponse{
			Summary: appcommands.CommandsSummary{Total: 5, Synced: 3, Drifted: 2},
		},
	}
	hooksSvc := &overviewStubHooksService{
		list: apphooks.HooksListResponse{
			Summary: apphooks.HooksSummary{Total: 6, Healthy: 4, Zombie: 2, Disabled: 0},
		},
	}
	rulesSvc := &overviewStubRulesService{
		snapshot: apprules.RulesSnapshot{
			Rules: []apprules.RuleItem{
				{ID: "r1", Title: "Global Style", Targets: map[string]bool{"codex": true, "claude": true}},
				{ID: "r2", Title: "Security", Targets: map[string]bool{"codex": true}},
				{ID: "r3", Title: "Disabled", Targets: map[string]bool{"codex": false}},
			},
			Targets: []apprules.RuleTargetStatus{
				{ID: "codex", Status: "synced", NeedsSync: false},
				{ID: "claude", Status: "drift", NeedsSync: true},
				{ID: "cursor", Status: "unmanaged", NeedsSync: false},
			},
		},
	}

	router := newRouterWithAllServicesAndGovernanceAndAddr(
		"",
		skillSvc,
		toolSvc,
		nil,
		nil,
		nil,
		pluginSvc,
		rulesSvc,
		mcpSvc,
		hooksSvc,
		cmdSvc,
		"127.0.0.1:16888",
	)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", recorder.Code, recorder.Body.String())
	}

	var got openapi.OverviewResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode overview: %v", err)
	}

	if got.Summary.Skills != (openapi.AssetSummary{Total: 2, InUse: 1, NeedsReview: 1}) {
		t.Errorf("skills = %#v, want {2 1 1}", got.Summary.Skills)
	}
	if got.Summary.SlashCommands != (openapi.AssetSummary{Total: 5, InUse: 3, NeedsReview: 2}) {
		t.Errorf("slashCommands = %#v, want {5 3 2}", got.Summary.SlashCommands)
	}
	if got.Summary.McpServers != (openapi.AssetSummary{Total: 4, InUse: 3, NeedsReview: 1}) {
		t.Errorf("mcpServers = %#v, want {4 3 1}", got.Summary.McpServers)
	}
	if got.Summary.HarnessRoots != 2 {
		t.Errorf("harnessRoots = %d, want 2", got.Summary.HarnessRoots)
	}
	if got.Summary.Plugins == nil || *got.Summary.Plugins != (openapi.AssetSummary{Total: 3, InUse: 2, NeedsReview: 2}) {
		t.Errorf("plugins = %#v, want {3 2 2}", got.Summary.Plugins)
	}
	if got.Summary.Rules == nil || *got.Summary.Rules != (openapi.AssetSummary{Total: 3, InUse: 2, NeedsReview: 2}) {
		t.Errorf("rules = %#v, want {3 2 2}", got.Summary.Rules)
	}
	if got.Summary.Hooks == nil || *got.Summary.Hooks != (openapi.AssetSummary{Total: 6, InUse: 4, NeedsReview: 2}) {
		t.Errorf("hooks = %#v, want {6 4 2}", got.Summary.Hooks)
	}

	queueCountByKind := map[openapi.QueueSummaryKind]int{}
	for _, q := range got.Queues {
		queueCountByKind[q.Kind] = q.Count
	}
	wantQueues := map[openapi.QueueSummaryKind]int{
		openapi.QueueSummaryKindSkill:        1,
		openapi.QueueSummaryKindSlashCommand: 2,
		openapi.QueueSummaryKindMcp:          1,
		openapi.QueueSummaryKindHook:         2,
		openapi.QueueSummaryKindRule:         2,
		openapi.QueueSummaryKindPlugin:       2,
		openapi.QueueSummaryKindTool:         1,
	}
	if !reflect.DeepEqual(queueCountByKind, wantQueues) {
		t.Errorf("queue counts = %#v, want %#v", queueCountByKind, wantQueues)
	}

	if got.ServiceStatus == nil {
		t.Fatal("serviceStatus is nil")
	}
	if !got.ServiceStatus.Running || !got.ServiceStatus.InventoryHealthy {
		t.Errorf("serviceStatus health = %#v", got.ServiceStatus)
	}
	if got.ServiceStatus.Address == nil || *got.ServiceStatus.Address != "http://127.0.0.1:16888" {
		t.Errorf("serviceStatus.address = %v, want http://127.0.0.1:16888", got.ServiceStatus.Address)
	}
	if got.ServiceStatus.Port == nil || *got.ServiceStatus.Port != 16888 {
		t.Errorf("serviceStatus.port = %v, want 16888", got.ServiceStatus.Port)
	}
	if got.ServiceStatus.DegradedModules == nil || len(*got.ServiceStatus.DegradedModules) != 0 {
		t.Errorf("serviceStatus.degradedModules = %#v, want empty slice", got.ServiceStatus.DegradedModules)
	}
}

func TestOverviewDegradesGracefullyWhenSingleServiceFails(t *testing.T) {
	router := newRouterWithAllServicesAndGovernance(
		"",
		newHTTPFixtureService(t),
		&overviewStubToolService{listErr: errors.New("tool probe timeout")},
		nil,
		nil,
		nil,
		&overviewStubPluginService{listErr: errors.New("plugin store locked")},
		&overviewStubRulesService{snapErr: errors.New("rules read error")},
		&overviewStubMCPService{listErr: errors.New("mcp config malformed")},
		&overviewStubHooksService{
			list: apphooks.HooksListResponse{
				Summary: apphooks.HooksSummary{Total: 3, Healthy: 2, Zombie: 1},
			},
		},
		&overviewStubCommandsService{
			list: appcommands.CommandsListResponse{
				Summary: appcommands.CommandsSummary{Total: 2, Synced: 2, Drifted: 0},
			},
		},
	)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 on partial failure: %s", recorder.Code, recorder.Body.String())
	}

	var got openapi.OverviewResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode overview: %v", err)
	}

	// Healthy modules keep their real counts.
	if got.Summary.Skills != (openapi.AssetSummary{Total: 2, InUse: 1, NeedsReview: 1}) {
		t.Errorf("skills = %#v, want {2 1 1}", got.Summary.Skills)
	}
	if got.Summary.SlashCommands != (openapi.AssetSummary{Total: 2, InUse: 2, NeedsReview: 0}) {
		t.Errorf("slashCommands = %#v, want {2 2 0}", got.Summary.SlashCommands)
	}
	if got.Summary.Hooks == nil || *got.Summary.Hooks != (openapi.AssetSummary{Total: 3, InUse: 2, NeedsReview: 1}) {
		t.Errorf("hooks = %#v, want {3 2 1}", got.Summary.Hooks)
	}

	// Failed modules degrade to zero cleanly without failing the response.
	if got.Summary.McpServers != (openapi.AssetSummary{}) {
		t.Errorf("mcpServers = %#v, want zero", got.Summary.McpServers)
	}
	if got.Summary.Plugins == nil || *got.Summary.Plugins != (openapi.AssetSummary{}) {
		t.Errorf("plugins = %#v, want zero", got.Summary.Plugins)
	}
	if got.Summary.Rules == nil || *got.Summary.Rules != (openapi.AssetSummary{}) {
		t.Errorf("rules = %#v, want zero", got.Summary.Rules)
	}
	if got.Summary.HarnessRoots != 3 {
		t.Errorf("harnessRoots fallback = %d, want 3", got.Summary.HarnessRoots)
	}

	if got.ServiceStatus == nil {
		t.Fatal("serviceStatus is nil")
	}
	if !got.ServiceStatus.Running {
		t.Errorf("serviceStatus.running = false, want true")
	}
	if got.ServiceStatus.InventoryHealthy {
		t.Errorf("serviceStatus.inventoryHealthy = true, want false when modules degraded")
	}
	wantDegraded := []string{"tools", "mcp", "plugins", "rules"}
	if got.ServiceStatus.DegradedModules == nil || !reflect.DeepEqual(*got.ServiceStatus.DegradedModules, wantDegraded) {
		t.Errorf("serviceStatus.degradedModules = %#v, want %#v", got.ServiceStatus.DegradedModules, wantDegraded)
	}
}

type overviewStubToolService struct {
	list    apptools.ToolList
	listErr error
}

func (s *overviewStubToolService) List(context.Context) (apptools.ToolList, error) {
	return s.list, s.listErr
}
func (s *overviewStubToolService) Get(context.Context, domain.ToolID) (domain.ToolSnapshot, error) {
	return domain.ToolSnapshot{}, nil
}
func (s *overviewStubToolService) Scan(context.Context, bool) (apptools.ToolList, error) {
	return s.list, s.listErr
}
func (s *overviewStubToolService) GetSettings(context.Context) domain.ToolSettingsView {
	return domain.ToolSettingsView{}
}
func (s *overviewStubToolService) UpdateSettings(context.Context, domain.ToolSettings) (domain.ToolSettingsView, error) {
	return domain.ToolSettingsView{}, nil
}
func (s *overviewStubToolService) StartAction(context.Context, domain.ToolID, domain.ToolAction, aitool.ActionRequest, string) (domain.ToolOperation, error) {
	return domain.ToolOperation{}, nil
}
func (s *overviewStubToolService) GetOperation(string) (domain.ToolOperation, error) {
	return domain.ToolOperation{}, nil
}
func (s *overviewStubToolService) ListOperations() []domain.ToolOperation { return nil }
func (s *overviewStubToolService) SubscribeOperation(context.Context, string) (<-chan apptools.OperationStreamEvent, error) {
	return nil, nil
}

type overviewStubPluginService struct {
	snapshot appplugins.Snapshot
	listErr  error
}

func (s *overviewStubPluginService) List(context.Context) (appplugins.Snapshot, error) {
	return s.snapshot, s.listErr
}
func (s *overviewStubPluginService) Scan(context.Context) (appplugins.Snapshot, error) {
	return s.snapshot, s.listErr
}
func (s *overviewStubPluginService) Get(context.Context, string) (appplugins.Plugin, error) {
	return appplugins.Plugin{}, nil
}
func (s *overviewStubPluginService) CreatePlan(context.Context, appplugins.PlanRequest) (domain.Plan, error) {
	return domain.Plan{}, nil
}
func (s *overviewStubPluginService) GetPlan(string) (domain.Plan, error) { return domain.Plan{}, nil }
func (s *overviewStubPluginService) ApplyPlan(context.Context, string) (appplugins.ApplyResult, error) {
	return appplugins.ApplyResult{}, nil
}
func (s *overviewStubPluginService) ListOperations(context.Context) ([]domain.Operation, error) {
	return nil, nil
}

type overviewStubMCPService struct {
	list    appmcp.MCPListResponse
	listErr error
}

func (s *overviewStubMCPService) List(context.Context) (appmcp.MCPListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubMCPService) Scan(context.Context) (appmcp.MCPListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubMCPService) Get(context.Context, string) (appmcp.MCPServerItem, error) {
	return appmcp.MCPServerItem{}, appmcp.ErrServerNotFound
}
func (s *overviewStubMCPService) CreateAdoptPlan(context.Context, string, appmcp.AdoptPlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateUpsertPlan(context.Context, appmcp.UpsertServerRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateBindPlan(context.Context, string, appmcp.BindPlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateUnbindPlan(context.Context, string, appmcp.UnbindPlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateSyncPlan(context.Context, string, appmcp.SyncPlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateFixPlan(context.Context, string, appmcp.FixPlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) CreateDeletePlan(context.Context, string, appmcp.DeletePlanRequest) (domain.Plan, error) {
	return domain.Plan{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) GetPlan(string) (domain.Plan, error) {
	return domain.Plan{}, store.ErrPlanNotFound
}
func (s *overviewStubMCPService) ApplyPlan(context.Context, string) (appmcp.ApplyResult, error) {
	return appmcp.ApplyResult{}, appmcp.ErrPlanUnavailable
}
func (s *overviewStubMCPService) ProbeServer(context.Context, string, appmcp.MCPProbeRequest) (appmcp.MCPProbeResult, error) {
	return appmcp.MCPProbeResult{}, appmcp.ErrServerNotFound
}
func (s *overviewStubMCPService) ListSecrets(context.Context) (appmcp.MCPSecretListResponse, error) {
	return appmcp.MCPSecretListResponse{}, nil
}
func (s *overviewStubMCPService) PutSecret(context.Context, string, appmcp.PutMCPSecretRequest) (appmcp.MCPSecretMeta, error) {
	return appmcp.MCPSecretMeta{}, nil
}
func (s *overviewStubMCPService) DeleteSecret(context.Context, string) (appmcp.DeleteMCPSecretResponse, error) {
	return appmcp.DeleteMCPSecretResponse{}, nil
}
func (s *overviewStubMCPService) FixIssue(context.Context, string, string) (appmcp.MCPListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubMCPService) UpsertServer(context.Context, appmcp.UpsertServerRequest) (appmcp.MCPListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubMCPService) DeleteServer(context.Context, string, bool) (appmcp.MCPListResponse, error) {
	return s.list, s.listErr
}

type overviewStubCommandsService struct {
	list    appcommands.CommandsListResponse
	listErr error
}

func (s *overviewStubCommandsService) List(context.Context) (appcommands.CommandsListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubCommandsService) Save(context.Context, appcommands.SaveCommandRequest) (appcommands.CommandsListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubCommandsService) Delete(context.Context, string) (appcommands.CommandsListResponse, error) {
	return s.list, s.listErr
}

type overviewStubHooksService struct {
	list    apphooks.HooksListResponse
	listErr error
}

func (s *overviewStubHooksService) List(context.Context) (apphooks.HooksListResponse, error) {
	return s.list, s.listErr
}
func (s *overviewStubHooksService) Clean(context.Context, []string, bool) (apphooks.CleanResult, error) {
	return apphooks.CleanResult{}, nil
}

type overviewStubRulesService struct {
	snapshot apprules.RulesSnapshot
	snapErr  error
}

func (s *overviewStubRulesService) Snapshot(context.Context) (apprules.RulesSnapshot, error) {
	return s.snapshot, s.snapErr
}
func (s *overviewStubRulesService) SaveRule(context.Context, apprules.RuleItem) (apprules.RuleItem, error) {
	return apprules.RuleItem{}, nil
}
func (s *overviewStubRulesService) DeleteRule(context.Context, string) error { return nil }
func (s *overviewStubRulesService) ReorderRules(context.Context, string, []string) (apprules.RulesSnapshot, error) {
	return s.snapshot, s.snapErr
}
func (s *overviewStubRulesService) ReorderTargetRules(context.Context, string, []string) (apprules.RulesSnapshot, error) {
	return s.snapshot, s.snapErr
}
func (s *overviewStubRulesService) AdoptBlocks(context.Context, string, []apprules.AdoptDecision) (apprules.RulesSnapshot, error) {
	return s.snapshot, s.snapErr
}
func (s *overviewStubRulesService) PreviewDiff(context.Context, string) (apprules.TargetDiffPreview, error) {
	return apprules.TargetDiffPreview{}, nil
}
func (s *overviewStubRulesService) SyncTargets(context.Context, []string) (apprules.SyncResult, error) {
	return apprules.SyncResult{}, nil
}

func TestStaticFilesAndSPAFallback(t *testing.T) {
	dist := t.TempDir()
	index := "<!doctype html><title>skill-king app</title>"
	asset := "console.log('skill-king')"
	writeTestFile(t, filepath.Join(dist, "index.html"), index)
	writeTestFile(t, filepath.Join(dist, "assets", "app.js"), asset)
	router := NewRouter(dist)

	t.Run("serves existing asset", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(recorder.Body.String()); got != asset {
			t.Fatalf("body = %q, want %q", got, asset)
		}
	})

	t.Run("falls back to index for client route", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/skills/example", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(recorder.Body.String()); got != index {
			t.Fatalf("body = %q, want index document", got)
		}
	})

	t.Run("does not use SPA fallback for unknown API", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
		var got struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.Error.Code != "not_found" {
			t.Fatalf("error code = %q, want not_found", got.Error.Code)
		}
	})
}

func TestMissingFrontendResponse(t *testing.T) {
	missingDist := filepath.Join(t.TempDir(), "missing-dist")
	recorder := httptest.NewRecorder()
	NewRouter(missingDist).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if got := recorder.Body.String(); !strings.Contains(got, "Frontend build missing.") {
		t.Fatalf("body does not explain missing frontend: %q", got)
	}
}

func writeTestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}
