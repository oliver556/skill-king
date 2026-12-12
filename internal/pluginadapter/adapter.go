package pluginadapter

import (
	"context"

	"github.com/oliver556/skill-king/internal/domain"
)

type Marketplace struct {
	Name       string `json:"name"`
	Root       string `json:"root"`
	SourceType string `json:"sourceType"`
	Source     string `json:"source"`
}

type ObservedPlugin struct {
	ID               string `json:"id"`
	Selector         string `json:"selector"`
	Name             string `json:"name"`
	MarketplaceName  string `json:"marketplaceName"`
	Version          string `json:"version"`
	InstalledVersion string `json:"installedVersion,omitempty"`
	AvailableVersion string `json:"availableVersion,omitempty"`
	Installed        bool   `json:"installed"`
	Enabled          bool   `json:"enabled"`
	SourcePath       string `json:"sourcePath"`
	MarketplaceRoot  string `json:"marketplaceRoot"`
	InstallPolicy    string `json:"installPolicy"`
	AuthPolicy       string `json:"authPolicy"`
	RuntimePath      string `json:"runtimePath,omitempty"`
}

type Snapshot struct {
	Marketplaces []Marketplace    `json:"marketplaces"`
	Plugins      []ObservedPlugin `json:"plugins"`
}

type Adapter interface {
	Discover(context.Context) (Snapshot, error)
	Add(context.Context, string) error
	Remove(context.Context, string) error
	SetEnabled(context.Context, string, bool) error
	Capabilities() domain.PluginCapabilities
}
