package plugins

import (
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

type Diagnostic struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

type Plugin struct {
	ID                string                         `json:"id"`
	Selector          string                         `json:"selector"`
	Name              string                         `json:"name"`
	Description       string                         `json:"description"`
	MarketplaceName   string                         `json:"marketplaceName"`
	SourceKind        domain.PluginSourceKind        `json:"sourceKind"`
	SourcePath        string                         `json:"sourcePath"`
	RuntimePath       string                         `json:"runtimePath,omitempty"`
	InstalledVersion  string                         `json:"installedVersion,omitempty"`
	AvailableVersion  string                         `json:"availableVersion,omitempty"`
	ContentHash       string                         `json:"contentHash,omitempty"`
	InstallationState domain.PluginInstallationState `json:"installationState"`
	EnabledState      domain.PluginEnabledState      `json:"enabledState"`
	UpdateState       domain.PluginUpdateState       `json:"updateState"`
	HealthState       domain.PluginHealthState       `json:"healthState"`
	Components        []domain.PluginComponent       `json:"components"`
	Capabilities      domain.PluginCapabilities      `json:"capabilities"`
	Diagnostics       []Diagnostic                   `json:"diagnostics"`
}

type Summary struct {
	Installed      int `json:"installed"`
	Enabled        int `json:"enabled"`
	Disabled       int `json:"disabled"`
	NeedsAttention int `json:"needsAttention"`
	Components     int `json:"components"`
}

type Snapshot struct {
	Plugins     []Plugin     `json:"plugins"`
	Summary     Summary      `json:"summary"`
	ScannedAt   time.Time    `json:"scannedAt"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}
