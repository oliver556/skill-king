package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSkillDirectoryParsesFrontmatterAndRetainsRaw(t *testing.T) {
	root := t.TempDir()
	raw := "---\nname: deploy\ndescription: Deploy safely\nversion: 1.2.3\n---\n\n# Deploy\n"
	writeTestFile(t, filepath.Join(root, "SKILL.md"), raw)

	got := ParseSkillDirectory(root)

	if got.Name != "deploy" || got.Description != "Deploy safely" || got.Version != "1.2.3" {
		t.Fatalf("unexpected metadata: %#v", got)
	}
	if !got.Document.Parsed || got.Document.Raw != raw || got.ContentHash == "" {
		t.Fatalf("unexpected parsed document: %#v", got)
	}
	if len(got.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", got.Diagnostics)
	}
}

func TestParseSkillDirectoryReadsIntrinsicSourceMetadata(t *testing.T) {
	t.Run("repository takes precedence", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "SKILL.md"), `---
name: grill-me
source_kind: github
source_locator: github:mattpocock/skills/grill-me
repository: https://github.com/mattpocock/skills
github: https://github.com/fallback/skills
---
`)

		parsed := ParseSkillDirectory(root)

		if parsed.SourceKind != "github" || parsed.SourceLocator != "github:mattpocock/skills/grill-me" {
			t.Fatalf("source metadata = %#v", parsed)
		}
		if parsed.RepositoryURL != "https://github.com/mattpocock/skills" {
			t.Fatalf("RepositoryURL = %q, want repository field", parsed.RepositoryURL)
		}
	})

	t.Run("github is fallback", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "SKILL.md"), `---
name: grill-me
github: https://github.com/mattpocock/skills
---
`)

		parsed := ParseSkillDirectory(root)

		if parsed.RepositoryURL != "https://github.com/mattpocock/skills" {
			t.Fatalf("RepositoryURL = %q, want github fallback", parsed.RepositoryURL)
		}
	})
}

func TestParseSkillDirectoryDiagnosesMissingAndInvalidFrontmatter(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		got := ParseSkillDirectory(t.TempDir())
		assertDiagnosticCode(t, got.Diagnostics, "skill_document_missing")
	})

	t.Run("invalid", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: [\n---\nbody")
		got := ParseSkillDirectory(root)
		if got.Document.Parsed {
			t.Fatal("invalid document marked parsed")
		}
		assertDiagnosticCode(t, got.Diagnostics, "skill_frontmatter_invalid")
	})

	t.Run("required name", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "SKILL.md"), "---\ndescription: missing name\n---\n")
		got := ParseSkillDirectory(root)
		assertDiagnosticCode(t, got.Diagnostics, "skill_frontmatter_missing_name")
	})
}

func TestSkillContentHashCoversPathsTypesTargetsAndContents(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: hash\n---\n")
	writeTestFile(t, filepath.Join(root, "assets", "a.txt"), "one")
	if err := os.Symlink("assets/a.txt", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}

	first := ParseSkillDirectory(root).ContentHash
	writeTestFile(t, filepath.Join(root, "assets", "a.txt"), "two")
	second := ParseSkillDirectory(root).ContentHash
	if first == second {
		t.Fatal("file content did not affect hash")
	}
	if err := os.Remove(filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("SKILL.md", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	third := ParseSkillDirectory(root).ContentHash
	if second == third {
		t.Fatal("symlink target did not affect hash")
	}
}

func TestParseSkillDirectoryDiagnosesEscapingSymlink(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.txt")
	writeTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: unsafe\n---\n")
	writeTestFile(t, outside, "secret")
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}

	got := ParseSkillDirectory(root)
	assertDiagnosticCode(t, got.Diagnostics, "skill_symlink_outside_root")
}

func TestParseSkillDirectoryRejectsEscapingSkillDocumentSymlink(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "SKILL.md")
	writeTestFile(t, outside, "---\nname: stolen\n---\nsecret\n")
	if err := os.Symlink(outside, filepath.Join(root, "SKILL.md")); err != nil {
		t.Fatal(err)
	}

	got := ParseSkillDirectory(root)

	if got.Document.Raw != "" || got.Document.Parsed || got.Name != "" {
		t.Fatalf("escaping document was read: %#v", got)
	}
	assertDiagnosticCode(t, got.Diagnostics, "skill_document_outside_root")
}

func TestSkillContentHashIsEmptyWhenEntryCannotBeResolved(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: broken\n---\n")
	if err := os.Symlink("missing", filepath.Join(root, "broken-link")); err != nil {
		t.Fatal(err)
	}

	got := ParseSkillDirectory(root)

	if got.ContentHash != "" {
		t.Fatalf("ContentHash = %q, want empty after incomplete traversal", got.ContentHash)
	}
	assertDiagnosticCode(t, got.Diagnostics, "skill_symlink_broken")
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertDiagnosticCode(t *testing.T, diagnostics []Diagnostic, code string) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return
		}
	}
	t.Fatalf("diagnostic %q not found in %#v", code, diagnostics)
}
