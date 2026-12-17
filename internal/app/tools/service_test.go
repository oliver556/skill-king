package tools

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/aitool"
	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

type fakeAdapter struct {
	definition        domain.ToolDefinition
	snapshot          domain.ToolSnapshot
	err               error
	panicValue        any
	requiresElevation bool
}

func (f *fakeAdapter) Definition() domain.ToolDefinition { return f.definition }
func (f *fakeAdapter) Detect(context.Context) (domain.ToolSnapshot, error) {
	if f.panicValue != nil {
		panic(f.panicValue)
	}
	return f.snapshot, f.err
}
func (f *fakeAdapter) ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error) {
	return domain.ToolVersionResult{Version: "2.0.0", CheckedAt: time.Now()}, nil
}
func (f *fakeAdapter) BuildPlan(_ context.Context, action domain.ToolAction, _ aitool.ActionRequest, snapshot domain.ToolSnapshot) (domain.ToolPlan, error) {
	return domain.ToolPlan{ID: "plan-1", ToolID: f.definition.ID, Action: action, Status: domain.ToolPlanDraft, BeforeSnapshot: snapshot, Commands: []domain.ToolCommandSpec{{Executable: "/bin/true", TimeoutSeconds: 1, RequiresElevation: f.requiresElevation}}, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}, nil
}
func (f *fakeAdapter) Verify(context.Context, domain.ToolPlan) (domain.ToolSnapshot, error) {
	return f.snapshot, nil
}

type fakeRunner struct{ err error }

func (f fakeRunner) Run(context.Context, domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	return appruntime.CommandResult{}, f.err
}

type blockingStreamingRunner struct {
	release chan struct{}
}

type blockingStreamingBroker struct {
	release chan struct{}
}

func (f *blockingStreamingBroker) Run(_ context.Context, _ domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	<-f.release
	return appruntime.CommandResult{Stdout: "authorized output\n"}, nil
}

func (f *blockingStreamingBroker) RunStreaming(_ context.Context, _ domain.ToolCommandSpec, emit func(appruntime.OutputChunk)) (appruntime.CommandResult, error) {
	emit(appruntime.OutputChunk{Stream: appruntime.OutputStdout, Data: "authorized output\n"})
	<-f.release
	return appruntime.CommandResult{Stdout: "authorized output\n"}, nil
}

func (f *blockingStreamingRunner) Run(context.Context, domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	return appruntime.CommandResult{}, nil
}

func (f *blockingStreamingRunner) RunStreaming(_ context.Context, _ domain.ToolCommandSpec, emit func(appruntime.OutputChunk)) (appruntime.CommandResult, error) {
	<-f.release
	emit(appruntime.OutputChunk{Stream: appruntime.OutputStdout, Data: "download 50%\n"})
	return appruntime.CommandResult{Stdout: "download 50%\n"}, nil
}

func TestScanKeepsSuccessfulToolsWhenOneFails(t *testing.T) {
	codex := &fakeAdapter{definition: domain.ToolDefinition{ID: domain.ToolCodex}, snapshot: domain.ToolSnapshot{Definition: domain.ToolDefinition{ID: domain.ToolCodex}, InstallState: domain.ToolInstallInstalled}}
	claude := &fakeAdapter{definition: domain.ToolDefinition{ID: domain.ToolClaudeCode}, err: errors.New("broken")}
	service := NewService(aitool.NewRegistryWithAdapters(codex, claude), fakeRunner{})
	list, err := service.Scan(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 2 || list.Tools[0].InstallState != domain.ToolInstallInstalled || list.Tools[1].HealthState != domain.ToolHealthDetectionFailed {
		t.Fatalf("list = %#v", list)
	}
}

func TestListScansWhenNewToolMissingFromSnapshots(t *testing.T) {
	codexDef := domain.ToolDefinition{ID: domain.ToolCodex, Name: "Codex CLI", Kind: domain.ToolKindCLI}
	agDef := domain.ToolDefinition{ID: domain.ToolAntigravity, Name: "Antigravity", Kind: domain.ToolKindDesktopApp}
	codex := &fakeAdapter{definition: codexDef, snapshot: domain.ToolSnapshot{Definition: codexDef, InstallState: domain.ToolInstallInstalled, HealthState: domain.ToolHealthHealthy}}
	ag := &fakeAdapter{definition: agDef, snapshot: domain.ToolSnapshot{Definition: agDef, InstallState: domain.ToolInstallInstalled, HealthState: domain.ToolHealthHealthy, ExecutablePath: "/Applications/Antigravity.app"}}

	service := NewService(aitool.NewRegistryWithAdapters(codex, ag), fakeRunner{})
	service.snapshots[domain.ToolCodex] = codex.snapshot

	list, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 2 || list.Tools[1].Definition.Name != "Antigravity" || list.Tools[1].InstallState != domain.ToolInstallInstalled {
		t.Fatalf("list = %#v", list)
	}
}

func TestScanRecoversAdapterPanic(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex}
	service := NewService(aitool.NewRegistryWithAdapters(&fakeAdapter{definition: definition, panicValue: "boom"}), fakeRunner{})

	list, err := service.Scan(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 1 || list.Tools[0].HealthState != domain.ToolHealthDetectionFailed {
		t.Fatalf("list = %#v", list)
	}
	if len(list.Tools[0].Diagnostics) != 1 || list.Tools[0].Diagnostics[0].Code != "detection_panic" {
		t.Fatalf("diagnostics = %#v", list.Tools[0].Diagnostics)
	}
}

func TestStartActionCompletesOperation(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex, ManagementMode: domain.ToolManagementFull}
	adapter := &fakeAdapter{definition: definition, snapshot: domain.ToolSnapshot{Definition: definition, InstallState: domain.ToolInstallInstalled}}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), fakeRunner{})
	if _, err := service.Scan(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	op, err := service.StartAction(context.Background(), domain.ToolCodex, domain.ToolActionUpdate, aitool.ActionRequest{Version: "stable"}, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		current, getErr := service.GetOperation(op.ID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if current.Status == domain.ToolOperationSucceeded {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("operation did not complete")
}

func TestOperationOutputStreamsWithoutReplay(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex, ManagementMode: domain.ToolManagementFull}
	adapter := &fakeAdapter{definition: definition, snapshot: domain.ToolSnapshot{Definition: definition, InstallState: domain.ToolInstallInstalled}}
	runner := &blockingStreamingRunner{release: make(chan struct{})}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), runner)
	if _, err := service.Scan(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	op, err := service.StartAction(context.Background(), domain.ToolCodex, domain.ToolActionUpdate, aitool.ActionRequest{Version: "stable"}, "stream-key")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := service.SubscribeOperation(ctx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	close(runner.release)

	deadline := time.After(time.Second)
	foundOutput := false
	for !foundOutput {
		select {
		case event := <-events:
			foundOutput = event.Type == OperationStreamOutput && event.Stream == appruntime.OutputStdout && event.Data == "download 50%\n"
		case <-deadline:
			t.Fatal("timed out waiting for operation output")
		}
	}
	for {
		current, getErr := service.GetOperation(op.ID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if !current.Status.Active() {
			break
		}
		time.Sleep(time.Millisecond)
	}

	replayCtx, replayCancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer replayCancel()
	replay, err := service.SubscribeOperation(replayCtx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case event := <-replay:
		t.Fatalf("closed output was replayed: %#v", event)
	case <-replayCtx.Done():
	}
}

func TestActiveOperationBuffersEarlyEventsForLateSubscriber(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex, ManagementMode: domain.ToolManagementFull}
	adapter := &fakeAdapter{definition: definition, snapshot: domain.ToolSnapshot{Definition: definition, InstallState: domain.ToolInstallInstalled}}
	runner := &blockingStreamingRunner{release: make(chan struct{})}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), runner)
	if _, err := service.Scan(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	op, err := service.StartAction(context.Background(), domain.ToolCodex, domain.ToolActionUpdate, aitool.ActionRequest{Version: "stable"}, "early-buffer-key")
	if err != nil {
		t.Fatal(err)
	}
	// Wait until execute() has started running and emitted the command echo before subscribing.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		current, getErr := service.GetOperation(op.ID)
		if getErr == nil && current.Status == domain.ToolOperationRunning {
			break
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := service.SubscribeOperation(ctx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer close(runner.release)

	sawRunning := false
	timeout := time.After(time.Second)
	for !sawRunning {
		select {
		case event := <-events:
			if event.Type == OperationStreamStatus && event.Status == domain.ToolOperationRunning {
				sawRunning = true
			}
		case <-timeout:
			t.Fatal("late subscriber missed buffered active operation events")
		}
	}
}

func TestElevatedOperationStreamsBeforeCommandCompletes(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex, ManagementMode: domain.ToolManagementFull}
	adapter := &fakeAdapter{definition: definition, snapshot: domain.ToolSnapshot{Definition: definition, InstallState: domain.ToolInstallInstalled}, requiresElevation: true}
	broker := &blockingStreamingBroker{release: make(chan struct{})}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), fakeRunner{})
	service.broker = broker
	if _, err := service.Scan(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	op, err := service.StartAction(context.Background(), domain.ToolCodex, domain.ToolActionRepair, aitool.ActionRequest{Version: "stable"}, "elevated-stream-key")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := service.SubscribeOperation(ctx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer close(broker.release)
	deadline := time.After(100 * time.Millisecond)
	for {
		select {
		case event := <-events:
			if event.Type == OperationStreamOutput {
				if event.Data != "authorized output\n" {
					t.Fatalf("event = %#v", event)
				}
				return
			}
		case <-deadline:
			t.Fatal("elevated output was not streamed before command completion")
		}
	}
}

type fallbackTestAdapter struct {
	definition domain.ToolDefinition
	mu         sync.Mutex
	requests   []aitool.ActionRequest
	verifyRuns int
}

func (f *fallbackTestAdapter) Definition() domain.ToolDefinition { return f.definition }
func (f *fallbackTestAdapter) Detect(context.Context) (domain.ToolSnapshot, error) {
	return domain.ToolSnapshot{
		Definition:     f.definition,
		InstallState:   domain.ToolInstallInstalled,
		HealthState:    domain.ToolHealthHealthy,
		InstallChannel: domain.ToolChannelNPM,
		CurrentVersion: "0.144.5",
	}, nil
}
func (f *fallbackTestAdapter) ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error) {
	return domain.ToolVersionResult{Version: "0.178.0", CheckedAt: time.Now()}, nil
}
func (f *fallbackTestAdapter) BuildPlan(_ context.Context, action domain.ToolAction, req aitool.ActionRequest, snapshot domain.ToolSnapshot) (domain.ToolPlan, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	f.mu.Unlock()
	reg := "https://registry.npmmirror.com/"
	if req.ForceOfficialRegistry {
		reg = domain.OfficialNPMRegistry
	}
	return domain.ToolPlan{
		ID:             "plan-fb",
		ToolID:         f.definition.ID,
		Action:         action,
		Status:         domain.ToolPlanDraft,
		Channel:        domain.ToolChannelNPM,
		Registry:       reg,
		BeforeSnapshot: snapshot,
		Commands:       []domain.ToolCommandSpec{{Executable: "/bin/true", TimeoutSeconds: 1}},
		CreatedAt:      time.Now(),
		ExpiresAt:      time.Now().Add(time.Minute),
	}, nil
}
func (f *fallbackTestAdapter) Verify(_ context.Context, plan domain.ToolPlan) (domain.ToolSnapshot, error) {
	f.mu.Lock()
	f.verifyRuns++
	f.mu.Unlock()
	if plan.Registry != domain.OfficialNPMRegistry {
		return domain.ToolSnapshot{
			Definition:     f.definition,
			InstallState:   domain.ToolInstallInstalled,
			HealthState:    domain.ToolHealthVersionUnreadable,
			InstallChannel: domain.ToolChannelNPM,
			Diagnostics: []domain.ToolDiagnostic{{
				Code:    "version_unreadable",
				Message: "broken binary",
				Detail:  "Missing optional dependency @openai/codex-darwin-arm64",
			}},
		}, nil
	}
	return domain.ToolSnapshot{
		Definition:     f.definition,
		InstallState:   domain.ToolInstallInstalled,
		HealthState:    domain.ToolHealthHealthy,
		InstallChannel: domain.ToolChannelNPM,
		CurrentVersion: "0.178.0",
	}, nil
}

func TestExecuteFallsBackToOfficialRegistryWhenVerificationFails(t *testing.T) {
	def := domain.ToolDefinition{ID: domain.ToolCodex, ManagementMode: domain.ToolManagementFull}
	adapter := &fallbackTestAdapter{definition: def}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), fakeRunner{})
	if _, err := service.UpdateSettings(context.Background(), domain.ToolSettings{
		NPMRegistryMode:    domain.ToolRegistryCustom,
		CustomNPMRegistry:  "https://registry.npmmirror.com",
		FallbackToOfficial: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Scan(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	op, err := service.StartAction(context.Background(), domain.ToolCodex, domain.ToolActionRepair, aitool.ActionRequest{Version: "stable", Channel: domain.ToolChannelNPM}, "fallback-key")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		current, getErr := service.GetOperation(op.ID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if !current.Status.Active() {
			if current.Status != domain.ToolOperationSucceeded {
				t.Fatalf("status = %q, failure = %#v", current.Status, current.Failure)
			}
			adapter.mu.Lock()
			defer adapter.mu.Unlock()
			if len(adapter.requests) != 2 || !adapter.requests[1].ForceOfficialRegistry {
				t.Fatalf("expected second fallback request with ForceOfficialRegistry=true, got %#v", adapter.requests)
			}
			if current.AfterSnapshot == nil || current.AfterSnapshot.CurrentVersion != "0.178.0" || current.AfterSnapshot.HealthState != domain.ToolHealthHealthy {
				t.Fatalf("afterSnapshot = %#v", current.AfterSnapshot)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("fallback operation did not finish")
}

func TestToolSettingsValidationAndDefaults(t *testing.T) {
	service := NewService(aitool.NewRegistryWithAdapters(), fakeRunner{})
	defaults := service.GetSettings(context.Background())
	if defaults.NPMRegistryMode != domain.ToolRegistryOfficial || !defaults.FallbackToOfficial {
		t.Fatalf("defaults = %#v", defaults)
	}
	if _, err := service.UpdateSettings(context.Background(), domain.ToolSettings{
		NPMRegistryMode: domain.ToolRegistryCustom,
	}); !errors.Is(err, ErrInvalidSettings) {
		t.Fatalf("expected ErrInvalidSettings, got %v", err)
	}
	updated, err := service.UpdateSettings(context.Background(), domain.ToolSettings{
		NPMRegistryMode:    domain.ToolRegistryCustom,
		CustomNPMRegistry:  "https://registry.npmmirror.com",
		FallbackToOfficial: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.EffectiveNPMRegistry != "https://registry.npmmirror.com/" || updated.FallbackToOfficial {
		t.Fatalf("updated = %#v", updated)
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		left  string
		right string
		want  int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.3", "2.0.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.2.3", "1.3.0", -1},
		{"1.10.0", "1.2.9", 1},
		{"1.2.3", "1.2.4", -1},
		{"1.2.10", "1.2.2", 1},
		{"invalid", "1.2.3", 0},
		{"1.2.3", "invalid", 0},
		{"1.2.3-", "1.2.3", 0},
		// SemVer prerelease precedence: prerelease < matching release; numeric < alphanumeric.
		{"1.2.3-beta.1", "1.2.3", -1},
		{"1.2.3", "1.2.3-beta.1", 1},
		{"1.2.3-alpha.1", "1.2.3-beta.1", -1},
		{"1.2.3-beta.2", "1.2.3-beta.10", -1},
		{"1.2.3-beta.10", "1.2.3-beta.2", 1},
		{"1.2.3-alpha", "1.2.3-alpha.1", -1},
		{"1.2.3-1", "1.2.3-alpha", -1},
		{"1.2.3-rc.1+build.1", "1.2.3-rc.1+build.2", 0},
		{"v1.2.3", "1.2.3", 0},
		// Two-segment version numbers (major.minor treated as major.minor.0).
		{"1.2", "1.3", -1},
		{"1.10", "1.2", 1},
		{"1.2", "1.2.0", 0},
		{"1.2", "1.2.1", -1},
		{"1.2.1", "1.2", 1},
	}
	for _, tc := range cases {
		if got := compareVersions(tc.left, tc.right); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.left, tc.right, got, tc.want)
		}
	}
}

type versionCheckAdapter struct {
	definition domain.ToolDefinition
	snapshot   domain.ToolSnapshot
	latest     domain.ToolVersionResult
	latestErr  error
}

func (a *versionCheckAdapter) Definition() domain.ToolDefinition { return a.definition }
func (a *versionCheckAdapter) Detect(context.Context) (domain.ToolSnapshot, error) {
	return a.snapshot, nil
}
func (a *versionCheckAdapter) ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error) {
	return a.latest, a.latestErr
}
func (a *versionCheckAdapter) BuildPlan(context.Context, domain.ToolAction, aitool.ActionRequest, domain.ToolSnapshot) (domain.ToolPlan, error) {
	return domain.ToolPlan{}, aitool.ErrActionNotSupported
}
func (a *versionCheckAdapter) Verify(context.Context, domain.ToolPlan) (domain.ToolSnapshot, error) {
	return a.snapshot, nil
}

func TestScanUpdateStateAcrossCLIAndDesktopBoundaries(t *testing.T) {
	cliOutdatedDef := domain.ToolDefinition{ID: domain.ToolCodex, Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull}
	cliUpToDateDef := domain.ToolDefinition{ID: domain.ToolClaudeCode, Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull}
	cliCheckFailDef := domain.ToolDefinition{ID: domain.ToolGeminiCLI, Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull}
	desktopOutdatedDef := domain.ToolDefinition{ID: domain.ToolCursor, Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly}
	desktopCheckFailDef := domain.ToolDefinition{ID: domain.ToolAntigravity, Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly}

	adapters := []aitool.Adapter{
		&versionCheckAdapter{
			definition: cliOutdatedDef,
			snapshot:   domain.ToolSnapshot{Definition: cliOutdatedDef, InstallState: domain.ToolInstallInstalled, CurrentVersion: "0.144.5"},
			latest:     domain.ToolVersionResult{Version: "0.178.0", CheckedAt: time.Now()},
		},
		&versionCheckAdapter{
			definition: cliUpToDateDef,
			snapshot:   domain.ToolSnapshot{Definition: cliUpToDateDef, InstallState: domain.ToolInstallInstalled, CurrentVersion: "2.1.0"},
			latest:     domain.ToolVersionResult{Version: "2.1.0", CheckedAt: time.Now()},
		},
		&versionCheckAdapter{
			definition: cliCheckFailDef,
			snapshot:   domain.ToolSnapshot{Definition: cliCheckFailDef, InstallState: domain.ToolInstallInstalled, CurrentVersion: "1.0.0"},
			latestErr:  errors.New("registry timeout"),
		},
		&versionCheckAdapter{
			definition: desktopOutdatedDef,
			snapshot:   domain.ToolSnapshot{Definition: desktopOutdatedDef, InstallState: domain.ToolInstallInstalled, CurrentVersion: "1.40.0"},
			latest:     domain.ToolVersionResult{Version: "1.45.0", CheckedAt: time.Now()},
		},
		&versionCheckAdapter{
			definition: desktopCheckFailDef,
			snapshot:   domain.ToolSnapshot{Definition: desktopCheckFailDef, InstallState: domain.ToolInstallInstalled, UpdateState: domain.ToolUpdateUnknown, CurrentVersion: "2.40.0"},
			latestErr:  errors.New("cask api down"),
		},
	}

	service := NewService(aitool.NewRegistryWithAdapters(adapters...), fakeRunner{})
	list, err := service.Scan(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[domain.ToolID]domain.ToolSnapshot{}
	for _, snap := range list.Tools {
		byID[snap.Definition.ID] = snap
	}

	if got := byID[domain.ToolCodex]; got.UpdateState != domain.ToolUpdateAvailable || got.LatestVersion != "0.178.0" {
		t.Fatalf("cli outdated = %+v", got)
	}
	if got := byID[domain.ToolClaudeCode]; got.UpdateState != domain.ToolUpdateUpToDate || got.LatestVersion != "2.1.0" {
		t.Fatalf("cli up-to-date = %+v", got)
	}
	if got := byID[domain.ToolGeminiCLI]; got.UpdateState != domain.ToolUpdateCheckFailed || len(got.Diagnostics) == 0 {
		t.Fatalf("cli check failed = %+v", got)
	}
	if got := byID[domain.ToolCursor]; got.UpdateState != domain.ToolUpdateAvailable || got.LatestVersion != "1.45.0" {
		t.Fatalf("desktop outdated = %+v", got)
	}
	// Detect-only desktop tools suppress version_check_failed status and diagnostics on fetch error.
	if got := byID[domain.ToolAntigravity]; got.UpdateState != domain.ToolUpdateUnknown || len(got.Diagnostics) != 0 {
		t.Fatalf("desktop check failed should stay unknown without diagnostics, got %+v", got)
	}
	if list.Summary.UpdatesAvailable != 2 {
		t.Fatalf("UpdatesAvailable = %d, want 2", list.Summary.UpdatesAvailable)
	}
}
