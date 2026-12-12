package plugins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
	"github.com/oliver556/skill-king/internal/store"
)

func TestCodexIntegrationLifecycleUsesIsolatedHome(t *testing.T) {
	if os.Getenv("SKILL_KING_CODEX_INTEGRATION") != "1" {
		t.Skip("set SKILL_KING_CODEX_INTEGRATION=1 to run the real Codex Plugin lifecycle")
	}
	codex, err := exec.LookPath("codex")
	if err != nil {
		t.Skip("codex executable is unavailable")
	}
	realConfig := filepath.Join(userHomeDir(t), ".codex", "config.toml")
	realConfigBefore := fileDigest(t, realConfig)
	t.Cleanup(func() {
		if got := fileDigest(t, realConfig); got != realConfigBefore {
			t.Errorf("real Codex config changed: before=%s after=%s", realConfigBefore, got)
		}
	})

	ctx := context.Background()
	codexHome := t.TempDir()
	marketplace := createIntegrationMarketplace(t, "1.0.0")
	runCodexIntegrationCommand(t, ctx, codex, codexHome, "plugin", "marketplace", "add", marketplace, "--json")
	runCodexIntegrationCommand(t, ctx, codex, codexHome, "plugin", "add", "fixture@skill-king-integration", "--json")

	data := t.TempDir()
	database, err := store.OpenSQLite(filepath.Join(data, "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	audit, err := store.NewAuditStore(database)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(ServiceOptions{
		Adapter: pluginadapter.NewCodex(pluginadapter.CodexOptions{
			Runner: appruntime.CommandRunner{}, Executable: codex, CodexHome: codexHome,
		}),
		Plans: store.NewPlanStore(filepath.Join(data, "plans")), Audit: audit,
	})

	plugin := integrationPlugin(t, service, ctx)
	applyIntegrationPlan(t, service, ctx, plugin, domain.PlanKindPluginDisable)
	plugin = integrationPlugin(t, service, ctx)
	if plugin.EnabledState != domain.PluginDisabled {
		t.Fatalf("disabled Plugin state = %s", plugin.EnabledState)
	}
	applyIntegrationPlan(t, service, ctx, plugin, domain.PlanKindPluginEnable)
	plugin = integrationPlugin(t, service, ctx)
	if plugin.EnabledState != domain.PluginEnabled {
		t.Fatalf("enabled Plugin state = %s", plugin.EnabledState)
	}

	writeIntegrationPluginManifest(t, marketplace, "1.1.0")
	if _, err := service.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	plugin = integrationPlugin(t, service, ctx)
	if plugin.UpdateState != domain.PluginUpdateAvailable || plugin.AvailableVersion != "1.1.0" {
		t.Fatalf("update evidence = %+v", plugin)
	}
	applyIntegrationPlan(t, service, ctx, plugin, domain.PlanKindPluginUpdate)
	plugin = integrationPlugin(t, service, ctx)
	if plugin.InstalledVersion != "1.1.0" {
		t.Fatalf("updated version = %q", plugin.InstalledVersion)
	}

	applyIntegrationPlan(t, service, ctx, plugin, domain.PlanKindPluginUninstall)
	snapshot, err := service.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Plugins) != 0 {
		t.Fatalf("Plugins after uninstall = %+v", snapshot.Plugins)
	}
}

func createIntegrationMarketplace(t *testing.T, version string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".agents", "plugins"), 0o700); err != nil {
		t.Fatal(err)
	}
	marketplace := `{
  "name": "skill-king-integration",
  "interface": { "displayName": "Skill King Integration" },
  "plugins": [{
    "name": "fixture",
    "source": { "source": "local", "path": "./plugins/fixture" },
    "policy": { "installation": "AVAILABLE", "authentication": "ON_INSTALL" },
    "category": "Productivity"
  }]
}`
	if err := os.WriteFile(filepath.Join(root, ".agents", "plugins", "marketplace.json"), []byte(marketplace), 0o600); err != nil {
		t.Fatal(err)
	}
	writeIntegrationPluginManifest(t, root, version)
	return root
}

func writeIntegrationPluginManifest(t *testing.T, marketplace, version string) {
	t.Helper()
	pluginRoot := filepath.Join(marketplace, "plugins", "fixture")
	if err := os.MkdirAll(filepath.Join(pluginRoot, ".codex-plugin"), 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `{
  "name": "fixture",
  "version": "` + version + `",
  "description": "Skill King isolated lifecycle fixture",
  "author": { "name": "Skill King" },
  "license": "MIT",
  "interface": {
    "displayName": "Fixture",
    "shortDescription": "Isolated lifecycle fixture",
    "longDescription": "Validates Plugin lifecycle without touching the real Codex home.",
    "developerName": "Skill King",
    "category": "Productivity",
    "capabilities": ["Interactive"]
  }
}`
	if err := os.WriteFile(filepath.Join(pluginRoot, ".codex-plugin", "plugin.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
}

func runCodexIntegrationCommand(t *testing.T, ctx context.Context, executable, codexHome string, args ...string) appruntime.CommandResult {
	t.Helper()
	result, err := (appruntime.CommandRunner{}).Run(ctx, domain.ToolCommandSpec{
		Executable: executable, Args: args, Environment: map[string]string{"CODEX_HOME": codexHome}, TimeoutSeconds: 60,
	})
	if err != nil {
		t.Fatalf("codex %v: %v\n%s", args, err, result.Stderr)
	}
	return result
}

func integrationPlugin(t *testing.T, service *Service, ctx context.Context) Plugin {
	t.Helper()
	snapshot, err := service.Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Diagnostics) > 0 {
		t.Fatalf("Plugin diagnostics = %+v", snapshot.Diagnostics)
	}
	if len(snapshot.Plugins) != 1 {
		t.Fatalf("Plugins = %+v", snapshot.Plugins)
	}
	return snapshot.Plugins[0]
}

func applyIntegrationPlan(t *testing.T, service *Service, ctx context.Context, plugin Plugin, kind domain.PlanKind) {
	t.Helper()
	plan, err := service.CreatePlan(ctx, PlanRequest{PluginID: plugin.ID, Kind: kind, ExpectedContentHash: plugin.ContentHash})
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.ApplyPlan(ctx, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(%s): %v; operation=%+v", kind, err, result.Operation)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded || len(result.Operation.Events) != len(plan.Actions)*2 {
		t.Fatalf("ApplyPlan(%s) operation = %+v", kind, result.Operation)
	}
}

func userHomeDir(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	return home
}

func fileDigest(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "missing"
	}
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}
