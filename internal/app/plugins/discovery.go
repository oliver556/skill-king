package plugins

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	"github.com/oliver556/skill-king/internal/store"
)

type codexManifest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Skills      string `json:"skills"`
	MCPServers  string `json:"mcpServers"`
	Apps        string `json:"apps"`
}

func buildPlugin(
	item pluginadapter.ObservedPlugin,
	capabilities domain.PluginCapabilities,
) Plugin {
	installedVersion := item.InstalledVersion
	availableVersion := item.AvailableVersion
	if item.Installed && installedVersion == "" {
		installedVersion = item.Version
	}
	plugin := Plugin{
		ID: item.ID, Selector: item.Selector, Name: item.Name, MarketplaceName: item.MarketplaceName,
		SourceKind: pluginSourceKind(item), SourcePath: item.SourcePath, RuntimePath: item.RuntimePath,
		InstalledVersion: installedVersion, AvailableVersion: availableVersion,
		HealthState: domain.PluginHealthHealthy,
		Components:  []domain.PluginComponent{}, Capabilities: capabilities, Diagnostics: []Diagnostic{},
	}
	plugin.ContentHash = observedPluginStateHash(item)
	plugin.InstallationState = domain.PluginInstallationInstalled
	if item.Enabled {
		plugin.EnabledState = domain.PluginEnabled
	} else {
		plugin.EnabledState = domain.PluginDisabled
	}
	if systemMarketplace(item.MarketplaceName) {
		plugin.UpdateState = domain.PluginUpdateAutoManaged
	} else if availableVersion != "" && availableVersion != installedVersion {
		plugin.UpdateState = domain.PluginUpdateAvailable
	} else {
		plugin.UpdateState = domain.PluginUpdateCurrent
	}
	inspectionRoot := item.RuntimePath
	manifest, components, contentHash, err := inspectPluginPackage(inspectionRoot)
	if err != nil {
		plugin.HealthState = domain.PluginHealthBroken
		plugin.Diagnostics = append(plugin.Diagnostics, Diagnostic{Code: "plugin_package_invalid", Message: "Plugin package could not be inspected", Detail: err.Error()})
		return plugin
	}
	plugin.Description = manifest.Description
	plugin.Components = components
	plugin.ContentHash = contentHash
	return plugin
}

func observedPluginStateHash(item pluginadapter.ObservedPlugin) string {
	raw, _ := json.Marshal(item)
	digest := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(digest[:])
}

func inspectPluginPackage(root string) (codexManifest, []domain.PluginComponent, string, error) {
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return codexManifest{}, nil, "", err
	}
	manifestPath := filepath.Join(resolvedRoot, ".codex-plugin", "plugin.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return codexManifest{}, nil, "", err
	}
	var manifest codexManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return codexManifest{}, nil, "", err
	}
	if strings.TrimSpace(manifest.Name) == "" || strings.TrimSpace(manifest.Version) == "" {
		return codexManifest{}, nil, "", fmt.Errorf("Plugin manifest name and version are required")
	}
	components := []domain.PluginComponent{}
	if manifest.Skills != "" {
		skillsRoot, err := resolvePluginPath(resolvedRoot, manifest.Skills)
		if err != nil {
			return codexManifest{}, nil, "", err
		}
		entries, err := os.ReadDir(skillsRoot)
		if err != nil {
			return codexManifest{}, nil, "", err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			skillRoot := filepath.Join(skillsRoot, entry.Name())
			if _, err := os.Stat(filepath.Join(skillRoot, "SKILL.md")); err != nil {
				continue
			}
			hash, err := store.HashMarketplaceSkillDirectory(skillRoot)
			if err != nil {
				return codexManifest{}, nil, "", err
			}
			relative, _ := filepath.Rel(resolvedRoot, skillRoot)
			components = append(components, domain.PluginComponent{
				ID: "skill:" + entry.Name(), Name: entry.Name(), Kind: "skill",
				RelativePath: filepath.ToSlash(relative), ContentHash: hash,
			})
		}
	}
	for _, declared := range []struct{ kind, path string }{{"mcp", manifest.MCPServers}, {"app", manifest.Apps}} {
		if declared.path == "" {
			continue
		}
		componentPath, err := resolvePluginPath(resolvedRoot, declared.path)
		if err != nil {
			return codexManifest{}, nil, "", err
		}
		names, hash, err := namedJSONComponents(componentPath, declared.kind)
		if err != nil {
			return codexManifest{}, nil, "", err
		}
		relative, _ := filepath.Rel(resolvedRoot, componentPath)
		for _, name := range names {
			components = append(components, domain.PluginComponent{
				ID: declared.kind + ":" + name, Name: name, Kind: declared.kind,
				RelativePath: filepath.ToSlash(relative), ContentHash: hash,
			})
		}
	}
	sort.Slice(components, func(i, j int) bool { return components[i].ID < components[j].ID })
	hash, err := store.HashMarketplaceSkillDirectory(resolvedRoot)
	return manifest, components, hash, err
}

func resolvePluginPath(root, declared string) (string, error) {
	if filepath.IsAbs(declared) {
		return "", fmt.Errorf("Plugin component path must be relative: %q", declared)
	}
	candidate := filepath.Join(root, filepath.FromSlash(declared))
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("Plugin component path escapes package: %q", declared)
	}
	return resolved, nil
}

func namedJSONComponents(path, kind string) ([]string, string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	var payload map[string]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, "", err
	}
	key := kind + "s"
	if kind == "mcp" {
		key = "mcpServers"
	}
	items := payload[key]
	names := make([]string, 0, len(items))
	for name := range items {
		names = append(names, name)
	}
	sort.Strings(names)
	sum := sha256.Sum256(raw)
	return names, "sha256:" + hex.EncodeToString(sum[:]), nil
}

func systemMarketplace(name string) bool {
	return name == "openai-bundled" || name == "openai-primary-runtime"
}

func pluginSourceKind(item pluginadapter.ObservedPlugin) domain.PluginSourceKind {
	switch item.MarketplaceName {
	case "openai-bundled":
		return domain.PluginSourceBundled
	case "openai-primary-runtime":
		return domain.PluginSourcePrimaryRuntime
	}
	if strings.Contains(item.MarketplaceName, "curated") {
		return domain.PluginSourceCurated
	}
	if item.MarketplaceRoot != "" && filepath.IsAbs(item.MarketplaceRoot) {
		return domain.PluginSourceLocal
	}
	return domain.PluginSourceMarketplace
}

func summarize(plugins []Plugin) Summary {
	summary := Summary{}
	for _, plugin := range plugins {
		summary.Components += len(plugin.Components)
		if plugin.InstallationState == domain.PluginInstallationInstalled {
			summary.Installed++
		}
		switch plugin.EnabledState {
		case domain.PluginEnabled:
			summary.Enabled++
		case domain.PluginDisabled:
			summary.Disabled++
		}
		if plugin.HealthState != domain.PluginHealthHealthy {
			summary.NeedsAttention++
		}
	}
	return summary
}
