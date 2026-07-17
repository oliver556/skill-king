package aitool

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

type fakeRunner struct {
	result appruntime.CommandResult
	err    error
}

func (f fakeRunner) Run(context.Context, domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	return f.result, f.err
}

func TestRegistryOrder(t *testing.T) {
	registry := NewRegistry(Dependencies{Runner: fakeRunner{}, Now: time.Now})
	got := make([]domain.ToolID, 0)
	for _, adapter := range registry.Adapters() {
		got = append(got, adapter.Definition().ID)
	}
	want := []domain.ToolID{domain.ToolCodex, domain.ToolClaudeCode, domain.ToolCursor}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestCLIAdapterDetectsInstalledVersion(t *testing.T) {
	deps := Dependencies{
		Runner:         fakeRunner{result: appruntime.CommandResult{Stdout: "codex-cli 0.144.5\n"}},
		FindExecutable: func(name string) (string, error) { return "/tmp/" + name, nil },
		ResolvePath:    func(path string) (string, error) { return path, nil },
		Now:            func() time.Time { return time.Unix(1, 0).UTC() },
	}
	snapshot, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.InstallState != domain.ToolInstallInstalled || snapshot.CurrentVersion != "0.144.5" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
}

func TestCLIAdapterInfersInstallScopeFromResolvedPath(t *testing.T) {
	tests := []struct {
		name     string
		resolved string
		want     domain.ToolInstallScope
	}{
		{name: "user managed", resolved: "/Users/test/.nvm/versions/node/v22/lib/node_modules/@openai/codex/bin/codex.js", want: domain.ToolScopeUser},
		{name: "system managed", resolved: "/opt/homebrew/Caskroom/claude-code/2.1.153/claude", want: domain.ToolScopeSystem},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := Dependencies{
				Runner:         fakeRunner{result: appruntime.CommandResult{Stdout: "0.144.5"}},
				FindExecutable: func(string) (string, error) { return tt.resolved, nil },
				ResolvePath:    func(string) (string, error) { return tt.resolved, nil },
				HomeDir:        "/Users/test",
				Now:            time.Now,
			}
			snapshot, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if snapshot.InstallScope != tt.want {
				t.Fatalf("scope = %q, want %q", snapshot.InstallScope, tt.want)
			}
		})
	}
}

func TestCLIAdapterReportsMissing(t *testing.T) {
	deps := Dependencies{
		Runner: fakeRunner{}, FindExecutable: func(string) (string, error) { return "", errors.New("missing") },
		Now: time.Now,
	}
	snapshot, err := NewRegistry(deps).MustGet(domain.ToolClaudeCode).Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.InstallState != domain.ToolInstallNotInstalled {
		t.Fatalf("state = %q", snapshot.InstallState)
	}
}

func TestCursorRejectsLifecyclePlans(t *testing.T) {
	adapter := NewRegistry(Dependencies{Runner: fakeRunner{}, Now: time.Now}).MustGet(domain.ToolCursor)
	_, err := adapter.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{}, domain.ToolSnapshot{})
	if !errors.Is(err, ErrActionNotSupported) {
		t.Fatalf("BuildPlan() error = %v", err)
	}
}

func TestInstalledUnknownChannelRejectsUpdate(t *testing.T) {
	deps := Dependencies{Runner: fakeRunner{}, FindExecutable: func(name string) (string, error) { return "/usr/bin/" + name, nil }, Now: time.Now}
	adapter := NewRegistry(deps).MustGet(domain.ToolCodex)
	_, err := adapter.BuildPlan(context.Background(), domain.ToolActionUpdate, ActionRequest{Version: "stable", Channel: domain.ToolChannelAuto}, domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelUnknown})
	if !errors.Is(err, ErrChannelUnavailable) {
		t.Fatalf("BuildPlan() error = %v", err)
	}
}

func TestPlanRejectsInvalidVersion(t *testing.T) {
	deps := Dependencies{Runner: fakeRunner{}, FindExecutable: func(name string) (string, error) { return "/usr/bin/" + name, nil }, Now: time.Now}
	adapter := NewRegistry(deps).MustGet(domain.ToolCodex)
	_, err := adapter.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{Version: "latest;bad", Channel: domain.ToolChannelNPM}, domain.ToolSnapshot{})
	if err == nil {
		t.Fatal("BuildPlan() error = nil")
	}
}
