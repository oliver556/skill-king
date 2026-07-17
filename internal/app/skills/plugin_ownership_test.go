package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestPluginOwnershipInstalledManifestCreatesActiveOwnership(t *testing.T) {
	data := t.TempDir()
	installations := filepath.Join(data, "plugins", "installations")
	packagesRoot := filepath.Join(data, "plugins", "packages")
	packageRoot := filepath.Join(packagesRoot, "deploy", "1.0.0")
	skillPath := filepath.Join(packageRoot, "skills", "release")
	writeTestFile(t, filepath.Join(skillPath, "SKILL.md"), "---\nname: release\n---\n")
	writeTestFile(t, filepath.Join(packageRoot, ".codex-plugin", "plugin.json"), `{}`)
	writeTestFile(t, filepath.Join(installations, "install-1.json"), fmt.Sprintf(`{
  "installationId":"install-1", "pluginId":"deploy", "version":"1.0.0",
  "harness":"codex", "scope":"user", "packageRoot":%q,
  "manifestPath":".codex-plugin/plugin.json",
  "components":[{"type":"skill", "relativePath":"skills/release"}]
}`, packageRoot))

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	if len(snapshot.Installations) != 1 || snapshot.Installations[0].EvidenceState != PluginEvidenceInstalled {
		t.Fatalf("unexpected installations: %#v", snapshot.Installations)
	}
	owner, ok := snapshot.ActiveOwner(skillPath)
	if !ok || owner.PluginID != "deploy" || owner.EvidenceState != PluginEvidenceInstalled {
		t.Fatalf("active owner not found: %#v, %v", owner, ok)
	}
}

func TestPluginOwnershipCachedAndCatalogEvidenceIsNotActive(t *testing.T) {
	codexRoot := t.TempDir()
	codexPlugin := filepath.Join(codexRoot, "source", "cached", "v1")
	codexSkill := filepath.Join(codexPlugin, "skills", "one")
	writeTestFile(t, filepath.Join(codexSkill, "SKILL.md"), "---\nname: one\n---\n")
	writeTestFile(t, filepath.Join(codexPlugin, ".codex-plugin", "plugin.json"), `{"name":"cached","skills":"skills"}`)

	marketplaces := t.TempDir()
	marketplace := filepath.Join(marketplaces, "official")
	catalogPlugin := filepath.Join(marketplace, "plugins", "catalogued")
	catalogSkill := filepath.Join(catalogPlugin, "skills", "two")
	writeTestFile(t, filepath.Join(catalogSkill, "SKILL.md"), "---\nname: two\n---\n")
	writeTestFile(t, filepath.Join(marketplace, ".claude-plugin", "marketplace.json"), `{
  "plugins":[{"name":"catalogued","source":"plugins/catalogued","strict":false,"skills":["skills/two"]}]
}`)
	known := filepath.Join(t.TempDir(), "known_marketplaces.json")
	writeTestFile(t, known, fmt.Sprintf(`{"official":{"installLocation":%q}}`, marketplace))

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		CodexCacheRoot:        codexRoot,
		ClaudeMarketplaceFile: known,
	})

	assertComponentEvidence(t, snapshot.Components, codexSkill, PluginEvidenceCached)
	assertComponentEvidence(t, snapshot.Components, catalogSkill, PluginEvidenceCatalog)
	if _, ok := snapshot.ActiveOwner(codexSkill); ok {
		t.Fatal("cached component became active ownership")
	}
	if _, ok := snapshot.ActiveOwner(catalogSkill); ok {
		t.Fatal("catalog component became active ownership")
	}
}

func TestCodexCacheRequiresExplicitStringSkills(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "implicit", ".codex-plugin", "plugin.json"), `{"name":"implicit"}`)
	writeTestFile(t, filepath.Join(root, "array", ".codex-plugin", "plugin.json"), `{"name":"array","skills":["skills/a"]}`)
	writeTestFile(t, filepath.Join(root, "implicit", "skills", "a", "SKILL.md"), "---\nname: a\n---\n")

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{CodexCacheRoot: root})
	if len(snapshot.Components) != 0 {
		t.Fatalf("Codex inferred non-string skills: %#v", snapshot.Components)
	}
}

func TestClaudeStrictCacheUsesDefaultSkillsDirectory(t *testing.T) {
	root := t.TempDir()
	pluginRoot := filepath.Join(root, "official", "strict", "abc")
	skillPath := filepath.Join(pluginRoot, "skills", "default", "SKILL.md")
	writeTestFile(t, skillPath, "---\nname: default\n---\n")
	writeTestFile(t, filepath.Join(pluginRoot, ".claude-plugin", "plugin.json"), `{"name":"strict"}`)

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{ClaudeCacheRoot: root})
	assertComponentEvidence(t, snapshot.Components, filepath.Dir(skillPath), PluginEvidenceCached)
}

func TestPluginOwnershipRejectsEscapingComponentsAndContinues(t *testing.T) {
	installations := t.TempDir()
	packagesRoot := t.TempDir()
	packageRoot := filepath.Join(packagesRoot, "package")
	good := filepath.Join(packageRoot, "skills", "good")
	writeTestFile(t, filepath.Join(good, "SKILL.md"), "---\nname: good\n---\n")
	writeTestFile(t, filepath.Join(packageRoot, "plugin.json"), `{}`)
	writeTestFile(t, filepath.Join(installations, "bad.json"), fmt.Sprintf(`{
  "installationId":"bad", "pluginId":"bad", "version":"1", "harness":"codex",
  "scope":"user", "packageRoot":%q, "manifestPath":"plugin.json",
  "components":[{"type":"skill","path":"../escape"}]
}`, packageRoot))
	writeTestFile(t, filepath.Join(installations, "good.json"), fmt.Sprintf(`{
  "installationId":"good", "pluginId":"good", "version":"1", "harness":"claude_code",
  "scope":"user", "packageRoot":%q, "manifestPath":"plugin.json",
  "components":[{"type":"skill","path":"skills/good"}]
}`, packageRoot))

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})
	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_component_outside_package")
	if _, ok := snapshot.ActiveOwner(good); !ok {
		t.Fatal("valid installation lost after another installation failed")
	}
}

func TestPluginOwnershipRejectsUntrustedInstalledPackageRoots(t *testing.T) {
	packagesRoot := t.TempDir()
	outside := filepath.Join(t.TempDir(), "forged-package")
	writeTestFile(t, filepath.Join(outside, "plugin.json"), `{}`)
	writeTestFile(t, filepath.Join(outside, "skills", "stolen", "SKILL.md"), "---\nname: stolen\n---\n")

	tests := []struct {
		name        string
		packageRoot string
	}{
		{name: "relative", packageRoot: "relative/package"},
		{name: "equal trusted root", packageRoot: packagesRoot},
		{name: "outside trusted root", packageRoot: outside},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installations := t.TempDir()
			writeTestFile(t, filepath.Join(installations, "forged.json"), fmt.Sprintf(`{
  "installationId":"forged", "pluginId":"forged", "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":"plugin.json",
  "components":[{"type":"skill","path":"skills/stolen"}]
}`, tt.packageRoot))

			snapshot := ScanPluginOwnership(PluginOwnershipOptions{
				InstallationsDir:   installations,
				PluginPackagesRoot: packagesRoot,
			})

			assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_package_root_untrusted")
			if len(snapshot.Installations) != 0 || len(snapshot.Components) != 0 {
				t.Fatalf("untrusted installation was accepted: %#v", snapshot)
			}
		})
	}
}

func TestPluginOwnershipRejectsPackageRootSymlinkOutsideTrustedRoot(t *testing.T) {
	packagesRoot := t.TempDir()
	outside := filepath.Join(t.TempDir(), "forged-package")
	writeTestFile(t, filepath.Join(outside, "plugin.json"), `{}`)
	writeTestFile(t, filepath.Join(outside, "skills", "stolen", "SKILL.md"), "---\nname: stolen\n---\n")
	linkedPackage := filepath.Join(packagesRoot, "linked")
	if err := os.Symlink(outside, linkedPackage); err != nil {
		t.Fatal(err)
	}
	installations := t.TempDir()
	writeTestFile(t, filepath.Join(installations, "forged.json"), fmt.Sprintf(`{
  "installationId":"forged", "pluginId":"forged", "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":"plugin.json",
  "components":[{"type":"skill","path":"skills/stolen"}]
}`, linkedPackage))

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_package_root_untrusted")
	if _, ok := snapshot.ActiveOwner(filepath.Join(outside, "skills", "stolen")); ok {
		t.Fatal("symlink-escaped package became active")
	}
}

func TestPluginOwnershipRejectsInstallationManifestSymlinkOutsideInstallationsDir(t *testing.T) {
	installations := t.TempDir()
	packagesRoot := t.TempDir()
	packageRoot := filepath.Join(packagesRoot, "package")
	writeTestFile(t, filepath.Join(packageRoot, "plugin.json"), `{}`)
	outsideManifest := filepath.Join(t.TempDir(), "forged.json")
	writeTestFile(t, outsideManifest, fmt.Sprintf(`{
  "installationId":"forged", "pluginId":"forged", "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":"plugin.json"
}`, packageRoot))
	if err := os.Symlink(outsideManifest, filepath.Join(installations, "forged.json")); err != nil {
		t.Fatal(err)
	}

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_installation_outside_root")
	if len(snapshot.Installations) != 0 {
		t.Fatalf("forged installation was accepted: %#v", snapshot.Installations)
	}
}

func TestPluginOwnershipRejectsManifestPathOutsidePackageRoot(t *testing.T) {
	installations := t.TempDir()
	packagesRoot := t.TempDir()
	packageRoot := filepath.Join(packagesRoot, "package")
	writeTestFile(t, filepath.Join(packageRoot, "skills", "one", "SKILL.md"), "---\nname: one\n---\n")
	outsideManifest := filepath.Join(t.TempDir(), "plugin.json")
	writeTestFile(t, outsideManifest, `{}`)
	writeTestFile(t, filepath.Join(installations, "forged.json"), fmt.Sprintf(`{
  "installationId":"forged", "pluginId":"forged", "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":%q,
  "components":[{"type":"skill","path":"skills/one"}]
}`, packageRoot, outsideManifest))

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_manifest_outside_package")
	if len(snapshot.Installations) != 0 || len(snapshot.Components) != 0 {
		t.Fatalf("forged manifest path was accepted: %#v", snapshot)
	}
}

func TestPluginOwnershipDuplicateInstallationIDIsNeverActive(t *testing.T) {
	installations := t.TempDir()
	packagesRoot := t.TempDir()
	var skillPaths []string
	for _, name := range []string{"one", "two"} {
		packageRoot := filepath.Join(packagesRoot, name)
		skillPath := filepath.Join(packageRoot, "skills", name)
		skillPaths = append(skillPaths, skillPath)
		writeTestFile(t, filepath.Join(skillPath, "SKILL.md"), "---\nname: "+name+"\n---\n")
		writeTestFile(t, filepath.Join(packageRoot, "plugin.json"), `{}`)
		writeTestFile(t, filepath.Join(installations, name+".json"), fmt.Sprintf(`{
  "installationId":"duplicate", "pluginId":%q, "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":"plugin.json",
  "components":[{"type":"skill","path":%q}]
}`, name, packageRoot, filepath.Join("skills", name)))
	}

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_installation_duplicate")
	for _, skillPath := range skillPaths {
		if _, ok := snapshot.ActiveOwner(skillPath); ok {
			t.Fatalf("duplicate installation owns %q", skillPath)
		}
	}
}

func TestPluginOwnershipConflictingInstalledClaimsHaveNoActiveOwner(t *testing.T) {
	installations := t.TempDir()
	packagesRoot := t.TempDir()
	packageRoot := filepath.Join(packagesRoot, "shared")
	skillPath := filepath.Join(packageRoot, "skills", "same")
	writeTestFile(t, filepath.Join(skillPath, "SKILL.md"), "---\nname: same\n---\n")
	for _, name := range []string{"one", "two"} {
		manifestPath := filepath.Join(packageRoot, name+".json")
		writeTestFile(t, manifestPath, `{}`)
		writeTestFile(t, filepath.Join(installations, name+".json"), fmt.Sprintf(`{
  "installationId":%q, "pluginId":%q, "harness":"codex", "scope":"user",
  "packageRoot":%q, "manifestPath":%q,
  "components":[{"type":"skill","path":"skills/same"}]
}`, name, name, packageRoot, manifestPath))
	}

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		InstallationsDir:   installations,
		PluginPackagesRoot: packagesRoot,
	})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_ownership_conflict")
	if _, ok := snapshot.ActiveOwner(skillPath); ok {
		t.Fatal("conflicting path retained an active owner")
	}
}

func TestPluginOwnershipCachedComponentSymlinkCannotEscapePackage(t *testing.T) {
	cacheRoot := t.TempDir()
	packageRoot := filepath.Join(cacheRoot, "cached")
	outsideSkill := filepath.Join(t.TempDir(), "outside")
	writeTestFile(t, filepath.Join(outsideSkill, "SKILL.md"), "---\nname: outside\n---\n")
	writeTestFile(t, filepath.Join(packageRoot, ".codex-plugin", "plugin.json"), `{"name":"cached","skills":"skills/escape"}`)
	if err := os.MkdirAll(filepath.Join(packageRoot, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideSkill, filepath.Join(packageRoot, "skills", "escape")); err != nil {
		t.Fatal(err)
	}

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{CodexCacheRoot: cacheRoot})

	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_component_outside_package")
	if len(snapshot.Components) != 0 {
		t.Fatalf("escaping cached component was accepted: %#v", snapshot.Components)
	}
}

func TestCursorReturnsOnlyUnpublishedContractDiagnostic(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "plugin", "skills", "a", "SKILL.md"), "---\nname: a\n---\n")

	snapshot := ScanPluginOwnership(PluginOwnershipOptions{CursorPluginRoot: root})
	if len(snapshot.Installations) != 0 || len(snapshot.Components) != 0 {
		t.Fatalf("Cursor produced ownership evidence: %#v", snapshot)
	}
	assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_contract_unpublished")
}

func TestPluginOwnershipMissingOptionalRootsAreSilent(t *testing.T) {
	base := t.TempDir()
	snapshot := ScanPluginOwnership(PluginOwnershipOptions{
		CodexCacheRoot:        filepath.Join(base, "missing-codex-cache"),
		ClaudeCacheRoot:       filepath.Join(base, "missing-claude-cache"),
		ClaudeMarketplaceFile: filepath.Join(base, "missing-marketplaces.json"),
		CursorPluginRoot:      filepath.Join(base, "missing-cursor-plugins"),
	})

	if len(snapshot.Diagnostics) != 0 {
		t.Fatalf("missing optional roots produced diagnostics: %#v", snapshot.Diagnostics)
	}
}

func TestPluginOwnershipUnreadableOptionalPathsAreDiagnosed(t *testing.T) {
	t.Run("cache root", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Chmod(root, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(root, 0o755)
		if _, err := os.ReadDir(root); err == nil {
			t.Skip("current user can read mode-000 directories")
		}

		snapshot := ScanPluginOwnership(PluginOwnershipOptions{CodexCacheRoot: root})
		assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_cache_entry_unreadable")
	})

	t.Run("known marketplace file", func(t *testing.T) {
		snapshot := ScanPluginOwnership(PluginOwnershipOptions{ClaudeMarketplaceFile: t.TempDir()})
		assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_marketplaces_unreadable")
	})

	t.Run("cursor root", func(t *testing.T) {
		parent := t.TempDir()
		root := filepath.Join(parent, "cursor")
		if err := os.Mkdir(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(parent, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(parent, 0o755)
		if _, err := os.Stat(root); err == nil {
			t.Skip("current user can traverse mode-000 directories")
		}

		snapshot := ScanPluginOwnership(PluginOwnershipOptions{CursorPluginRoot: root})
		assertDiagnosticCode(t, snapshot.Diagnostics, "plugin_cursor_root_unreadable")
	})
}

func assertComponentEvidence(t *testing.T, components []PluginComponent, path string, state PluginEvidenceState) {
	t.Helper()
	path = canonicalPath(path)
	for _, component := range components {
		if canonicalPath(component.Path) == path && component.EvidenceState == state {
			return
		}
	}
	t.Fatalf("component %q with state %q not found in %#v", path, state, components)
}
