package skills

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

func TestParseUserGitHubSource(t *testing.T) {
	cases := []struct {
		name      string
		repo      string
		path      string
		wantID    string
		wantLabel string
		wantRev   string
		wantPath  string
		wantErr   bool
	}{
		{
			name:      "shorthand owner/repo",
			repo:      "simple0926/app-logo-design",
			wantID:    "github:simple0926/app-logo-design",
			wantLabel: "simple0926/app-logo-design",
		},
		{
			name:      "full https URL",
			repo:      "https://github.com/simple0926/app-logo-design",
			wantID:    "github:simple0926/app-logo-design",
			wantLabel: "simple0926/app-logo-design",
		},
		{
			name:      "tree URL with subpath",
			repo:      "https://github.com/simple0926/app-logo-design/tree/main/skills/logo-designer",
			wantID:    "github:simple0926/app-logo-design",
			wantLabel: "simple0926/app-logo-design",
			wantRev:   "main",
			wantPath:  "skills/logo-designer",
		},
		{
			name:      "blob URL stripping SKILL.md",
			repo:      "https://github.com/simple0926/app-logo-design/blob/main/skills/logo-designer/SKILL.md",
			wantID:    "github:simple0926/app-logo-design",
			wantLabel: "simple0926/app-logo-design",
			wantRev:   "main",
			wantPath:  "skills/logo-designer",
		},
		{
			name:    "invalid URL",
			repo:    "not-a-repo",
			wantErr: true,
		},
		{
			name:    "path traversal rejected",
			repo:    "simple0926/app-logo-design",
			path:    "../secret",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseUserGitHubSource(tc.repo, tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (%+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.RepositoryID != tc.wantID || got.RepositoryLabel != tc.wantLabel ||
				got.Revision != tc.wantRev || got.SourcePath != tc.wantPath ||
				got.EvidenceKind != domain.SourceEvidenceUserBound {
				t.Fatalf("got %+v, want id=%q label=%q rev=%q path=%q", got, tc.wantID, tc.wantLabel, tc.wantRev, tc.wantPath)
			}
		})
	}
}

func TestServiceUpdateSkillSource(t *testing.T) {
	homeDir := t.TempDir()
	dataDir := filepath.Join(homeDir, "Library", "Application Support", "Skill King")
	paths := platform.Paths{
		HomeDir:          homeDir,
		SharedSkillsDir: filepath.Join(dataDir, "skills"),
		ManifestDir:      filepath.Join(dataDir, "manifests"),
		PlanDir:          filepath.Join(dataDir, "plans"),
		BackupDir:        filepath.Join(dataDir, "backups"),
	}

	skillDir := filepath.Join(paths.SharedSkillsDir, "logo-designer")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("mkdir skill dir: %v", err)
	}
	skillMD := "---\nname: logo-designer\ndescription: Design logos\n---\n# Logo Designer\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillMD), 0o644); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}
	parsed := ParseSkillDirectory(skillDir)
	manifestPath := filepath.Join(paths.ManifestDir, "assets.json")
	if err := store.SaveAssetManifest(manifestPath, store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "skill-logo",
			Name:          "logo-designer",
			CanonicalPath: skillDir,
			ContentHash:   parsed.ContentHash,
		}},
	}); err != nil {
		t.Fatalf("save manifest: %v", err)
	}

	service := NewService(paths)
	if _, err := service.Scan(nil); err != nil {
		t.Fatalf("initial scan: %v", err)
	}

	// 1. Bind GitHub repository + custom group
	group := "设计套件"
	updated, err := service.UpdateSkillSource("skill-logo", SkillSourceUpdateRequest{
		Mode:          SkillSourceUpdateModeGitHub,
		RepositoryURL: "https://github.com/simple0926/app-logo-design",
		CustomGroup:   &group,
	})
	if err != nil {
		t.Fatalf("bind github: %v", err)
	}
	if updated.Provenance.RepositoryLabel != "simple0926/app-logo-design" ||
		updated.Provenance.EvidenceKind != domain.SourceEvidenceUserBound ||
		updated.UpstreamState != domain.SkillUpstreamTracked ||
		updated.CustomGroup != "设计套件" {
		t.Fatalf("unexpected updated asset after github bind: %+v", updated)
	}

	// 2. Group-only update preserves provenance
	newGroup := "品牌工具"
	updated, err = service.UpdateSkillSource("skill-logo", SkillSourceUpdateRequest{
		Mode:        SkillSourceUpdateModeGroupOnly,
		CustomGroup: &newGroup,
	})
	if err != nil {
		t.Fatalf("group only update: %v", err)
	}
	if updated.CustomGroup != "品牌工具" || updated.Provenance.RepositoryLabel != "simple0926/app-logo-design" {
		t.Fatalf("unexpected asset after group update: %+v", updated)
	}

	// 3. Switch to local_custom clears repo tracking
	emptyGroup := ""
	updated, err = service.UpdateSkillSource("skill-logo", SkillSourceUpdateRequest{
		Mode:        SkillSourceUpdateModeLocalCustom,
		CustomGroup: &emptyGroup,
	})
	if err != nil {
		t.Fatalf("local custom update: %v", err)
	}
	if updated.Provenance.Kind != domain.ProvenanceKindLocalCustom ||
		updated.UpstreamState != domain.SkillUpstreamNative ||
		updated.CustomGroup != "" {
		t.Fatalf("unexpected asset after local_custom: %+v", updated)
	}
}
