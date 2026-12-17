// TC-009: Skill 统一库存采纳、canonical 原地纳管与按 Harness 绑定计划
package skills

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

func TestCreateAdoptPlanPersistsDraftWithoutMutatingAssets(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	now := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	before, err := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(source) error = %v", err)
	}

	plan, err := CreatePlan(PlanOptions{
		Snapshot:  fixture.snapshot,
		Paths:     fixture.paths,
		Registry:  harness.NewRegistry(),
		Manifest:  fixture.manifest,
		PlanStore: fixture.planStore,
		Now:       func() time.Time { return now },
	}, PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt) error = %v", err)
	}

	wantTarget := filepath.Join(fixture.paths.SharedSkillsDir, "reviewer")
	if plan.ID == "" || strings.ContainsAny(plan.ID, `/\\`) {
		t.Fatalf("plan.ID = %q, want safe random ID", plan.ID)
	}
	if plan.SkillID != fixture.asset.ID || plan.Kind != domain.PlanKindAdopt {
		t.Fatalf("plan identity = (%q, %q), want (%q, adopt)", plan.SkillID, plan.Kind, fixture.asset.ID)
	}
	if plan.Status != domain.PlanStatusDraft || plan.SnapshotID != fixture.snapshot.ID {
		t.Fatalf("plan state = (%q, %q), want (draft, %q)", plan.Status, plan.SnapshotID, fixture.snapshot.ID)
	}
	if plan.SourcePath != fixture.source || plan.TargetPath != wantTarget {
		t.Fatalf("plan paths = (%q, %q), want (%q, %q)", plan.SourcePath, plan.TargetPath, fixture.source, wantTarget)
	}
	if plan.ExpectedContentHash != fixture.asset.ContentHash || !plan.CanApply {
		t.Fatalf("plan precondition = (%q, %t), want (%q, true)", plan.ExpectedContentHash, plan.CanApply, fixture.asset.ContentHash)
	}
	if !plan.CreatedAt.Equal(now) || !plan.ExpiresAt.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("plan times = (%v, %v), want (%v, %v)", plan.CreatedAt, plan.ExpiresAt, now, now.Add(15*time.Minute))
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "copy_directory" || plan.Actions[0].Order != 0 {
		t.Fatalf("plan.Actions = %#v, want one ordered copy_directory", plan.Actions)
	}
	if len(plan.Risks) == 0 || plan.Conflicts == nil || plan.Actions[0].ID == "" {
		t.Fatalf("plan review fields incomplete: %#v", plan)
	}
	wantHash, err := calculatePlanHash(plan)
	if err != nil {
		t.Fatalf("calculatePlanHash() error = %v", err)
	}
	if plan.PlanHash != wantHash || !strings.HasPrefix(plan.PlanHash, "sha256:") {
		t.Fatalf("plan.PlanHash = %q, want %q", plan.PlanHash, wantHash)
	}

	stored, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if !reflect.DeepEqual(stored, plan) {
		t.Fatalf("stored plan = %#v, want %#v", stored, plan)
	}
	after, err := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(source after plan) error = %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatal("adopt planning changed candidate contents")
	}
	if _, err := os.Lstat(wantTarget); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Lstat(adopt target) error = %v, want not exist", err)
	}
	if !reflect.DeepEqual(fixture.manifest, store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion}) {
		t.Fatalf("manifest mutated = %#v", fixture.manifest)
	}
}

func TestCreateAdoptPlanRegistersUnmanagedCanonicalDirectoryInPlace(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	canonical := filepath.Join(fixture.paths.SharedSkillsDir, fixture.asset.Name)
	if err := os.MkdirAll(filepath.Dir(canonical), 0o755); err != nil {
		t.Fatalf("MkdirAll(canonical parent) error = %v", err)
	}
	if err := os.Rename(fixture.source, canonical); err != nil {
		t.Fatalf("Rename(source, canonical) error = %v", err)
	}
	fixture.source = canonical
	fixture.asset.Source.Path = fixture.paths.SharedSkillsDir
	fixture.asset.PhysicalLocations[0].Path = canonical
	fixture.asset.PhysicalLocations[0].RealPath = canonical
	fixture.snapshot.SourceGroups[0].Source = fixture.asset.Source
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt canonical candidate) error = %v", err)
	}
	if !plan.CanApply || len(plan.Conflicts) != 0 {
		t.Fatalf("plan applicability = (%t, %#v), want applicable without conflicts", plan.CanApply, plan.Conflicts)
	}
	if plan.SourcePath != canonical || plan.TargetPath != canonical {
		t.Fatalf("plan paths = (%q, %q), want canonical %q", plan.SourcePath, plan.TargetPath, canonical)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "register_canonical_candidate" {
		t.Fatalf("plan.Actions = %#v, want register_canonical_candidate", plan.Actions)
	}
}

func TestCreateEditPlanStagesManagedDocumentWithoutMutatingCanonicalSkill(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	before, err := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(before) error = %v", err)
	}
	raw := "---\nname: reviewer\ndescription: edited\n---\nnew body\n"

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindEdit,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		DocumentRaw:         raw,
	})
	if err != nil {
		t.Fatalf("CreatePlan(edit) error = %v", err)
	}
	if plan.Kind != domain.PlanKindEdit || !plan.CanApply || plan.ResultContentHash == "" || plan.ResultContentHash == fixture.asset.ContentHash {
		t.Fatalf("plan = %#v, want applicable edit with new result hash", plan)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "replace_directory" {
		t.Fatalf("plan.Actions = %#v, want replace_directory", plan.Actions)
	}
	staged, err := os.ReadFile(filepath.Join(plan.SourcePath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(staged) error = %v", err)
	}
	if string(staged) != raw {
		t.Fatalf("staged SKILL.md = %q, want %q", staged, raw)
	}
	after, err := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(after) error = %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("canonical changed during planning: %q", after)
	}
}

func TestCreateEditPlanRejectsInvalidDocumentWithoutMutatingCanonicalSkill(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	before, err := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(before) error = %v", err)
	}

	_, err = CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindEdit,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		DocumentRaw:         "not frontmatter",
	})
	if !errors.Is(err, ErrInvalidSkillDocument) {
		t.Fatalf("CreatePlan(invalid edit) error = %v, want ErrInvalidSkillDocument", err)
	}
	after, readErr := os.ReadFile(filepath.Join(fixture.source, "SKILL.md"))
	if readErr != nil {
		t.Fatalf("ReadFile(after) error = %v", readErr)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatal("invalid edit changed canonical Skill")
	}
}

func TestCreateEditPlanRejectsUnmanagedSkill(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	_, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindEdit,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		DocumentRaw:         "---\nname: reviewer\n---\nbody\n",
	})
	if !errors.Is(err, ErrSkillNotManaged) {
		t.Fatalf("CreatePlan(edit candidate) error = %v, want ErrSkillNotManaged", err)
	}
}

func TestCreateCopyPlanAllowsPluginComponentAndPreservesProvenance(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStatePluginComponent, "reviewer")
	fixture.asset.Source.Kind = domain.SkillSourceKindPlugin
	fixture.asset.Source.PluginID = "plugin-one"
	fixture.asset.Provenance = domain.SkillProvenance{
		Kind:          domain.ProvenanceKindPlugin,
		RepositoryID:  "github:acme/plugin",
		RepositoryURL: "https://github.com/acme/plugin",
		Revision:      "v2",
		SourcePath:    "skills/reviewer",
	}
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindCopy,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(copy) error = %v", err)
	}
	if plan.Kind != domain.PlanKindCopy || !plan.CanApply || !reflect.DeepEqual(plan.Provenance, fixture.asset.Provenance) {
		t.Fatalf("plan = %#v, want applicable copy preserving provenance", plan)
	}
	if plan.OriginPluginID != "plugin-one" {
		t.Fatalf("plan.OriginPluginID = %q, want plugin-one", plan.OriginPluginID)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "copy_directory" {
		t.Fatalf("plan.Actions = %#v, want copy_directory", plan.Actions)
	}
}

func TestCreateUpdatePlanMergesTrackedUpstreamWithoutMutatingCanonical(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	basePath := filepath.Join(t.TempDir(), "base")
	incomingPath := filepath.Join(t.TempDir(), "incoming")
	writeTestFile(t, filepath.Join(basePath, "SKILL.md"), "---\nname: reviewer\n---\none\ntwo\nthree\n")
	writeTestFile(t, filepath.Join(fixture.source, "SKILL.md"), "---\nname: reviewer\n---\nONE\ntwo\nthree\n")
	writeTestFile(t, filepath.Join(incomingPath, "SKILL.md"), "---\nname: reviewer\n---\none\ntwo\nTHREE\n")
	baseParsed := ParseSkillDirectory(basePath)
	localParsed := ParseSkillDirectory(fixture.source)
	incomingParsed := ParseSkillDirectory(incomingPath)
	fixture.asset.ContentHash = localParsed.ContentHash
	fixture.asset.Provenance = domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "v1", SourcePath: "skills/reviewer"}
	fixture.asset.UpstreamState = domain.SkillUpstreamTracked
	fixture.asset.CustomizationState = domain.SkillCustomizationModified
	fixture.asset.BaseContentHash = baseParsed.ContentHash
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
	fixture.manifest.Skills[0].ContentHash = localParsed.ContentHash
	fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance
	fixture.manifest.Skills[0].UpstreamState = domain.SkillUpstreamTracked
	fixture.manifest.Skills[0].CustomizationState = domain.SkillCustomizationModified
	fixture.paths.SkillSnapshotsDir = filepath.Join(t.TempDir(), "snapshots")
	fixture.manifest.Skills[0].BaseContentHash = baseParsed.ContentHash
	fixture.paths.SkillSnapshotsDir = filepath.Join(t.TempDir(), "snapshots")
	snapshotStore := store.NewSkillSnapshotStore(fixture.paths.SkillSnapshotsDir)
	if _, err := snapshotStore.Save(basePath, baseParsed.ContentHash); err != nil {
		t.Fatalf("Save(base) error = %v", err)
	}
	_ = mustSnapshotPath(t, snapshotStore, baseParsed.ContentHash)

	options := fixture.options()
	options.UpstreamFetcher = staticUpstreamFetcher{snapshot: UpstreamSnapshot{Directory: incomingPath, Revision: "v2", ContentHash: incomingParsed.ContentHash}}
	plan, err := CreatePlan(options, PlanRequest{
		Kind:                domain.PlanKindUpdate,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: localParsed.ContentHash,
		UpdateStrategy:      domain.SkillUpdateMerge,
	})
	if err != nil {
		t.Fatalf("CreatePlan(update) error = %v", err)
	}
	if !plan.CanApply || plan.TargetRevision != "v2" || plan.IncomingContentHash != incomingParsed.ContentHash {
		t.Fatalf("plan = %#v, want applicable v2 update", plan)
	}
	merged, err := os.ReadFile(filepath.Join(plan.SourcePath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(merged) error = %v", err)
	}
	if !strings.Contains(string(merged), "ONE\ntwo\nTHREE") {
		t.Fatalf("merged = %q", merged)
	}
}

func TestCreateUpdatePlanIsNotApplicableWhenMergedContentIsUnchanged(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	incomingPath := filepath.Join(t.TempDir(), "incoming")
	writeSkill(t, incomingPath, "reviewer", "planner fixture", "1.0.0")
	incomingParsed := ParseSkillDirectory(incomingPath)
	fixture.asset.Provenance = domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGit,
		RepositoryID:  "git:test",
		RepositoryURL: "/repo",
		Revision:      "v1",
		SourcePath:    "skills/reviewer",
	}
	fixture.asset.UpstreamState = domain.SkillUpstreamTracked
	fixture.asset.BaseContentHash = fixture.asset.ContentHash
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
	fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance
	fixture.manifest.Skills[0].UpstreamState = domain.SkillUpstreamTracked
	fixture.manifest.Skills[0].BaseContentHash = fixture.asset.ContentHash
	fixture.paths.SkillSnapshotsDir = filepath.Join(t.TempDir(), "snapshots")
	if _, err := store.NewSkillSnapshotStore(fixture.paths.SkillSnapshotsDir).Save(fixture.source, fixture.asset.ContentHash); err != nil {
		t.Fatalf("Save(base) error = %v", err)
	}

	options := fixture.options()
	options.UpstreamFetcher = staticUpstreamFetcher{snapshot: UpstreamSnapshot{
		Directory:   incomingPath,
		Revision:    "v1",
		ContentHash: incomingParsed.ContentHash,
	}}
	plan, err := CreatePlan(options, PlanRequest{
		Kind:                domain.PlanKindUpdate,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		UpdateStrategy:      domain.SkillUpdateMerge,
	})
	if err != nil {
		t.Fatalf("CreatePlan(update) error = %v", err)
	}
	if plan.CanApply || len(plan.Conflicts) != 0 || len(plan.FileChanges) != 0 || plan.ResultContentHash != fixture.asset.ContentHash {
		t.Fatalf("plan = %#v, want non-applicable up-to-date result", plan)
	}
}

func TestCreateUpdatePlanRestoresTrackedSkillFromLatestUpstream(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	incomingPath := filepath.Join(t.TempDir(), "incoming")
	writeSkill(t, incomingPath, "reviewer", "upstream content", "2.0.0")
	writeTestFile(t, filepath.Join(incomingPath, "reference.md"), "upstream reference\n")
	incomingParsed := ParseSkillDirectory(incomingPath)
	fixture.asset.Provenance = domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
	fixture.asset.UpstreamState = domain.SkillUpstreamTracked
	fixture.asset.CustomizationState = domain.SkillCustomizationModified
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
	fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance
	fixture.manifest.Skills[0].UpstreamState = domain.SkillUpstreamTracked
	fixture.manifest.Skills[0].CustomizationState = domain.SkillCustomizationModified
	fixture.paths.SkillSnapshotsDir = filepath.Join(t.TempDir(), "snapshots")

	options := fixture.options()
	options.UpstreamFetcher = staticUpstreamFetcher{snapshot: UpstreamSnapshot{Directory: incomingPath, Revision: "revision-v2", ContentHash: incomingParsed.ContentHash}}
	plan, err := CreatePlan(options, PlanRequest{
		Kind:                domain.PlanKindUpdate,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		UpdateStrategy:      domain.SkillUpdateStrategy("restore_upstream"),
	})
	if err != nil {
		t.Fatalf("CreatePlan(restore) error = %v", err)
	}
	if !plan.CanApply || plan.UpdateStrategy != domain.SkillUpdateStrategy("restore_upstream") ||
		plan.ResultContentHash != incomingParsed.ContentHash || len(plan.FileChanges) != 2 {
		t.Fatalf("plan = %#v, want applicable upstream restore with file preview", plan)
	}
	if parsed := ParseSkillDirectory(plan.SourcePath); parsed.ContentHash != incomingParsed.ContentHash {
		t.Fatalf("staged restore hash = %q, want %q", parsed.ContentHash, incomingParsed.ContentHash)
	}
}

func TestCreateUpdatePlanReconnectsDetachedSkillEvenWhenContentMatches(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	incomingPath := filepath.Join(t.TempDir(), "incoming")
	writeSkill(t, incomingPath, "reviewer", "planner fixture", "1.0.0")
	incomingParsed := ParseSkillDirectory(incomingPath)
	fixture.asset.Provenance = domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
	fixture.asset.UpstreamState = domain.SkillUpstreamDetached
	fixture.asset.CustomizationState = domain.SkillCustomizationModified
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
	fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance
	fixture.manifest.Skills[0].UpstreamState = domain.SkillUpstreamDetached
	fixture.manifest.Skills[0].CustomizationState = domain.SkillCustomizationModified
	fixture.paths.SkillSnapshotsDir = filepath.Join(t.TempDir(), "snapshots")

	options := fixture.options()
	options.UpstreamFetcher = staticUpstreamFetcher{snapshot: UpstreamSnapshot{Directory: incomingPath, Revision: "revision-v1", ContentHash: incomingParsed.ContentHash}}
	plan, err := CreatePlan(options, PlanRequest{
		Kind:                domain.PlanKindUpdate,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		UpdateStrategy:      domain.SkillUpdateStrategy("reconnect_upstream"),
	})
	if err != nil {
		t.Fatalf("CreatePlan(reconnect) error = %v", err)
	}
	if !plan.CanApply || plan.ResultContentHash != fixture.asset.ContentHash || len(plan.FileChanges) != 0 {
		t.Fatalf("plan = %#v, want applicable metadata reconnect", plan)
	}
}

func TestCreateUpdatePlanRejectsInvalidUpstreamStateTransitions(t *testing.T) {
	tests := []struct {
		name     string
		state    domain.SkillUpstreamState
		strategy domain.SkillUpdateStrategy
	}{
		{name: "detached merge", state: domain.SkillUpstreamDetached, strategy: domain.SkillUpdateMerge},
		{name: "detached restore", state: domain.SkillUpstreamDetached, strategy: domain.SkillUpdateStrategy("restore_upstream")},
		{name: "tracked reconnect", state: domain.SkillUpstreamTracked, strategy: domain.SkillUpdateStrategy("reconnect_upstream")},
		{name: "detached detach", state: domain.SkillUpstreamDetached, strategy: domain.SkillUpdateKeepLocalDetach},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			fixture.asset.Provenance = domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
			fixture.asset.UpstreamState = tt.state
			fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
			fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance
			fixture.manifest.Skills[0].UpstreamState = tt.state
			options := fixture.options()
			options.UpstreamFetcher = staticUpstreamFetcher{err: errors.New("fetch should not run")}
			if _, err := CreatePlan(options, PlanRequest{
				Kind:                domain.PlanKindUpdate,
				SkillID:             fixture.asset.ID,
				ExpectedContentHash: fixture.asset.ContentHash,
				UpdateStrategy:      tt.strategy,
			}); err == nil {
				t.Fatalf("CreatePlan(%s) error = nil, want invalid transition", tt.strategy)
			}
		})
	}
}

func TestCreateUpdatePlanDetachesWithoutFetchingUpstream(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	fixture.asset.Provenance = domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGit,
		RepositoryID:  "git:test",
		RepositoryURL: "/unavailable/repository",
		Revision:      "v1",
		SourcePath:    "skills/reviewer",
	}
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset
	fixture.manifest.Skills[0].Provenance = &fixture.asset.Provenance

	options := fixture.options()
	options.UpstreamFetcher = staticUpstreamFetcher{err: errors.New("fetch must not run")}
	plan, err := CreatePlan(options, PlanRequest{
		Kind:                domain.PlanKindUpdate,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
		UpdateStrategy:      domain.SkillUpdateKeepLocalDetach,
	})
	if err != nil {
		t.Fatalf("CreatePlan(detach) error = %v", err)
	}
	if !plan.CanApply || plan.UpdateStrategy != domain.SkillUpdateKeepLocalDetach || plan.SourcePath != fixture.source || plan.TargetPath != fixture.source {
		t.Fatalf("plan = %#v, want applicable local detach", plan)
	}
}

type staticUpstreamFetcher struct {
	snapshot UpstreamSnapshot
	err      error
}

func (fetcher staticUpstreamFetcher) Fetch(domain.SkillProvenance, string) (UpstreamSnapshot, error) {
	return fetcher.snapshot, fetcher.err
}

func mustSnapshotPath(t *testing.T, snapshotStore *store.SkillSnapshotStore, hash string) string {
	t.Helper()
	path, err := snapshotStore.Path(hash)
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	return path
}

func TestCreateAdoptPlanPinsProvenanceInPlanHash(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	fixture.asset.Provenance = domain.SkillProvenance{
		Kind:         domain.ProvenanceKindGitHub,
		RepositoryID: "github:acme/skills",
		Revision:     "main",
		SourcePath:   "skills/reviewer",
		EvidenceKind: domain.SourceEvidenceManagerMetadata,
	}
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt) error = %v", err)
	}
	if !reflect.DeepEqual(plan.Provenance, fixture.asset.Provenance) {
		t.Fatalf("plan.Provenance = %#v, want %#v", plan.Provenance, fixture.asset.Provenance)
	}

	changed := plan
	changed.Provenance.Revision = "next"
	changedHash, err := calculatePlanHash(changed)
	if err != nil {
		t.Fatalf("calculatePlanHash(changed provenance) error = %v", err)
	}
	if changedHash == plan.PlanHash {
		t.Fatalf("plan hash did not include provenance: %q", plan.PlanHash)
	}
}

func TestPlanHashOmitsZeroProvenanceForLegacyCompatibility(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt) error = %v", err)
	}

	legacy := plan
	legacy.PlanHash = ""
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatalf("json.Marshal(legacy Plan) error = %v", err)
	}
	legacyData := bytes.Replace(data, []byte(`,"provenance":{}`), nil, 1)
	legacySum := sha256.Sum256(legacyData)
	want := fmt.Sprintf("sha256:%x", legacySum)
	if plan.PlanHash != want {
		t.Fatalf("plan.PlanHash = %q, want legacy hash %q", plan.PlanHash, want)
	}
}

func TestCreateAdoptPlanIncludesUserHarnessTakeover(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	userSource := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", fixture.asset.Name)
	if err := os.MkdirAll(filepath.Dir(userSource), 0o755); err != nil {
		t.Fatalf("MkdirAll(user source parent) error = %v", err)
	}
	if err := os.Rename(fixture.source, userSource); err != nil {
		t.Fatalf("Rename(source, user source) error = %v", err)
	}
	fixture.source = userSource
	fixture.asset.Source.Path = userSource
	fixture.asset.PhysicalLocations[0].Path = userSource
	fixture.asset.PhysicalLocations[0].RealPath = userSource
	fixture.asset.DiscoveryObservations = []domain.DiscoveryObservation{{
		ID:                 "observation-codex-user",
		PhysicalLocationID: fixture.asset.PhysicalLocations[0].ID,
		Harness:            domain.HarnessCodex,
		Scope:              domain.ScopeUser,
		Relation:           domain.LocationRelationDirect,
	}}
	fixture.snapshot.SourceGroups[0].Source = fixture.asset.Source
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(user takeover) error = %v", err)
	}
	if plan.Harness != domain.HarnessCodex || plan.Scope != domain.ScopeUser {
		t.Fatalf("plan target = (%q, %q), want (codex, user)", plan.Harness, plan.Scope)
	}
	if len(plan.Actions) != 2 {
		t.Fatalf("plan actions = %#v, want copy plus source replacement", plan.Actions)
	}
	copyAction, replaceAction := plan.Actions[0], plan.Actions[1]
	if copyAction.Kind != "copy_directory" || copyAction.SourcePath != userSource || copyAction.TargetPath != plan.TargetPath {
		t.Fatalf("copy action = %#v, want user source to canonical target", copyAction)
	}
	if replaceAction.Kind != "replace_directory_with_symlink" || replaceAction.Order != 1 ||
		replaceAction.SourcePath != plan.TargetPath || replaceAction.TargetPath != userSource {
		t.Fatalf("replace action = %#v, want canonical source to original user path", replaceAction)
	}
	info, err := os.Lstat(userSource)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("planning changed user source: info = %v, error = %v", info, err)
	}
}

func TestCreateAdoptPlanReplacesExistingUserHarnessSymlink(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	userLink := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", fixture.asset.Name)
	if err := os.MkdirAll(filepath.Dir(userLink), 0o755); err != nil {
		t.Fatalf("MkdirAll(user link parent) error = %v", err)
	}
	if err := os.Symlink(fixture.source, userLink); err != nil {
		t.Fatalf("Symlink(user source) error = %v", err)
	}
	fixture.asset.Source.Path = fixture.source
	fixture.asset.PhysicalLocations[0].Path = userLink
	fixture.asset.PhysicalLocations[0].RealPath = fixture.source
	fixture.asset.PhysicalLocations[0].EntryType = domain.EntryTypeSymlink
	fixture.asset.DiscoveryObservations = []domain.DiscoveryObservation{{
		ID:                 "observation-codex-user-link",
		PhysicalLocationID: fixture.asset.PhysicalLocations[0].ID,
		Harness:            domain.HarnessCodex,
		Scope:              domain.ScopeUser,
		Relation:           domain.LocationRelationDirect,
	}}
	fixture.snapshot.SourceGroups[0].Source = fixture.asset.Source
	fixture.snapshot.SourceGroups[0].Skills[0] = fixture.asset

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(user symlink takeover) error = %v", err)
	}
	if len(plan.Actions) != 2 || plan.Actions[1].Kind != "replace_directory_with_symlink" {
		t.Fatalf("plan actions = %#v, want copy plus symlink replacement", plan.Actions)
	}
	if plan.SourcePath != fixture.source || plan.Actions[1].TargetPath != userLink {
		t.Fatalf("plan paths = (%q, %q), want external source %q and user link %q", plan.SourcePath, plan.Actions[1].TargetPath, fixture.source, userLink)
	}
	assertSymlinkTo(t, userLink, fixture.source)
}

func TestCreateAdoptPlanUsesCryptoRandomIDs(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	options := fixture.options()
	request := PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	}
	first, err := CreatePlan(options, request)
	if err != nil {
		t.Fatalf("first CreatePlan() error = %v", err)
	}
	second, err := CreatePlan(options, request)
	if err != nil {
		t.Fatalf("second CreatePlan() error = %v", err)
	}
	if first.ID == second.ID || first.Actions[0].ID == second.Actions[0].ID {
		t.Fatalf("random IDs repeated: plan (%q, %q), action (%q, %q)", first.ID, second.ID, first.Actions[0].ID, second.Actions[0].ID)
	}
}

func TestCreateAdoptPlanPersistsTargetExistsConflict(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	target := filepath.Join(fixture.paths.SharedSkillsDir, fixture.asset.Name)
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("MkdirAll(target) error = %v", err)
	}

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt conflict) error = %v", err)
	}
	if plan.CanApply || len(plan.Conflicts) != 1 || plan.Conflicts[0].Code != "target_exists" {
		t.Fatalf("conflicting plan = %#v, want target_exists and canApply=false", plan)
	}
	if _, err := fixture.planStore.Load(plan.ID); err != nil {
		t.Fatalf("conflicting plan was not persisted: %v", err)
	}
}

func TestCreateAdoptPlanRejectsUnsafeSkillNames(t *testing.T) {
	for _, name := range []string{"", " ", ".", "..", "nested/name", `nested\name`} {
		t.Run(name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
			fixture.snapshot.SourceGroups[0].Skills[0].Name = name
			_, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindAdopt,
				SkillID:             fixture.asset.ID,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if !errors.Is(err, ErrUnsafeSkillName) {
				t.Fatalf("CreatePlan() error = %v, want ErrUnsafeSkillName", err)
			}
		})
	}
}

func TestCreateAdoptPlanRejectsNonCandidateAndPlugin(t *testing.T) {
	tests := []struct {
		name       string
		state      domain.ManagementState
		wantErr    error
		sourceKind domain.SkillSourceKind
	}{
		{name: "managed", state: domain.ManagementStateManaged, wantErr: ErrSkillNotCandidate},
		{name: "plugin", state: domain.ManagementStatePluginComponent, sourceKind: domain.SkillSourceKindPlugin, wantErr: ErrPluginAdoptionForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, tt.state, "reviewer")
			fixture.snapshot.SourceGroups[0].Skills[0].Source.Kind = tt.sourceKind
			_, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindAdopt,
				SkillID:             fixture.asset.ID,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreatePlan() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreatePlanRejectsStaleExpectedHashWithoutSaving(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	_, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindAdopt,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: "stale",
	})
	if !errors.Is(err, ErrStaleExpectedContentHash) {
		t.Fatalf("CreatePlan() error = %v, want ErrStaleExpectedContentHash", err)
	}
	entries, readErr := os.ReadDir(fixture.paths.PlanDir)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		t.Fatalf("ReadDir(plan dir) error = %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("saved plans = %d, want 0", len(entries))
	}
}

func TestCreateBindPlanSelectsUserDirectRootWithoutWritingBinding(t *testing.T) {
	tests := []struct {
		name    string
		harness domain.HarnessKind
		dir     string
	}{
		{name: "codex", harness: domain.HarnessCodex, dir: ".agents"},
		{name: "claude", harness: domain.HarnessClaudeCode, dir: ".claude"},
		{name: "cursor", harness: domain.HarnessCursor, dir: ".cursor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			repo := t.TempDir()
			plan, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindBind,
				SkillID:             fixture.asset.ID,
				Harness:             tt.harness,
				Scope:               domain.ScopeUser,
				Project:             &platform.ProjectContext{RepoRoot: repo, CWD: repo},
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if err != nil {
				t.Fatalf("CreatePlan(bind) error = %v", err)
			}
			wantTarget := filepath.Join(fixture.paths.HomeDir, tt.dir, "skills", "reviewer")
			if plan.SourcePath != fixture.source || plan.TargetPath != wantTarget || !plan.CanApply {
				t.Fatalf("bind plan = %#v, want source %q, target %q, canApply", plan, fixture.source, wantTarget)
			}
			if plan.Harness != tt.harness || plan.Scope != domain.ScopeUser {
				t.Fatalf("bind plan identity = %q/%q, want %q/%q", plan.Harness, plan.Scope, tt.harness, domain.ScopeUser)
			}
			if plan.ProjectContext != nil {
				t.Fatalf("user plan ProjectContext = %#v, want nil", plan.ProjectContext)
			}
			if len(plan.Actions) != 1 || plan.Actions[0].Kind != "create_symlink" {
				t.Fatalf("bind actions = %#v, want create_symlink", plan.Actions)
			}
			if _, err := os.Lstat(wantTarget); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("Lstat(binding target) error = %v, want not exist", err)
			}
		})
	}
}

func TestCreateBindPlanRejectsRepoScope(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	_, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindBind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		Project:             &platform.ProjectContext{RepoRoot: t.TempDir(), CWD: t.TempDir()},
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if !errors.Is(err, ErrInvalidBindingRequest) || !strings.Contains(err.Error(), "new repo bindings are disabled") {
		t.Fatalf("CreatePlan(repo bind) error = %v, want disabled ErrInvalidBindingRequest", err)
	}
}

func TestCreateBindPlanRequiresExplicitRepoProjectContext(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	_, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindBind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if !errors.Is(err, ErrInvalidBindingRequest) {
		t.Fatalf("CreatePlan(repo bind) error = %v, want ErrInvalidBindingRequest", err)
	}
}

func TestCreateBindPlanDefersUnsupportedHarnesses(t *testing.T) {
	for _, harnessKind := range []domain.HarnessKind{domain.HarnessOpenCode, domain.HarnessOpenClaw} {
		t.Run(string(harnessKind), func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			plan, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindBind,
				SkillID:             fixture.asset.ID,
				Harness:             harnessKind,
				Scope:               domain.ScopeUser,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if err != nil {
				t.Fatalf("CreatePlan(deferred bind) error = %v", err)
			}
			if plan.CanApply || len(plan.Conflicts) != 1 || plan.Conflicts[0].Code != "harness_deferred" {
				t.Fatalf("deferred plan = %#v, want harness_deferred conflict", plan)
			}
			if _, err := fixture.planStore.Load(plan.ID); err != nil {
				t.Fatalf("deferred plan was not persisted: %v", err)
			}
		})
	}
}

func TestCreateBindPlanTreatsSameSourceSymlinkAsIdempotent(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	target := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")
	makeSymlink(t, fixture.source, target)

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindBind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeUser,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(idempotent bind) error = %v", err)
	}
	if !plan.CanApply || len(plan.Conflicts) != 0 || plan.Actions[0].Kind != "ensure_symlink" {
		t.Fatalf("idempotent bind plan = %#v", plan)
	}
	if len(plan.Risks) != 1 || !strings.Contains(strings.ToLower(plan.Risks[0]), "low risk") {
		t.Fatalf("idempotent risks = %#v, want low risk", plan.Risks)
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil || canonicalPath(resolved) != canonicalPath(fixture.source) {
		t.Fatalf("planning changed symlink: resolved=%q error=%v", resolved, err)
	}
}

func TestCreateBindPlanReportsExistingTargetConflicts(t *testing.T) {
	tests := []struct {
		name     string
		prepare  func(*testing.T, plannerFixture, string)
		wantCode string
	}{
		{
			name: "real directory",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatalf("MkdirAll(target) error = %v", err)
				}
			},
			wantCode: "target_not_symlink",
		},
		{
			name: "foreign symlink",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				foreign := filepath.Join(t.TempDir(), "foreign")
				if err := os.MkdirAll(foreign, 0o755); err != nil {
					t.Fatalf("MkdirAll(foreign) error = %v", err)
				}
				makeSymlink(t, foreign, target)
			},
			wantCode: "target_points_elsewhere",
		},
		{
			name: "broken symlink",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				makeSymlink(t, filepath.Join(t.TempDir(), "missing"), target)
			},
			wantCode: "target_symlink_broken",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			target := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")
			tt.prepare(t, fixture, target)
			plan, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindBind,
				SkillID:             fixture.asset.ID,
				Harness:             domain.HarnessCodex,
				Scope:               domain.ScopeUser,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if err != nil {
				t.Fatalf("CreatePlan(conflicting bind) error = %v", err)
			}
			if plan.CanApply || len(plan.Conflicts) != 1 || plan.Conflicts[0].Code != tt.wantCode {
				t.Fatalf("conflicting bind plan = %#v, want %q", plan, tt.wantCode)
			}
		})
	}
}

func TestCreateBindPlanRequiresManagedSkillAndFreshHash(t *testing.T) {
	t.Run("candidate", func(t *testing.T) {
		fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
		_, err := CreatePlan(fixture.options(), PlanRequest{
			Kind:                domain.PlanKindBind,
			SkillID:             fixture.asset.ID,
			Harness:             domain.HarnessCodex,
			Scope:               domain.ScopeUser,
			ExpectedContentHash: fixture.asset.ContentHash,
		})
		if !errors.Is(err, ErrSkillNotManaged) {
			t.Fatalf("CreatePlan(candidate bind) error = %v, want ErrSkillNotManaged", err)
		}
	})
	t.Run("stale", func(t *testing.T) {
		fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
		_, err := CreatePlan(fixture.options(), PlanRequest{
			Kind:                domain.PlanKindBind,
			SkillID:             fixture.asset.ID,
			Harness:             domain.HarnessCodex,
			Scope:               domain.ScopeUser,
			ExpectedContentHash: "stale",
		})
		if !errors.Is(err, ErrStaleExpectedContentHash) {
			t.Fatalf("CreatePlan(stale bind) error = %v, want ErrStaleExpectedContentHash", err)
		}
	})
}

func TestCreateUnbindPlanOnlyPlansRemovalOfOwnedCanonicalSymlink(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	target := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")
	makeSymlink(t, fixture.source, target)
	fixture.manifest.Bindings = []store.ManagedBinding{{
		Harness:    domain.HarnessCodex,
		Scope:      domain.ScopeUser,
		Path:       target,
		SourcePath: fixture.source,
	}}

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindUnbind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeUser,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(unbind) error = %v", err)
	}
	if !plan.CanApply || plan.SourcePath != fixture.source || plan.TargetPath != target {
		t.Fatalf("unbind plan = %#v, want applicable owned target", plan)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != "remove_symlink" {
		t.Fatalf("unbind actions = %#v, want remove_symlink", plan.Actions)
	}
	info, err := os.Lstat(target)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("planning removed or replaced binding: info=%v error=%v", info, err)
	}
	if _, err := os.Stat(fixture.source); err != nil {
		t.Fatalf("planning changed canonical source: %v", err)
	}
}

func TestCreateDeletePlanIncludesEveryOwnedBindingAndCanonicalDirectory(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	targets := []struct {
		harness domain.HarnessKind
		path    string
	}{
		{harness: domain.HarnessCodex, path: filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")},
		{harness: domain.HarnessClaudeCode, path: filepath.Join(fixture.paths.HomeDir, ".claude", "skills", "reviewer")},
	}
	for _, target := range targets {
		makeSymlink(t, fixture.source, target.path)
		fixture.manifest.Bindings = append(fixture.manifest.Bindings, store.ManagedBinding{
			Harness: target.harness, Scope: domain.ScopeUser, Path: target.path, SourcePath: fixture.source,
		})
	}

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindDelete,
		SkillID:             fixture.asset.ID,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(delete) error = %v", err)
	}
	if plan.Kind != domain.PlanKindDelete || !plan.CanApply || plan.TargetPath != fixture.source {
		t.Fatalf("delete plan = %#v", plan)
	}
	if len(plan.Actions) != 3 || plan.Actions[0].Kind != "remove_symlink" ||
		plan.Actions[1].Kind != "remove_symlink" || plan.Actions[2].Kind != "delete_directory" {
		t.Fatalf("delete actions = %#v", plan.Actions)
	}
	for _, target := range targets {
		if info, statErr := os.Lstat(target.path); statErr != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("planning changed binding %q: info=%v error=%v", target.path, info, statErr)
		}
	}
	if _, err := os.Stat(fixture.source); err != nil {
		t.Fatalf("planning changed canonical: %v", err)
	}
}

func TestCreateDeletePlanAllowsCandidateAndRejectsPluginComponent(t *testing.T) {
	candidateFixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
	plan, err := CreatePlan(candidateFixture.options(), PlanRequest{
		Kind: domain.PlanKindDelete, SkillID: candidateFixture.asset.ID, ExpectedContentHash: candidateFixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(candidate delete) error = %v", err)
	}
	if !plan.CanApply || len(plan.Actions) != 1 || plan.Actions[0].Kind != "delete_candidate" {
		t.Fatalf("unexpected candidate delete plan: %+v", plan)
	}

	pluginFixture := newPlannerFixture(t, domain.ManagementStatePluginComponent, "reviewer")
	_, err = CreatePlan(pluginFixture.options(), PlanRequest{
		Kind: domain.PlanKindDelete, SkillID: pluginFixture.asset.ID, ExpectedContentHash: pluginFixture.asset.ContentHash,
	})
	if !errors.Is(err, ErrSkillNotManaged) {
		t.Fatalf("CreatePlan(plugin_component delete) error = %v, want ErrSkillNotManaged", err)
	}
}

func TestCreateUnbindPlanUsesSingleOwnedUserManifestPath(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	target := filepath.Join(fixture.paths.HomeDir, ".custom", "skills", "reviewer")
	makeSymlink(t, fixture.source, target)
	fixture.manifest.Bindings = []store.ManagedBinding{{
		Harness:    domain.HarnessCodex,
		Scope:      domain.ScopeUser,
		Path:       target,
		SourcePath: fixture.source,
	}}

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindUnbind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeUser,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(custom user unbind) error = %v", err)
	}
	if plan.TargetPath != target || !plan.CanApply {
		t.Fatalf("custom user unbind plan = %#v, want target %q", plan, target)
	}
}

func TestCreateUnbindPlanUsesOwnedLegacyRepoBindingWithoutProjectContext(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	repo := filepath.Join(t.TempDir(), "repo")
	target := filepath.Join(repo, ".agents", "skills", "reviewer")
	makeSymlink(t, fixture.source, target)
	fixture.manifest.Bindings = []store.ManagedBinding{{
		Harness:    domain.HarnessCodex,
		Scope:      domain.ScopeRepo,
		Path:       target,
		SourcePath: fixture.source,
	}}

	plan, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindUnbind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(repo unbind) error = %v", err)
	}
	if plan.TargetPath != target || !plan.CanApply {
		t.Fatalf("repo unbind plan = %#v, want target %q", plan, target)
	}
}

func TestCreateUnbindPlanRejectsAmbiguousLegacyRepoBindings(t *testing.T) {
	fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
	for _, repo := range []string{"repo-a", "repo-b"} {
		target := filepath.Join(t.TempDir(), repo, ".agents", "skills", "reviewer")
		makeSymlink(t, fixture.source, target)
		fixture.manifest.Bindings = append(fixture.manifest.Bindings, store.ManagedBinding{
			Harness:    domain.HarnessCodex,
			Scope:      domain.ScopeRepo,
			Path:       target,
			SourcePath: fixture.source,
		})
	}

	_, err := CreatePlan(fixture.options(), PlanRequest{
		Kind:                domain.PlanKindUnbind,
		SkillID:             fixture.asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		ExpectedContentHash: fixture.asset.ContentHash,
	})
	if !errors.Is(err, ErrInvalidBindingRequest) {
		t.Fatalf("CreatePlan(ambiguous repo unbind) error = %v, want ErrInvalidBindingRequest", err)
	}
}

func TestCreateUnbindPlanRejectsUnownedManifestBindings(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*plannerFixture, string)
	}{
		{name: "missing", mutate: func(_ *plannerFixture, _ string) {}},
		{
			name: "wrong source",
			mutate: func(fixture *plannerFixture, target string) {
				fixture.manifest.Bindings = []store.ManagedBinding{{
					Harness: domain.HarnessCodex, Scope: domain.ScopeUser, Path: target,
					SourcePath: filepath.Join(t.TempDir(), "other"),
				}}
			},
		},
		{
			name: "wrong harness",
			mutate: func(fixture *plannerFixture, target string) {
				fixture.manifest.Bindings = []store.ManagedBinding{{
					Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser, Path: target, SourcePath: fixture.source,
				}}
			},
		},
		{
			name: "wrong scope",
			mutate: func(fixture *plannerFixture, target string) {
				fixture.manifest.Bindings = []store.ManagedBinding{{
					Harness: domain.HarnessCodex, Scope: domain.ScopeRepo, Path: target, SourcePath: fixture.source,
				}}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			target := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")
			makeSymlink(t, fixture.source, target)
			tt.mutate(&fixture, target)
			plan, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindUnbind,
				SkillID:             fixture.asset.ID,
				Harness:             domain.HarnessCodex,
				Scope:               domain.ScopeUser,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if err != nil {
				t.Fatalf("CreatePlan(unowned unbind) error = %v", err)
			}
			if plan.CanApply || len(plan.Conflicts) != 1 || plan.Conflicts[0].Code != "binding_not_managed" {
				t.Fatalf("unowned plan = %#v, want binding_not_managed", plan)
			}
			if _, err := os.Lstat(target); err != nil {
				t.Fatalf("planning removed unowned target: %v", err)
			}
		})
	}
}

func TestCreateUnbindPlanRejectsUnsafeCurrentTargets(t *testing.T) {
	tests := []struct {
		name     string
		prepare  func(*testing.T, plannerFixture, string)
		wantCode string
	}{
		{
			name: "missing",
			prepare: func(_ *testing.T, _ plannerFixture, _ string) {
			},
			wantCode: "binding_missing",
		},
		{
			name: "real directory",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatalf("MkdirAll(target) error = %v", err)
				}
			},
			wantCode: "binding_not_symlink",
		},
		{
			name: "foreign symlink",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				foreign := filepath.Join(t.TempDir(), "foreign")
				if err := os.MkdirAll(foreign, 0o755); err != nil {
					t.Fatalf("MkdirAll(foreign) error = %v", err)
				}
				makeSymlink(t, foreign, target)
			},
			wantCode: "binding_points_elsewhere",
		},
		{
			name: "broken symlink",
			prepare: func(t *testing.T, _ plannerFixture, target string) {
				makeSymlink(t, filepath.Join(t.TempDir(), "missing"), target)
			},
			wantCode: "binding_symlink_broken",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
			target := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", "reviewer")
			tt.prepare(t, fixture, target)
			fixture.manifest.Bindings = []store.ManagedBinding{{
				Harness: domain.HarnessCodex, Scope: domain.ScopeUser, Path: target, SourcePath: fixture.source,
			}}
			plan, err := CreatePlan(fixture.options(), PlanRequest{
				Kind:                domain.PlanKindUnbind,
				SkillID:             fixture.asset.ID,
				Harness:             domain.HarnessCodex,
				Scope:               domain.ScopeUser,
				ExpectedContentHash: fixture.asset.ContentHash,
			})
			if err != nil {
				t.Fatalf("CreatePlan(unsafe unbind) error = %v", err)
			}
			if plan.CanApply || len(plan.Conflicts) != 1 || plan.Conflicts[0].Code != tt.wantCode {
				t.Fatalf("unsafe unbind plan = %#v, want %q", plan, tt.wantCode)
			}
		})
	}
}

func TestCreateUnbindPlanRequiresManagedSkillAndFreshHash(t *testing.T) {
	t.Run("candidate", func(t *testing.T) {
		fixture := newPlannerFixture(t, domain.ManagementStateCandidate, "reviewer")
		_, err := CreatePlan(fixture.options(), PlanRequest{
			Kind:                domain.PlanKindUnbind,
			SkillID:             fixture.asset.ID,
			Harness:             domain.HarnessCodex,
			Scope:               domain.ScopeUser,
			ExpectedContentHash: fixture.asset.ContentHash,
		})
		if !errors.Is(err, ErrSkillNotManaged) {
			t.Fatalf("CreatePlan(candidate unbind) error = %v, want ErrSkillNotManaged", err)
		}
	})
	t.Run("stale", func(t *testing.T) {
		fixture := newPlannerFixture(t, domain.ManagementStateManaged, "reviewer")
		_, err := CreatePlan(fixture.options(), PlanRequest{
			Kind:                domain.PlanKindUnbind,
			SkillID:             fixture.asset.ID,
			Harness:             domain.HarnessCodex,
			Scope:               domain.ScopeUser,
			ExpectedContentHash: "stale",
		})
		if !errors.Is(err, ErrStaleExpectedContentHash) {
			t.Fatalf("CreatePlan(stale unbind) error = %v, want ErrStaleExpectedContentHash", err)
		}
	})
}

type plannerFixture struct {
	paths     platform.Paths
	manifest  store.AssetManifest
	planStore *store.PlanStore
	snapshot  ScanSnapshot
	asset     domain.SkillAsset
	source    string
}

func newPlannerFixture(t *testing.T, state domain.ManagementState, name string) plannerFixture {
	t.Helper()
	base := t.TempDir()
	source := filepath.Join(base, "source", "reviewer")
	writeSkill(t, source, name, "planner fixture", "1.0.0")
	parsed := ParseSkillDirectory(source)
	asset := domain.SkillAsset{
		ID:              "skill-1",
		Name:            name,
		ManagementState: state,
		ContentHash:     parsed.ContentHash,
		Source: domain.SkillSource{
			ID:   "source-1",
			Kind: domain.SkillSourceKindExternal,
			Name: name,
			Path: source,
		},
		PhysicalLocations: []domain.PhysicalLocation{{
			ID:          "location-1",
			Path:        source,
			RealPath:    source,
			EntryType:   domain.EntryTypeDirectory,
			ContentHash: parsed.ContentHash,
		}},
		Bindings: []domain.SkillBinding{},
	}
	manifest := store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion}
	if state == domain.ManagementStateManaged {
		canonical := filepath.Join(base, "shared", "skills", name)
		if err := os.MkdirAll(filepath.Dir(canonical), 0o755); err != nil {
			t.Fatalf("MkdirAll(canonical parent) error = %v", err)
		}
		if err := os.Rename(source, canonical); err != nil {
			t.Fatalf("Rename(source, canonical) error = %v", err)
		}
		source = canonical
		asset.Source.Kind = domain.SkillSourceKindCanonical
		asset.Source.Path = filepath.Dir(canonical)
		asset.PhysicalLocations[0].Path = canonical
		asset.PhysicalLocations[0].RealPath = canonical
		manifest.Skills = []store.ManagedSkill{{
			ID:            asset.ID,
			Name:          name,
			CanonicalPath: canonical,
			ContentHash:   asset.ContentHash,
		}}
	}
	paths := platform.Paths{
		HomeDir:         filepath.Join(base, "home"),
		SharedSkillsDir: filepath.Join(base, "shared", "skills"),
		PlanDir:         filepath.Join(base, "plans"),
	}
	snapshot := ScanSnapshot{
		ID:        "snapshot-1",
		ScannedAt: time.Date(2026, time.July, 15, 11, 59, 0, 0, time.UTC),
		SourceGroups: []SourceGroup{{
			Source: asset.Source,
			Skills: []domain.SkillAsset{asset},
		}},
		Diagnostics: []domain.SkillDiagnostic{},
	}
	return plannerFixture{
		paths:     paths,
		manifest:  manifest,
		planStore: store.NewPlanStore(paths.PlanDir),
		snapshot:  snapshot,
		asset:     asset,
		source:    source,
	}
}

func (fixture plannerFixture) options() PlanOptions {
	return PlanOptions{
		Snapshot:  fixture.snapshot,
		Paths:     fixture.paths,
		Registry:  harness.NewRegistry(),
		Manifest:  fixture.manifest,
		PlanStore: fixture.planStore,
	}
}
