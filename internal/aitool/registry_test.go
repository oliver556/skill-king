// TC-027: AI 工具 12 项注册表检测与 6 个 CLI 生命周期管理
package aitool

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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
	want := []domain.ToolID{
		domain.ToolCodex, domain.ToolClaudeCode, domain.ToolCursor, domain.ToolAntigravity,
		domain.ToolOpenCode, domain.ToolOpenClaw, domain.ToolGeminiCLI, domain.ToolQwenCode,
		domain.ToolWindsurf, domain.ToolVSCode, domain.ToolTrae, domain.ToolKiro,
	}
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

func TestAntigravityDetectsDesktopAppAndRejectsLifecyclePlans(t *testing.T) {
	home := t.TempDir()
	appDir := filepath.Join(home, "Applications", "Antigravity Prism.app")
	if err := os.MkdirAll(filepath.Join(appDir, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>CFBundleShortVersionString</key>
  <string>2.40.0</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(appDir, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{
		Runner:         fakeRunner{},
		FindExecutable: func(string) (string, error) { return "", errors.New("missing") },
		Stat: func(path string) (os.FileInfo, error) {
			if path == appDir {
				return os.Stat(appDir)
			}
			return nil, os.ErrNotExist
		},
		HomeDir: home,
		GOOS:    "darwin",
		Now:     time.Now,
	}
	adapter := NewRegistry(deps).MustGet(domain.ToolAntigravity)
	snapshot, err := adapter.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.InstallState != domain.ToolInstallInstalled || snapshot.ExecutablePath != appDir || snapshot.InstallScope != domain.ToolScopeUser || snapshot.CurrentVersion != "2.40.0" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if _, err := adapter.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{}, snapshot); !errors.Is(err, ErrActionNotSupported) {
		t.Fatalf("BuildPlan() error = %v", err)
	}
}

func TestDesktopAppResolvesLatestFromHTTPJSON(t *testing.T) {
	deps := Dependencies{
		Runner: fakeRunner{},
		HTTPGet: func(_ context.Context, url string) ([]byte, error) {
			if url == "" {
				t.Fatal("expected non-empty URL")
			}
			return []byte(`{"version":"2.40.0,5902526466359296"}`), nil
		},
		Now: time.Now,
	}
	res, err := NewRegistry(deps).MustGet(domain.ToolAntigravity).ResolveLatest(context.Background(), domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled})
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != "2.40.0" {
		t.Fatalf("version = %q, want 2.40.0", res.Version)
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

func TestBuildPlanPrefersSiblingNPMForInstalledCLI(t *testing.T) {
	binDir := t.TempDir()
	siblingNPM := filepath.Join(binDir, "npm")
	if err := os.WriteFile(siblingNPM, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{
		Runner:         fakeRunner{},
		FindExecutable: func(name string) (string, error) { return "/other/node/bin/" + name, nil },
		Now:            time.Now,
	}
	adapter := NewRegistry(deps).MustGet(domain.ToolCodex)
	plan, err := adapter.BuildPlan(context.Background(), domain.ToolActionUpdate, ActionRequest{Version: "stable", Channel: domain.ToolChannelAuto}, domain.ToolSnapshot{
		InstallState:   domain.ToolInstallInstalled,
		InstallChannel: domain.ToolChannelNPM,
		ExecutablePath: filepath.Join(binDir, "codex"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Commands) != 1 || plan.Commands[0].Executable != siblingNPM {
		t.Fatalf("commands = %#v, want executable %q", plan.Commands, siblingNPM)
	}
	if pathEnv := plan.Commands[0].Environment["PATH"]; pathEnv == "" || pathEnv[:len(binDir)] != binDir {
		t.Fatalf("PATH = %q, want prefix %q", pathEnv, binDir)
	}
}

func TestBuildPlanRepairUsesForceAndConfiguredRegistry(t *testing.T) {
	settings := domain.ToolSettings{
		NPMRegistryMode:    domain.ToolRegistryCustom,
		CustomNPMRegistry:  "https://registry.npmmirror.com/",
		FallbackToOfficial: true,
	}
	deps := Dependencies{
		Runner:           fakeRunner{},
		FindExecutable:   func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
		SettingsProvider: func() domain.ToolSettings { return settings },
		Now:              time.Now,
	}
	adapter := NewRegistry(deps).MustGet(domain.ToolCodex)
	snapshot := domain.ToolSnapshot{
		InstallState:   domain.ToolInstallInstalled,
		InstallChannel: domain.ToolChannelNPM,
		ExecutablePath: "/usr/local/bin/codex",
	}

	plan, err := adapter.BuildPlan(context.Background(), domain.ToolActionRepair, ActionRequest{Version: "stable", Channel: domain.ToolChannelAuto}, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	wantArgs := []string{"install", "-g", "--force", "--loglevel=http", "--registry=https://registry.npmmirror.com/", "@openai/codex@latest"}
	if !reflect.DeepEqual(plan.Commands[0].Args, wantArgs) {
		t.Fatalf("args = %v, want %v", plan.Commands[0].Args, wantArgs)
	}
	if plan.Registry != "https://registry.npmmirror.com/" {
		t.Fatalf("registry = %q", plan.Registry)
	}

	forced, err := adapter.BuildPlan(context.Background(), domain.ToolActionRepair, ActionRequest{Version: "stable", Channel: domain.ToolChannelAuto, ForceOfficialRegistry: true}, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	wantForced := []string{"install", "-g", "--force", "--loglevel=http", "--registry=https://registry.npmjs.org/", "@openai/codex@latest"}
	if !reflect.DeepEqual(forced.Commands[0].Args, wantForced) {
		t.Fatalf("forced args = %v, want %v", forced.Commands[0].Args, wantForced)
	}
	if forced.Registry != domain.OfficialNPMRegistry {
		t.Fatalf("forced registry = %q", forced.Registry)
	}
}

func TestDetectReportsAlternateInstallations(t *testing.T) {
	deps := Dependencies{
		Runner:         fakeRunner{result: appruntime.CommandResult{Stdout: "codex-cli 0.178.0\n"}},
		FindExecutable: func(name string) (string, error) { return "/Users/test/.nvm/versions/node/v22.18.0/bin/" + name, nil },
		FindAllExecutables: func(name string) []string {
			return []string{
				"/Users/test/.nvm/versions/node/v22.18.0/bin/" + name,
				"/Users/test/.nvm/versions/node/v24.15.0/bin/" + name,
			}
		},
		ResolvePath: func(path string) (string, error) { return path, nil },
		HomeDir:     "/Users/test",
		Now:         time.Now,
	}
	snapshot, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	wantAlts := []string{"/Users/test/.nvm/versions/node/v24.15.0/bin/codex"}
	if !reflect.DeepEqual(snapshot.AlternatePaths, wantAlts) {
		t.Fatalf("AlternatePaths = %v, want %v", snapshot.AlternatePaths, wantAlts)
	}
	foundDiag := false
	for _, d := range snapshot.Diagnostics {
		if d.Code == "multiple_installations" {
			foundDiag = true
		}
	}
	if !foundDiag {
		t.Fatalf("expected multiple_installations diagnostic, got %#v", snapshot.Diagnostics)
	}
}

func TestDesktopAppPrefersAppBundleVersionOverCompanionCLI(t *testing.T) {
	home := t.TempDir()
	appDir := filepath.Join(home, "Applications", "Antigravity.app")
	if err := os.MkdirAll(filepath.Join(appDir, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>CFBundleShortVersionString</key>
  <string>2.41.1</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(appDir, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{
		Runner:         fakeRunner{result: appruntime.CommandResult{Stdout: "1.5.32\n"}},
		FindExecutable: func(string) (string, error) { return "/Users/test/.local/bin/agy", nil },
		ResolvePath:    func(p string) (string, error) { return p, nil },
		Stat: func(path string) (os.FileInfo, error) {
			if path == appDir {
				return os.Stat(appDir)
			}
			return nil, os.ErrNotExist
		},
		HomeDir: home,
		GOOS:    "darwin",
		Now:     time.Now,
	}
	snapshot, err := NewRegistry(deps).MustGet(domain.ToolAntigravity).Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ExecutablePath != appDir || snapshot.CurrentVersion != "2.41.1" {
		t.Fatalf("expected desktop app %q v2.41.1, got path=%q version=%q", appDir, snapshot.ExecutablePath, snapshot.CurrentVersion)
	}
}
