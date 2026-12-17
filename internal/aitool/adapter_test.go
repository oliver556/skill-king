package aitool

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

type recordingRunner struct {
	specs  []domain.ToolCommandSpec
	result appruntime.CommandResult
	err    error
	fn     func(context.Context, domain.ToolCommandSpec) (appruntime.CommandResult, error)
}

func (r *recordingRunner) Run(ctx context.Context, spec domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	r.specs = append(r.specs, spec)
	if r.fn != nil {
		return r.fn(ctx, spec)
	}
	return r.result, r.err
}

func TestVersionExtractionAndStrictValidation(t *testing.T) {
	t.Run("versionPattern extracts semver from noisy outputs", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{input: "codex-cli 0.144.5\n", want: "0.144.5"},
			{input: "v2.41.1-beta.2", want: "2.41.1-beta.2"},
			{input: "v2.41.1+build.99", want: "2.41.1+build.99"},
			{input: "v2.41.1-beta.2+build.99", want: "2.41.1-beta.2+build.99"},
			{input: "Welcome!\nVersion: 1.0.0-rc.1 (darwin/arm64)", want: "1.0.0-rc.1"},
			{input: "2.40.0,5902526466359296", want: "2.40.0"},
			{input: "no version here", want: ""},
			{input: "", want: ""},
			{input: "1.2", want: ""},
		}
		for _, tc := range cases {
			if got := versionPattern.FindString(tc.input); got != tc.want {
				t.Errorf("versionPattern(%q) = %q, want %q", tc.input, got, tc.want)
			}
		}
	})

	t.Run("strictVersionPattern rejects injection and non-semver strings", func(t *testing.T) {
		valid := []string{"0.0.1", "1.2.3", "10.20.30-alpha.1", "1.2.3+meta.4", "1.2.3-rc.1+sha.abc", "2.41.1-beta.2+build.99"}
		for _, v := range valid {
			if !strictVersionPattern.MatchString(v) {
				t.Errorf("strictVersionPattern(%q) = false, want true", v)
			}
		}
		invalid := []string{
			"",
			"latest",
			"stable",
			"v1.2.3",
			"1.2",
			"1.2.3-",
			"1.2.3+",
			"1.2.3-alpha..1",
			"1.2.3;rm -rf /",
			"1.2.3 && echo pwned",
			"1.2.3 | cat /etc/passwd",
			"$(whoami)",
			"`id`",
			"1.2.3 ",
			" 1.2.3",
			"1.2.3\n4.5.6",
		}
		for _, v := range invalid {
			if strictVersionPattern.MatchString(v) {
				t.Errorf("strictVersionPattern(%q) = true, want false", v)
			}
		}
	})

	t.Run("readDesktopAppVersion parses Info.plist with fallbacks", func(t *testing.T) {
		base := t.TempDir()

		// 1. CFBundleShortVersionString with semver.
		app1 := filepath.Join(base, "ShortSemver.app")
		if err := os.MkdirAll(filepath.Join(app1, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app1, "Contents", "Info.plist"), []byte(`<plist><dict><key>CFBundleShortVersionString</key><string>v3.4.5-rc.1</string><key>CFBundleVersion</key><string>999</string></dict></plist>`), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readDesktopAppVersion(app1); got != "3.4.5-rc.1" {
			t.Fatalf("app1 version = %q, want 3.4.5-rc.1", got)
		}

		// 2. Non-semver CFBundleShortVersionString falls back to raw trimmed value.
		app2 := filepath.Join(base, "ShortRaw.app")
		if err := os.MkdirAll(filepath.Join(app2, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app2, "Contents", "Info.plist"), []byte(`<plist><dict><key>CFBundleShortVersionString</key><string> 2.4 </string></dict></plist>`), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readDesktopAppVersion(app2); got != "2.4" {
			t.Fatalf("app2 version = %q, want 2.4", got)
		}

		// 3. Missing short version falls back to CFBundleVersion.
		app3 := filepath.Join(base, "BundleFallback.app")
		if err := os.MkdirAll(filepath.Join(app3, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app3, "Contents", "Info.plist"), []byte(`<plist><dict><key>CFBundleVersion</key><string>1.9.8</string></dict></plist>`), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readDesktopAppVersion(app3); got != "1.9.8" {
			t.Fatalf("app3 version = %q, want 1.9.8", got)
		}

		// 4. Missing or corrupt plist returns empty string safely.
		if got := readDesktopAppVersion(filepath.Join(base, "Missing.app")); got != "" {
			t.Fatalf("missing plist version = %q, want empty", got)
		}
		app4 := filepath.Join(base, "Corrupt.app")
		if err := os.MkdirAll(filepath.Join(app4, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app4, "Contents", "Info.plist"), []byte(`not xml at all`), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readDesktopAppVersion(app4); got != "" {
			t.Fatalf("corrupt plist version = %q, want empty", got)
		}
	})
}

func TestRegistryDefinitionsAndManagementModeBoundaries(t *testing.T) {
	home := t.TempDir()
	registry := NewRegistry(Dependencies{
		Runner:         &recordingRunner{},
		FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
		ResolvePath:    func(p string) (string, error) { return p, nil },
		Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		HomeDir:        home,
		GOOS:           "darwin",
		Now:            func() time.Time { return time.Unix(100, 0).UTC() },
	})

	adapters := registry.Adapters()
	if len(adapters) != 12 {
		t.Fatalf("len(Adapters) = %d, want 12", len(adapters))
	}
	// Mutating returned slice must not mutate registry internals.
	adapters[0] = nil
	if registry.Adapters()[0] == nil {
		t.Fatalf("Adapters() did not return a defensive copy")
	}

	if _, ok := registry.Get(domain.ToolID("nonexistent")); ok {
		t.Fatalf("expected unknown tool lookup to return ok=false")
	}

	t.Run("MustGet panics on unknown tool", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected MustGet to panic for unknown ID")
			}
		}()
		registry.MustGet(domain.ToolID("nonexistent"))
	})

	allActions := []domain.ToolAction{
		domain.ToolActionInstall,
		domain.ToolActionUpdate,
		domain.ToolActionRepair,
		domain.ToolActionUninstall,
	}

	for _, adapter := range registry.Adapters() {
		def := adapter.Definition()
		if !def.ID.Valid() || def.Name == "" || def.OfficialDocs == "" {
			t.Fatalf("invalid definition: %+v", def)
		}
		switch def.Kind {
		case domain.ToolKindDesktopApp:
			if def.ManagementMode != domain.ToolManagementDetectOnly {
				t.Fatalf("desktop tool %s has ManagementMode=%q, want detect_only", def.ID, def.ManagementMode)
			}
			if len(def.SupportedActions()) != 0 {
				t.Fatalf("desktop tool %s SupportedActions = %v, want empty", def.ID, def.SupportedActions())
			}
			for _, act := range allActions {
				if _, err := adapter.BuildPlan(context.Background(), act, ActionRequest{Channel: domain.ToolChannelNPM}, domain.ToolSnapshot{}); !errors.Is(err, ErrActionNotSupported) {
					t.Fatalf("desktop tool %s action %s err = %v, want ErrActionNotSupported", def.ID, act, err)
				}
			}
		case domain.ToolKindCLI:
			if def.ManagementMode != domain.ToolManagementFull {
				t.Fatalf("cli tool %s has ManagementMode=%q, want full", def.ID, def.ManagementMode)
			}
			if !reflect.DeepEqual(def.SupportedActions(), allActions) {
				t.Fatalf("cli tool %s SupportedActions = %v, want %v", def.ID, def.SupportedActions(), allActions)
			}
			snap := domain.ToolSnapshot{
				InstallState:   domain.ToolInstallInstalled,
				InstallChannel: domain.ToolChannelNPM,
				ExecutablePath: "/usr/local/bin/tool",
			}
			for _, act := range allActions {
				plan, err := adapter.BuildPlan(context.Background(), act, ActionRequest{Version: "stable", Channel: domain.ToolChannelNPM}, snap)
				if err != nil {
					t.Fatalf("cli tool %s action %s unexpected err = %v", def.ID, act, err)
				}
				if plan.ToolID != def.ID || plan.Action != act || len(plan.Commands) != 1 {
					t.Fatalf("cli tool %s plan = %+v", def.ID, plan)
				}
			}
		default:
			t.Fatalf("unexpected kind %q for tool %s", def.Kind, def.ID)
		}
	}
}

func TestDetectEdgeCasesAndFaultTolerance(t *testing.T) {
	fixedNow := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

	t.Run("ResolvePath failure sets path_invalid", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(string) (string, error) { return "/broken/symlink/codex", nil },
			ResolvePath:    func(string) (string, error) { return "", errors.New("dangling symlink") },
			HomeDir:        t.TempDir(),
			Now:            func() time.Time { return fixedNow },
		}
		snap, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if snap.InstallState != domain.ToolInstallInstalled || snap.HealthState != domain.ToolHealthPathInvalid {
			t.Fatalf("snap = %+v", snap)
		}
		if len(snap.Diagnostics) != 1 || snap.Diagnostics[0].Code != "path_invalid" {
			t.Fatalf("diagnostics = %+v", snap.Diagnostics)
		}
	})

	t.Run("unknown channel on full CLI marks channel_unknown while keeping version", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{result: appruntime.CommandResult{Stdout: "codex 1.2.3\n"}},
			FindExecutable: func(string) (string, error) { return "/custom/bin/codex", nil },
			ResolvePath:    func(p string) (string, error) { return p, nil },
			HomeDir:        t.TempDir(),
			Now:            func() time.Time { return fixedNow },
		}
		snap, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if snap.HealthState != domain.ToolHealthChannelUnknown || snap.CurrentVersion != "1.2.3" || snap.InstallChannel != domain.ToolChannelUnknown {
			t.Fatalf("snap = %+v", snap)
		}
	})

	t.Run("version command failure uses stderr then stdout then err detail", func(t *testing.T) {
		cases := []struct {
			name       string
			res        appruntime.CommandResult
			err        error
			wantDetail string
		}{
			{name: "prefers stderr", res: appruntime.CommandResult{Stdout: "out", Stderr: "  segfault  "}, err: errors.New("exit 139"), wantDetail: "segfault"},
			{name: "falls back to stdout", res: appruntime.CommandResult{Stdout: "  broken module  "}, err: errors.New("exit 1"), wantDetail: "broken module"},
			{name: "falls back to error text", res: appruntime.CommandResult{}, err: errors.New("exec format error"), wantDetail: "exec format error"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				deps := Dependencies{
					Runner:         &recordingRunner{result: tc.res, err: tc.err},
					FindExecutable: func(string) (string, error) { return "/Users/test/node_modules/.bin/codex", nil },
					ResolvePath:    func(p string) (string, error) { return p, nil },
					HomeDir:        "/Users/test",
					Now:            func() time.Time { return fixedNow },
				}
				snap, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				if snap.HealthState != domain.ToolHealthVersionUnreadable {
					t.Fatalf("HealthState = %q, want version_unreadable", snap.HealthState)
				}
				if len(snap.Diagnostics) != 1 || snap.Diagnostics[0].Code != "version_unreadable" || snap.Diagnostics[0].Detail != tc.wantDetail {
					t.Fatalf("diagnostics = %+v, want detail %q", snap.Diagnostics, tc.wantDetail)
				}
			})
		}
	})

	t.Run("empty or non-version command output marks version_unreadable", func(t *testing.T) {
		for _, out := range []string{"", "   \n", "usage: codex [options]"} {
			deps := Dependencies{
				Runner:         &recordingRunner{result: appruntime.CommandResult{Stdout: out}},
				FindExecutable: func(string) (string, error) { return "/Users/test/node_modules/.bin/codex", nil },
				ResolvePath:    func(p string) (string, error) { return p, nil },
				HomeDir:        "/Users/test",
				Now:            func() time.Time { return fixedNow },
			}
			snap, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if snap.HealthState != domain.ToolHealthVersionUnreadable || snap.CurrentVersion != "" {
				t.Fatalf("output=%q => health=%q ver=%q", out, snap.HealthState, snap.CurrentVersion)
			}
		}
	})

	t.Run("extracts version from stderr when stdout is empty", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{result: appruntime.CommandResult{Stderr: "claude 2.0.15\n"}},
			FindExecutable: func(string) (string, error) { return "/opt/homebrew/Cellar/claude-code/2.0.15/bin/claude", nil },
			ResolvePath:    func(p string) (string, error) { return p, nil },
			HomeDir:        t.TempDir(),
			Now:            func() time.Time { return fixedNow },
		}
		snap, err := NewRegistry(deps).MustGet(domain.ToolClaudeCode).Detect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if snap.HealthState != domain.ToolHealthHealthy || snap.CurrentVersion != "2.0.15" || snap.InstallChannel != domain.ToolChannelHomebrew {
			t.Fatalf("snap = %+v", snap)
		}
	})

	t.Run("desktop app on linux skips app bundle and falls back to CLI", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{result: appruntime.CommandResult{Stdout: "1.50.2\n"}},
			FindExecutable: func(string) (string, error) { return "/usr/local/bin/cursor", nil },
			ResolvePath:    func(p string) (string, error) { return p, nil },
			Stat:           func(string) (os.FileInfo, error) { t.Fatal("Stat should not be called for desktop app on linux"); return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
			GOOS:           "linux",
			Now:            func() time.Time { return fixedNow },
		}
		adapter := NewRegistry(deps).MustGet(domain.ToolCursor)
		snap, err := adapter.Detect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if snap.InstallState != domain.ToolInstallInstalled || snap.CurrentVersion != "1.50.2" {
			t.Fatalf("snap = %+v", snap)
		}
		verified, err := adapter.Verify(context.Background(), domain.ToolPlan{})
		if err != nil || verified.CurrentVersion != "1.50.2" {
			t.Fatalf("verify = %+v, err = %v", verified, err)
		}
	})
}

func TestResolveLatestChannelsAndFaultTolerance(t *testing.T) {
	fixedNow := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

	t.Run("HTTP latestVersionURL handles JSON, plain text, empty body, and network error", func(t *testing.T) {
		cases := []struct {
			name    string
			body    []byte
			httpErr error
			want    string
			wantErr bool
		}{
			{name: "json version field", body: []byte(`{"version":"1.2.3-beta.1"}`), want: "1.2.3-beta.1"},
			{name: "plain text fallback", body: []byte(`release 4.5.6 available`), want: "4.5.6"},
			{name: "empty body errors", body: []byte(``), wantErr: true},
			{name: "no semver errors", body: []byte(`{"version":"nightly"}`), wantErr: true},
			{name: "http error propagates", httpErr: errors.New("timeout"), wantErr: true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				deps := Dependencies{
					Runner:  &recordingRunner{},
					HTTPGet: func(context.Context, string) ([]byte, error) { return tc.body, tc.httpErr },
					HomeDir: t.TempDir(),
					Now:     func() time.Time { return fixedNow },
				}
				res, err := NewRegistry(deps).MustGet(domain.ToolCursor).ResolveLatest(context.Background(), domain.ToolSnapshot{})
				if tc.wantErr {
					if err == nil {
						t.Fatalf("expected error, got %+v", res)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if res.Version != tc.want || !res.CheckedAt.Equal(fixedNow) {
					t.Fatalf("res = %+v, want version=%q checkedAt=%v", res, tc.want, fixedNow)
				}
			})
		}
	})

	t.Run("NPM channel uses configured registry and parses output", func(t *testing.T) {
		runner := &recordingRunner{result: appruntime.CommandResult{Stdout: "\"0.180.1\"\n"}}
		deps := Dependencies{
			Runner:         runner,
			FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			SettingsProvider: func() domain.ToolSettings {
				return domain.ToolSettings{NPMRegistryMode: domain.ToolRegistryOfficial}
			},
			HomeDir: t.TempDir(),
			Now:     func() time.Time { return fixedNow },
		}
		res, err := NewRegistry(deps).MustGet(domain.ToolCodex).ResolveLatest(context.Background(), domain.ToolSnapshot{
			InstallChannel: domain.ToolChannelUnknown, // unknown defaults to npm
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Version != "0.180.1" {
			t.Fatalf("version = %q, want 0.180.1", res.Version)
		}
		wantArgs := []string{"view", "@openai/codex", "version", "--json", "--registry=" + domain.OfficialNPMRegistry}
		if len(runner.specs) != 1 || !reflect.DeepEqual(runner.specs[0].Args, wantArgs) {
			t.Fatalf("specs = %+v, want args %v", runner.specs, wantArgs)
		}
	})

	t.Run("Homebrew channel invokes brew info cask json", func(t *testing.T) {
		runner := &recordingRunner{result: appruntime.CommandResult{Stdout: `{"casks":[{"version":"2.1.0"}]}`}}
		deps := Dependencies{
			Runner:         runner,
			FindExecutable: func(name string) (string, error) { return "/opt/homebrew/bin/" + name, nil },
			HomeDir:        t.TempDir(),
			Now:            func() time.Time { return fixedNow },
		}
		res, err := NewRegistry(deps).MustGet(domain.ToolClaudeCode).ResolveLatest(context.Background(), domain.ToolSnapshot{
			InstallChannel: domain.ToolChannelHomebrew,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Version != "2.1.0" {
			t.Fatalf("version = %q, want 2.1.0", res.Version)
		}
		wantArgs := []string{"info", "--cask", "--json=v2", "claude-code"}
		if len(runner.specs) != 1 || !reflect.DeepEqual(runner.specs[0].Args, wantArgs) {
			t.Fatalf("specs = %+v", runner.specs)
		}
	})

	t.Run("missing package manager returns ErrChannelUnavailable", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(string) (string, error) { return "", errors.New("not found") },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
		}
		_, err := NewRegistry(deps).MustGet(domain.ToolCodex).ResolveLatest(context.Background(), domain.ToolSnapshot{
			InstallChannel: domain.ToolChannelNPM,
		})
		if !errors.Is(err, ErrChannelUnavailable) {
			t.Fatalf("err = %v, want ErrChannelUnavailable", err)
		}
	})

	t.Run("empty or failing runner output returns error", func(t *testing.T) {
		for _, runner := range []*recordingRunner{
			{err: errors.New("network unreachable")},
			{result: appruntime.CommandResult{Stdout: ""}},
			{result: appruntime.CommandResult{Stdout: "null"}},
		} {
			deps := Dependencies{
				Runner:         runner,
				FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
				Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
				HomeDir:        t.TempDir(),
			}
			if _, err := NewRegistry(deps).MustGet(domain.ToolCodex).ResolveLatest(context.Background(), domain.ToolSnapshot{InstallChannel: domain.ToolChannelNPM}); err == nil {
				t.Fatalf("expected error for runner %+v", runner)
			}
		}
	})

	t.Run("adapter without packages or URL returns ErrActionNotSupported", func(t *testing.T) {
		adapter := &commandAdapter{
			definition: domain.ToolDefinition{ID: domain.ToolCodex},
			deps:       normalizeDependencies(Dependencies{HomeDir: t.TempDir()}),
		}
		if _, err := adapter.ResolveLatest(context.Background(), domain.ToolSnapshot{}); !errors.Is(err, ErrActionNotSupported) {
			t.Fatalf("err = %v, want ErrActionNotSupported", err)
		}
	})
}

func TestBuildPlanCommandSafetyAndChannelSelection(t *testing.T) {
	fixedNow := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)

	t.Run("npm and brew actions construct safe argv without shell wrapping", func(t *testing.T) {
		deps := Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(name string) (string, error) { return "/opt/homebrew/bin/" + name, nil },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
			Now:            func() time.Time { return fixedNow },
		}
		adapter := NewRegistry(deps).MustGet(domain.ToolCodex)

		cases := []struct {
			name     string
			action   domain.ToolAction
			req      ActionRequest
			snap     domain.ToolSnapshot
			wantExec string
			wantArgs []string
			wantReg  string
		}{
			{
				name:     "npm install exact version with official registry",
				action:   domain.ToolActionInstall,
				req:      ActionRequest{Version: "0.179.0", Channel: domain.ToolChannelNPM},
				wantExec: "/opt/homebrew/bin/npm",
				wantArgs: []string{"install", "-g", "--loglevel=http", "--registry=" + domain.OfficialNPMRegistry, "@openai/codex@0.179.0"},
				wantReg:  domain.OfficialNPMRegistry,
			},
			{
				name:     "npm uninstall omits registry and version",
				action:   domain.ToolActionUninstall,
				req:      ActionRequest{Channel: domain.ToolChannelNPM},
				snap:     domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelNPM},
				wantExec: "/opt/homebrew/bin/npm",
				wantArgs: []string{"uninstall", "-g", "--loglevel=http", "@openai/codex"},
				wantReg:  "",
			},
			{
				name:     "brew install cask",
				action:   domain.ToolActionInstall,
				req:      ActionRequest{Channel: domain.ToolChannelHomebrew},
				wantExec: "/opt/homebrew/bin/brew",
				wantArgs: []string{"install", "--cask", "codex"},
			},
			{
				name:     "brew update cask",
				action:   domain.ToolActionUpdate,
				req:      ActionRequest{Channel: domain.ToolChannelHomebrew},
				snap:     domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelHomebrew},
				wantExec: "/opt/homebrew/bin/brew",
				wantArgs: []string{"upgrade", "--cask", "codex"},
			},
			{
				name:     "brew repair cask",
				action:   domain.ToolActionRepair,
				req:      ActionRequest{Channel: domain.ToolChannelHomebrew},
				snap:     domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelHomebrew},
				wantExec: "/opt/homebrew/bin/brew",
				wantArgs: []string{"reinstall", "--cask", "codex"},
			},
			{
				name:     "brew uninstall cask",
				action:   domain.ToolActionUninstall,
				req:      ActionRequest{Channel: domain.ToolChannelHomebrew},
				snap:     domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelHomebrew},
				wantExec: "/opt/homebrew/bin/brew",
				wantArgs: []string{"uninstall", "--cask", "codex"},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				plan, err := adapter.BuildPlan(context.Background(), tc.action, tc.req, tc.snap)
				if err != nil {
					t.Fatalf("BuildPlan err = %v", err)
				}
				if len(plan.Commands) != 1 {
					t.Fatalf("commands = %+v", plan.Commands)
				}
				cmd := plan.Commands[0]
				if cmd.Executable != tc.wantExec || !reflect.DeepEqual(cmd.Args, tc.wantArgs) {
					t.Fatalf("cmd = %q %v, want %q %v", cmd.Executable, cmd.Args, tc.wantExec, tc.wantArgs)
				}
				if plan.Registry != tc.wantReg {
					t.Fatalf("registry = %q, want %q", plan.Registry, tc.wantReg)
				}
				// Ensure direct binary invocation (no shell wrappers) and sensitive env keys scrubbed.
				baseExec := filepath.Base(cmd.Executable)
				if baseExec == "sh" || baseExec == "bash" || baseExec == "zsh" || baseExec == "cmd" {
					t.Fatalf("unexpected shell executable %q", cmd.Executable)
				}
				wantRemoved := []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GITHUB_TOKEN"}
				if !reflect.DeepEqual(cmd.RemovedEnvKeys, wantRemoved) {
					t.Fatalf("RemovedEnvKeys = %v, want %v", cmd.RemovedEnvKeys, wantRemoved)
				}
				if cmd.TimeoutSeconds != 300 {
					t.Fatalf("TimeoutSeconds = %d, want 300", cmd.TimeoutSeconds)
				}
				if !plan.ExpiresAt.Equal(fixedNow.Add(10 * time.Minute)) {
					t.Fatalf("ExpiresAt = %v, want %v", plan.ExpiresAt, fixedNow.Add(10*time.Minute))
				}
			})
		}
	})

	t.Run("auto channel falls back to brew when npm missing, and errors when both missing", func(t *testing.T) {
		brewOnly := NewRegistry(Dependencies{
			Runner: &recordingRunner{},
			FindExecutable: func(name string) (string, error) {
				if name == "brew" {
					return "/opt/homebrew/bin/brew", nil
				}
				return "", errors.New("not found")
			},
			HomeDir: t.TempDir(),
			Now:     func() time.Time { return fixedNow },
		}).MustGet(domain.ToolCodex)

		plan, err := brewOnly.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{}, domain.ToolSnapshot{})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if plan.Channel != domain.ToolChannelHomebrew || plan.Commands[0].Executable != "/opt/homebrew/bin/brew" {
			t.Fatalf("plan = %+v", plan)
		}

		noManagers := NewRegistry(Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(string) (string, error) { return "", errors.New("not found") },
			HomeDir:        t.TempDir(),
		}).MustGet(domain.ToolCodex)
		if _, err := noManagers.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{}, domain.ToolSnapshot{}); !errors.Is(err, ErrChannelUnavailable) {
			t.Fatalf("err = %v, want ErrChannelUnavailable", err)
		}

		// Tools without brewPackage (e.g. openclaw, qwen_code) must NOT fall back to Homebrew or accept explicit Homebrew channel.
		for _, toolID := range []domain.ToolID{domain.ToolOpenClaw, domain.ToolQwenCode} {
			regBrewOnly := NewRegistry(Dependencies{
				Runner: &recordingRunner{},
				FindExecutable: func(name string) (string, error) {
					if name == "brew" {
						return "/opt/homebrew/bin/brew", nil
					}
					return "", errors.New("not found")
				},
				HomeDir: t.TempDir(),
				Now:     func() time.Time { return fixedNow },
			})
			adapterNoBrew := regBrewOnly.MustGet(toolID)
			if _, err := adapterNoBrew.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{}, domain.ToolSnapshot{}); !errors.Is(err, ErrChannelUnavailable) {
				t.Fatalf("%s auto fallback without npm err = %v, want ErrChannelUnavailable", toolID, err)
			}
			if _, err := adapterNoBrew.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{Channel: domain.ToolChannelHomebrew}, domain.ToolSnapshot{}); !errors.Is(err, ErrChannelUnavailable) {
				t.Fatalf("%s explicit homebrew err = %v, want ErrChannelUnavailable", toolID, err)
			}
			if _, err := adapterNoBrew.ResolveLatest(context.Background(), domain.ToolSnapshot{InstallChannel: domain.ToolChannelHomebrew}); !errors.Is(err, ErrChannelUnavailable) {
				t.Fatalf("%s ResolveLatest homebrew err = %v, want ErrChannelUnavailable", toolID, err)
			}
		}
	})

	t.Run("installed unknown channel rejects auto uninstall, allows explicit npm", func(t *testing.T) {
		adapter := NewRegistry(Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
		}).MustGet(domain.ToolCodex)
		snap := domain.ToolSnapshot{InstallState: domain.ToolInstallInstalled, InstallChannel: domain.ToolChannelUnknown}

		if _, err := adapter.BuildPlan(context.Background(), domain.ToolActionUninstall, ActionRequest{Channel: domain.ToolChannelAuto}, snap); !errors.Is(err, ErrChannelUnavailable) {
			t.Fatalf("err = %v, want ErrChannelUnavailable", err)
		}
		plan, err := adapter.BuildPlan(context.Background(), domain.ToolActionUninstall, ActionRequest{Channel: domain.ToolChannelNPM}, snap)
		if err != nil || plan.Channel != domain.ToolChannelNPM {
			t.Fatalf("explicit channel uninstall failed: plan=%+v err=%v", plan, err)
		}
	})

	t.Run("unsupported action and channel return sentinel errors", func(t *testing.T) {
		adapter := NewRegistry(Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
		}).MustGet(domain.ToolCodex)
		if _, err := adapter.BuildPlan(context.Background(), domain.ToolAction("bogus"), ActionRequest{Channel: domain.ToolChannelNPM}, domain.ToolSnapshot{}); !errors.Is(err, ErrActionNotSupported) {
			t.Fatalf("err = %v, want ErrActionNotSupported", err)
		}
		if _, err := adapter.BuildPlan(context.Background(), domain.ToolAction("bogus"), ActionRequest{Channel: domain.ToolChannelHomebrew}, domain.ToolSnapshot{}); !errors.Is(err, ErrActionNotSupported) {
			t.Fatalf("err = %v, want ErrActionNotSupported", err)
		}
		if _, err := adapter.BuildPlan(context.Background(), domain.ToolActionInstall, ActionRequest{Channel: domain.ToolInstallChannel("apt")}, domain.ToolSnapshot{}); !errors.Is(err, ErrChannelUnavailable) {
			t.Fatalf("err = %v, want ErrChannelUnavailable", err)
		}
	})

	t.Run("effectiveNPMRegistry precedence and dynamic SetSettingsProvider", func(t *testing.T) {
		reg := NewRegistry(Dependencies{
			Runner:         &recordingRunner{},
			FindExecutable: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
			Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			HomeDir:        t.TempDir(),
		})
		adapter := reg.MustGet(domain.ToolCodex).(*commandAdapter)

		// Default is official registry.
		if got := adapter.effectiveNPMRegistry(ActionRequest{}); got != domain.OfficialNPMRegistry {
			t.Fatalf("default registry = %q, want %q", got, domain.OfficialNPMRegistry)
		}
		// Dynamic provider: system mode -> empty string (let npm use its own config).
		reg.SetSettingsProvider(func() domain.ToolSettings {
			return domain.ToolSettings{NPMRegistryMode: domain.ToolRegistrySystem}
		})
		if got := adapter.effectiveNPMRegistry(ActionRequest{}); got != "" {
			t.Fatalf("system mode registry = %q, want empty", got)
		}
		// Explicit request.Registry overrides provider.
		if got := adapter.effectiveNPMRegistry(ActionRequest{Registry: " https://mirror.example/ "}); got != "https://mirror.example/" {
			t.Fatalf("explicit registry = %q", got)
		}
		// ForceOfficialRegistry overrides everything.
		if got := adapter.effectiveNPMRegistry(ActionRequest{Registry: "https://mirror.example/", ForceOfficialRegistry: true}); got != domain.OfficialNPMRegistry {
			t.Fatalf("forced official registry = %q", got)
		}
		// Unknown registry mode falls back to official.
		reg.SetSettingsProvider(func() domain.ToolSettings {
			return domain.ToolSettings{NPMRegistryMode: domain.ToolRegistryMode("weird")}
		})
		if got := adapter.effectiveNPMRegistry(ActionRequest{}); got != domain.OfficialNPMRegistry {
			t.Fatalf("unknown mode registry = %q, want official", got)
		}
	})
}

func TestChannelScopePathNVMAndRegistryHelpers(t *testing.T) {
	t.Run("inferChannel", func(t *testing.T) {
		cases := map[string]domain.ToolInstallChannel{
			"/opt/homebrew/bin/codex":                      domain.ToolChannelHomebrew,
			"/usr/local/Caskroom/claude-code/1.0/claude":   domain.ToolChannelHomebrew,
			"/opt/homebrew/Cellar/opencode/1.0/bin/op":     domain.ToolChannelHomebrew,
			"/Users/u/.nvm/lib/node_modules/@openai/codex": domain.ToolChannelNPM,
			"/Users/u/.cache/npm/bin/codex":                domain.ToolChannelNPM,
			"/usr/local/bin/custom-tool":                   domain.ToolChannelUnknown,
		}
		for p, want := range cases {
			if got := inferChannel(p); got != want {
				t.Errorf("inferChannel(%q) = %q, want %q", p, got, want)
			}
		}
	})

	t.Run("inferScope prevents home prefix spoofing", func(t *testing.T) {
		if got := inferScope("/Users/alice/bin/codex", "/Users/alice"); got != domain.ToolScopeUser {
			t.Fatalf("inside home = %q, want user", got)
		}
		if got := inferScope("/Users/alice-other/bin/codex", "/Users/alice"); got != domain.ToolScopeSystem {
			t.Fatalf("sibling home prefix = %q, want system", got)
		}
		if got := inferScope("/opt/homebrew/bin/codex", "/Users/alice"); got != domain.ToolScopeSystem {
			t.Fatalf("system path = %q, want system", got)
		}
		if got := inferScope("relative/bin/codex", ""); got != domain.ToolScopeUnknown {
			t.Fatalf("relative path = %q, want unknown", got)
		}
	})

	t.Run("prependPath", func(t *testing.T) {
		sep := string(os.PathListSeparator)
		if got := prependPath("", "/usr/bin"); got != "/usr/bin" {
			t.Fatalf("empty dir = %q", got)
		}
		if got := prependPath("/custom/bin", ""); got != "/custom/bin" {
			t.Fatalf("empty current = %q", got)
		}
		if got := prependPath("/custom/bin", "/custom/bin"+sep+"/usr/bin"); got != "/custom/bin"+sep+"/usr/bin" {
			t.Fatalf("already prefixed = %q", got)
		}
		if got := prependPath("/custom/bin", "/usr/bin"); got != "/custom/bin"+sep+"/usr/bin" {
			t.Fatalf("prepended = %q", got)
		}
	})

	t.Run("normalizeRegistryURL", func(t *testing.T) {
		cases := []struct {
			raw  string
			want string
		}{
			{"https://registry.npmjs.org", "https://registry.npmjs.org/"},
			{"  https://registry.npmmirror.com/  ", "https://registry.npmmirror.com/"},
			{"http://127.0.0.1:4873", "http://127.0.0.1:4873/"},
			{"", ""},
			{"undefined", ""},
			{"NULL", ""},
			{"ftp://example.com/", ""},
			{"https://", ""},
			{"not-a-url", ""},
		}
		for _, tc := range cases {
			if got := normalizeRegistryURL(tc.raw); got != tc.want {
				t.Errorf("normalizeRegistryURL(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		}
	})

	t.Run("readNVMDefaultAlias and mismatch diagnostic", func(t *testing.T) {
		home := t.TempDir()
		if got := readNVMDefaultAlias(""); got != "" {
			t.Fatalf("empty home = %q", got)
		}
		if got := readNVMDefaultAlias(home); got != "" {
			t.Fatalf("missing alias file = %q", got)
		}
		aliasDir := filepath.Join(home, ".nvm", "alias")
		if err := os.MkdirAll(aliasDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(aliasDir, "default"), []byte("22.18.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readNVMDefaultAlias(home); got != "v22.18.0" {
			t.Fatalf("numeric alias = %q, want v22.18.0", got)
		}
		if err := os.WriteFile(filepath.Join(aliasDir, "default"), []byte("lts/*\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := readNVMDefaultAlias(home); got != "lts/*" {
			t.Fatalf("symbolic alias = %q, want lts/*", got)
		}

		// Verify Detect attaches NVM default mismatch note when running under a different node version.
		if err := os.WriteFile(filepath.Join(aliasDir, "default"), []byte("22.18.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		deps := Dependencies{
			Runner:         &recordingRunner{result: appruntime.CommandResult{Stdout: "0.178.0"}},
			FindExecutable: func(name string) (string, error) { return filepath.Join(home, ".nvm", "versions", "node", "v20.10.0", "bin", name), nil },
			FindAllExecutables: func(name string) []string {
				return []string{
					filepath.Join(home, ".nvm", "versions", "node", "v20.10.0", "bin", name),
					filepath.Join(home, ".nvm", "versions", "node", "v22.18.0", "bin", name),
				}
			},
			ResolvePath: func(p string) (string, error) { return p, nil },
			HomeDir:     home,
			Now:         time.Now,
		}
		snap, err := NewRegistry(deps).MustGet(domain.ToolCodex).Detect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		foundNote := false
		for _, d := range snap.Diagnostics {
			if d.Code == "multiple_installations" && strings.Contains(d.Detail, "v22.18.0") {
				foundNote = true
			}
		}
		if !foundNote {
			t.Fatalf("expected nvm default alias note in diagnostics: %+v", snap.Diagnostics)
		}
	})

	t.Run("defaultFindAllExecutables discovers executable binaries in temp home and PATH", func(t *testing.T) {
		home := t.TempDir()
		binName := "skillking-unit-test-synthetic-bin"

		nvmBinDir := filepath.Join(home, ".nvm", "versions", "node", "v22.0.0", "bin")
		localBinDir := filepath.Join(home, ".local", "bin")
		pathBinDir := t.TempDir()
		for _, dir := range []string{nvmBinDir, localBinDir, pathBinDir} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		exec1 := filepath.Join(nvmBinDir, binName)
		exec2 := filepath.Join(pathBinDir, binName)
		nonExec := filepath.Join(localBinDir, binName)
		if err := os.WriteFile(exec1, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(exec2, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(nonExec, []byte("not executable"), 0o644); err != nil {
			t.Fatal(err)
		}

		t.Setenv("PATH", pathBinDir)
		got := defaultFindAllExecutables(binName, home)
		if len(got) != 2 || got[0] != exec2 || got[1] != exec1 {
			t.Fatalf("defaultFindAllExecutables = %v, want [%s %s]", got, exec2, exec1)
		}
		if gotEmpty := defaultFindAllExecutables("", home); gotEmpty != nil {
			t.Fatalf("empty binary = %v, want nil", gotEmpty)
		}
	})

	t.Run("DetectSystemNPMRegistry honors env, runner, npmrc, and official fallback", func(t *testing.T) {
		home := t.TempDir()
		emptyPath := t.TempDir()
		t.Setenv("npm_config_registry", "")
		t.Setenv("NPM_CONFIG_REGISTRY", "")
		t.Setenv("PATH", emptyPath)

		// 1. Falls back to official when nothing configured.
		if got := DetectSystemNPMRegistry(context.Background(), nil, home); got != domain.OfficialNPMRegistry {
			t.Fatalf("fallback = %q, want %q", got, domain.OfficialNPMRegistry)
		}

		// 2. Reads .npmrc inside isolated temp homeDir (ignoring comments).
		npmrc := "# comment\n; semicolon\nregistry=https://registry.npmmirror.com\n"
		if err := os.WriteFile(filepath.Join(home, ".npmrc"), []byte(npmrc), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := DetectSystemNPMRegistry(context.Background(), nil, home); got != "https://registry.npmmirror.com/" {
			t.Fatalf("npmrc = %q, want https://registry.npmmirror.com/", got)
		}

		// 3. Runner output overrides .npmrc when npm is on PATH.
		fakeBin := filepath.Join(emptyPath, "npm")
		if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		runner := &recordingRunner{result: appruntime.CommandResult{Stdout: "https://npm.corp.example\n"}}
		if got := DetectSystemNPMRegistry(context.Background(), runner, home); got != "https://npm.corp.example/" {
			t.Fatalf("runner = %q, want https://npm.corp.example/", got)
		}

		// 4. NPM_CONFIG_REGISTRY overrides runner, and lowercase npm_config_registry wins highest.
		t.Setenv("NPM_CONFIG_REGISTRY", "https://upper.example")
		if got := DetectSystemNPMRegistry(context.Background(), runner, home); got != "https://upper.example/" {
			t.Fatalf("NPM_CONFIG_REGISTRY = %q", got)
		}
		t.Setenv("npm_config_registry", "https://lower.example")
		if got := DetectSystemNPMRegistry(context.Background(), runner, home); got != "https://lower.example/" {
			t.Fatalf("npm_config_registry = %q", got)
		}

		// 5. Invalid env registry values are ignored and fall through to the next valid source.
		t.Setenv("npm_config_registry", "not-a-url")
		t.Setenv("NPM_CONFIG_REGISTRY", "https://upper.example")
		if got := DetectSystemNPMRegistry(context.Background(), runner, home); got != "https://upper.example/" {
			t.Fatalf("invalid lower env fallback = %q, want https://upper.example/", got)
		}
		t.Setenv("NPM_CONFIG_REGISTRY", "undefined")
		if got := DetectSystemNPMRegistry(context.Background(), runner, home); got != "https://npm.corp.example/" {
			t.Fatalf("both invalid env fallback to runner = %q, want https://npm.corp.example/", got)
		}
		if got := DetectSystemNPMRegistry(context.Background(), nil, home); got != "https://registry.npmmirror.com/" {
			t.Fatalf("both invalid env fallback to npmrc = %q, want https://registry.npmmirror.com/", got)
		}
		if got := DetectSystemNPMRegistry(context.Background(), nil, t.TempDir()); got != domain.OfficialNPMRegistry {
			t.Fatalf("both invalid env fallback to official = %q, want %q", got, domain.OfficialNPMRegistry)
		}
	})

	t.Run("defaultHTTPGet against local test server", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/fail" {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":"9.8.7"}`))
		}))
		defer srv.Close()

		body, err := defaultHTTPGet(context.Background(), srv.URL+"/ok")
		if err != nil || string(body) != `{"version":"9.8.7"}` {
			t.Fatalf("ok body=%q err=%v", string(body), err)
		}
		if _, err := defaultHTTPGet(context.Background(), srv.URL+"/fail"); err == nil {
			t.Fatalf("expected error on 502 status")
		}
		if _, err := defaultHTTPGet(context.Background(), "://bad-url"); err == nil {
			t.Fatalf("expected error on invalid URL")
		}
	})
}
