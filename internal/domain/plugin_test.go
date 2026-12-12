package domain

import "testing"

func TestNewObservedPluginIDIncludesHarnessMarketplaceAndName(t *testing.T) {
	got := NewObservedPluginID(HarnessCodex, "openai-curated", "github")
	if got != "codex:openai-curated:github" {
		t.Fatalf("NewObservedPluginID() = %q", got)
	}
}

func TestPluginLifecycleStatesValidate(t *testing.T) {
	for _, state := range []PluginInstallationState{PluginInstallationInstalled, PluginInstallationUninstalling} {
		if !state.Valid() {
			t.Errorf("PluginInstallationState(%q).Valid() = false", state)
		}
	}
	if PluginInstallationState("available").Valid() {
		t.Fatal("available Plugin installation state remains valid")
	}
	for _, state := range []PluginEnabledState{PluginEnabled, PluginDisabled, PluginEnabledUnknown} {
		if !state.Valid() {
			t.Errorf("PluginEnabledState(%q).Valid() = false", state)
		}
	}
	for _, state := range []PluginUpdateState{PluginUpdateCurrent, PluginUpdateAvailable, PluginUpdateAutoManaged, PluginUpdateUnknown} {
		if !state.Valid() {
			t.Errorf("PluginUpdateState(%q).Valid() = false", state)
		}
	}
	for _, state := range []PluginHealthState{PluginHealthHealthy, PluginHealthDrifted, PluginHealthBroken, PluginHealthOperationFailed} {
		if !state.Valid() {
			t.Errorf("PluginHealthState(%q).Valid() = false", state)
		}
	}
}

func TestPluginPlanKinds(t *testing.T) {
	want := []PlanKind{
		PlanKindPluginEnable,
		PlanKindPluginDisable,
		PlanKindPluginUpdate,
		PlanKindPluginUninstall,
	}
	for _, kind := range want {
		if !kind.Plugin() {
			t.Errorf("PlanKind(%q).Plugin() = false", kind)
		}
	}
	if PlanKindAdopt.Plugin() {
		t.Fatal("PlanKindAdopt.Plugin() = true")
	}
}
