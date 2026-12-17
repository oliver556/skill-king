// REQ-005: 多 Harness 资产只读扫描、Plugin 优先归属与冲突识别
package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type ScanOptions struct {
	Paths     platform.Paths
	Project   *platform.ProjectContext
	Manifest  store.AssetManifest
	Ownership PluginOwnershipSnapshot
	Now       func() time.Time
}

type SourceGroup struct {
	Source domain.SkillSource  `json:"source"`
	Skills []domain.SkillAsset `json:"skills"`
}

type SkillSourceGroup = SourceGroup

type ScanSnapshot struct {
	ID                  string                   `json:"id"`
	ScannedAt           time.Time                `json:"scannedAt"`
	CatalogMatchPending bool                     `json:"catalogMatchPending"`
	SourceGroups        []SourceGroup            `json:"sourceGroups"`
	Diagnostics         []domain.SkillDiagnostic `json:"diagnostics"`
}

func Scan(options ScanOptions) ScanSnapshot {
	now := time.Now
	if options.Now != nil {
		now = options.Now
	}
	builder := newMergeBuilder(options)
	scanActivePluginOwnership(builder, options.Ownership)
	scanManagedCanonical(builder, options.Paths, options.Manifest)
	registry := harness.NewRegistry()
	roots := uniqueHarnessRoots(registry, options.Paths, options.Project)
	for _, root := range roots {
		scanHarnessRoot(builder, root)
	}
	return builder.snapshot(now())
}

func scanManagedCanonical(
	builder *mergeBuilder,
	paths platform.Paths,
	manifest store.AssetManifest,
) {
	skills := append([]store.ManagedSkill{}, manifest.Skills...)
	sort.Slice(skills, func(i, j int) bool {
		return canonicalPath(skills[i].CanonicalPath) < canonicalPath(skills[j].CanonicalPath)
	})
	managedByRealPath := make(map[string]store.ManagedSkill, len(skills))
	for _, managed := range skills {
		if managed.CanonicalPath != "" {
			managedByRealPath[canonicalPath(managed.CanonicalPath)] = managed
		}
	}
	pendingByRealPath := make(map[string]store.PendingMarketplaceSkill, len(manifest.PendingMarketplaceSkills))
	for _, pending := range manifest.PendingMarketplaceSkills {
		pendingByRealPath[canonicalPath(pending.Path)] = pending
	}

	visited := map[string]struct{}{}
	if paths.SharedSkillsDir != "" {
		entries, err := os.ReadDir(paths.SharedSkillsDir)
		if err != nil {
			if !os.IsNotExist(err) {
				builder.addDiagnostic(scanDiagnostic("skill_root_unreadable", paths.SharedSkillsDir, err))
			}
		} else {
			for _, entry := range entries {
				path := filepath.Join(paths.SharedSkillsDir, entry.Name())
				path, realPath, entryType, ok := inspectSkillEntry(builder, path)
				if !ok {
					continue
				}
				if managed, registered := managedByRealPath[realPath]; registered {
					builder.addManaged(path, realPath, entryType, paths.SharedSkillsDir, managed)
					visited[managed.ID] = struct{}{}
					continue
				}
				if pending, registered := pendingByRealPath[realPath]; registered {
					builder.addPendingMarketplace(path, realPath, entryType, pending)
					continue
				}
				builder.addCanonicalOrphan(path, realPath, entryType, paths.SharedSkillsDir)
			}
		}
	}

	for _, managed := range skills {
		if managed.CanonicalPath == "" {
			continue
		}
		if _, ok := visited[managed.ID]; ok {
			continue
		}
		path, realPath, entryType, ok := inspectCanonicalEntry(builder, managed.CanonicalPath)
		if !ok {
			continue
		}
		builder.addManaged(path, realPath, entryType, paths.SharedSkillsDir, managed)
	}
}

func inspectCanonicalEntry(builder *mergeBuilder, path string) (string, string, domain.EntryType, bool) {
	if _, err := os.Lstat(path); err != nil {
		if !os.IsNotExist(err) {
			builder.addDiagnostic(scanDiagnostic("skill_entry_unreadable", path, err))
		}
		return "", "", "", false
	}
	return inspectSkillEntry(builder, path)
}

func scanActivePluginOwnership(builder *mergeBuilder, ownership PluginOwnershipSnapshot) {
	components := append([]PluginComponent{}, ownership.Components...)
	sort.Slice(components, func(i, j int) bool { return components[i].Path < components[j].Path })
	for _, component := range components {
		if component.EvidenceState != PluginEvidenceInstalled || component.Type != "skill" {
			continue
		}
		owner, active := ownership.ActiveOwner(component.Path)
		if !active || owner.InstallationID != component.InstallationID {
			continue
		}
		path, realPath, entryType, ok := inspectSkillEntry(builder, component.Path)
		if !ok {
			continue
		}
		builder.addPlugin(path, realPath, entryType, owner)
	}
}

type harnessRoot struct {
	path         string
	observations []harness.Root
}

func uniqueHarnessRoots(
	registry harness.Registry,
	paths platform.Paths,
	project *platform.ProjectContext,
) []harnessRoot {
	byPath := map[string]*harnessRoot{}
	for _, harnessKind := range registry.Harnesses() {
		roots, _, ok := registry.SkillRoots(harnessKind, paths, project)
		if !ok || len(roots) == 0 {
			continue
		}
		for _, root := range roots {
			key := canonicalPath(root.Path)
			group, exists := byPath[key]
			if !exists {
				group = &harnessRoot{path: root.Path, observations: []harness.Root{}}
				byPath[key] = group
			}
			group.observations = append(group.observations, root)
		}
	}

	keys := make([]string, 0, len(byPath))
	for key := range byPath {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]harnessRoot, 0, len(keys))
	for _, key := range keys {
		group := byPath[key]
		sort.Slice(group.observations, func(i, j int) bool {
			left := group.observations[i]
			right := group.observations[j]
			if left.Harness != right.Harness {
				return left.Harness < right.Harness
			}
			if left.Scope != right.Scope {
				return left.Scope < right.Scope
			}
			return left.Relation < right.Relation
		})
		result = append(result, *group)
	}
	return result
}

func scanHarnessRoot(builder *mergeBuilder, root harnessRoot) {
	entries, err := os.ReadDir(root.path)
	if err != nil {
		if !os.IsNotExist(err) {
			builder.addDiagnostic(scanDiagnostic("skill_root_unreadable", root.path, err))
		}
		return
	}
	for _, entry := range entries {
		path := filepath.Join(root.path, entry.Name())
		path, realPath, entryType, ok := inspectSkillEntry(builder, path)
		if !ok {
			continue
		}
		observations := make([]observationInput, 0, len(root.observations))
		for _, rootObservation := range root.observations {
			observations = append(observations, observationInput{
				harness:  rootObservation.Harness,
				scope:    rootObservation.Scope,
				relation: rootObservation.Relation,
			})
		}
		builder.addCandidate(path, filepath.Clean(realPath), entryType, observations)
	}
}

func inspectSkillEntry(builder *mergeBuilder, path string) (string, string, domain.EntryType, bool) {
	info, err := os.Lstat(path)
	if err != nil {
		builder.addDiagnostic(scanDiagnostic("skill_entry_unreadable", path, err))
		return "", "", "", false
	}
	entryType := domain.EntryTypeDirectory
	if info.Mode()&os.ModeSymlink != 0 {
		entryType = domain.EntryTypeSymlink
	} else if !info.IsDir() {
		builder.addDiagnostic(scanDiagnostic(
			"skill_entry_invalid",
			path,
			fmt.Errorf("entry is neither a directory nor a symlink"),
		))
		return "", "", "", false
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		builder.addDiagnostic(scanDiagnostic("skill_symlink_broken", path, err))
		return "", "", "", false
	}
	realPath, err = filepath.Abs(realPath)
	if err != nil {
		builder.addDiagnostic(scanDiagnostic("skill_entry_unreadable", path, err))
		return "", "", "", false
	}
	return path, filepath.Clean(realPath), entryType, true
}

func scanDiagnostic(code, path string, err error) domain.SkillDiagnostic {
	return domain.SkillDiagnostic{
		Code:        code,
		Severity:    domain.DiagnosticSeverityWarning,
		Message:     err.Error(),
		Recoverable: true,
		Path:        path,
	}
}
