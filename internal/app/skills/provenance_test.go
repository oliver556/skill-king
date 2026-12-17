// TC-008: 多管理器 Skill 来源归因与手动来源/分组修改
package skills

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestResolveProvenancePrefersIntrinsicMetadata(t *testing.T) {
	repositoryRoot := t.TempDir()
	skillRoot := filepath.Join(repositoryRoot, "catalog", "grill me")
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = git@github.com:mattpocock/skills.git
`)
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/feature/release\n")
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: grill-me\n---\n")

	parsed := ParsedSkill{
		Name:          "grill-me",
		SourceKind:    "github",
		SourceLocator: "github:mattpocock/skills/catalog/grill me",
	}
	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, parsed)

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	want := domain.SkillProvenance{
		Kind:            domain.ProvenanceKindGitHub,
		RepositoryID:    "github:mattpocock/skills",
		RepositoryLabel: "mattpocock/skills",
		RepositoryURL:   "https://github.com/mattpocock/skills",
		Revision:        "feature/release",
		SourcePath:      "catalog/grill me",
		SourceURL:       "https://github.com/mattpocock/skills/tree/feature%2Frelease/catalog/grill%20me",
		EvidenceKind:    domain.SourceEvidenceSkillMetadata,
	}
	if got != want {
		t.Fatalf("provenance = %#v, want %#v", got, want)
	}
}

func TestResolveProvenanceUsesIntrinsicRepositoryMetadata(t *testing.T) {
	root := t.TempDir()
	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, root, ParsedSkill{
		RepositoryURL: "https://github.com/Acme/Skill-Pack.git",
	})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if got.RepositoryID != "github:Acme/Skill-Pack" ||
		got.RepositoryURL != "https://github.com/Acme/Skill-Pack" ||
		got.EvidenceKind != domain.SourceEvidenceSkillMetadata {
		t.Fatalf("provenance = %#v", got)
	}
}

func TestResolveProvenanceRejectsTraversalSourcePath(t *testing.T) {
	locators := []string{
		"github:owner/repo/./skill",
		"github:owner/repo/../skill",
		`github:owner/repo/..\skill`,
	}
	for _, locator := range locators {
		t.Run(locator, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			skillRoot := filepath.Join(repositoryRoot, "skills", "local")
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: local\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{
				SourceKind:    "github",
				SourceLocator: locator,
			})

			if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() || got.SourceURL != "" {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
			if !diagnostics[0].Recoverable {
				t.Fatalf("diagnostic = %#v", diagnostics[0])
			}
		})
	}
}

func TestGitProvenanceResolvesDirectoryRepository(t *testing.T) {
	repositoryRoot := t.TempDir()
	skillRoot := filepath.Join(repositoryRoot, "skills", "engineering docs", "grill#with")
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = ssh://git@github.com/mattpocock/skills.git
`)
	writeProvenanceTestFile(
		t,
		filepath.Join(repositoryRoot, ".git", "HEAD"),
		"0123456789abcdef0123456789abcdef01234567\n",
	)
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: grill-with-docs\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	want := domain.SkillProvenance{
		Kind:            domain.ProvenanceKindGitHub,
		RepositoryID:    "github:mattpocock/skills",
		RepositoryLabel: "mattpocock/skills",
		RepositoryURL:   "https://github.com/mattpocock/skills",
		Revision:        "0123456789abcdef0123456789abcdef01234567",
		SourcePath:      "skills/engineering docs/grill#with",
		SourceURL: "https://github.com/mattpocock/skills/tree/" +
			"0123456789abcdef0123456789abcdef01234567/skills/engineering%20docs/grill%23with",
		EvidenceKind: domain.SourceEvidenceGitRemote,
	}
	if got != want {
		t.Fatalf("provenance = %#v, want %#v", got, want)
	}
}

func TestGitProvenanceResolvesGitDirPointer(t *testing.T) {
	data := t.TempDir()
	repositoryRoot := filepath.Join(data, "worktree")
	gitDir := filepath.Join(data, "git-metadata")
	skillRoot := filepath.Join(repositoryRoot, "skills", "release")
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git"), "gitdir: ../git-metadata\n")
	writeProvenanceTestFile(t, filepath.Join(gitDir, "config"), `[remote "origin"]
	url = git@github.com:acme/plugin-pack.git
`)
	writeProvenanceTestFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/main\n")
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: release\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if got.RepositoryID != "github:acme/plugin-pack" ||
		got.Revision != "main" ||
		got.SourcePath != "skills/release" ||
		got.EvidenceKind != domain.SourceEvidenceGitRemote {
		t.Fatalf("provenance = %#v", got)
	}
}

func TestGitProvenanceRejectsInvalidSymbolicHEAD(t *testing.T) {
	heads := []string{
		"ref: refs/heads/\n",
		"ref: refs/heads/main\nref: refs/heads/other\n",
		"ref: refs/heads/../main\n",
	}
	for _, head := range heads {
		t.Run(fmt.Sprintf("%q", head), func(t *testing.T) {
			repositoryRoot := t.TempDir()
			skillRoot := filepath.Join(repositoryRoot, "skills", "one")
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), head)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if got.RepositoryID != "github:owner/repo" || got.Revision != "" || got.SourceURL != "" {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
		})
	}
}

func TestGitProvenanceRejectsInvalidDetachedHEAD(t *testing.T) {
	heads := []string{
		"abc123\n",
		strings.Repeat("a", 39) + "\n",
		strings.Repeat("z", 40) + "\n",
	}
	for _, head := range heads {
		t.Run(head, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			skillRoot := filepath.Join(repositoryRoot, "skills", "one")
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), head)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if got.RepositoryID != "github:owner/repo" || got.Revision != "" || got.SourceURL != "" {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
		})
	}
}

func TestGitProvenanceRejectsSymlinkMetadata(t *testing.T) {
	t.Run("marker", func(t *testing.T) {
		data := t.TempDir()
		repositoryRoot := filepath.Join(data, "repository")
		skillRoot := filepath.Join(repositoryRoot, "skills", "one")
		gitDir := filepath.Join(data, "git-dir")
		markerTarget := filepath.Join(data, "git-marker")
		writeProvenanceTestFile(t, filepath.Join(gitDir, "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
		writeProvenanceTestFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/main\n")
		writeProvenanceTestFile(t, markerTarget, "gitdir: "+gitDir+"\n")
		writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")
		if err := os.Symlink(markerTarget, filepath.Join(repositoryRoot, ".git")); err != nil {
			t.Fatal(err)
		}

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})

	t.Run("commondir", func(t *testing.T) {
		data := t.TempDir()
		repositoryRoot := filepath.Join(data, "repository")
		skillRoot := filepath.Join(repositoryRoot, "skills", "one")
		commonDir := filepath.Join(data, "common")
		commonDirTarget := filepath.Join(data, "commondir-target")
		writeProvenanceTestFile(t, filepath.Join(commonDir, "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
		writeProvenanceTestFile(t, commonDirTarget, commonDir+"\n")
		writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
		writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")
		if err := os.Symlink(commonDirTarget, filepath.Join(repositoryRoot, ".git", "commondir")); err != nil {
			t.Fatal(err)
		}

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})

	t.Run("config", func(t *testing.T) {
		repositoryRoot := t.TempDir()
		skillRoot := filepath.Join(repositoryRoot, "skills", "one")
		outsideConfig := filepath.Join(t.TempDir(), "config")
		writeProvenanceTestFile(t, outsideConfig, `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
		writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
		writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")
		if err := os.Symlink(outsideConfig, filepath.Join(repositoryRoot, ".git", "config")); err != nil {
			t.Fatal(err)
		}

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})

	t.Run("HEAD", func(t *testing.T) {
		repositoryRoot := t.TempDir()
		skillRoot := filepath.Join(repositoryRoot, "skills", "one")
		outsideHEAD := filepath.Join(t.TempDir(), "HEAD")
		writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
		writeProvenanceTestFile(t, outsideHEAD, "ref: refs/heads/main\n")
		writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")
		if err := os.Symlink(outsideHEAD, filepath.Join(repositoryRoot, ".git", "HEAD")); err != nil {
			t.Fatal(err)
		}

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

		if got.RepositoryID != "github:owner/repo" || got.Revision != "" || got.SourceURL != "" {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})
}

func TestGitProvenanceRejectsOversizedMetadata(t *testing.T) {
	const oversized = 2 << 20
	tests := []struct {
		name  string
		setup func(t *testing.T, repositoryRoot string)
	}{
		{
			name: "marker",
			setup: func(t *testing.T, repositoryRoot string) {
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git"), "gitdir: "+strings.Repeat("a", oversized))
			},
		},
		{
			name: "commondir",
			setup: func(t *testing.T, repositoryRoot string) {
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "commondir"), strings.Repeat("a", oversized))
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
			},
		},
		{
			name: "config",
			setup: func(t *testing.T, repositoryRoot string) {
				config := "[remote \"origin\"]\n\turl = https://github.com/owner/repo.git\n#" + strings.Repeat("a", oversized)
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), config)
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
			},
		},
		{
			name: "HEAD",
			setup: func(t *testing.T, repositoryRoot string) {
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), `[remote "origin"]
	url = https://github.com/owner/repo.git
`)
				writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main"+strings.Repeat(" ", oversized))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			skillRoot := filepath.Join(repositoryRoot, "skills", "one")
			tt.setup(t, repositoryRoot)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

			_, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
			if !strings.Contains(diagnostics[0].Message, "size limit") {
				t.Fatalf("diagnostic = %#v", diagnostics[0])
			}
		})
	}
}

func TestGitProvenanceCapsConfigLineSize(t *testing.T) {
	repositoryRoot := t.TempDir()
	skillRoot := filepath.Join(repositoryRoot, "skills", "one")
	config := "[remote \"origin\"]\n\turl = https://github.com/owner/repo.git\n#" + strings.Repeat("a", 32<<10) + "\n"
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), config)
	writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
}

func TestGitHubRemoteNormalization(t *testing.T) {
	remotes := []string{
		"https://github.com/owner/repo.git",
		"ssh://git@github.com/owner/repo.git",
		"git@github.com:owner/repo.git",
	}
	for _, remote := range remotes {
		t.Run(remote, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			skillRoot := filepath.Join(repositoryRoot, "skills", "one")
			config := fmt.Sprintf("[remote \"origin\"]\n\turl = %s\n", remote)
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "config"), config)
			writeProvenanceTestFile(t, filepath.Join(repositoryRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %#v", diagnostics)
			}
			if got.RepositoryID != "github:owner/repo" ||
				got.RepositoryURL != "https://github.com/owner/repo" {
				t.Fatalf("provenance = %#v", got)
			}
		})
	}
}

func TestPluginProvenanceResolvesKnownManifestFields(t *testing.T) {
	tests := []struct {
		name         string
		manifestPath string
		manifest     string
	}{
		{
			name:         "Claude plugin repository string",
			manifestPath: filepath.Join(".claude-plugin", "plugin.json"),
			manifest:     `{"repository":"https://github.com/acme/claude-skills.git"}`,
		},
		{
			name:         "Claude marketplace homepage",
			manifestPath: filepath.Join(".claude-plugin", "marketplace.json"),
			manifest:     `{"homepage":"https://github.com/acme/claude-skills"}`,
		},
		{
			name:         "Codex plugin repository object",
			manifestPath: filepath.Join(".codex-plugin", "plugin.json"),
			manifest:     `{"repository":{"type":"git","url":"https://github.com/acme/claude-skills.git"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packageRoot := t.TempDir()
			skillRoot := filepath.Join(packageRoot, "skills", "plugin name")
			writeProvenanceTestFile(t, filepath.Join(packageRoot, tt.manifestPath), tt.manifest)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: plugin\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %#v", diagnostics)
			}
			want := domain.SkillProvenance{
				Kind:            domain.ProvenanceKindPlugin,
				RepositoryID:    "github:acme/claude-skills",
				RepositoryLabel: "acme/claude-skills",
				RepositoryURL:   "https://github.com/acme/claude-skills",
				SourcePath:      "skills/plugin name",
				EvidenceKind:    domain.SourceEvidencePluginManifest,
			}
			if got != want {
				t.Fatalf("provenance = %#v, want %#v", got, want)
			}
		})
	}
}

func TestPluginProvenanceResolvesMarketplacePluginBySource(t *testing.T) {
	marketplaceRoot := t.TempDir()
	pluginRoot := filepath.Join(marketplaceRoot, "plugins", "target")
	skillRoot := filepath.Join(pluginRoot, "skills", "one")
	writeProvenanceTestFile(
		t,
		filepath.Join(marketplaceRoot, ".claude-plugin", "marketplace.json"),
		`{
  "plugins": [
    {
      "name": "other",
      "source": "plugins/other",
      "repository": "https://github.com/acme/other"
    },
    {
      "name": "target",
      "source": {"path": "plugins/target"},
      "homepage": "https://github.com/acme/target"
    }
  ]
}`,
	)
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if got.RepositoryID != "github:acme/target" ||
		got.SourcePath != "skills/one" ||
		got.EvidenceKind != domain.SourceEvidencePluginManifest {
		t.Fatalf("provenance = %#v", got)
	}
}

func TestPluginProvenanceRejectsSymlinkManifest(t *testing.T) {
	packageRoot := t.TempDir()
	skillRoot := filepath.Join(packageRoot, "skills", "one")
	manifestPath := filepath.Join(packageRoot, ".codex-plugin", "plugin.json")
	outsideManifest := filepath.Join(t.TempDir(), "plugin.json")
	writeProvenanceTestFile(t, outsideManifest, `{"repository":"https://github.com/acme/outside"}`)
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideManifest, manifestPath); err != nil {
		t.Fatal(err)
	}
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
}

func TestPluginProvenanceRejectsFIFOManifest(t *testing.T) {
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skip("mkfifo is unavailable")
	}
	packageRoot := t.TempDir()
	skillRoot := filepath.Join(packageRoot, "skills", "one")
	manifestPath := filepath.Join(packageRoot, ".codex-plugin", "plugin.json")
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(mkfifo, manifestPath).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v: %s", err, output)
	}
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
}

func TestPluginProvenanceRejectsManifestOutsideBoundary(t *testing.T) {
	packageRoot := t.TempDir()
	skillRoot := filepath.Join(packageRoot, "skills", "one")
	outsideManifestDir := t.TempDir()
	writeProvenanceTestFile(
		t,
		filepath.Join(outsideManifestDir, "plugin.json"),
		`{"repository":"https://github.com/acme/outside"}`,
	)
	if err := os.Symlink(outsideManifestDir, filepath.Join(packageRoot, ".codex-plugin")); err != nil {
		t.Fatal(err)
	}
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
}

func TestValidateSameFileIdentityRejectsReplacement(t *testing.T) {
	firstPath := filepath.Join(t.TempDir(), "first")
	secondPath := filepath.Join(t.TempDir(), "second")
	writeProvenanceTestFile(t, firstPath, "first")
	writeProvenanceTestFile(t, secondPath, "second")
	firstInfo, err := os.Stat(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	secondInfo, err := os.Stat(secondPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := validateSameFileIdentity(firstInfo, secondInfo); err == nil {
		t.Fatal("different files passed identity validation")
	}
}

func TestReadBoundedRegularFileCanonicalizesSymlinkBoundary(t *testing.T) {
	realBoundary := t.TempDir()
	linkedParent := t.TempDir()
	linkedBoundary := filepath.Join(linkedParent, "boundary")
	if err := os.Symlink(realBoundary, linkedBoundary); err != nil {
		t.Fatal(err)
	}
	writeProvenanceTestFile(t, filepath.Join(realBoundary, "config"), "safe")

	raw, err := readBoundedRegularFile(
		filepath.Join(linkedBoundary, "config"),
		1024,
		linkedBoundary,
	)
	if err != nil {
		t.Fatalf("readBoundedRegularFile() error = %v", err)
	}
	if string(raw) != "safe" {
		t.Fatalf("readBoundedRegularFile() = %q", raw)
	}
}

func TestPluginProvenanceRejectsOversizedManifest(t *testing.T) {
	packageRoot := t.TempDir()
	skillRoot := filepath.Join(packageRoot, "skills", "one")
	manifestPath := filepath.Join(packageRoot, ".codex-plugin", "plugin.json")
	writeProvenanceTestFile(t, manifestPath, strings.Repeat(" ", (1<<20)+1))
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	if !strings.Contains(diagnostics[0].Message, "size limit") {
		t.Fatalf("diagnostic = %#v", diagnostics[0])
	}
}

func TestPluginProvenanceDiagnosesMalformedFieldAlongsideValidField(t *testing.T) {
	manifests := []string{
		`{"repository":"not a URL","homepage":"https://github.com/acme/valid"}`,
		`{"repository":42,"homepage":"https://github.com/acme/valid"}`,
	}
	for _, manifest := range manifests {
		t.Run(manifest, func(t *testing.T) {
			packageRoot := t.TempDir()
			skillRoot := filepath.Join(packageRoot, "skills", "one")
			writeProvenanceTestFile(t, filepath.Join(packageRoot, ".codex-plugin", "plugin.json"), manifest)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: one\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if got.RepositoryID != "github:acme/valid" {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
			if !diagnostics[0].Recoverable {
				t.Fatalf("diagnostic = %#v", diagnostics[0])
			}
		})
	}
}

func TestPluginProvenanceRejectsInvalidRepositoryURLs(t *testing.T) {
	references := []string{
		"git@github.com:acme/private.git",
		"http://github.com/acme/private",
		"https://github.com/ac me/private",
		"https://github.com/acme/private/tree/main",
		"https://example.com/acme/private",
	}
	for _, reference := range references {
		t.Run(reference, func(t *testing.T) {
			packageRoot := t.TempDir()
			manifestPath := filepath.Join(packageRoot, ".codex-plugin", "plugin.json")
			skillRoot := filepath.Join(packageRoot, "skills", "plugin")
			manifest := fmt.Sprintf(`{"repository":%q}`, reference)
			writeProvenanceTestFile(t, manifestPath, manifest)
			writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: plugin\n---\n")

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{})

			if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
			realManifestPath, err := filepath.EvalSymlinks(manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			if !diagnostics[0].Recoverable || diagnostics[0].Path != realManifestPath {
				t.Fatalf("diagnostic = %#v", diagnostics[0])
			}
		})
	}
}

func TestProvenanceConflictReturnsUnknown(t *testing.T) {
	packageRoot := t.TempDir()
	skillRoot := filepath.Join(packageRoot, "skills", "conflict")
	writeProvenanceTestFile(
		t,
		filepath.Join(packageRoot, ".claude-plugin", "plugin.json"),
		`{"repository":"https://github.com/other/repository"}`,
	)
	writeProvenanceTestFile(t, filepath.Join(skillRoot, "SKILL.md"), "---\nname: conflict\n---\n")

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, skillRoot, ParsedSkill{
		SourceKind:    "github",
		SourceLocator: "github:owner/repository/skills/conflict",
	})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
	if !diagnostics[0].Recoverable {
		t.Fatalf("diagnostic = %#v", diagnostics[0])
	}
	for _, detail := range []string{
		"github:owner/repository",
		"skill_metadata",
		"github:other/repository",
		"plugin_manifest",
	} {
		if !strings.Contains(diagnostics[0].Message, detail) {
			t.Fatalf("diagnostic = %#v, missing %q", diagnostics[0], detail)
		}
	}
}

func TestResolveProvenanceReturnsUnknownWithoutEvidence(t *testing.T) {
	root := t.TempDir()
	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: t.TempDir()}, root, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	want := domain.SkillProvenance{Kind: domain.ProvenanceKindLocalUnknown}
	if got != want {
		t.Fatalf("provenance = %#v, want %#v", got, want)
	}
}

func TestSkillProvenanceResolverCachesGitEvidenceForScan(t *testing.T) {
	repositoryRoot := t.TempDir()
	firstSkill := filepath.Join(repositoryRoot, "skills", "one")
	secondSkill := filepath.Join(repositoryRoot, "skills", "two")
	configPath := filepath.Join(repositoryRoot, ".git", "config")
	headPath := filepath.Join(repositoryRoot, ".git", "HEAD")
	writeProvenanceTestFile(t, configPath, `[remote "origin"]
	url = https://github.com/acme/original.git
`)
	writeProvenanceTestFile(t, headPath, "ref: refs/heads/main\n")
	writeProvenanceTestFile(t, filepath.Join(firstSkill, "SKILL.md"), "---\nname: one\n---\n")
	writeProvenanceTestFile(t, filepath.Join(secondSkill, "SKILL.md"), "---\nname: two\n---\n")

	resolver := NewSkillProvenanceResolver(ProvenanceOptions{})
	first, firstDiagnostics := resolver.Resolve(firstSkill, ParsedSkill{})
	if len(firstDiagnostics) != 0 {
		t.Fatalf("first diagnostics = %#v", firstDiagnostics)
	}

	writeProvenanceTestFile(t, configPath, `[remote "origin"]
	url = https://github.com/acme/changed.git
`)
	writeProvenanceTestFile(t, headPath, "ref: refs/heads/changed\n")
	second, secondDiagnostics := resolver.Resolve(secondSkill, ParsedSkill{})
	if len(secondDiagnostics) != 0 {
		t.Fatalf("second diagnostics = %#v", secondDiagnostics)
	}

	if first.RepositoryID != "github:acme/original" || second.RepositoryID != first.RepositoryID {
		t.Fatalf("first = %#v, second = %#v", first, second)
	}
	if first.Revision != "main" || second.Revision != first.Revision {
		t.Fatalf("first = %#v, second = %#v", first, second)
	}
	if second.SourcePath != "skills/two" {
		t.Fatalf("second provenance = %#v", second)
	}
}

func TestSkillProvenanceResolverCachesPluginEvidenceForScan(t *testing.T) {
	packageRoot := t.TempDir()
	firstSkill := filepath.Join(packageRoot, "skills", "one")
	secondSkill := filepath.Join(packageRoot, "skills", "two")
	manifestPath := filepath.Join(packageRoot, ".codex-plugin", "plugin.json")
	writeProvenanceTestFile(t, manifestPath, `{"repository":"https://github.com/acme/original"}`)
	writeProvenanceTestFile(t, filepath.Join(firstSkill, "SKILL.md"), "---\nname: one\n---\n")
	writeProvenanceTestFile(t, filepath.Join(secondSkill, "SKILL.md"), "---\nname: two\n---\n")

	resolver := NewSkillProvenanceResolver(ProvenanceOptions{})
	first, firstDiagnostics := resolver.Resolve(firstSkill, ParsedSkill{})
	if len(firstDiagnostics) != 0 {
		t.Fatalf("first diagnostics = %#v", firstDiagnostics)
	}

	writeProvenanceTestFile(t, manifestPath, `{"repository":"https://github.com/acme/changed"}`)
	second, secondDiagnostics := resolver.Resolve(secondSkill, ParsedSkill{})
	if len(secondDiagnostics) != 0 {
		t.Fatalf("second diagnostics = %#v", secondDiagnostics)
	}

	if first.RepositoryID != "github:acme/original" || second.RepositoryID != first.RepositoryID {
		t.Fatalf("first = %#v, second = %#v", first, second)
	}
	if second.SourcePath != "skills/two" {
		t.Fatalf("second provenance = %#v", second)
	}
}

func writeProvenanceTestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertProvenanceDiagnostic(t *testing.T, diagnostics []domain.SkillDiagnostic, code string) {
	t.Helper()
	if len(diagnostics) != 1 || diagnostics[0].Code != code {
		t.Fatalf("diagnostics = %#v, want one %q diagnostic", diagnostics, code)
	}
}
