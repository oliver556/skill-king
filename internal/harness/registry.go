package harness

import (
	"path/filepath"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
)

type rootResolver func(platform.Paths, *platform.ProjectContext) []Root

type adapter struct {
	capability Capability
	roots      rootResolver
}

type Registry struct {
	harnesses []domain.HarnessKind
	adapters  map[domain.HarnessKind]adapter
}

func NewRegistry() Registry {
	return Registry{
		harnesses: []domain.HarnessKind{
			domain.HarnessCodex,
			domain.HarnessClaudeCode,
			domain.HarnessCursor,
			domain.HarnessOpenCode,
			domain.HarnessOpenClaw,
			domain.HarnessAntigravity,
		},
		adapters: map[domain.HarnessKind]adapter{
			domain.HarnessCodex: {
				capability: CapabilityAvailable,
				roots:      codexRoots,
			},
			domain.HarnessClaudeCode: {
				capability: CapabilityAvailable,
				roots:      claudeRoots,
			},
			domain.HarnessCursor: {
				capability: CapabilityAvailable,
				roots:      cursorRoots,
			},
			domain.HarnessOpenCode: {
				capability: CapabilityDeferred,
				roots:      opencodeRoots,
			},
			domain.HarnessOpenClaw: {
				capability: CapabilityDeferred,
			},
			domain.HarnessAntigravity: {
				capability: CapabilityAvailable,
				roots:      antigravityRoots,
			},
		},
	}
}

func (r Registry) Harnesses() []domain.HarnessKind {
	return append([]domain.HarnessKind{}, r.harnesses...)
}

func (r Registry) SkillRoots(
	harness domain.HarnessKind,
	paths platform.Paths,
	project *platform.ProjectContext,
) ([]Root, Capability, bool) {
	adapter, ok := r.adapters[harness]
	if !ok {
		return []Root{}, "", false
	}
	if adapter.roots == nil {
		return []Root{}, adapter.capability, true
	}
	return adapter.roots(paths, project), adapter.capability, true
}

func codexRoots(paths platform.Paths, _ *platform.ProjectContext) []Root {
	return []Root{
		makeUserRoot(paths.HomeDir, domain.HarnessCodex, domain.LocationRelationDirect, ".agents"),
		makeUserRoot(paths.HomeDir, domain.HarnessCodex, domain.LocationRelationCompatible, ".codex"),
	}
}

func opencodeRoots(paths platform.Paths, _ *platform.ProjectContext) []Root {
	return []Root{
		makeUserRoot(paths.HomeDir, domain.HarnessOpenCode, domain.LocationRelationDirect, filepath.Join(".config", "opencode")),
		makeUserRoot(paths.HomeDir, domain.HarnessOpenCode, domain.LocationRelationCompatible, ".claude"),
		makeUserRoot(paths.HomeDir, domain.HarnessOpenCode, domain.LocationRelationCompatible, ".agents"),
	}
}

func claudeRoots(paths platform.Paths, _ *platform.ProjectContext) []Root {
	return []Root{
		makeUserRoot(paths.HomeDir, domain.HarnessClaudeCode, domain.LocationRelationDirect, ".claude"),
	}
}

func cursorRoots(paths platform.Paths, _ *platform.ProjectContext) []Root {
	kinds := []rootKind{
		{dirName: ".cursor", relation: domain.LocationRelationDirect},
		{dirName: ".agents", relation: domain.LocationRelationCompatible},
		{dirName: ".claude", relation: domain.LocationRelationCompatible},
		{dirName: ".codex", relation: domain.LocationRelationCompatible},
	}
	roots := make([]Root, 0, len(kinds))
	for _, kind := range kinds {
		roots = append(roots, makeUserRoot(paths.HomeDir, domain.HarnessCursor, kind.relation, kind.dirName))
	}
	return roots
}

func antigravityRoots(paths platform.Paths, _ *platform.ProjectContext) []Root {
	return []Root{
		makeUserRoot(paths.HomeDir, domain.HarnessAntigravity, domain.LocationRelationDirect, filepath.Join(".gemini", "config")),
		makeUserRoot(paths.HomeDir, domain.HarnessAntigravity, domain.LocationRelationCompatible, ".agents"),
	}
}

type rootKind struct {
	dirName  string
	relation domain.LocationRelation
}

func makeUserRoot(
	home string,
	harness domain.HarnessKind,
	relation domain.LocationRelation,
	dirName string,
) Root {
	return Root{
		Harness:      harness,
		Scope:        domain.ScopeUser,
		Relation:     relation,
		Path:         filepath.Join(home, dirName, "skills"),
		PathTemplate: filepath.Join("$HOME", dirName, "skills"),
		Writable:     relation == domain.LocationRelationDirect,
	}
}
