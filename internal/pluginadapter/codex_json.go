package pluginadapter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type codexMarketplaceSource struct {
	SourceType string `json:"sourceType"`
	Source     string `json:"source"`
}

type codexMarketplace struct {
	Name              string                 `json:"name"`
	Root              string                 `json:"root"`
	MarketplaceSource codexMarketplaceSource `json:"marketplaceSource"`
}

type codexMarketplaceList struct {
	Marketplaces []codexMarketplace `json:"marketplaces"`
}

type codexPluginSource struct {
	Source string `json:"source"`
	Path   string `json:"path"`
}

type codexPlugin struct {
	PluginID          string                 `json:"pluginId"`
	Name              string                 `json:"name"`
	MarketplaceName   string                 `json:"marketplaceName"`
	Version           string                 `json:"version"`
	Installed         bool                   `json:"installed"`
	Enabled           bool                   `json:"enabled"`
	Source            codexPluginSource      `json:"source"`
	MarketplaceSource codexMarketplaceSource `json:"marketplaceSource"`
	InstallPolicy     string                 `json:"installPolicy"`
	AuthPolicy        string                 `json:"authPolicy"`
}

type codexPluginList struct {
	Installed []codexPlugin `json:"installed"`
	Available []codexPlugin `json:"available"`
}

func parseCodexMarketplaces(raw string) ([]Marketplace, error) {
	var payload codexMarketplaceList
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, fmt.Errorf("decode Codex Plugin Marketplaces: %w", err)
	}
	marketplaces := make([]Marketplace, 0, len(payload.Marketplaces))
	for _, item := range payload.Marketplaces {
		marketplaces = append(marketplaces, Marketplace{
			Name: item.Name, Root: item.Root,
			SourceType: item.MarketplaceSource.SourceType, Source: item.MarketplaceSource.Source,
		})
	}
	return marketplaces, nil
}

func parseCodexPlugins(raw, codexHome string) ([]ObservedPlugin, error) {
	var payload codexPluginList
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, fmt.Errorf("decode Codex Plugins: %w", err)
	}
	bySelector := make(map[string]ObservedPlugin, len(payload.Installed))
	order := make([]string, 0, len(payload.Installed))
	for _, item := range payload.Installed {
		plugin := observedPluginFromCodex(item)
		plugin.Installed = true
		plugin.Enabled = item.Enabled
		plugin.InstalledVersion = item.Version
		plugin.Version = item.Version
		plugin.AvailableVersion = pluginSourceVersion(item.Source.Path)
		if codexHome != "" {
			plugin.RuntimePath = filepath.Join(codexHome, "plugins", "cache", item.MarketplaceName, item.Name, item.Version)
		}
		bySelector[item.PluginID] = plugin
		order = append(order, item.PluginID)
	}
	for _, item := range payload.Available {
		plugin, exists := bySelector[item.PluginID]
		if !exists {
			continue
		}
		plugin.AvailableVersion = item.Version
		plugin.SourcePath = item.Source.Path
		plugin.MarketplaceRoot = item.MarketplaceSource.Source
		plugin.InstallPolicy = item.InstallPolicy
		plugin.AuthPolicy = item.AuthPolicy
		bySelector[item.PluginID] = plugin
	}
	plugins := make([]ObservedPlugin, 0, len(order))
	for _, selector := range order {
		plugins = append(plugins, bySelector[selector])
	}
	return plugins, nil
}

func pluginSourceVersion(root string) string {
	if root == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(root, ".codex-plugin", "plugin.json"))
	if err != nil {
		return ""
	}
	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return ""
	}
	return manifest.Version
}

func observedPluginFromCodex(item codexPlugin) ObservedPlugin {
	return ObservedPlugin{
		ID: domainObservedPluginID(item.MarketplaceName, item.Name), Selector: item.PluginID,
		Name: item.Name, MarketplaceName: item.MarketplaceName,
		SourcePath: item.Source.Path, MarketplaceRoot: item.MarketplaceSource.Source,
		InstallPolicy: item.InstallPolicy, AuthPolicy: item.AuthPolicy,
	}
}

func domainObservedPluginID(marketplace, name string) string {
	return "codex:" + marketplace + ":" + name
}
