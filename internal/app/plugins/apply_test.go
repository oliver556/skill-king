// TC-031: Codex Plugin 启停/更新（含失败回滚）与非破坏卸载生命周期
package plugins

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	"github.com/oliver556/skill-king/internal/store"
)

type mutationAdapter struct {
	plugins        map[string]pluginadapter.ObservedPlugin
	added          []string
	removed        []string
	enabled        []string
	setEnabledErr  error
	addErrs        []error
	addVersions    []string
	setEnabledErrs []error
}

func (adapter *mutationAdapter) Discover(context.Context) (pluginadapter.Snapshot, error) {
	items := make([]pluginadapter.ObservedPlugin, 0, len(adapter.plugins))
	for _, item := range adapter.plugins {
		items = append(items, item)
	}
	return pluginadapter.Snapshot{Plugins: items}, nil
}
func (adapter *mutationAdapter) Add(_ context.Context, selector string) error {
	adapter.added = append(adapter.added, selector)
	call := len(adapter.added) - 1
	if call < len(adapter.addErrs) && adapter.addErrs[call] != nil {
		return adapter.addErrs[call]
	}
	item := adapter.plugins[selector]
	item.Installed = true
	item.Enabled = true
	version := item.AvailableVersion
	if call < len(adapter.addVersions) && adapter.addVersions[call] != "" {
		version = adapter.addVersions[call]
	}
	item.InstalledVersion = version
	item.Version = version
	adapter.plugins[selector] = item
	return nil
}
func (adapter *mutationAdapter) Remove(_ context.Context, selector string) error {
	adapter.removed = append(adapter.removed, selector)
	item := adapter.plugins[selector]
	item.Installed = false
	item.Enabled = false
	item.InstalledVersion = ""
	adapter.plugins[selector] = item
	return nil
}
func (adapter *mutationAdapter) SetEnabled(_ context.Context, selector string, enabled bool) error {
	adapter.enabled = append(adapter.enabled, selector+"="+map[bool]string{true: "true", false: "false"}[enabled])
	call := len(adapter.enabled) - 1
	if call < len(adapter.setEnabledErrs) && adapter.setEnabledErrs[call] != nil {
		return adapter.setEnabledErrs[call]
	}
	if adapter.setEnabledErr != nil {
		return adapter.setEnabledErr
	}
	item := adapter.plugins[selector]
	item.Enabled = enabled
	adapter.plugins[selector] = item
	return nil
}

func TestApplyUpdateReportsVerifiedRollback(t *testing.T) {
	root := pluginFixture(t, "demo", "1.3.0")
	item := observed("demo", "community", "1.2.3", root, true)
	item.AvailableVersion = "1.3.0"
	service, adapter := newApplyTestServiceWithAudit(t, item)
	adapter.addErrs = []error{errors.New("download failed"), nil}
	adapter.addVersions = []string{"", "1.2.3"}

	result, err := applyPluginPlanFailure(t, service, item.ID, domain.PlanKindPluginUpdate)
	if err == nil || !strings.Contains(err.Error(), "download failed") {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if !result.Operation.RolledBack {
		t.Fatalf("operation = %+v, want verified rollback", result.Operation)
	}
	got := adapter.plugins[item.Selector]
	if !got.Installed || !got.Enabled || got.InstalledVersion != "1.2.3" {
		t.Fatalf("restored Plugin = %+v", got)
	}
	if event := result.Operation.Events[len(result.Operation.Events)-1]; event.Kind != "rollback_succeeded" || !event.Succeeded {
		t.Fatalf("last event = %+v", event)
	}
}

func TestApplyUpdateDoesNotClaimRollbackForDifferentVersion(t *testing.T) {
	root := pluginFixture(t, "demo", "1.3.0")
	item := observed("demo", "community", "1.2.3", root, true)
	item.AvailableVersion = "1.3.0"
	service, adapter := newApplyTestServiceWithAudit(t, item)
	adapter.addErrs = []error{errors.New("download failed"), nil}
	adapter.addVersions = []string{"", "1.3.0"}

	result, err := applyPluginPlanFailure(t, service, item.ID, domain.PlanKindPluginUpdate)
	if err == nil || !strings.Contains(err.Error(), "did not restore version 1.2.3") {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if result.Operation.RolledBack {
		t.Fatalf("operation = %+v, must not claim rollback", result.Operation)
	}
	if event := result.Operation.Events[len(result.Operation.Events)-1]; event.Kind != "rollback_failed" || event.Succeeded {
		t.Fatalf("last event = %+v", event)
	}
}

func TestApplyUpdateReportsRollbackAddFailure(t *testing.T) {
	root := pluginFixture(t, "demo", "1.3.0")
	item := observed("demo", "community", "1.2.3", root, true)
	item.AvailableVersion = "1.3.0"
	service, adapter := newApplyTestServiceWithAudit(t, item)
	adapter.addErrs = []error{errors.New("update failed"), errors.New("restore failed")}

	result, err := applyPluginPlanFailure(t, service, item.ID, domain.PlanKindPluginUpdate)
	if err == nil || !strings.Contains(err.Error(), "restore failed") || result.Operation.RolledBack {
		t.Fatalf("result = %+v, error = %v", result, err)
	}
}

func TestApplyUpdateRestoresAfterEnabledStateFailure(t *testing.T) {
	root := pluginFixture(t, "demo", "1.3.0")
	item := observed("demo", "community", "1.2.3", root, true)
	item.Enabled = false
	item.AvailableVersion = "1.3.0"
	service, adapter := newApplyTestServiceWithAudit(t, item)
	adapter.addVersions = []string{"1.3.0", "1.2.3"}
	adapter.setEnabledErrs = []error{errors.New("write config failed"), nil}

	result, err := applyPluginPlanFailure(t, service, item.ID, domain.PlanKindPluginUpdate)
	if err == nil || !result.Operation.RolledBack {
		t.Fatalf("result = %+v, error = %v", result, err)
	}
	got := adapter.plugins[item.Selector]
	if got.Enabled || got.InstalledVersion != "1.2.3" {
		t.Fatalf("restored Plugin = %+v", got)
	}
}

func TestApplyRecordsActionEvents(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	item := observed("demo", "community", "1.2.3", root, true)
	service, _ := newApplyTestServiceWithAudit(t, item)

	result := applyPluginPlan(t, service, item.ID, domain.PlanKindPluginDisable)
	stored, err := service.audit.GetOperation(context.Background(), result.Operation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Events) != 4 {
		t.Fatalf("events = %+v, want started/succeeded for two actions", stored.Events)
	}
	wantKinds := []string{"action_started", "action_succeeded", "action_started", "action_succeeded"}
	for index, event := range stored.Events {
		if event.Kind != wantKinds[index] || !strings.Contains(event.Message, "Plugin") || event.Path != item.Selector {
			t.Fatalf("event %d = %+v", index, event)
		}
	}
}

func TestApplyRecordsFailedActionDetail(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	item := observed("demo", "community", "1.2.3", root, true)
	service, adapter := newApplyTestServiceWithAudit(t, item)
	adapter.setEnabledErr = errors.New("config.toml is read-only")
	plugin, err := service.Get(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), PlanRequest{PluginID: item.ID, Kind: domain.PlanKindPluginDisable, ExpectedContentHash: plugin.ContentHash})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.ApplyPlan(context.Background(), plan.ID)
	if err == nil || !strings.Contains(err.Error(), "config.toml is read-only") {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	stored, loadErr := service.audit.GetOperation(context.Background(), result.Operation.ID)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if stored.Status != domain.OperationStatusFailed || stored.Failure == nil || !strings.Contains(stored.Failure.Error.Detail, "config.toml is read-only") {
		t.Fatalf("stored operation = %+v", stored)
	}
	if len(stored.Events) != 2 || stored.Events[1].Kind != "action_failed" || stored.Events[1].Succeeded || !strings.Contains(stored.Events[1].Message, "config.toml is read-only") {
		t.Fatalf("events = %+v", stored.Events)
	}
}
func (*mutationAdapter) Capabilities() domain.PluginCapabilities {
	return domain.PluginCapabilities{Discover: true, Remove: true, UpdateMode: "reinstall", EnableDisable: true, Scope: domain.ScopeUser}
}

func TestApplyEnableDisableAndUninstallUseOriginalSelector(t *testing.T) {
	root := pluginFixture(t, "demo", "1.2.3")
	item := observed("demo", "community", "1.2.3", root, true)
	service, adapter := newApplyTestService(t, item)

	applyPluginPlan(t, service, item.ID, domain.PlanKindPluginDisable)
	applyPluginPlan(t, service, item.ID, domain.PlanKindPluginEnable)
	applyPluginPlan(t, service, item.ID, domain.PlanKindPluginUninstall)

	if len(adapter.added) != 0 || strings.Join(adapter.removed, ",") != "demo@community" {
		t.Fatalf("added=%v removed=%v", adapter.added, adapter.removed)
	}
	if strings.Join(adapter.enabled, ",") != "demo@community=false,demo@community=true" {
		t.Fatalf("enabled=%v", adapter.enabled)
	}
}

func TestApplyUpdatePreservesDisabledState(t *testing.T) {
	root := pluginFixture(t, "demo", "1.3.0")
	item := observed("demo", "community", "1.2.3", root, true)
	item.Enabled = false
	item.AvailableVersion = "1.3.0"
	service, adapter := newApplyTestService(t, item)

	result := applyPluginPlan(t, service, item.ID, domain.PlanKindPluginUpdate)
	if result.Operation.Status != domain.OperationStatusSucceeded || adapter.plugins[item.Selector].InstalledVersion != "1.3.0" {
		t.Fatalf("result=%+v plugin=%+v", result, adapter.plugins[item.Selector])
	}
	if got := adapter.enabled[len(adapter.enabled)-1]; got != "demo@community=false" {
		t.Fatalf("enabled=%v", adapter.enabled)
	}
}

func newApplyTestService(t *testing.T, items ...pluginadapter.ObservedPlugin) (*Service, *mutationAdapter) {
	t.Helper()
	plugins := map[string]pluginadapter.ObservedPlugin{}
	for _, item := range items {
		plugins[item.Selector] = item
	}
	adapter := &mutationAdapter{plugins: plugins}
	data := t.TempDir()
	return NewService(ServiceOptions{Adapter: adapter, Plans: store.NewPlanStore(filepath.Join(data, "plans"))}), adapter
}

func newApplyTestServiceWithAudit(t *testing.T, items ...pluginadapter.ObservedPlugin) (*Service, *mutationAdapter) {
	t.Helper()
	service, adapter := newApplyTestService(t, items...)
	database, err := store.OpenSQLite(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	audit, err := store.NewAuditStore(database)
	if err != nil {
		t.Fatal(err)
	}
	service.audit = audit
	return service, adapter
}

func applyPluginPlan(t *testing.T, service *Service, id string, kind domain.PlanKind) ApplyResult {
	t.Helper()
	plugin, err := service.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), PlanRequest{PluginID: id, Kind: kind, ExpectedContentHash: plugin.ContentHash})
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.ApplyPlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func applyPluginPlanFailure(t *testing.T, service *Service, id string, kind domain.PlanKind) (ApplyResult, error) {
	t.Helper()
	plugin, err := service.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), PlanRequest{PluginID: id, Kind: kind, ExpectedContentHash: plugin.ContentHash})
	if err != nil {
		t.Fatal(err)
	}
	return service.ApplyPlan(context.Background(), plan.ID)
}
