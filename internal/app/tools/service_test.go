package tools

import (
	"context"
	"errors"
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
