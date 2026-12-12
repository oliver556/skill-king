package domain

import (
	"fmt"
	"strings"
)

type PluginInstallationState string

const (
	PluginInstallationInstalled    PluginInstallationState = "installed"
	PluginInstallationUninstalling PluginInstallationState = "uninstalling"
)

func (state PluginInstallationState) Valid() bool {
	switch state {
	case PluginInstallationInstalled, PluginInstallationUninstalling:
		return true
	default:
		return false
	}
}

type PluginEnabledState string

const (
	PluginEnabled        PluginEnabledState = "enabled"
	PluginDisabled       PluginEnabledState = "disabled"
	PluginEnabledUnknown PluginEnabledState = "unknown"
)

func (state PluginEnabledState) Valid() bool {
	switch state {
	case PluginEnabled, PluginDisabled, PluginEnabledUnknown:
		return true
	default:
		return false
	}
}

type PluginUpdateState string

const (
	PluginUpdateCurrent     PluginUpdateState = "current"
	PluginUpdateAvailable   PluginUpdateState = "update_available"
	PluginUpdateAutoManaged PluginUpdateState = "auto_managed"
	PluginUpdateUnknown     PluginUpdateState = "unknown"
)

func (state PluginUpdateState) Valid() bool {
	switch state {
	case PluginUpdateCurrent, PluginUpdateAvailable, PluginUpdateAutoManaged, PluginUpdateUnknown:
		return true
	default:
		return false
	}
}

type PluginHealthState string

const (
	PluginHealthHealthy         PluginHealthState = "healthy"
	PluginHealthDrifted         PluginHealthState = "drifted"
	PluginHealthBroken          PluginHealthState = "broken"
	PluginHealthOperationFailed PluginHealthState = "operation_failed"
)

func (state PluginHealthState) Valid() bool {
	switch state {
	case PluginHealthHealthy, PluginHealthDrifted, PluginHealthBroken, PluginHealthOperationFailed:
		return true
	default:
		return false
	}
}

type PluginSourceKind string

const (
	PluginSourceBundled        PluginSourceKind = "bundled"
	PluginSourcePrimaryRuntime PluginSourceKind = "primary_runtime"
	PluginSourceCurated        PluginSourceKind = "curated"
	PluginSourceMarketplace    PluginSourceKind = "marketplace"
	PluginSourceLocal          PluginSourceKind = "local"
)

type PluginCapabilities struct {
	Discover      bool   `json:"discover"`
	Remove        bool   `json:"remove"`
	UpdateMode    string `json:"updateMode"`
	EnableDisable bool   `json:"enableDisable"`
	HotReload     bool   `json:"hotReload"`
	Scope         Scope  `json:"scope"`
}

type PluginComponent struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	RelativePath string `json:"relativePath"`
	ContentHash  string `json:"contentHash"`
}

func NewObservedPluginID(harness HarnessKind, marketplace, name string) string {
	return fmt.Sprintf("%s:%s:%s", harness, strings.TrimSpace(marketplace), strings.TrimSpace(name))
}

type PluginPlanContext struct {
	OriginalMarketplace      string `json:"originalMarketplace,omitempty"`
	OriginalSelector         string `json:"originalSelector,omitempty"`
	OriginalVersion          string `json:"originalVersion,omitempty"`
	OriginalRuntimePath      string `json:"originalRuntimePath,omitempty"`
	OriginalContentHash      string `json:"originalContentHash,omitempty"`
	OriginalPackageBackupRef string `json:"originalPackageBackupRef,omitempty"`
	TargetVersion            string `json:"targetVersion,omitempty"`
	MarketplaceID            string `json:"marketplaceId,omitempty"`
	InstallationRef          string `json:"installationRef,omitempty"`
}
