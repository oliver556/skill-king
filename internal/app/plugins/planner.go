package plugins

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

var (
	ErrPluginOperationUnavailable = errors.New("plugin operation is unavailable")
	ErrPluginStateStale           = errors.New("plugin state changed")
	ErrPluginPlanKind             = errors.New("unsupported Plugin Plan kind")
)

type PlanRequest struct {
	PluginID            string
	Kind                domain.PlanKind
	ExpectedContentHash string
}

func (service *Service) CreatePlan(ctx context.Context, request PlanRequest) (domain.Plan, error) {
	if service.plans == nil {
		return domain.Plan{}, errors.New("Plugin Plan dependencies are unavailable")
	}
	plugin, err := service.Get(ctx, request.PluginID)
	if err != nil {
		return domain.Plan{}, err
	}
	if request.ExpectedContentHash == "" || plugin.ContentHash != request.ExpectedContentHash {
		return domain.Plan{}, ErrPluginStateStale
	}
	if !request.Kind.Plugin() {
		return domain.Plan{}, ErrPluginPlanKind
	}
	if !pluginOperationAvailable(plugin, request.Kind) {
		return domain.Plan{}, fmt.Errorf(
			"%w: action=%s installation=%s enabled=%s update=%s",
			ErrPluginOperationUnavailable,
			request.Kind,
			plugin.InstallationState,
			plugin.EnabledState,
			plugin.UpdateState,
		)
	}
	id, err := randomPluginID()
	if err != nil {
		return domain.Plan{}, err
	}
	version := plugin.InstalledVersion
	if request.Kind == domain.PlanKindPluginUpdate {
		version = plugin.AvailableVersion
	}
	plan := domain.Plan{
		ID: id, PluginID: plugin.ID, Kind: request.Kind, Status: domain.PlanStatusDraft,
		SnapshotID: plugin.ContentHash, PlanHash: plugin.ContentHash,
		SourcePath: plugin.SourcePath, TargetPath: plugin.Selector,
		ExpectedContentHash: plugin.ContentHash,
		Risks:               []string{"Quit Codex Desktop before Apply; restart it after the Plugin operation completes"},
		Conflicts:           []domain.PlanConflict{}, Actions: pluginPlanActions(plugin, request.Kind),
		CanApply: true, CreatedAt: service.now().UTC(), ExpiresAt: service.now().UTC().Add(15 * time.Minute),
		Plugin: &domain.PluginPlanContext{
			OriginalMarketplace: plugin.MarketplaceName, OriginalSelector: plugin.Selector,
			OriginalVersion: plugin.InstalledVersion, OriginalRuntimePath: plugin.RuntimePath,
			OriginalContentHash: plugin.ContentHash, TargetVersion: version,
			MarketplaceID: plugin.MarketplaceName, InstallationRef: plugin.Selector,
		},
	}
	if err := service.plans.Save(plan); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}

func pluginOperationAvailable(plugin Plugin, kind domain.PlanKind) bool {
	switch kind {
	case domain.PlanKindPluginEnable:
		return plugin.InstallationState == domain.PluginInstallationInstalled && plugin.EnabledState == domain.PluginDisabled && plugin.Capabilities.EnableDisable
	case domain.PlanKindPluginDisable:
		return plugin.InstallationState == domain.PluginInstallationInstalled && plugin.EnabledState == domain.PluginEnabled && plugin.Capabilities.EnableDisable
	case domain.PlanKindPluginUpdate:
		return plugin.InstallationState == domain.PluginInstallationInstalled && plugin.UpdateState == domain.PluginUpdateAvailable && plugin.Capabilities.UpdateMode == "reinstall" && plugin.Capabilities.Remove
	case domain.PlanKindPluginUninstall:
		return plugin.InstallationState == domain.PluginInstallationInstalled && plugin.Capabilities.Remove
	default:
		return false
	}
}

func pluginPlanActions(plugin Plugin, kind domain.PlanKind) []domain.PlanAction {
	selector := plugin.Selector
	switch kind {
	case domain.PlanKindPluginEnable:
		return enabledPlanActions(selector, true)
	case domain.PlanKindPluginDisable:
		return enabledPlanActions(selector, false)
	case domain.PlanKindPluginUpdate:
		return []domain.PlanAction{
			{ID: "remove", Order: 0, Kind: "codex_plugin_remove", Description: "Remove current Plugin through Codex", TargetPath: selector},
			{ID: "add", Order: 1, Kind: "codex_plugin_add", Description: "Install current Marketplace version through Codex", TargetPath: selector},
			{ID: "enabled", Order: 2, Kind: "restore_plugin_enabled_state", Description: "Restore current enabled state", TargetPath: selector},
			{ID: "verify", Order: 3, Kind: "verify_plugin_updated", Description: "Verify Codex reports the new version", TargetPath: selector},
		}
	case domain.PlanKindPluginUninstall:
		return []domain.PlanAction{
			{ID: "remove", Order: 0, Kind: "codex_plugin_remove", Description: "Uninstall Plugin through Codex", TargetPath: selector},
			{ID: "verify", Order: 1, Kind: "verify_plugin_uninstalled", Description: "Verify Codex no longer reports the Plugin installed", TargetPath: selector},
		}
	default:
		return nil
	}
}

func enabledPlanActions(selector string, enabled bool) []domain.PlanAction {
	state := "enabled"
	if !enabled {
		state = "disabled"
	}
	return []domain.PlanAction{
		{ID: "enabled", Order: 0, Kind: "set_plugin_enabled", Description: "Set Plugin " + state + " in Codex configuration", TargetPath: selector},
		{ID: "verify", Order: 1, Kind: "verify_plugin_" + state, Description: "Verify Codex reports the Plugin " + state, TargetPath: selector},
	}
}

func randomPluginID() (string, error) {
	buffer := make([]byte, 12)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "plugin-" + hex.EncodeToString(buffer), nil
}
