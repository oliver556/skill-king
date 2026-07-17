package skills

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	modernsqlite "modernc.org/sqlite"
)

func TestSkillManagerProvenanceResolvesSharedManifestEntries(t *testing.T) {
	home := isolatedProvenanceHome(t)
	appData := filepath.Join(home, "Library", "Application Support", "skill-manager")
	firstRoot := filepath.Join(appData, "shared", "grill-me")
	secondRoot := filepath.Join(appData, "shared", "grill-with-docs")
	writeProvenanceTestFile(t, filepath.Join(firstRoot, "SKILL.md"), "---\nname: grill-me\n---\n")
	writeProvenanceTestFile(t, filepath.Join(secondRoot, "SKILL.md"), "---\nname: grill-with-docs\n---\n")
	writeProvenanceTestFile(t, filepath.Join(appData, "manifest.json"), `{
  "entries": [
    {
      "packageDir": "grill-me",
      "sourceKind": "github",
      "sourceLocator": "github:mattpocock/skills/grill-me",
      "sourceRef": "main",
      "sourcePath": "skills/productivity/grill-me"
    },
    {
      "packageDir": "grill-with-docs",
      "sourceKind": "github",
      "sourceLocator": "github:mattpocock/skills/grill-with-docs",
      "sourceRef": "main",
      "sourcePath": "skills/productivity/grill-with-docs"
    }
  ]
}`)

	resolver := NewSkillProvenanceResolver(ProvenanceOptions{HomeDir: home})
	first, firstDiagnostics := resolver.Resolve(firstRoot, ParsedSkill{})
	second, secondDiagnostics := resolver.Resolve(secondRoot, ParsedSkill{})

	if len(firstDiagnostics) != 0 || len(secondDiagnostics) != 0 {
		t.Fatalf("diagnostics = %#v, %#v", firstDiagnostics, secondDiagnostics)
	}
	assertExternalProvenance(t, first, "skills/productivity/grill-me")
	assertExternalProvenance(t, second, "skills/productivity/grill-with-docs")
	if first.RepositoryID != second.RepositoryID {
		t.Fatalf("repository IDs = %q, %q", first.RepositoryID, second.RepositoryID)
	}
}

func TestSkillManagerProvenanceRequiresDirectSharedChildAndMatchingPackage(t *testing.T) {
	home := isolatedProvenanceHome(t)
	appData := filepath.Join(home, "Library", "Application Support", "skill-manager")
	outsideRoot := filepath.Join(appData, "other", "grill-me")
	nestedRoot := filepath.Join(appData, "shared", "group", "grill-me")
	mismatchedRoot := filepath.Join(appData, "shared", "actual-name")
	manifest := `{"entries":[{"packageDir":"grill-me","sourceKind":"github","sourceLocator":"github:mattpocock/skills/grill-me","sourceRef":"main","sourcePath":"skills/productivity/grill-me"}]}`
	writeProvenanceTestFile(t, filepath.Join(appData, "manifest.json"), manifest)
	for _, root := range []string{outsideRoot, nestedRoot, mismatchedRoot} {
		writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})
		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() || len(diagnostics) != 0 {
			t.Fatalf("root %q: provenance = %#v, diagnostics = %#v", root, got, diagnostics)
		}
	}
}

func TestSkillManagerProvenanceDiagnosesMalformedAndConflictingEvidence(t *testing.T) {
	tests := []struct {
		name       string
		manifest   string
		diagnostic string
	}{
		{name: "malformed", manifest: `{"entries":[{"packageDir":"grill-me","sourceKind":"github","sourceLocator":17}]}`, diagnostic: "source_evidence_unreadable"},
		{name: "missing entries", manifest: `{}`, diagnostic: "source_evidence_unreadable"},
		{name: "absolute source path", manifest: `{"entries":[{"packageDir":"grill-me","sourceKind":"github","sourceLocator":"github:mattpocock/skills/grill-me","sourceRef":"main","sourcePath":"/skills/productivity/grill-me"}]}`, diagnostic: "source_evidence_unreadable"},
		{name: "valid plus malformed", manifest: `{"entries":[
          {"packageDir":"grill-me","sourceKind":"github","sourceLocator":"github:mattpocock/skills/grill-me","sourceRef":"main","sourcePath":"skills/productivity/grill-me"},
          {"packageDir":"grill-me","sourceKind":"local","sourceLocator":"github:mattpocock/skills/grill-me"}
        ]}`, diagnostic: "source_evidence_unreadable"},
		{name: "conflict", manifest: `{"entries":[
          {"packageDir":"grill-me","sourceKind":"github","sourceLocator":"github:mattpocock/skills/grill-me","sourceRef":"main","sourcePath":"skills/productivity/grill-me"},
          {"packageDir":"grill-me","sourceKind":"github","sourceLocator":"github:acme/other/grill-me","sourceRef":"main","sourcePath":"skills/grill-me"}
        ]}`, diagnostic: "source_evidence_conflict"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := isolatedProvenanceHome(t)
			appData := filepath.Join(home, "Library", "Application Support", "skill-manager")
			root := filepath.Join(appData, "shared", "grill-me")
			writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
			writeProvenanceTestFile(t, filepath.Join(appData, "manifest.json"), test.manifest)

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

			if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, test.diagnostic)
			if !diagnostics[0].Recoverable {
				t.Fatalf("diagnostic = %#v", diagnostics[0])
			}
		})
	}
}

func TestCCSwitchProvenanceResolvesDefaultStorageReadOnly(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
	databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, databasePath)
	before, err := os.ReadFile(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	assertExternalProvenance(t, got, "skills/productivity/grill-me")
	after, err := os.ReadFile(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("CC Switch database changed during provenance resolution")
	}
}

func TestCCSwitchProvenanceUsesConfiguredStorageAndRejectsOutsidePath(t *testing.T) {
	home := isolatedProvenanceHome(t)
	configuredRoot := filepath.Join(home, "custom-skills")
	root := filepath.Join(configuredRoot, "grill-me")
	outsideRoot := filepath.Join(home, "elsewhere", "grill-me")
	writeProvenanceTestFile(t, filepath.Join(home, ".cc-switch", "settings.json"), `{"skillStorageLocation":"`+filepath.ToSlash(configuredRoot)+`"}`)
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	writeProvenanceTestFile(t, filepath.Join(outsideRoot, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, filepath.Join(home, ".cc-switch", "cc-switch.db"))

	configured, configuredDiagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})
	outside, outsideDiagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, outsideRoot, ParsedSkill{})

	if len(configuredDiagnostics) != 0 || !configured.KnownRepository() {
		t.Fatalf("configured provenance = %#v, diagnostics = %#v", configured, configuredDiagnostics)
	}
	if outside.Kind != domain.ProvenanceKindLocalUnknown || outside.KnownRepository() || len(outsideDiagnostics) != 0 {
		t.Fatalf("outside provenance = %#v, diagnostics = %#v", outside, outsideDiagnostics)
	}
}

func TestCCSwitchProvenanceDiagnosesDatabaseAndFormatErrors(t *testing.T) {
	t.Run("database", func(t *testing.T) {
		home := isolatedProvenanceHome(t)
		root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
		writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
		writeProvenanceTestFile(t, filepath.Join(home, ".cc-switch", "cc-switch.db"), "not sqlite")

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})

	t.Run("readme repository conflict", func(t *testing.T) {
		home := isolatedProvenanceHome(t)
		root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
		databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
		writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
		createCCSwitchFixtureWithReadme(t, databasePath, "https://github.com/acme/other/blob/main/skills/grill-me/SKILL.md")

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

		if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
	})
}

func TestCCSwitchProvenanceConflictsWithHigherPriorityRepository(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, filepath.Join(home, ".cc-switch", "cc-switch.db"))

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{
		SourceKind:    "github",
		SourceLocator: "github:acme/other/grill-me",
	})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
}

func TestCCSwitchProvenanceSameRepositoryFieldConflict(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, filepath.Join(home, ".cc-switch", "cc-switch.db"))

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{
		SourceKind:    "github",
		SourceLocator: "github:mattpocock/skills/different/path",
	})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
}

func TestCCSwitchProvenanceMalformedRecordBlocksValidRecord(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
	databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, databasePath)
	database := openCCSwitchFixture(t, databasePath)
	insertCCSwitchSkill(t, database,
		"invalid/grill-me", "grill-me", "bad owner", "skills", "main",
		"https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md",
	)

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	if !hasProvenanceDiagnostic(diagnostics, "source_evidence_unreadable") {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestCCSwitchProvenanceDuplicateDirectoryConflict(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
	databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
	createCCSwitchFixture(t, databasePath)
	database := openCCSwitchFixture(t, databasePath)
	insertCCSwitchSkill(t, database,
		"duplicate/grill-me", "grill-me", "mattpocock", "skills", "main",
		"https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md",
	)

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

	if got.Kind != domain.ProvenanceKindLocalUnknown || got.KnownRepository() {
		t.Fatalf("provenance = %#v", got)
	}
	assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
}

func TestCCSwitchProvenanceReadonlySnapshotRejectsWrites(t *testing.T) {
	root := filepath.Join(t.TempDir(), "CC Switch # % ? [fixture]")
	databasePath := filepath.Join(root, "cc-switch #1?.db")
	safePath := filepath.Join(t.TempDir(), "cc-switch.db")
	createCCSwitchFixture(t, safePath)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(safePath, databasePath); err != nil {
		t.Fatal(err)
	}

	snapshot, err := openCCSwitchReadonlySnapshot(databasePath, root)
	if err != nil {
		t.Fatal(err)
	}
	tempDir := snapshot.tempDir

	_, err = snapshot.database.Exec(`CREATE TABLE forbidden (id INTEGER)`)
	if err == nil {
		t.Fatal("write through readonly snapshot succeeded")
	}
	var sqliteError *modernsqlite.Error
	if !errors.As(err, &sqliteError) || sqliteError.Code()&0xff != 8 {
		t.Fatalf("write error = %T %v, want SQLITE_READONLY", err, err)
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Fatalf("snapshot temp directory still exists: %v", err)
	}
}

func TestCCSwitchProvenanceReadonlyDSNSupportsSpecialPathCharacters(t *testing.T) {
	root := filepath.Join(t.TempDir(), "SQLite # % ? [fixture]")
	databasePath := filepath.Join(root, "cc-switch #1?.db")
	safePath := filepath.Join(t.TempDir(), "cc-switch.db")
	createCCSwitchFixture(t, safePath)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(safePath, databasePath); err != nil {
		t.Fatal(err)
	}

	database, err := openSQLiteReadonlyDatabase(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM skills`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("skill count = %d, want 1", count)
	}
}

func TestCCSwitchProvenanceSnapshotSurvivesSourceReplacement(t *testing.T) {
	home := isolatedProvenanceHome(t)
	ccSwitchRoot := filepath.Join(home, ".cc-switch")
	databasePath := filepath.Join(ccSwitchRoot, "cc-switch.db")
	createCCSwitchFixture(t, databasePath)

	snapshot, err := openCCSwitchReadonlySnapshot(databasePath, ccSwitchRoot)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := snapshot.Close(); err != nil {
			t.Errorf("close snapshot: %v", err)
		}
	}()

	replacementPath := filepath.Join(home, "replacement.db")
	createCCSwitchFixture(t, replacementPath)
	replacement := openCCSwitchFixture(t, replacementPath)
	if _, err := replacement.Exec(`UPDATE skills SET repo_owner = 'acme', repo_name = 'replacement'`); err != nil {
		t.Fatal(err)
	}
	if err := replacement.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacementPath, databasePath); err != nil {
		t.Fatal(err)
	}

	candidates, diagnostics := queryCCSwitchProvenance(
		context.Background(),
		snapshot.database,
		databasePath,
		"grill-me",
	)
	if len(diagnostics) != 0 || len(candidates) != 1 || candidates[0].RepositoryID != "github:mattpocock/skills" {
		t.Fatalf("candidates = %#v, diagnostics = %#v", candidates, diagnostics)
	}
}

func TestCCSwitchProvenanceSnapshotIncludesCommittedWALPages(t *testing.T) {
	home := isolatedProvenanceHome(t)
	root := filepath.Join(home, ".cc-switch", "skills", "wal-only")
	databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
	writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: wal-only\n---\n")
	createCCSwitchFixture(t, databasePath)
	writer := openCCSwitchFixture(t, databasePath)
	writer.SetMaxOpenConns(1)
	if _, err := writer.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(`PRAGMA wal_autocheckpoint=0`); err != nil {
		t.Fatal(err)
	}
	insertCCSwitchSkill(t, writer,
		"mattpocock/skills/wal-only", "wal-only", "mattpocock", "skills", "main",
		"https://github.com/mattpocock/skills/blob/main/skills/productivity/wal-only/SKILL.md",
	)
	walInfo, err := os.Stat(databasePath + "-wal")
	if err != nil {
		t.Fatal(err)
	}
	if walInfo.Size() == 0 {
		t.Fatal("WAL file is empty")
	}

	got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	assertExternalProvenance(t, got, "skills/productivity/wal-only")
}

func TestCCSwitchProvenanceRejectsDatabaseSymlinkAndOversize(t *testing.T) {
	t.Run("symlink", func(t *testing.T) {
		home := isolatedProvenanceHome(t)
		root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
		databasePath := filepath.Join(home, ".cc-switch", "cc-switch.db")
		targetPath := filepath.Join(home, "outside.db")
		writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
		createCCSwitchFixture(t, targetPath)
		if err := os.Symlink(targetPath, databasePath); err != nil {
			t.Fatal(err)
		}

		got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

		if got.KnownRepository() {
			t.Fatalf("provenance = %#v", got)
		}
		assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
	})

	t.Run("oversize", func(t *testing.T) {
		root := t.TempDir()
		databasePath := filepath.Join(root, "cc-switch.db")
		file, err := os.Create(databasePath)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Truncate(maxCCSwitchDatabaseSize + 1); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}

		_, err = openCCSwitchReadonlySnapshot(databasePath, root)
		if err == nil || !strings.Contains(err.Error(), "size limit") {
			t.Fatalf("open error = %v", err)
		}
	})
}

func TestCCSwitchProvenanceQueryHonorsCanceledContext(t *testing.T) {
	root := t.TempDir()
	databasePath := filepath.Join(root, "cc-switch.db")
	createCCSwitchFixture(t, databasePath)
	snapshot, err := openCCSwitchReadonlySnapshot(databasePath, root)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	candidates, diagnostics := queryCCSwitchProvenance(ctx, snapshot.database, databasePath, "grill-me")

	if len(candidates) != 0 || !hasProvenanceDiagnostic(diagnostics, "source_evidence_unreadable") {
		t.Fatalf("candidates = %#v, diagnostics = %#v", candidates, diagnostics)
	}
}

func TestSkillManagerProvenanceRejectsManifestSymlinkAndOversize(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, appData, manifestPath string)
	}{
		{name: "symlink", setup: func(t *testing.T, appData, manifestPath string) {
			target := filepath.Join(filepath.Dir(appData), "outside-manifest.json")
			writeProvenanceTestFile(t, target, `{"entries":[]}`)
			if err := os.Symlink(target, manifestPath); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "oversize", setup: func(t *testing.T, _, manifestPath string) {
			writeProvenanceTestFile(t, manifestPath, strings.Repeat(" ", int(maxSkillManagerManifestSize)+1))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := isolatedProvenanceHome(t)
			appData := filepath.Join(home, "Library", "Application Support", "skill-manager")
			root := filepath.Join(appData, "shared", "grill-me")
			manifestPath := filepath.Join(appData, "manifest.json")
			writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
			test.setup(t, appData, manifestPath)

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

			if got.KnownRepository() {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
		})
	}
}

func TestCCSwitchProvenanceRejectsSettingsSymlinkAndOversize(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, home, settingsPath string)
	}{
		{name: "symlink", setup: func(t *testing.T, home, settingsPath string) {
			target := filepath.Join(home, "outside-settings.json")
			writeProvenanceTestFile(t, target, `{"skillStorageLocation":"cc_switch"}`)
			if err := os.Symlink(target, settingsPath); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "oversize", setup: func(t *testing.T, _, settingsPath string) {
			writeProvenanceTestFile(t, settingsPath, strings.Repeat(" ", int(maxCCSwitchSettingsSize)+1))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := isolatedProvenanceHome(t)
			root := filepath.Join(home, ".cc-switch", "skills", "grill-me")
			settingsPath := filepath.Join(home, ".cc-switch", "settings.json")
			writeProvenanceTestFile(t, filepath.Join(root, "SKILL.md"), "---\nname: grill-me\n---\n")
			createCCSwitchFixture(t, filepath.Join(home, ".cc-switch", "cc-switch.db"))
			test.setup(t, home, settingsPath)

			got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{HomeDir: home}, root, ParsedSkill{})

			if got.KnownRepository() {
				t.Fatalf("provenance = %#v", got)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_unreadable")
		})
	}
}

func TestProvenanceSameRepositoryConflict(t *testing.T) {
	base := domain.SkillProvenance{
		Kind:            domain.ProvenanceKindGitHub,
		RepositoryID:    "github:mattpocock/skills",
		RepositoryLabel: "mattpocock/skills",
		RepositoryURL:   "https://github.com/mattpocock/skills",
		Revision:        "main",
		SourcePath:      "skills/productivity/grill-me",
		EvidenceKind:    domain.SourceEvidenceManagerMetadata,
	}
	tests := []struct {
		name   string
		mutate func(*domain.SkillProvenance)
	}{
		{name: "repository URL", mutate: func(candidate *domain.SkillProvenance) {
			candidate.RepositoryURL = "https://github.com/mattpocock/other"
		}},
		{name: "revision", mutate: func(candidate *domain.SkillProvenance) { candidate.Revision = "release" }},
		{name: "source path", mutate: func(candidate *domain.SkillProvenance) { candidate.SourcePath = "skills/other" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := base
			test.mutate(&candidate)

			got, ok, diagnostics := combineAdapterEvidence("fixture", []domain.SkillProvenance{base, candidate}, nil)

			if ok || got.KnownRepository() {
				t.Fatalf("provenance = %#v, ok = %t", got, ok)
			}
			assertProvenanceDiagnostic(t, diagnostics, "source_evidence_conflict")
		})
	}
}

func TestProvenanceSameRepositoryEnrichesOnlyEmptyFieldsAndDeduplicates(t *testing.T) {
	base := domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGitHub,
		RepositoryID:  "github:mattpocock/skills",
		RepositoryURL: "https://github.com/mattpocock/skills",
		EvidenceKind:  domain.SourceEvidenceSkillMetadata,
	}
	secondary := domain.SkillProvenance{
		Kind:            domain.ProvenanceKindGitHub,
		RepositoryID:    "github:mattpocock/skills",
		RepositoryLabel: "mattpocock/skills",
		RepositoryURL:   "https://github.com/mattpocock/skills",
		Revision:        "main",
		SourcePath:      "skills/productivity/grill-me",
		EvidenceKind:    domain.SourceEvidenceManagerMetadata,
	}

	got, ok, diagnostics := combineAdapterEvidence("fixture", []domain.SkillProvenance{base, secondary, secondary}, nil)

	if !ok || len(diagnostics) != 0 {
		t.Fatalf("provenance = %#v, ok = %t, diagnostics = %#v", got, ok, diagnostics)
	}
	if got.RepositoryLabel != secondary.RepositoryLabel || got.Revision != secondary.Revision ||
		got.SourcePath != secondary.SourcePath || got.EvidenceKind != base.EvidenceKind {
		t.Fatalf("provenance = %#v", got)
	}
}

func isolatedProvenanceHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	return home
}

func createCCSwitchFixture(t *testing.T, path string) {
	t.Helper()
	createCCSwitchFixtureWithReadme(t, path, "https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md")
}

func createCCSwitchFixtureWithReadme(t *testing.T, path, readmeURL string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	database, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if _, err := database.Exec(`CREATE TABLE skills (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      directory TEXT NOT NULL,
      repo_owner TEXT,
      repo_name TEXT,
      repo_branch TEXT DEFAULT 'main',
      readme_url TEXT,
      enabled_claude BOOLEAN NOT NULL DEFAULT 0,
      enabled_codex BOOLEAN NOT NULL DEFAULT 0,
      enabled_gemini BOOLEAN NOT NULL DEFAULT 0,
      enabled_opencode BOOLEAN NOT NULL DEFAULT 0,
      enabled_hermes BOOLEAN NOT NULL DEFAULT 0,
      installed_at INTEGER NOT NULL DEFAULT 0,
      updated_at INTEGER NOT NULL DEFAULT 0
    )`); err != nil {
		t.Fatal(err)
	}
	insertCCSwitchSkill(t, database,
		"mattpocock/skills/grill-me", "grill-me", "mattpocock", "skills", "main", readmeURL,
	)
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
}

func openCCSwitchFixture(t *testing.T, path string) *sql.DB {
	t.Helper()
	database, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func insertCCSwitchSkill(
	t *testing.T,
	database *sql.DB,
	id string,
	directory string,
	owner string,
	repository string,
	revision string,
	readmeURL string,
) {
	t.Helper()
	if _, err := database.Exec(`INSERT INTO skills (
      id,name,directory,repo_owner,repo_name,repo_branch,readme_url,
      enabled_claude,enabled_codex,enabled_gemini,enabled_opencode,
      enabled_hermes,installed_at,updated_at
    ) VALUES (?,?,?,?,?,?,?,1,0,0,0,0,1,0)`,
		id, filepath.Base(directory), directory, owner, repository, revision, readmeURL,
	); err != nil {
		t.Fatal(err)
	}
}

func assertExternalProvenance(t *testing.T, got domain.SkillProvenance, sourcePath string) {
	t.Helper()
	want := domain.SkillProvenance{
		Kind:            domain.ProvenanceKindGitHub,
		RepositoryID:    "github:mattpocock/skills",
		RepositoryLabel: "mattpocock/skills",
		RepositoryURL:   "https://github.com/mattpocock/skills",
		Revision:        "main",
		SourcePath:      sourcePath,
		SourceURL:       "https://github.com/mattpocock/skills/tree/main/" + sourcePath,
		EvidenceKind:    domain.SourceEvidenceManagerMetadata,
	}
	if got != want {
		t.Fatalf("provenance = %#v, want %#v", got, want)
	}
}
