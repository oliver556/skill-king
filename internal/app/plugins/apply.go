// REQ-022: Codex Plugin 启停/更新（含失败回滚）与非破坏卸载生命周期
package plugins

import (
	"context"
	"errors"
	"fmt"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
)

type ApplyResult struct {
	Operation domain.Operation `json:"operation"`
	Snapshot  Snapshot         `json:"snapshot"`
}

func (service *Service) ApplyPlan(ctx context.Context, planID string) (ApplyResult, error) {
	if service.plans == nil {
		return ApplyResult{}, errors.New("Plugin Apply dependencies are unavailable")
	}
	service.applyMu.Lock()
	defer service.applyMu.Unlock()
	plan, err := service.plans.Load(planID)
	if err != nil {
		return ApplyResult{}, err
	}
	if !plan.Kind.Plugin() || plan.Status != domain.PlanStatusDraft || !plan.CanApply || plan.Plugin == nil {
		return ApplyResult{}, errors.New("Plugin Plan is not applicable")
	}
	if service.now().After(plan.ExpiresAt) {
		plan.Status = domain.PlanStatusExpired
		_ = service.plans.Update(plan, domain.PlanStatusDraft)
		return ApplyResult{}, errors.New("Plugin Plan expired")
	}
	operationID, err := randomPluginID()
	if err != nil {
		return ApplyResult{}, err
	}
	operation := domain.Operation{ID: operationID, PlanID: plan.ID, PluginID: plan.PluginID, Kind: plan.Kind, Status: domain.OperationStatusRunning, StartedAt: service.now().UTC(), Events: []domain.OperationEvent{}}
	if service.audit != nil {
		if err := service.audit.StartOperation(ctx, operation); err != nil {
			return ApplyResult{}, err
		}
	}
	rolledBack, applyErr := service.applyLifecyclePlan(ctx, plan, &operation)
	completedAt := service.now().UTC()
	operation.CompletedAt = &completedAt
	if applyErr != nil {
		operation.Status = domain.OperationStatusFailed
		operation.RolledBack = rolledBack
		operation.Failure = &domain.OperationFailure{Error: domain.OperationError{Code: "plugin_apply_failed", Message: "Plugin operation failed", Detail: applyErr.Error()}}
		plan.Status = domain.PlanStatusFailed
		_ = service.plans.Update(plan, domain.PlanStatusDraft)
		if service.audit != nil {
			applyErr = errors.Join(applyErr, service.audit.CompleteOperation(ctx, operation))
		}
		return ApplyResult{Operation: operation}, applyErr
	}
	operation.Status = domain.OperationStatusSucceeded
	plan.Status = domain.PlanStatusApplied
	plan.AppliedAt = &completedAt
	if service.audit != nil {
		if err := service.audit.CompleteOperation(ctx, operation); err != nil {
			return ApplyResult{Operation: operation}, err
		}
	}
	if err := service.plans.Update(plan, domain.PlanStatusDraft); err != nil {
		return ApplyResult{Operation: operation}, err
	}
	snapshot, err := service.Scan(ctx)
	return ApplyResult{Operation: operation, Snapshot: snapshot}, err
}

func (service *Service) applyLifecyclePlan(ctx context.Context, plan domain.Plan, operation *domain.Operation) (bool, error) {
	plugin, err := service.Get(ctx, plan.PluginID)
	if err != nil {
		return false, err
	}
	if plugin.ContentHash != plan.ExpectedContentHash || !pluginOperationAvailable(plugin, plan.Kind) {
		return false, ErrPluginStateStale
	}
	selector := plan.Plugin.OriginalSelector
	switch plan.Kind {
	case domain.PlanKindPluginEnable:
		if err := service.runPluginAction(ctx, operation, plan.Actions[0], func() error {
			return service.setEnabled(ctx, selector, true)
		}); err != nil {
			return false, err
		}
		return false, service.runPluginAction(ctx, operation, plan.Actions[1], func() error {
			return service.requirePluginState(ctx, selector, true, boolPointer(true), "")
		})
	case domain.PlanKindPluginDisable:
		if err := service.runPluginAction(ctx, operation, plan.Actions[0], func() error {
			return service.setEnabled(ctx, selector, false)
		}); err != nil {
			return false, err
		}
		return false, service.runPluginAction(ctx, operation, plan.Actions[1], func() error {
			return service.requirePluginState(ctx, selector, true, boolPointer(false), "")
		})
	case domain.PlanKindPluginUpdate:
		return service.applyUpdate(ctx, plugin, plan, operation)
	case domain.PlanKindPluginUninstall:
		if err := service.runPluginAction(ctx, operation, plan.Actions[0], func() error {
			if err := service.adapter.Remove(ctx, selector); err != nil {
				return fmt.Errorf("uninstall Plugin: %w", err)
			}
			return nil
		}); err != nil {
			return false, err
		}
		return false, service.runPluginAction(ctx, operation, plan.Actions[1], func() error {
			return service.requirePluginState(ctx, selector, false, nil, "")
		})
	default:
		return false, ErrPluginPlanKind
	}
}

func (service *Service) setEnabled(ctx context.Context, selector string, enabled bool) error {
	if err := service.adapter.SetEnabled(ctx, selector, enabled); err != nil {
		return fmt.Errorf("set Plugin enabled state: %w", err)
	}
	return nil
}

func (service *Service) applyUpdate(ctx context.Context, plugin Plugin, plan domain.Plan, operation *domain.Operation) (bool, error) {
	enabled := plugin.EnabledState == domain.PluginEnabled
	selector := plugin.Selector
	if err := service.runPluginAction(ctx, operation, plan.Actions[0], func() error {
		if err := service.adapter.Remove(ctx, selector); err != nil {
			return fmt.Errorf("remove current Plugin: %w", err)
		}
		return nil
	}); err != nil {
		return false, err
	}
	if err := service.runPluginAction(ctx, operation, plan.Actions[1], func() error {
		if err := service.adapter.Add(ctx, selector); err != nil {
			return fmt.Errorf("install updated Plugin: %w", err)
		}
		return nil
	}); err != nil {
		rolledBack, restoreErr := service.restoreOriginalPlugin(ctx, plugin, operation)
		return rolledBack, errors.Join(err, restoreErr)
	}
	if err := service.runPluginAction(ctx, operation, plan.Actions[2], func() error {
		if err := service.adapter.SetEnabled(ctx, selector, enabled); err != nil {
			return fmt.Errorf("restore Plugin enabled state: %w", err)
		}
		return nil
	}); err != nil {
		rolledBack, restoreErr := service.restoreOriginalPlugin(ctx, plugin, operation)
		return rolledBack, errors.Join(err, restoreErr)
	}
	if err := service.runPluginAction(ctx, operation, plan.Actions[3], func() error {
		return service.requirePluginState(ctx, selector, true, &enabled, plan.Plugin.TargetVersion)
	}); err != nil {
		rolledBack, restoreErr := service.restoreOriginalPlugin(ctx, plugin, operation)
		return rolledBack, errors.Join(err, restoreErr)
	}
	return false, nil
}

func (service *Service) restoreOriginalPlugin(ctx context.Context, original Plugin, operation *domain.Operation) (bool, error) {
	selector := original.Selector
	if err := service.appendPluginEvent(ctx, operation, "rollback_started", "Restore original Plugin state", false, selector); err != nil {
		return false, err
	}

	var restoreErr error
	snapshot, err := service.adapter.Discover(ctx)
	if err != nil {
		restoreErr = fmt.Errorf("inspect Plugin before rollback: %w", err)
	} else if observedPluginInstalled(snapshot, selector) {
		if err := service.adapter.Remove(ctx, selector); err != nil {
			restoreErr = fmt.Errorf("remove replacement Plugin during rollback: %w", err)
		}
	}
	if restoreErr == nil {
		if err := service.adapter.Add(ctx, selector); err != nil {
			restoreErr = fmt.Errorf("restore original Plugin selector: %w", err)
		}
	}
	enabled := original.EnabledState == domain.PluginEnabled
	if restoreErr == nil {
		if err := service.adapter.SetEnabled(ctx, selector, enabled); err != nil {
			restoreErr = fmt.Errorf("restore original Plugin enabled state: %w", err)
		}
	}
	if restoreErr == nil {
		restoreErr = service.verifyOriginalPlugin(ctx, selector, original.InstalledVersion, enabled)
	}
	if restoreErr != nil {
		eventErr := service.appendPluginEvent(ctx, operation, "rollback_failed", "Restore original Plugin state: "+restoreErr.Error(), false, selector)
		return false, errors.Join(fmt.Errorf("restore original Plugin: %w", restoreErr), eventErr)
	}
	if err := service.appendPluginEvent(ctx, operation, "rollback_succeeded", "Original Plugin state restored and verified", true, selector); err != nil {
		return false, err
	}
	return true, nil
}

func observedPluginInstalled(snapshot pluginadapter.Snapshot, selector string) bool {
	for _, plugin := range snapshot.Plugins {
		if plugin.Selector == selector {
			return plugin.Installed
		}
	}
	return false
}

func (service *Service) verifyOriginalPlugin(ctx context.Context, selector, version string, enabled bool) error {
	snapshot, err := service.adapter.Discover(ctx)
	if err != nil {
		return fmt.Errorf("verify rollback: %w", err)
	}
	for _, plugin := range snapshot.Plugins {
		if plugin.Selector != selector || !plugin.Installed {
			continue
		}
		installedVersion := plugin.InstalledVersion
		if installedVersion == "" {
			installedVersion = plugin.Version
		}
		if installedVersion != version {
			return fmt.Errorf("Codex Plugin selector %q restored version %q; did not restore version %s", selector, installedVersion, version)
		}
		if plugin.Enabled != enabled {
			return fmt.Errorf("Codex Plugin selector %q did not restore enabled=%t", selector, enabled)
		}
		return nil
	}
	return fmt.Errorf("Codex Plugin selector %q was not installed after rollback", selector)
}

func (service *Service) runPluginAction(ctx context.Context, operation *domain.Operation, action domain.PlanAction, apply func() error) error {
	if err := service.appendPluginEvent(ctx, operation, "action_started", action.Description, false, action.TargetPath); err != nil {
		return err
	}
	if err := apply(); err != nil {
		eventErr := service.appendPluginEvent(ctx, operation, "action_failed", action.Description+": "+err.Error(), false, action.TargetPath)
		return errors.Join(err, eventErr)
	}
	return service.appendPluginEvent(ctx, operation, "action_succeeded", action.Description, true, action.TargetPath)
}

func (service *Service) appendPluginEvent(ctx context.Context, operation *domain.Operation, kind, message string, succeeded bool, path string) error {
	id, err := randomPluginID()
	if err != nil {
		return err
	}
	event := domain.OperationEvent{
		ID: id, OperationID: operation.ID, Kind: kind, Message: message,
		Succeeded: succeeded, OccurredAt: service.now().UTC(), Path: path,
	}
	if service.audit != nil {
		if err := service.audit.AppendEvent(ctx, event); err != nil {
			return err
		}
	}
	operation.Events = append(operation.Events, event)
	return nil
}

func boolPointer(value bool) *bool {
	return &value
}

func (service *Service) requirePluginState(ctx context.Context, selector string, installed bool, enabled *bool, version string) error {
	snapshot, err := service.adapter.Discover(ctx)
	if err != nil {
		return err
	}
	for _, plugin := range snapshot.Plugins {
		if plugin.Selector != selector {
			continue
		}
		if plugin.Installed != installed {
			return fmt.Errorf("Codex Plugin selector %q did not reach requested state", selector)
		}
		if enabled != nil && plugin.Enabled != *enabled {
			return fmt.Errorf("Codex Plugin selector %q did not reach requested state", selector)
		}
		installedVersion := plugin.InstalledVersion
		if installedVersion == "" {
			installedVersion = plugin.Version
		}
		if version != "" && installedVersion != version {
			return fmt.Errorf("Codex Plugin selector %q did not reach requested state", selector)
		}
		return nil
	}
	if !installed {
		return nil
	}
	return fmt.Errorf("Codex Plugin selector %q did not reach requested state", selector)
}
