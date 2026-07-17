package skills

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

type PluginEvidenceState string

const (
	PluginEvidenceCatalog   PluginEvidenceState = "catalog"
	PluginEvidenceCached    PluginEvidenceState = "cached"
	PluginEvidenceInstalled PluginEvidenceState = "installed"
)

type PluginInstallation struct {
	InstallationID string              `json:"installationId"`
	PluginID       string              `json:"pluginId"`
	Version        string              `json:"version"`
	Harness        domain.HarnessKind  `json:"harness"`
	Scope          domain.Scope        `json:"scope"`
	PackageRoot    string              `json:"packageRoot"`
	ManifestPath   string              `json:"manifestPath"`
	EvidenceState  PluginEvidenceState `json:"evidenceState"`
}

type PluginComponent struct {
	InstallationID string              `json:"installationId,omitempty"`
	PluginID       string              `json:"pluginId"`
	Version        string              `json:"version,omitempty"`
	Type           string              `json:"type"`
	Path           string              `json:"path"`
	PackageRoot    string              `json:"packageRoot"`
	ManifestPath   string              `json:"manifestPath"`
	Harness        domain.HarnessKind  `json:"harness"`
	Scope          domain.Scope        `json:"scope"`
	EvidenceState  PluginEvidenceState `json:"evidenceState"`
}

type PluginOwnershipSnapshot struct {
	Installations []PluginInstallation     `json:"installations"`
	Components    []PluginComponent        `json:"components"`
	Diagnostics   []domain.SkillDiagnostic `json:"diagnostics"`
	active        map[string]PluginComponent
}

type PluginOwnershipOptions struct {
	InstallationsDir      string
	PluginPackagesRoot    string
	CodexCacheRoot        string
	ClaudeCacheRoot       string
	ClaudeMarketplaceFile string
	CursorPluginRoot      string
}

func ScanPluginOwnership(options PluginOwnershipOptions) PluginOwnershipSnapshot {
	snapshot := PluginOwnershipSnapshot{active: make(map[string]PluginComponent)}
	scanInstallationManifests(&snapshot, options.InstallationsDir, options.PluginPackagesRoot)
	scanCodexCache(&snapshot, options.CodexCacheRoot)
	scanClaudeCache(&snapshot, options.ClaudeCacheRoot)
	scanClaudeMarketplaces(&snapshot, options.ClaudeMarketplaceFile)
	diagnoseCursorPluginRoot(&snapshot, options.CursorPluginRoot)
	sort.Slice(snapshot.Installations, func(i, j int) bool {
		return snapshot.Installations[i].InstallationID < snapshot.Installations[j].InstallationID
	})
	sort.Slice(snapshot.Components, func(i, j int) bool {
		if snapshot.Components[i].Path == snapshot.Components[j].Path {
			return snapshot.Components[i].EvidenceState < snapshot.Components[j].EvidenceState
		}
		return snapshot.Components[i].Path < snapshot.Components[j].Path
	})
	return snapshot
}

func diagnoseCursorPluginRoot(snapshot *PluginOwnershipSnapshot, root string) {
	if root == "" {
		return
	}
	if _, err := os.Stat(root); err != nil {
		if !os.IsNotExist(err) {
			appendPluginDiagnostic(snapshot, "plugin_cursor_root_unreadable", root, domain.HarnessCursor, err)
		}
		return
	}
	snapshot.Diagnostics = append(snapshot.Diagnostics, domain.SkillDiagnostic{
		Code:        "plugin_contract_unpublished",
		Severity:    domain.DiagnosticSeverityInfo,
		Message:     "Cursor plugin installation and manifest contract is unpublished",
		Recoverable: true,
		Path:        root,
		Harness:     domain.HarnessCursor,
	})
}

func BuildPluginOwnershipSnapshot(options PluginOwnershipOptions) PluginOwnershipSnapshot {
	return ScanPluginOwnership(options)
}

func (snapshot PluginOwnershipSnapshot) ActiveOwner(path string) (PluginComponent, bool) {
	key := canonicalPath(path)
	component, ok := snapshot.active[key]
	return component, ok
}

func (snapshot PluginOwnershipSnapshot) Owns(path string) bool {
	_, ok := snapshot.ActiveOwner(path)
	return ok
}

type installationManifest struct {
	InstallationID string             `json:"installationId"`
	PluginID       string             `json:"pluginId"`
	Version        string             `json:"version"`
	Harness        domain.HarnessKind `json:"harness"`
	Scope          domain.Scope       `json:"scope"`
	PackageRoot    string             `json:"packageRoot"`
	ManifestPath   string             `json:"manifestPath"`
	Components     json.RawMessage    `json:"components"`
}

type componentDeclaration struct {
	Type         string `json:"type"`
	Kind         string `json:"kind"`
	Path         string `json:"path"`
	RelativePath string `json:"relativePath"`
}

type installationRecord struct {
	sourcePath   string
	installation PluginInstallation
	components   json.RawMessage
}

func scanInstallationManifests(snapshot *PluginOwnershipSnapshot, dir, packagesRoot string) {
	if dir == "" {
		return
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			appendPluginDiagnostic(snapshot, "plugin_installations_unreadable", dir, "", err)
		}
		return
	}
	realDir, err = filepath.Abs(realDir)
	if err != nil {
		appendPluginDiagnostic(snapshot, "plugin_installations_unreadable", dir, "", err)
		return
	}
	realPackagesRoot, rootErr := trustedPackagesRoot(packagesRoot)
	if rootErr != nil {
		appendPluginDiagnostic(snapshot, "plugin_package_root_untrusted", packagesRoot, "", rootErr)
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			appendPluginDiagnostic(snapshot, "plugin_installations_unreadable", dir, "", err)
		}
		return
	}
	records := make([]installationRecord, 0, len(entries))
	installationCounts := make(map[string]int)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if _, lstatErr := os.Lstat(path); lstatErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_installation_unreadable", path, "", lstatErr)
			continue
		}
		realPath, resolveErr := filepath.EvalSymlinks(path)
		if resolveErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_installation_unreadable", path, "", resolveErr)
			continue
		}
		if !pathWithinRoot(realDir, realPath) {
			appendPluginDiagnostic(snapshot, "plugin_installation_outside_root", path, "", fmt.Errorf("installation manifest resolves outside installations directory"))
			continue
		}
		raw, readErr := os.ReadFile(realPath)
		if readErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_installation_unreadable", path, "", readErr)
			continue
		}
		var manifest installationManifest
		if err := json.Unmarshal(raw, &manifest); err != nil {
			appendPluginDiagnostic(snapshot, "plugin_installation_invalid", path, "", err)
			continue
		}
		if manifest.InstallationID == "" || manifest.PluginID == "" || manifest.PackageRoot == "" || manifest.ManifestPath == "" || manifest.Harness == "" || manifest.Scope == "" {
			appendPluginDiagnostic(snapshot, "plugin_installation_invalid", path, manifest.Harness, fmt.Errorf("required installation manifest field is missing"))
			continue
		}
		packageRoot, packageErr := trustedPackageRoot(realPackagesRoot, manifest.PackageRoot)
		if packageErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_package_root_untrusted", path, manifest.Harness, packageErr)
			continue
		}
		manifestPath, manifestOK := resolveManifestPath(packageRoot, manifest.ManifestPath)
		if !manifestOK {
			appendPluginDiagnostic(snapshot, "plugin_manifest_outside_package", path, manifest.Harness, fmt.Errorf("manifest path must remain within package root"))
			continue
		}
		installation := PluginInstallation{
			InstallationID: manifest.InstallationID,
			PluginID:       manifest.PluginID,
			Version:        manifest.Version,
			Harness:        manifest.Harness,
			Scope:          manifest.Scope,
			PackageRoot:    packageRoot,
			ManifestPath:   manifestPath,
			EvidenceState:  PluginEvidenceInstalled,
		}
		records = append(records, installationRecord{sourcePath: path, installation: installation, components: manifest.Components})
		installationCounts[installation.InstallationID]++
	}

	duplicateInstallations := make(map[string]bool)
	for _, record := range records {
		if installationCounts[record.installation.InstallationID] > 1 {
			duplicateInstallations[record.installation.InstallationID] = true
		}
	}
	duplicateIDs := make([]string, 0, len(duplicateInstallations))
	for installationID := range duplicateInstallations {
		duplicateIDs = append(duplicateIDs, installationID)
	}
	sort.Strings(duplicateIDs)
	for _, installationID := range duplicateIDs {
		appendPluginDiagnostic(snapshot, "plugin_installation_duplicate", dir, "", fmt.Errorf("installation ID %q is declared more than once", installationID))
	}

	for _, record := range records {
		installation := record.installation
		snapshot.Installations = append(snapshot.Installations, installation)
		declarations, declarationErr := decodeComponentDeclarations(record.components)
		if declarationErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_components_invalid", record.sourcePath, installation.Harness, declarationErr)
			continue
		}
		for _, declaration := range declarations {
			component, ok := makePluginComponent(installation, declaration, PluginEvidenceInstalled, snapshot)
			if !ok {
				continue
			}
			snapshot.Components = append(snapshot.Components, component)
		}
	}
	activateInstalledOwners(snapshot, duplicateInstallations)
}

func trustedPackagesRoot(root string) (string, error) {
	if root == "" || !filepath.IsAbs(root) {
		return "", fmt.Errorf("trusted plugin packages root must be absolute")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(realRoot)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("trusted plugin packages root must be a directory")
	}
	return filepath.Abs(realRoot)
}

func trustedPackageRoot(trustedRoot, packageRoot string) (string, error) {
	if !filepath.IsAbs(packageRoot) {
		return "", fmt.Errorf("installed package root must be absolute")
	}
	realPackageRoot, err := filepath.EvalSymlinks(packageRoot)
	if err != nil {
		return "", err
	}
	realPackageRoot, err = filepath.Abs(realPackageRoot)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(realPackageRoot)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("installed package root must be a directory")
	}
	if !pathStrictlyWithinRoot(trustedRoot, realPackageRoot) {
		return "", fmt.Errorf("installed package root must be a child of trusted plugin packages root")
	}
	return filepath.Clean(realPackageRoot), nil
}

func resolveManifestPath(packageRoot, declared string) (string, bool) {
	if declared == "" {
		return "", false
	}
	candidate := declared
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(packageRoot, filepath.FromSlash(candidate))
	}
	resolved, ok := resolvePathWithinRoot(packageRoot, candidate)
	return resolved, ok && pathStrictlyWithinRoot(packageRoot, resolved)
}

func activateInstalledOwners(snapshot *PluginOwnershipSnapshot, duplicateInstallations map[string]bool) {
	claims := make(map[string][]PluginComponent)
	for _, component := range snapshot.Components {
		if component.EvidenceState != PluginEvidenceInstalled || duplicateInstallations[component.InstallationID] {
			continue
		}
		key := canonicalPath(component.Path)
		claims[key] = append(claims[key], component)
	}
	keys := make([]string, 0, len(claims))
	for key := range claims {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		components := claims[key]
		if len(components) == 1 {
			snapshot.active[key] = components[0]
			continue
		}
		appendPluginDiagnostic(snapshot, "plugin_ownership_conflict", key, components[0].Harness, fmt.Errorf("multiple installed components claim the same real path"))
		delete(snapshot.active, key)
	}
}

func decodeComponentDeclarations(raw json.RawMessage) ([]componentDeclaration, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var declarations []componentDeclaration
	if err := json.Unmarshal(raw, &declarations); err == nil {
		for i := range declarations {
			if declarations[i].Type == "" {
				declarations[i].Type = declarations[i].Kind
			}
			if declarations[i].Path == "" {
				declarations[i].Path = declarations[i].RelativePath
			}
		}
		return declarations, nil
	}
	var paths []string
	if err := json.Unmarshal(raw, &paths); err != nil {
		return nil, err
	}
	for _, path := range paths {
		declarations = append(declarations, componentDeclaration{Type: "skill", Path: path})
	}
	return declarations, nil
}

func makePluginComponent(installation PluginInstallation, declaration componentDeclaration, state PluginEvidenceState, snapshot *PluginOwnershipSnapshot) (PluginComponent, bool) {
	if declaration.Type == "" {
		declaration.Type = "skill"
	}
	componentPath, ok := resolveComponentPath(installation.PackageRoot, declaration.Path)
	if !ok {
		appendPluginDiagnostic(snapshot, "plugin_component_outside_package", declaration.Path, installation.Harness, fmt.Errorf("component path must remain within package root"))
		return PluginComponent{}, false
	}
	if filepath.Base(componentPath) == "SKILL.md" {
		componentPath = filepath.Dir(componentPath)
	}
	return PluginComponent{
		InstallationID: installation.InstallationID,
		PluginID:       installation.PluginID,
		Version:        installation.Version,
		Type:           declaration.Type,
		Path:           componentPath,
		PackageRoot:    installation.PackageRoot,
		ManifestPath:   installation.ManifestPath,
		Harness:        installation.Harness,
		Scope:          installation.Scope,
		EvidenceState:  state,
	}, true
}

type pluginManifest struct {
	Name   string          `json:"name"`
	ID     string          `json:"id"`
	Strict *bool           `json:"strict"`
	Skills json.RawMessage `json:"skills"`
}

func scanCodexCache(snapshot *PluginOwnershipSnapshot, root string) {
	for _, manifestPath := range findManifestFiles(root, filepath.Join(".codex-plugin", "plugin.json"), snapshot) {
		manifest, ok := readPluginManifest(manifestPath, domain.HarnessCodex, snapshot)
		if !ok {
			continue
		}
		var skillPath string
		if err := json.Unmarshal(manifest.Skills, &skillPath); err != nil || skillPath == "" {
			continue
		}
		packageRoot := filepath.Dir(filepath.Dir(manifestPath))
		for _, declaredPath := range expandSkillDirectory(packageRoot, skillPath) {
			appendManifestComponent(snapshot, manifest, packageRoot, manifestPath, declaredPath, domain.HarnessCodex, PluginEvidenceCached)
		}
	}
}

func scanClaudeCache(snapshot *PluginOwnershipSnapshot, root string) {
	for _, manifestPath := range findManifestFiles(root, filepath.Join(".claude-plugin", "plugin.json"), snapshot) {
		manifest, ok := readPluginManifest(manifestPath, domain.HarnessClaudeCode, snapshot)
		if !ok {
			continue
		}
		packageRoot := filepath.Dir(filepath.Dir(manifestPath))
		skills := explicitSkillPaths(manifest.Skills)
		if manifest.Strict == nil || *manifest.Strict {
			skills = append(skills, defaultSkillPaths(packageRoot)...)
		}
		for _, skillPath := range uniqueStrings(skills) {
			appendManifestComponent(snapshot, manifest, packageRoot, manifestPath, skillPath, domain.HarnessClaudeCode, PluginEvidenceCached)
		}
	}
}

type knownMarketplace struct {
	InstallLocation string `json:"installLocation"`
}

type marketplaceManifest struct {
	Plugins []struct {
		Name   string          `json:"name"`
		Source json.RawMessage `json:"source"`
		Strict *bool           `json:"strict"`
		Skills json.RawMessage `json:"skills"`
	} `json:"plugins"`
}

func scanClaudeMarketplaces(snapshot *PluginOwnershipSnapshot, knownFile string) {
	if knownFile == "" {
		return
	}
	raw, err := os.ReadFile(knownFile)
	if err != nil {
		if !os.IsNotExist(err) {
			appendPluginDiagnostic(snapshot, "plugin_marketplaces_unreadable", knownFile, domain.HarnessClaudeCode, err)
		}
		return
	}
	var known map[string]knownMarketplace
	if err := json.Unmarshal(raw, &known); err != nil {
		appendPluginDiagnostic(snapshot, "plugin_marketplaces_invalid", knownFile, domain.HarnessClaudeCode, err)
		return
	}
	for _, marketplace := range known {
		manifestPath := filepath.Join(marketplace.InstallLocation, ".claude-plugin", "marketplace.json")
		manifestRaw, readErr := os.ReadFile(manifestPath)
		if readErr != nil {
			appendPluginDiagnostic(snapshot, "plugin_marketplace_unreadable", manifestPath, domain.HarnessClaudeCode, readErr)
			continue
		}
		var manifest marketplaceManifest
		if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
			appendPluginDiagnostic(snapshot, "plugin_marketplace_invalid", manifestPath, domain.HarnessClaudeCode, err)
			continue
		}
		for _, plugin := range manifest.Plugins {
			source := marketplaceSourcePath(plugin.Source)
			if source == "" {
				continue
			}
			packageRoot, ok := resolveComponentPath(marketplace.InstallLocation, source)
			if !ok {
				appendPluginDiagnostic(snapshot, "plugin_component_outside_package", source, domain.HarnessClaudeCode, fmt.Errorf("plugin source escapes marketplace root"))
				continue
			}
			skills := explicitSkillPaths(plugin.Skills)
			if plugin.Strict == nil || *plugin.Strict {
				skills = append(skills, defaultSkillPaths(packageRoot)...)
			}
			pluginManifest := pluginManifest{Name: plugin.Name}
			for _, skillPath := range uniqueStrings(skills) {
				appendManifestComponent(snapshot, pluginManifest, packageRoot, manifestPath, skillPath, domain.HarnessClaudeCode, PluginEvidenceCatalog)
			}
		}
	}
}

func appendManifestComponent(snapshot *PluginOwnershipSnapshot, manifest pluginManifest, packageRoot, manifestPath, skillPath string, harness domain.HarnessKind, state PluginEvidenceState) {
	pluginID := manifest.Name
	if pluginID == "" {
		pluginID = manifest.ID
	}
	installation := PluginInstallation{
		PluginID: pluginID, Harness: harness, Scope: domain.ScopeUser,
		PackageRoot: packageRoot, ManifestPath: manifestPath, EvidenceState: state,
	}
	component, ok := makePluginComponent(installation, componentDeclaration{Type: "skill", Path: skillPath}, state, snapshot)
	if ok {
		snapshot.Components = append(snapshot.Components, component)
	}
}

func readPluginManifest(path string, harness domain.HarnessKind, snapshot *PluginOwnershipSnapshot) (pluginManifest, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		appendPluginDiagnostic(snapshot, "plugin_manifest_unreadable", path, harness, err)
		return pluginManifest{}, false
	}
	var manifest pluginManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		appendPluginDiagnostic(snapshot, "plugin_manifest_invalid", path, harness, err)
		return pluginManifest{}, false
	}
	return manifest, true
}

func findManifestFiles(root, suffix string, snapshot *PluginOwnershipSnapshot) []string {
	if root == "" {
		return nil
	}
	if _, err := os.Stat(root); err != nil {
		if !os.IsNotExist(err) {
			appendPluginDiagnostic(snapshot, "plugin_cache_unreadable", root, "", err)
		}
		return nil
	}
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			appendPluginDiagnostic(snapshot, "plugin_cache_entry_unreadable", path, "", err)
			return nil
		}
		if !entry.IsDir() && strings.HasSuffix(path, suffix) {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		appendPluginDiagnostic(snapshot, "plugin_cache_unreadable", root, "", err)
	}
	sort.Strings(paths)
	return paths
}

func explicitSkillPaths(raw json.RawMessage) []string {
	var paths []string
	if json.Unmarshal(raw, &paths) == nil {
		return paths
	}
	var path string
	if json.Unmarshal(raw, &path) == nil && path != "" {
		return []string{path}
	}
	return nil
}

func defaultSkillPaths(packageRoot string) []string {
	matches, _ := filepath.Glob(filepath.Join(packageRoot, "skills", "*", "SKILL.md"))
	paths := make([]string, 0, len(matches))
	for _, match := range matches {
		rel, err := filepath.Rel(packageRoot, filepath.Dir(match))
		if err == nil {
			paths = append(paths, rel)
		}
	}
	return paths
}

func expandSkillDirectory(packageRoot, declared string) []string {
	if declared == "" || filepath.IsAbs(declared) {
		return []string{declared}
	}
	root := filepath.Join(packageRoot, filepath.FromSlash(declared))
	if _, err := os.Stat(filepath.Join(root, "SKILL.md")); err == nil {
		return []string{declared}
	}
	matches, _ := filepath.Glob(filepath.Join(root, "*", "SKILL.md"))
	if len(matches) == 0 {
		return []string{declared}
	}
	paths := make([]string, 0, len(matches))
	for _, match := range matches {
		rel, err := filepath.Rel(packageRoot, filepath.Dir(match))
		if err == nil {
			paths = append(paths, rel)
		}
	}
	return paths
}

func marketplaceSourcePath(raw json.RawMessage) string {
	var path string
	if json.Unmarshal(raw, &path) == nil {
		return path
	}
	var source struct {
		Path string `json:"path"`
	}
	_ = json.Unmarshal(raw, &source)
	return source.Path
}

func resolveComponentPath(packageRoot, declared string) (string, bool) {
	if declared == "" || filepath.IsAbs(declared) {
		return "", false
	}
	candidate := filepath.Join(packageRoot, filepath.FromSlash(declared))
	return resolvePathWithinRoot(packageRoot, candidate)
}

func resolvePathWithinRoot(root, candidate string) (string, bool) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", false
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return "", false
	}
	absCandidate, err := filepath.Abs(candidate)
	if err != nil {
		return "", false
	}
	resolved, err := evalPathAllowMissing(absCandidate)
	if err != nil || !pathWithinRoot(realRoot, resolved) {
		return "", false
	}
	return filepath.Clean(resolved), true
}

func evalPathAllowMissing(path string) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return filepath.Abs(resolved)
		}
		if _, lstatErr := os.Lstat(current); lstatErr == nil || !os.IsNotExist(lstatErr) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func pathStrictlyWithinRoot(root, candidate string) bool {
	resolvedRoot, rootErr := evalPathAllowMissing(root)
	resolvedCandidate, candidateErr := evalPathAllowMissing(candidate)
	if rootErr != nil || candidateErr != nil || !pathWithinRoot(resolvedRoot, resolvedCandidate) {
		return false
	}
	return filepath.Clean(resolvedRoot) != filepath.Clean(resolvedCandidate)
}

func canonicalPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(real)
	}
	return filepath.Clean(abs)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func appendPluginDiagnostic(snapshot *PluginOwnershipSnapshot, code, path string, harness domain.HarnessKind, err error) {
	snapshot.Diagnostics = append(snapshot.Diagnostics, domain.SkillDiagnostic{
		Code: code, Severity: domain.DiagnosticSeverityWarning, Message: err.Error(),
		Recoverable: true, Path: path, Harness: harness,
	})
}
