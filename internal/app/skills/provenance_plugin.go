package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/oliver556/skill-king/internal/domain"
)

const maxPluginManifestSize int64 = 1 << 20

type pluginProvenanceAdapter struct {
	mu    sync.Mutex
	cache map[string]pluginBoundaryCacheEntry
}

type pluginBoundaryCacheEntry struct {
	boundary    string
	manifests   []provenancePluginManifest
	found       bool
	diagnostics []domain.SkillDiagnostic
}

var pluginManifestPaths = []string{
	filepath.Join(".claude-plugin", "plugin.json"),
	filepath.Join(".claude-plugin", "marketplace.json"),
	filepath.Join(".codex-plugin", "plugin.json"),
}

func newPluginProvenanceAdapter() *pluginProvenanceAdapter {
	return &pluginProvenanceAdapter{cache: make(map[string]pluginBoundaryCacheEntry)}
}

func (adapter *pluginProvenanceAdapter) Resolve(
	root string,
	_ ParsedSkill,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	current, err := filepath.Abs(realRoot)
	if err != nil {
		return domain.SkillProvenance{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			root,
			err,
		)}
	}

	entry := adapter.findPluginBoundary(current)
	if !entry.found {
		return domain.SkillProvenance{}, false, entry.diagnostics
	}
	return resolvePluginManifests(realRoot, entry.boundary, entry.manifests, entry.diagnostics)
}

type provenancePluginManifest struct {
	path string
	data map[string]any
}

func (adapter *pluginProvenanceAdapter) findPluginBoundary(root string) pluginBoundaryCacheEntry {
	adapter.mu.Lock()
	defer adapter.mu.Unlock()

	visited := []string{}
	current := root
	for {
		if cached, ok := adapter.cache[current]; ok {
			adapter.cachePluginBoundaryResult(visited, cached)
			return cached
		}
		visited = append(visited, current)
		manifests, diagnostics := pluginManifestsAtBoundary(current)
		if len(manifests) > 0 || len(diagnostics) > 0 {
			entry := pluginBoundaryCacheEntry{
				boundary:    current,
				manifests:   manifests,
				found:       true,
				diagnostics: diagnostics,
			}
			adapter.cachePluginBoundaryResult(visited, entry)
			return entry
		}
		parent := filepath.Dir(current)
		if parent == current {
			entry := pluginBoundaryCacheEntry{}
			adapter.cachePluginBoundaryResult(visited, entry)
			return entry
		}
		current = parent
	}
}

func (adapter *pluginProvenanceAdapter) cachePluginBoundaryResult(
	directories []string,
	entry pluginBoundaryCacheEntry,
) {
	for _, directory := range directories {
		adapter.cache[directory] = entry
	}
}

func pluginManifestsAtBoundary(root string) ([]provenancePluginManifest, []domain.SkillDiagnostic) {
	var manifests []provenancePluginManifest
	var diagnostics []domain.SkillDiagnostic
	for _, relativePath := range pluginManifestPaths {
		path := filepath.Join(root, relativePath)
		data, found, err := readPluginManifestData(root, path)
		if err != nil {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				path,
				err,
			))
			continue
		}
		if !found {
			continue
		}
		manifests = append(manifests, provenancePluginManifest{path: path, data: data})
	}
	return manifests, diagnostics
}

func readPluginManifestData(boundary, path string) (map[string]any, bool, error) {
	raw, err := readBoundedRegularFile(path, maxPluginManifestSize, boundary)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func resolvePluginManifests(
	skillRoot string,
	packageRoot string,
	manifests []provenancePluginManifest,
	diagnostics []domain.SkillDiagnostic,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	var candidates []domain.SkillProvenance
	for _, manifest := range manifests {
		references, evidenceRoot, present, malformed := pluginManifestRepositoryEvidence(
			manifest,
			skillRoot,
			packageRoot,
		)
		if !present {
			continue
		}
		validReference := false
		for _, reference := range references {
			owner, repository, ok := normalizeGitHubReference(reference, true)
			if !ok {
				malformed = true
				continue
			}
			validReference = true
			label := owner + "/" + repository
			candidate := domain.SkillProvenance{
				Kind:            domain.ProvenanceKindPlugin,
				RepositoryID:    "github:" + label,
				RepositoryLabel: label,
				RepositoryURL:   "https://github.com/" + label,
				EvidenceKind:    domain.SourceEvidencePluginManifest,
			}
			candidate.SourcePath = relativePluginSourcePath(evidenceRoot, skillRoot)
			candidates = append(candidates, candidate)
		}
		if !validReference || malformed {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				manifest.path,
				fmt.Errorf("Plugin repository metadata is not an absolute HTTPS GitHub repository URL"),
			))
		}
	}

	combined, ok, diagnostics := combineAdapterEvidence(packageRoot, candidates, diagnostics)
	if !ok {
		return domain.SkillProvenance{}, false, diagnostics
	}
	return combined, true, diagnostics
}

func pluginManifestRepositoryEvidence(
	manifest provenancePluginManifest,
	skillRoot string,
	packageRoot string,
) ([]string, string, bool, bool) {
	if filepath.Base(manifest.path) == "marketplace.json" {
		if references, pluginRoot, ok, malformed := marketplacePluginRepositoryEvidence(
			manifest.data,
			skillRoot,
			packageRoot,
		); ok {
			return references, pluginRoot, true, malformed
		}
	}
	references, present, malformed := pluginRepositoryReferences(manifest.data)
	return references, packageRoot, present, malformed
}

func marketplacePluginRepositoryEvidence(
	data map[string]any,
	skillRoot string,
	marketplaceRoot string,
) ([]string, string, bool, bool) {
	plugins, ok := data["plugins"].([]any)
	if !ok {
		return nil, "", false, false
	}
	for _, rawPlugin := range plugins {
		plugin, ok := rawPlugin.(map[string]any)
		if !ok {
			continue
		}
		source := provenanceMarketplaceSourcePath(plugin["source"])
		pluginRoot, ok := resolveComponentPath(marketplaceRoot, source)
		if !ok || !pathWithinRoot(pluginRoot, skillRoot) {
			continue
		}
		references, present, malformed := pluginRepositoryReferences(plugin)
		if present {
			return references, pluginRoot, true, malformed
		}
	}
	return nil, "", false, false
}

func provenanceMarketplaceSourcePath(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case map[string]any:
		path, _ := typed["path"].(string)
		return path
	default:
		return ""
	}
}

func relativePluginSourcePath(packageRoot, skillRoot string) string {
	relativePath, err := filepath.Rel(packageRoot, skillRoot)
	if err != nil || relativePath == "." || relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(relativePath)
}

func pluginRepositoryReferences(data map[string]any) ([]string, bool, bool) {
	var references []string
	present := false
	malformed := false
	for _, field := range []string{"repository", "homepage"} {
		value, ok := data[field]
		if !ok {
			continue
		}
		present = true
		switch typed := value.(type) {
		case string:
			references = append(references, typed)
		case map[string]any:
			if rawURL, ok := typed["url"].(string); ok {
				references = append(references, rawURL)
			} else {
				malformed = true
			}
		default:
			malformed = true
		}
	}
	return references, present, malformed
}
