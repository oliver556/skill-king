// TC-030: Codex Plugin 发现、来源分组与注册链完全接管
package plugins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
)

type fakeAdapter struct {
	snapshot pluginadapter.Snapshot
	err      error
}

func (adapter *fakeAdapter) Discover(context.Context) (pluginadapter.Snapshot, error) {
	return adapter.snapshot, adapter.err
}
func (*fakeAdapter) Add(context.Context, string) error              { return nil }
func (*fakeAdapter) Remove(context.Context, string) error           { return nil }
func (*fakeAdapter) SetEnabled(context.Context, string, bool) error { return nil }
func (*fakeAdapter) Capabilities() domain.PluginCapabilities {
	return domain.PluginCapabilities{Discover: true, Remove: true, UpdateMode: "reinstall", EnableDisable: true, Scope: domain.ScopeUser}
}

func TestDiscoverReturnsDiagnosticWhenCodexInventoryIsUnavailable(t *testing.T) {
	service := NewService(ServiceOptions{Adapter: &fakeAdapter{err: errors.New("configured Marketplace manifest is invalid")}})
	snapshot, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Plugins) != 0 || len(snapshot.Diagnostics) != 1 || snapshot.Diagnostics[0].Code != "codex_plugin_discovery_failed" {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}

func TestDiscoverIncludesOnlyInstalledPlugins(t *testing.T) {
	installedRoot := pluginFixture(t, "demo", "1.2.3")
	availableRoot := pluginFixture(t, "sites", "0.1.30")
	service := NewService(ServiceOptions{Adapter: &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: []pluginadapter.ObservedPlugin{
		observed("demo", "community", "1.2.3", installedRoot, true),
		observed("sites", "openai-bundled", "0.1.30", availableRoot, false),
	}}}})

	snapshot, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Plugins) != 1 {
		t.Fatalf("plugins = %+v", snapshot.Plugins)
	}
	installed := snapshot.Plugins[0]
	if installed.InstallationState != domain.PluginInstallationInstalled || installed.EnabledState != domain.PluginEnabled || installed.UpdateState != domain.PluginUpdateCurrent {
		t.Fatalf("installed = %+v", installed)
	}
	if snapshot.Summary.Installed != 1 || snapshot.Summary.Enabled != 1 {
		t.Fatalf("summary = %+v", snapshot.Summary)
	}
}

func TestListRefreshesCodexStateInsteadOfReturningCachedSnapshot(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	item := observed("demo", "community", "1.2.3", root, true)
	adapter := &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: []pluginadapter.ObservedPlugin{item}}}
	service := NewService(ServiceOptions{Adapter: adapter})

	first, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if first.Plugins[0].EnabledState != domain.PluginEnabled {
		t.Fatalf("first enabled state = %s", first.Plugins[0].EnabledState)
	}

	item.Enabled = false
	adapter.snapshot.Plugins[0] = item
	second, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.Plugins[0].EnabledState != domain.PluginDisabled {
		t.Fatalf("second enabled state = %s, want fresh disabled state", second.Plugins[0].EnabledState)
	}
}

func TestDiscoverMarksNewerMarketplaceVersionAndAutoManagedSources(t *testing.T) {
	communityRoot := pluginFixture(t, "demo", "1.3.0")
	bundledRoot := pluginFixture(t, "browser", "0.2.0")
	community := observed("demo", "community", "1.2.3", communityRoot, true)
	community.AvailableVersion = "1.3.0"
	bundled := observed("browser", "openai-bundled", "0.2.0", bundledRoot, true)
	service := NewService(ServiceOptions{Adapter: &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: []pluginadapter.ObservedPlugin{community, bundled}}}})

	snapshot, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Plugins[1].UpdateState != domain.PluginUpdateAvailable {
		t.Fatalf("community = %+v", snapshot.Plugins[1])
	}
	if snapshot.Plugins[0].UpdateState != domain.PluginUpdateAutoManaged {
		t.Fatalf("bundled = %+v", snapshot.Plugins[0])
	}
}

func TestDiscoverInspectsInstalledRuntimeCopy(t *testing.T) {
	marketplaceRoot := pluginFixture(t, "demo", "9.9.9")
	runtimeRoot := pluginFixture(t, "demo", "1.2.3")
	item := observed("demo", "community", "1.2.3", marketplaceRoot, true)
	item.RuntimePath = runtimeRoot
	service := NewService(ServiceOptions{Adapter: &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: []pluginadapter.ObservedPlugin{item}}}})

	snapshot, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, _, runtimeHash, _ := inspectPluginPackage(runtimeRoot)
	if snapshot.Plugins[0].ContentHash != runtimeHash {
		t.Fatalf("plugin = %+v", snapshot.Plugins[0])
	}
}

func TestBrokenRuntimeStillHasStateHashForUninstall(t *testing.T) {
	item := observed("broken", "community", "1.0.0", filepath.Join(t.TempDir(), "missing"), true)
	service := newPlannerTestService(t, item)
	plugin, err := service.Get(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if plugin.HealthState != domain.PluginHealthBroken || plugin.ContentHash == "" {
		t.Fatalf("broken Plugin = %+v", plugin)
	}
	if _, err := service.CreatePlan(context.Background(), PlanRequest{
		PluginID: plugin.ID, Kind: domain.PlanKindPluginUninstall, ExpectedContentHash: plugin.ContentHash,
	}); err != nil {
		t.Fatalf("CreatePlan(plugin_uninstall): %v", err)
	}
}

func TestDiscoverKeepsSameNameFromDifferentMarketplacesDistinct(t *testing.T) {
	root := pluginFixture(t, "demo", "1.0.0")
	service := NewService(ServiceOptions{Adapter: &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: []pluginadapter.ObservedPlugin{
		observed("demo", "one", "1.0.0", root, true),
		observed("demo", "two", "1.0.0", root, true),
	}}}})
	snapshot, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Plugins[0].ID == snapshot.Plugins[1].ID {
		t.Fatalf("IDs collide: %+v", snapshot.Plugins)
	}
}

func observed(name, marketplace, version, sourcePath string, installed bool) pluginadapter.ObservedPlugin {
	item := pluginadapter.ObservedPlugin{
		ID: domain.NewObservedPluginID(domain.HarnessCodex, marketplace, name), Selector: name + "@" + marketplace,
		Name: name, MarketplaceName: marketplace, Version: version, Installed: installed,
		Enabled: installed, SourcePath: sourcePath, MarketplaceRoot: filepath.Dir(filepath.Dir(sourcePath)),
		InstallPolicy: "AVAILABLE", RuntimePath: sourcePath,
	}
	if installed {
		item.InstalledVersion = version
	} else {
		item.AvailableVersion = version
	}
	return item
}

func pluginFixture(t *testing.T, name, version string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	writeFixture(t, filepath.Join(root, ".codex-plugin", "plugin.json"), `{
  "name":"`+name+`", "version":"`+version+`", "description":"Demo plugin",
  "skills":"./skills/", "mcpServers":"./.mcp.json", "apps":"./.app.json"
}`)
	writeFixture(t, filepath.Join(root, "skills", "one", "SKILL.md"), "# One\n")
	writeFixture(t, filepath.Join(root, "skills", "two", "SKILL.md"), "# Two\n")
	writeFixture(t, filepath.Join(root, ".mcp.json"), `{"mcpServers":{"demo-mcp":{"command":"demo"}}}`)
	writeFixture(t, filepath.Join(root, ".app.json"), `{"apps":{"demo-app":{"name":"Demo"}}}`)
	return root
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
