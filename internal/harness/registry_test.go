package harness

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
)

func TestRegistryReturnsUserRootsOnly(t *testing.T) {
	home := t.TempDir()
	paths := platform.Paths{HomeDir: home}
	registry := NewRegistry()

	tests := []struct {
		name       string
		id         domain.HarnessKind
		capability Capability
		want       []Root
	}{
		{
			name: "codex",
			id:   domain.HarnessCodex,
			want: []Root{
				userRoot(home, domain.HarnessCodex, domain.LocationRelationDirect, ".agents"),
				userRoot(home, domain.HarnessCodex, domain.LocationRelationCompatible, ".codex"),
			},
		},
		{
			name: "claude code",
			id:   domain.HarnessClaudeCode,
			want: []Root{
				{
					Harness:      domain.HarnessClaudeCode,
					Scope:        domain.ScopeUser,
					Relation:     domain.LocationRelationDirect,
					Path:         filepath.Join(home, ".claude", "skills"),
					PathTemplate: filepath.Join("$HOME", ".claude", "skills"),
					Writable:     true,
				},
			},
		},
		{
			name: "cursor",
			id:   domain.HarnessCursor,
			want: []Root{
				userRoot(home, domain.HarnessCursor, domain.LocationRelationDirect, ".cursor"),
				userRoot(home, domain.HarnessCursor, domain.LocationRelationCompatible, ".agents"),
				userRoot(home, domain.HarnessCursor, domain.LocationRelationCompatible, ".claude"),
				userRoot(home, domain.HarnessCursor, domain.LocationRelationCompatible, ".codex"),
			},
		},
		{
			name:       "opencode",
			id:         domain.HarnessOpenCode,
			capability: CapabilityDeferred,
			want: []Root{
				userRoot(home, domain.HarnessOpenCode, domain.LocationRelationDirect, filepath.Join(".config", "opencode")),
				userRoot(home, domain.HarnessOpenCode, domain.LocationRelationCompatible, ".claude"),
				userRoot(home, domain.HarnessOpenCode, domain.LocationRelationCompatible, ".agents"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, capability, ok := registry.SkillRoots(tt.id, paths, nil)
			if !ok {
				t.Fatal("SkillRoots() ok = false")
			}
			wantCapability := tt.capability
			if wantCapability == "" {
				wantCapability = CapabilityAvailable
			}
			if capability != wantCapability {
				t.Fatalf("SkillRoots() capability = %q, want %q", capability, wantCapability)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("SkillRoots() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestRegistryDoesNotReturnRepoRoots(t *testing.T) {
	repoRoot := t.TempDir()
	cwd := filepath.Join(repoRoot, "services", "api")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	project, err := platform.NewProjectContext(repoRoot, cwd)
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}

	registry := NewRegistry()
	paths := platform.Paths{HomeDir: t.TempDir()}
	resolvedRepoRoot := project.RepoRoot
	resolvedCWD := project.CWD

	_ = resolvedRepoRoot
	_ = resolvedCWD
	for _, harnessKind := range registry.Harnesses() {
		roots, _, _ := registry.SkillRoots(harnessKind, paths, &project)
		for _, root := range roots {
			if root.Scope != domain.ScopeUser {
				t.Fatalf("SkillRoots(%s) returned non-user root: %#v", harnessKind, root)
			}
		}
	}
}

func TestRegistryDoesNotReadProcessCWDWithoutProjectContext(t *testing.T) {
	processCWD := filepath.Join(t.TempDir(), "repo", "nested")
	if err := os.MkdirAll(processCWD, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	t.Chdir(processCWD)

	roots, _, _ := NewRegistry().SkillRoots(
		domain.HarnessCodex,
		platform.Paths{HomeDir: t.TempDir()},
		nil,
	)
	for _, root := range roots {
		if root.Scope == domain.ScopeRepo {
			t.Fatalf("unexpected repo root without project context: %#v", root)
		}
	}
}

func TestRegistryRejectsUnvalidatedProjectContext(t *testing.T) {
	repoRoot := t.TempDir()
	outside := t.TempDir()
	project := platform.ProjectContext{RepoRoot: repoRoot, CWD: outside}

	roots, _, _ := NewRegistry().SkillRoots(
		domain.HarnessCodex,
		platform.Paths{HomeDir: t.TempDir()},
		&project,
	)
	for _, root := range roots {
		if root.Scope == domain.ScopeRepo {
			t.Fatalf("unexpected repo root from unvalidated project context: %#v", root)
		}
	}
}

func TestDeferredHarnessReportsNoRoots(t *testing.T) {
	registry := NewRegistry()
	roots, capability, ok := registry.SkillRoots(domain.HarnessOpenClaw, platform.Paths{HomeDir: t.TempDir()}, nil)
	if !ok {
		t.Fatal("SkillRoots(openclaw) ok = false")
	}
	if capability != CapabilityDeferred {
		t.Errorf("SkillRoots(openclaw) capability = %q, want %q", capability, CapabilityDeferred)
	}
	if len(roots) != 0 {
		t.Errorf("SkillRoots(openclaw) returned roots: %#v", roots)
	}
}

func TestRegistryUsesClaudeCodeHarnessID(t *testing.T) {
	got := NewRegistry().Harnesses()
	want := []domain.HarnessKind{
		domain.HarnessCodex,
		domain.HarnessClaudeCode,
		domain.HarnessCursor,
		domain.HarnessOpenCode,
		domain.HarnessOpenClaw,
		domain.HarnessAntigravity,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Harnesses() = %q, want %q", got, want)
	}
	if got[1] != "claude_code" {
		t.Fatalf("Claude Code harness ID = %q", got[1])
	}
}

func TestAntigravitySkillRootsIncludeDirectAndCompatibleAgents(t *testing.T) {
	home := t.TempDir()
	roots, capability, ok := NewRegistry().SkillRoots(domain.HarnessAntigravity, platform.Paths{HomeDir: home}, nil)
	if !ok {
		t.Fatal("SkillRoots(antigravity) ok = false")
	}
	if capability != CapabilityAvailable {
		t.Fatalf("SkillRoots(antigravity) capability = %q, want %q", capability, CapabilityAvailable)
	}
	want := []Root{
		userRoot(home, domain.HarnessAntigravity, domain.LocationRelationDirect, filepath.Join(".gemini", "config")),
		userRoot(home, domain.HarnessAntigravity, domain.LocationRelationCompatible, ".agents"),
	}
	if !reflect.DeepEqual(roots, want) {
		t.Fatalf("SkillRoots(antigravity) = %#v, want %#v", roots, want)
	}
}

func userRoot(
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
