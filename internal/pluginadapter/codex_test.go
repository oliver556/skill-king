package pluginadapter

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

type recordingRunner struct {
	results []appruntime.CommandResult
	errors  []error
	specs   []domain.ToolCommandSpec
}

func (runner *recordingRunner) Run(_ context.Context, spec domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	runner.specs = append(runner.specs, spec)
	result := runner.results[0]
	runner.results = runner.results[1:]
	if len(runner.errors) == 0 {
		return result, nil
	}
	err := runner.errors[0]
	runner.errors = runner.errors[1:]
	return result, err
}

func TestCodexDiscoverIncludesRedactedCommandDiagnostic(t *testing.T) {
	runner := &recordingRunner{
		results: []appruntime.CommandResult{{Stderr: "marketplace root does not contain a supported manifest"}},
		errors:  []error{errors.New("command failed: exit status 1")},
	}
	adapter := NewCodex(CodexOptions{Runner: runner, Executable: "codex"})

	_, err := adapter.Discover(context.Background())
	if err == nil || !strings.Contains(err.Error(), "marketplace root does not contain a supported manifest") {
		t.Fatalf("Discover() error = %v", err)
	}
}

func TestCodexDiscoverParsesOfficialJSON(t *testing.T) {
	pluginJSON, err := os.ReadFile(filepath.Join("testdata", "codex_plugin_list.json"))
	if err != nil {
		t.Fatal(err)
	}
	marketplaceJSON, err := os.ReadFile(filepath.Join("testdata", "codex_marketplace_list.json"))
	if err != nil {
		t.Fatal(err)
	}
	runner := &recordingRunner{results: []appruntime.CommandResult{{Stdout: string(marketplaceJSON)}, {Stdout: string(pluginJSON)}}}
	adapter := NewCodex(CodexOptions{Runner: runner, Executable: "codex", CodexHome: "/codex-home"})

	snapshot, err := adapter.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Plugins) != 1 || len(snapshot.Marketplaces) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	wantArgs := []string{"plugin", "list", "--json"}
	if !reflect.DeepEqual(runner.specs[1].Args, wantArgs) {
		t.Fatalf("Plugin list args = %v, want %v", runner.specs[1].Args, wantArgs)
	}
	installed := snapshot.Plugins[0]
	if installed.Selector != "demo@community" || !installed.Installed || !installed.Enabled {
		t.Fatalf("installed = %+v", installed)
	}
	wantRuntime := filepath.Join("/codex-home", "plugins", "cache", "community", "demo", "1.2.3")
	if installed.RuntimePath != wantRuntime {
		t.Fatalf("RuntimePath = %q, want %q", installed.RuntimePath, wantRuntime)
	}
}

func TestParseCodexPluginsIgnoresAvailableOnlyEntries(t *testing.T) {
	raw := `{
  "installed": [],
  "available": [{"pluginId":"new@community","name":"new","marketplaceName":"community","version":"1.0.0","installed":false,"enabled":false,"source":{"path":"/new"},"marketplaceSource":{"source":"/market"}}]
}`
	plugins, err := parseCodexPlugins(raw, "/codex-home")
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 0 {
		t.Fatalf("plugins = %+v, want installed inventory only", plugins)
	}
}

func TestParseCodexPluginsMergesInstalledAndAvailableEvidenceBySelector(t *testing.T) {
	raw := `{
  "installed": [{"pluginId":"demo@community","name":"demo","marketplaceName":"community","version":"1.2.3","installed":true,"enabled":false,"source":{"path":"/old"},"marketplaceSource":{"source":"/market"}}],
  "available": [{"pluginId":"demo@community","name":"demo","marketplaceName":"community","version":"1.3.0","installed":false,"enabled":false,"source":{"path":"/new"},"marketplaceSource":{"source":"/market"}}]
}`
	plugins, err := parseCodexPlugins(raw, "/codex-home")
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 1 {
		t.Fatalf("plugins = %+v", plugins)
	}
	plugin := plugins[0]
	if plugin.InstalledVersion != "1.2.3" || plugin.AvailableVersion != "1.3.0" || plugin.SourcePath != "/new" || plugin.Enabled {
		t.Fatalf("plugin = %+v", plugin)
	}
}

func TestParseCodexPluginsReadsAvailableVersionFromInstalledSourceManifest(t *testing.T) {
	source := filepath.Join(t.TempDir(), "demo")
	if err := os.MkdirAll(filepath.Join(source, ".codex-plugin"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".codex-plugin", "plugin.json"), []byte(`{"name":"demo","version":"1.3.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "installed": [{"pluginId":"demo@community","name":"demo","marketplaceName":"community","version":"1.2.3","installed":true,"enabled":true,"source":{"source":"local","path":` + quotedJSON(t, source) + `},"marketplaceSource":{"sourceType":"local","source":"/market"}}],
  "available": []
}`

	plugins, err := parseCodexPlugins(raw, "/codex-home")
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 1 || plugins[0].InstalledVersion != "1.2.3" || plugins[0].AvailableVersion != "1.3.0" {
		t.Fatalf("plugins = %+v", plugins)
	}
}

func quotedJSON(t *testing.T, value string) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestCodexCommandsUseOfficialArgumentArrays(t *testing.T) {
	runner := &recordingRunner{results: []appruntime.CommandResult{{Stdout: `{}`}, {Stdout: `{}`}}}
	adapter := NewCodex(CodexOptions{Runner: runner, Executable: "codex", CodexHome: "/codex-home"})
	ctx := context.Background()
	if err := adapter.Add(ctx, "demo@community"); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Remove(ctx, "demo@community"); err != nil {
		t.Fatal(err)
	}

	want := [][]string{
		{"plugin", "add", "demo@community", "--json"},
		{"plugin", "remove", "demo@community", "--json"},
	}
	for index, spec := range runner.specs {
		if !reflect.DeepEqual(spec.Args, want[index]) {
			t.Errorf("command %d args = %v, want %v", index, spec.Args, want[index])
		}
	}
}

func TestCodexRejectsUntrustedSelector(t *testing.T) {
	adapter := NewCodex(CodexOptions{Runner: &recordingRunner{}, Executable: "codex", CodexHome: "/codex-home"})
	if err := adapter.Add(context.Background(), "demo;rm@community"); err == nil {
		t.Fatal("Add() error = nil")
	}
}

func TestCodexCapabilitiesMatchCurrentCLI(t *testing.T) {
	capabilities := NewCodex(CodexOptions{}).Capabilities()
	if !capabilities.Discover || !capabilities.Remove || !capabilities.EnableDisable || capabilities.HotReload {
		t.Fatalf("Capabilities() = %+v", capabilities)
	}
}
