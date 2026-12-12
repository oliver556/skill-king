package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestLoadAssetManifestReturnsValidEmptyManifestWhenMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")

	manifest, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if got, want := manifest.SchemaVersion, AssetManifestSchemaVersion; got != want {
		t.Fatalf("SchemaVersion = %d, want %d", got, want)
	}
	if manifest.Skills == nil || len(manifest.Skills) != 0 {
		t.Fatalf("Skills = %#v, want non-nil empty slice", manifest.Skills)
	}
	if manifest.Bindings == nil || len(manifest.Bindings) != 0 {
		t.Fatalf("Bindings = %#v, want non-nil empty slice", manifest.Bindings)
	}
}

func TestSaveAndLoadAssetManifestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "assets.json")
	want := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{
			{
				ID:            "skill-1",
				Name:          "reviewer",
				CanonicalPath: "/data/shared/skills/reviewer",
				ContentHash:   "sha256:first",
			},
		},
		Bindings: []ManagedBinding{
			{
				Harness:    "codex",
				Scope:      "user",
				Path:       "/home/test/.agents/skills/reviewer",
				SourcePath: "/data/shared/skills/reviewer",
			},
		},
	}

	if err := SaveAssetManifest(path, want); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	got, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadAssetManifest() = %#v, want %#v", got, want)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	for _, field := range []string{
		`"schemaVersion"`, `"id"`, `"name"`, `"canonicalPath"`,
		`"contentHash"`, `"harness"`, `"scope"`, `"path"`, `"sourcePath"`,
	} {
		if !strings.Contains(string(data), field) {
			t.Errorf("saved manifest does not contain field %s: %s", field, data)
		}
	}
}

func TestAssetManifestProvenanceRoundTripKeepsSchemaV1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	provenance := domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGitHub,
		RepositoryID:  "github:acme/skills",
		RepositoryURL: "https://github.com/acme/skills",
		Revision:      "main",
		SourcePath:    "skills/reviewer",
		EvidenceKind:  domain.SourceEvidenceManagerMetadata,
	}
	want := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{{
			ID:                 "skill-1",
			Name:               "reviewer",
			CanonicalPath:      "/data/shared/skills/reviewer",
			ContentHash:        "sha256:first",
			Provenance:         &provenance,
			UpstreamState:      domain.SkillUpstreamTracked,
			CustomizationState: domain.SkillCustomizationModified,
			BaseContentHash:    "sha256:base",
			UpstreamRevision:   "main",
			OriginPluginID:     "plugin-one",
		}},
		Bindings: []ManagedBinding{},
	}

	if err := SaveAssetManifest(path, want); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	got, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadAssetManifest() = %#v, want %#v", got, want)
	}
	if got.SchemaVersion != 1 {
		t.Fatalf("SchemaVersion = %d, want 1", got.SchemaVersion)
	}
}

func TestAssetManifestMarketplaceIdentityRoundTripKeepsSchemaV1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	identity := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh",
		CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository:    "acme/skills",
		Revision:      strings.Repeat("a", 40),
		SourcePath:    "skills/reviewer",
		ContentHash:   "sha256:" + strings.Repeat("b", 64),
	}
	want := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{{
			ID:            "skill-1",
			Name:          "reviewer",
			CanonicalPath: "/data/shared/skills/reviewer",
			ContentHash:   identity.ContentHash,
			Marketplace:   &identity,
		}},
		Bindings: []ManagedBinding{},
	}

	if err := SaveAssetManifest(path, want); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	got, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) || got.SchemaVersion != 1 {
		t.Fatalf("LoadAssetManifest() = %#v, want %#v", got, want)
	}
}

func TestAssetManifestPendingMarketplaceCandidateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	identity := domain.MarketplaceIdentity{
		CatalogSource: "skills.sh", CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository: "acme/skills", Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		ContentHash: "sha256:" + strings.Repeat("b", 64),
	}
	provenance := domain.SkillProvenance{
		Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/skills", RepositoryLabel: "acme/skills",
		RepositoryURL: "https://github.com/acme/skills", Revision: identity.Revision, SourcePath: identity.SourcePath,
	}
	want := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills:        []ManagedSkill{},
		Bindings:      []ManagedBinding{},
		PendingMarketplaceSkills: []PendingMarketplaceSkill{{
			ID: "pending-reviewer", Name: "reviewer", Path: "/data/shared/skills/reviewer",
			ContentHash: "canonical-hash", Provenance: provenance, Marketplace: identity,
		}},
	}
	if err := SaveAssetManifest(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("manifest = %#v, want %#v", got, want)
	}
}

func TestAssetManifestRejectsInvalidMarketplaceIdentity(t *testing.T) {
	identity := domain.MarketplaceIdentity{CatalogSource: "skills.sh"}
	manifest := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{{
			ID:            "skill-1",
			Name:          "reviewer",
			CanonicalPath: "/data/shared/skills/reviewer",
			ContentHash:   "sha256:first",
			Marketplace:   &identity,
		}},
		Bindings: []ManagedBinding{},
	}

	err := SaveAssetManifest(filepath.Join(t.TempDir(), "assets.json"), manifest)
	if err == nil || !strings.Contains(err.Error(), "invalid marketplace identity") {
		t.Fatalf("SaveAssetManifest() error = %v, want invalid marketplace identity", err)
	}
}

func TestAssetManifestRejectsInvalidSkillLifecycleState(t *testing.T) {
	manifest := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{{
			ID:                 "skill-1",
			Name:               "reviewer",
			CanonicalPath:      "/data/shared/skills/reviewer",
			ContentHash:        "sha256:first",
			UpstreamState:      domain.SkillUpstreamState("unknown"),
			CustomizationState: domain.SkillCustomizationClean,
		}},
		Bindings: []ManagedBinding{},
	}

	err := SaveAssetManifest(filepath.Join(t.TempDir(), "assets.json"), manifest)
	if err == nil || !strings.Contains(err.Error(), "invalid skill upstream state") {
		t.Fatalf("SaveAssetManifest() error = %v, want invalid upstream state", err)
	}
}

func TestLoadAssetManifestSchemaV1WithoutProvenance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	writeManifestFixture(t, path, `{
  "schemaVersion": 1,
  "skills": [
    {"id":"skill-1","name":"reviewer","canonicalPath":"/shared/reviewer","contentHash":"sha256:first"}
  ],
  "bindings": []
}`)

	manifest, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if len(manifest.Skills) != 1 || manifest.Skills[0].Provenance != nil {
		t.Fatalf("manifest.Skills = %#v, want legacy skill without provenance", manifest.Skills)
	}
}

func TestLoadAssetManifestNormalizesEmptyProvenanceToNil(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	writeManifestFixture(t, path, `{
  "schemaVersion": 1,
  "skills": [
    {"id":"skill-1","name":"reviewer","canonicalPath":"/shared/reviewer","contentHash":"sha256:first","provenance":{}}
  ],
  "bindings": []
}`)

	manifest, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if len(manifest.Skills) != 1 || manifest.Skills[0].Provenance != nil {
		t.Fatalf("manifest.Skills = %#v, want empty provenance normalized to nil", manifest.Skills)
	}
}

func TestSaveAssetManifestAtomicallyReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	if err := os.WriteFile(path, []byte("stale"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	want := AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills:        []ManagedSkill{},
		Bindings:      []ManagedBinding{},
	}

	if err := SaveAssetManifest(path, want); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}
	got, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadAssetManifest() = %#v, want %#v", got, want)
	}
}

func TestLoadAssetManifestRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	if err := os.WriteFile(path, []byte("not-json"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := LoadAssetManifest(path); err == nil {
		t.Fatal("LoadAssetManifest() error = nil, want invalid JSON error")
	}
}

func TestLoadAssetManifestRejectsDuplicateSkillID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	writeManifestFixture(t, path, `{
  "schemaVersion": 1,
  "skills": [
    {"id":"duplicate","name":"one","canonicalPath":"/one","contentHash":"hash-1"},
    {"id":"duplicate","name":"two","canonicalPath":"/two","contentHash":"hash-2"}
  ],
  "bindings": []
}`)

	if _, err := LoadAssetManifest(path); err == nil || !strings.Contains(err.Error(), "duplicate skill ID") {
		t.Fatalf("LoadAssetManifest() error = %v, want duplicate skill ID error", err)
	}
}

func TestLoadAssetManifestRejectsDuplicateCanonicalPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.json")
	writeManifestFixture(t, path, `{
  "schemaVersion": 1,
  "skills": [
    {"id":"one","name":"one","canonicalPath":"/same","contentHash":"hash-1"},
    {"id":"two","name":"two","canonicalPath":"/same","contentHash":"hash-2"}
  ],
  "bindings": []
}`)

	if _, err := LoadAssetManifest(path); err == nil || !strings.Contains(err.Error(), "duplicate canonical path") {
		t.Fatalf("LoadAssetManifest() error = %v, want duplicate canonical path error", err)
	}
}

func TestAssetManifestRejectsInvalidBaseContracts(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		name    string
		mutate  func(*AssetManifest)
		wantErr string
	}{
		{
			name: "empty skill ID",
			mutate: func(manifest *AssetManifest) {
				manifest.Skills[0].ID = ""
			},
			wantErr: "skill ID must not be empty",
		},
		{
			name: "empty skill name",
			mutate: func(manifest *AssetManifest) {
				manifest.Skills[0].Name = ""
			},
			wantErr: "skill name must not be empty",
		},
		{
			name: "empty skill content hash",
			mutate: func(manifest *AssetManifest) {
				manifest.Skills[0].ContentHash = ""
			},
			wantErr: "skill content hash must not be empty",
		},
		{
			name: "relative canonical path",
			mutate: func(manifest *AssetManifest) {
				manifest.Skills[0].CanonicalPath = filepath.Join("..", "escape")
				manifest.Bindings[0].SourcePath = manifest.Skills[0].CanonicalPath
			},
			wantErr: "canonical path must be absolute",
		},
		{
			name: "invalid harness",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings[0].Harness = domain.HarnessKind("shell")
			},
			wantErr: "invalid binding harness",
		},
		{
			name: "invalid scope",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings[0].Scope = domain.Scope("global")
			},
			wantErr: "invalid binding scope",
		},
		{
			name: "relative binding path",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings[0].Path = filepath.Join("..", "escape")
			},
			wantErr: "binding path must be absolute",
		},
		{
			name: "relative binding source path",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings[0].SourcePath = filepath.Join("..", "forged-source")
			},
			wantErr: "binding source path must be absolute",
		},
		{
			name: "forged binding source path",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings[0].SourcePath = filepath.Join(root, "forged-source")
			},
			wantErr: "binding source path does not match a canonical path",
		},
		{
			name: "duplicate binding",
			mutate: func(manifest *AssetManifest) {
				manifest.Bindings = append(manifest.Bindings, manifest.Bindings[0])
			},
			wantErr: "duplicate binding",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := validAssetManifest(root)
			tt.mutate(&manifest)

			savePath := filepath.Join(t.TempDir(), "saved.json")
			if err := SaveAssetManifest(savePath, manifest); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("SaveAssetManifest() error = %v, want %q", err, tt.wantErr)
			}

			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			loadPath := filepath.Join(t.TempDir(), "loaded.json")
			if err := os.WriteFile(loadPath, data, 0o644); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
			if _, err := LoadAssetManifest(loadPath); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("LoadAssetManifest() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func validAssetManifest(root string) AssetManifest {
	canonicalPath := filepath.Join(root, "shared", "skills", "reviewer")
	return AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills: []ManagedSkill{{
			ID:            "skill-1",
			Name:          "reviewer",
			CanonicalPath: canonicalPath,
			ContentHash:   "sha256:first",
		}},
		Bindings: []ManagedBinding{{
			Harness:    domain.HarnessCodex,
			Scope:      domain.ScopeUser,
			Path:       filepath.Join(root, "home", ".agents", "skills", "reviewer"),
			SourcePath: canonicalPath,
		}},
	}
}

func TestSaveAndLoadAssetManifestWithPolicyRoundTrip(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	path := filepath.Join(t.TempDir(), "nested", "assets.json")

	if err := SaveAssetManifestWithPolicy(path, manifest, policy); err != nil {
		t.Fatalf("SaveAssetManifestWithPolicy() error = %v", err)
	}
	got, err := LoadAssetManifestWithPolicy(path, policy)
	if err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
	if !reflect.DeepEqual(got, manifest) {
		t.Fatalf("LoadAssetManifestWithPolicy() = %#v, want %#v", got, manifest)
	}
}

func TestAssetManifestPolicyRejectsCanonicalPathOutsideSharedRoot(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	outside := filepath.Join(t.TempDir(), "outside-skill")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	manifest.Skills[0].CanonicalPath = outside
	manifest.Bindings[0].SourcePath = outside

	assertManifestPolicyRejects(t, manifest, policy, "canonical path must be a child of shared skills root")
}

func TestAssetManifestPolicyRejectsCanonicalPathEqualToSharedRoot(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	manifest.Skills[0].CanonicalPath = policy.SharedSkillsRoot
	manifest.Bindings[0].SourcePath = policy.SharedSkillsRoot

	assertManifestPolicyRejects(t, manifest, policy, "canonical path must be a child of shared skills root")
}

func TestAssetManifestPolicyRejectsCanonicalSymlinkEscape(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	outside := filepath.Join(t.TempDir(), "outside-skill")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	escape := filepath.Join(policy.SharedSkillsRoot, "escape")
	if err := os.Symlink(outside, escape); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	manifest.Skills[0].CanonicalPath = escape
	manifest.Bindings[0].SourcePath = escape

	assertManifestPolicyRejects(t, manifest, policy, "canonical path must be a child of shared skills root")
}

func TestAssetManifestPolicyAllowsMissingCanonicalPathInsideSharedRoot(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	if err := os.RemoveAll(manifest.Skills[0].CanonicalPath); err != nil {
		t.Fatalf("RemoveAll(canonical) error = %v", err)
	}

	path := filepath.Join(t.TempDir(), "assets.json")
	if err := SaveAssetManifest(path, manifest); err != nil {
		t.Fatalf("SaveAssetManifest() fixture error = %v", err)
	}
	if _, err := LoadAssetManifestWithPolicy(path, policy); err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
}

func TestAssetManifestPolicyRejectsMissingCanonicalUnderSymlinkEscape(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	escape := filepath.Join(policy.SharedSkillsRoot, "escape")
	if err := os.Symlink(outside, escape); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	manifest.Skills[0].CanonicalPath = filepath.Join(escape, "deleted")
	manifest.Bindings[0].SourcePath = manifest.Skills[0].CanonicalPath

	assertManifestPolicyRejects(t, manifest, policy, "canonical path must be a child of shared skills root")
}

func TestAssetManifestPolicyRejectsBindingPathOutsideAllowedRoots(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	manifest.Bindings[0].Path = filepath.Join(t.TempDir(), "outside-binding")

	assertManifestPolicyRejects(t, manifest, policy, "binding path must be a child of an allowed binding root")
}

func TestAssetManifestPolicyRejectsBindingPathEqualToAllowedRoot(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	manifest.Bindings[0].Path = policy.AllowedBindingRoots[0]

	assertManifestPolicyRejects(t, manifest, policy, "binding path must be a child of an allowed binding root")
}

func TestAssetManifestPolicyRejectsBindingSymlinkParentEscape(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	outside := t.TempDir()
	escapeParent := filepath.Join(policy.AllowedBindingRoots[0], "escape")
	if err := os.Symlink(outside, escapeParent); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	manifest.Bindings[0].Path = filepath.Join(escapeParent, "missing", "reviewer")

	assertManifestPolicyRejects(t, manifest, policy, "binding path must be a child of an allowed binding root")
}

func TestAssetManifestPolicyAllowsBindingSymlinkToCanonicalSkill(t *testing.T) {
	manifest, policy := validPolicyManifest(t)
	binding := manifest.Bindings[0]
	if err := os.Symlink(binding.SourcePath, binding.Path); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	path := filepath.Join(t.TempDir(), "assets.json")
	if err := SaveAssetManifestWithPolicy(path, manifest, policy); err != nil {
		t.Fatalf("SaveAssetManifestWithPolicy() error = %v", err)
	}
	if _, err := LoadAssetManifestWithPolicy(path, policy); err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
}

func TestAssetManifestPolicyRejectsRelativeRoots(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*ManifestPolicy)
		wantErr string
	}{
		{
			name: "relative shared skills root",
			mutate: func(policy *ManifestPolicy) {
				policy.SharedSkillsRoot = filepath.Join("relative", "shared")
			},
			wantErr: "shared skills root must be absolute",
		},
		{
			name: "relative allowed binding root",
			mutate: func(policy *ManifestPolicy) {
				policy.AllowedBindingRoots[0] = filepath.Join("relative", "bindings")
			},
			wantErr: "allowed binding root must be absolute",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, policy := validPolicyManifest(t)
			tt.mutate(&policy)
			assertManifestPolicyRejects(t, manifest, policy, tt.wantErr)
		})
	}
}

func TestLoadAssetManifestWithPolicyAllowsMissingRootsWithoutCreatingDirectories(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "manifests", "assets.json")
	policy := ManifestPolicy{
		SharedSkillsRoot: filepath.Join(root, "data", "shared", "skills"),
		AllowedBindingRoots: []string{
			filepath.Join(root, "home", ".agents", "skills"),
			filepath.Join(root, "repo", ".agents", "skills"),
		},
	}

	manifest, err := LoadAssetManifestWithPolicy(manifestPath, policy)
	if err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
	if !reflect.DeepEqual(manifest, emptyAssetManifest()) {
		t.Fatalf("LoadAssetManifestWithPolicy() = %#v, want empty manifest", manifest)
	}
	for _, path := range append([]string{filepath.Dir(manifestPath), policy.SharedSkillsRoot}, policy.AllowedBindingRoots...) {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Lstat(%q) error = %v, want not exist", path, err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("first-start root entries = %v, want none", entries)
	}
}

func TestResolvePolicyRootResolvesSymlinkParentForMissingRoot(t *testing.T) {
	realParent := t.TempDir()
	link := filepath.Join(t.TempDir(), "parent-link")
	if err := os.Symlink(realParent, link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	root := filepath.Join(link, "missing", "skills")

	got, err := resolvePolicyRoot("shared skills root", root)
	if err != nil {
		t.Fatalf("resolvePolicyRoot() error = %v", err)
	}
	resolvedParent, err := filepath.EvalSymlinks(realParent)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	if want := filepath.Join(resolvedParent, "missing", "skills"); got != want {
		t.Fatalf("resolvePolicyRoot() = %q, want %q", got, want)
	}
	if _, err := os.Lstat(filepath.Join(realParent, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Lstat() error = %v, want not exist", err)
	}
}

func TestAssetManifestPolicyRejectsUncleanRoots(t *testing.T) {
	separator := string(filepath.Separator)
	tests := []struct {
		name    string
		mutate  func(*ManifestPolicy)
		wantErr string
	}{
		{
			name: "unclean shared skills root",
			mutate: func(policy *ManifestPolicy) {
				policy.SharedSkillsRoot += separator + "nested" + separator + ".."
			},
			wantErr: "shared skills root must be clean",
		},
		{
			name: "unclean allowed binding root",
			mutate: func(policy *ManifestPolicy) {
				policy.AllowedBindingRoots[0] += separator + "."
			},
			wantErr: "allowed binding root must be clean",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, policy := validPolicyManifest(t)
			tt.mutate(&policy)
			assertManifestPolicyRejects(t, manifest, policy, tt.wantErr)
		})
	}
}

func TestAssetManifestPolicyRejectsExistingFileRoots(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*ManifestPolicy, string)
		wantErr string
	}{
		{
			name: "shared skills root is file",
			mutate: func(policy *ManifestPolicy, path string) {
				policy.SharedSkillsRoot = path
			},
			wantErr: "shared skills root must be a directory",
		},
		{
			name: "allowed binding root is file",
			mutate: func(policy *ManifestPolicy, path string) {
				policy.AllowedBindingRoots[0] = path
			},
			wantErr: "allowed binding root must be a directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			fileRoot := filepath.Join(root, "root-file")
			if err := os.WriteFile(fileRoot, []byte("not a directory"), 0o644); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
			policy := ManifestPolicy{
				SharedSkillsRoot:    filepath.Join(root, "missing-shared"),
				AllowedBindingRoots: []string{filepath.Join(root, "missing-bindings")},
			}
			tt.mutate(&policy, fileRoot)

			_, err := LoadAssetManifestWithPolicy(filepath.Join(root, "missing-manifest.json"), policy)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("LoadAssetManifestWithPolicy() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func validPolicyManifest(t *testing.T) (AssetManifest, ManifestPolicy) {
	t.Helper()
	root := t.TempDir()
	manifest := validAssetManifest(root)
	sharedRoot := filepath.Join(root, "shared", "skills")
	canonicalPath := manifest.Skills[0].CanonicalPath
	allowedRoot := filepath.Join(root, "home", ".agents", "skills")
	for _, path := range []string{canonicalPath, allowedRoot} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", path, err)
		}
	}
	return manifest, ManifestPolicy{
		SharedSkillsRoot:    sharedRoot,
		AllowedBindingRoots: []string{allowedRoot},
	}
}

func assertManifestPolicyRejects(
	t *testing.T,
	manifest AssetManifest,
	policy ManifestPolicy,
	wantErr string,
) {
	t.Helper()
	if err := SaveAssetManifestWithPolicy(filepath.Join(t.TempDir(), "saved.json"), manifest, policy); err == nil ||
		!strings.Contains(err.Error(), wantErr) {
		t.Fatalf("SaveAssetManifestWithPolicy() error = %v, want %q", err, wantErr)
	}

	loadPath := filepath.Join(t.TempDir(), "loaded.json")
	if err := SaveAssetManifest(loadPath, manifest); err != nil {
		t.Fatalf("SaveAssetManifest() fixture error = %v", err)
	}
	if _, err := LoadAssetManifestWithPolicy(loadPath, policy); err == nil ||
		!strings.Contains(err.Error(), wantErr) {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v, want %q", err, wantErr)
	}
}

func writeManifestFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
