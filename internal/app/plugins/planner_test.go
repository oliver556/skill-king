package plugins

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	"github.com/oliver556/skill-king/internal/store"
)

func TestLifecyclePlansUseOnlyNativeHostActions(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	installed := observed("demo", "community", "1.2.3", root, true)
	installed.AvailableVersion = "1.3.0"
	service := newPlannerTestService(t, installed)

	tests := []struct {
		id   string
		kind domain.PlanKind
		want []string
	}{
		{installed.ID, domain.PlanKindPluginDisable, []string{"set_plugin_enabled", "verify_plugin_disabled"}},
		{installed.ID, domain.PlanKindPluginUpdate, []string{"codex_plugin_remove", "codex_plugin_add", "restore_plugin_enabled_state", "verify_plugin_updated"}},
		{installed.ID, domain.PlanKindPluginUninstall, []string{"codex_plugin_remove", "verify_plugin_uninstalled"}},
	}
	for _, test := range tests {
		plugin, err := service.Get(context.Background(), test.id)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := service.CreatePlan(context.Background(), PlanRequest{PluginID: test.id, Kind: test.kind, ExpectedContentHash: plugin.ContentHash})
		if err != nil {
			t.Fatalf("CreatePlan(%s): %v", test.kind, err)
		}
		if len(plan.Actions) != len(test.want) {
			t.Fatalf("%s actions = %+v", test.kind, plan.Actions)
		}
		for index, action := range plan.Actions {
			if action.Kind != test.want[index] {
				t.Errorf("%s action %d = %q, want %q", test.kind, index, action.Kind, test.want[index])
			}
			if action.Kind == "copy_plugin_package" || action.Kind == "upsert_plugin_marketplace" {
				t.Fatalf("%s contains package-ownership action %+v", test.kind, action)
			}
		}
		if plan.Plugin.OriginalSelector != plugin.Selector || plan.Plugin.InstallationRef != plugin.Selector {
			t.Fatalf("%s selector context = %+v", test.kind, plan.Plugin)
		}
		if len(plan.Risks) == 0 || !strings.Contains(plan.Risks[0], "Quit Codex Desktop") {
			t.Fatalf("%s risks = %v", test.kind, plan.Risks)
		}
	}
}

func TestCreatePlanExplainsUnavailableOperation(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	installed := observed("demo", "community", "1.2.3", root, true)
	service := newPlannerTestService(t, installed)
	plugin, err := service.Get(context.Background(), installed.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.CreatePlan(context.Background(), PlanRequest{PluginID: plugin.ID, Kind: domain.PlanKindPluginEnable, ExpectedContentHash: plugin.ContentHash})
	if err == nil {
		t.Fatal("CreatePlan() error = nil")
	}
	for _, detail := range []string{"plugin_enable", "installation=installed", "enabled=enabled", "update=current"} {
		if !strings.Contains(err.Error(), detail) {
			t.Fatalf("CreatePlan() error = %q, want %q", err, detail)
		}
	}
}

func newPlannerTestService(t *testing.T, plugins ...pluginadapter.ObservedPlugin) *Service {
	t.Helper()
	data := t.TempDir()
	return NewService(ServiceOptions{
		Adapter: &fakeAdapter{snapshot: pluginadapter.Snapshot{Plugins: plugins}},
		Plans:   store.NewPlanStore(filepath.Join(data, "plans")),
	})
}
