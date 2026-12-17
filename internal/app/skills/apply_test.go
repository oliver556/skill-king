// TC-010, TC-013, TC-015: Skill 冲突拒绝、受管删除边界、Plan 过期/外部修改阻断与失败自动回滚
package skills

import (
	"context"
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

func TestApplyMarketplaceInstallCreatesManagedSkillWithoutBindings(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.marketplaceInstallPlan(t, "reviewer")
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		manifest := fixture.loadManifest(t)
		return Scan(ScanOptions{Paths: fixture.paths, Manifest: manifest}), nil
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded || result.Operation.RolledBack {
		t.Fatalf("operation = %#v", result.Operation)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 1 {
		t.Fatalf("manifest Skills = %#v, want one managed Skill", manifest.Skills)
	}
	if len(manifest.PendingMarketplaceSkills) != 0 {
		t.Fatalf("pending Skills = %#v, want none", manifest.PendingMarketplaceSkills)
	}
	managed := manifest.Skills[0]
	if managed.ID != plan.SkillID || managed.ContentHash != plan.ExpectedContentHash || managed.Marketplace == nil || *managed.Marketplace != *plan.Marketplace {
		t.Fatalf("managed Skill = %#v", managed)
	}
	if len(manifest.Bindings) != 0 {
		t.Fatalf("manifest Bindings = %#v, want none", manifest.Bindings)
	}
	assets := flattenAssets(result.Snapshot)
	if len(assets) != 1 || assets[0].WorkflowState != domain.WorkflowStateInUse || assets[0].ManagementState != domain.ManagementStateManaged || assets[0].AvailabilityState != domain.AvailabilityStateNone {
		t.Fatalf("rescan assets = %#v", assets)
	}
	snapshotPath, err := store.NewSkillSnapshotStore(fixture.paths.SkillSnapshotsDir).Path(plan.ExpectedContentHash)
	if err != nil {
		t.Fatal(err)
	}
	if parsed := ParseSkillDirectory(snapshotPath); parsed.ContentHash != plan.ExpectedContentHash {
		t.Fatalf("snapshot hash = %q", parsed.ContentHash)
	}
	if _, err := os.Stat(plan.SourcePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging Stat() error = %v", err)
	}
}

func TestApplyAdoptsLegacyPendingMarketplaceCandidateWithoutBinding(t *testing.T) {
	fixture := newApplyFixture(t)
	installPlan := fixture.marketplaceInstallPlan(t, "reviewer")
	if err := activateAdoptDirectory(installPlan.SourcePath, installPlan.TargetPath, installPlan.ExpectedContentHash, nil); err != nil {
		t.Fatal(err)
	}
	if installPlan.Marketplace == nil {
		t.Fatal("marketplace identity is nil")
	}
	manifest := store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills:        []store.ManagedSkill{},
		Bindings:      []store.ManagedBinding{},
		PendingMarketplaceSkills: []store.PendingMarketplaceSkill{{
			ID: installPlan.SkillID, Name: "reviewer", Path: installPlan.TargetPath,
			ContentHash: installPlan.ExpectedContentHash, Provenance: installPlan.Provenance,
			Marketplace: *installPlan.Marketplace,
		}},
	}
	if err := store.SaveAssetManifest(fixture.manifestPath, manifest); err != nil {
		t.Fatal(err)
	}
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		return Scan(ScanOptions{Paths: fixture.paths, Manifest: fixture.loadManifest(t)}), nil
	}
	installed := Scan(ScanOptions{Paths: fixture.paths, Manifest: fixture.loadManifest(t)})
	adoptPlan, err := CreatePlan(PlanOptions{
		Snapshot: installed, Paths: fixture.paths, Registry: fixture.options.Registry,
		Manifest: fixture.loadManifest(t), PlanStore: fixture.planStore, Now: fixture.options.Now,
	}, PlanRequest{
		Kind: domain.PlanKindAdopt, SkillID: installPlan.SkillID, ExpectedContentHash: installPlan.ExpectedContentHash,
	})
	if err != nil {
		t.Fatalf("CreatePlan(adopt pending marketplace) error = %v", err)
	}
	if len(adoptPlan.Actions) != 1 || adoptPlan.Actions[0].Kind != "register_marketplace_candidate" || adoptPlan.Marketplace == nil {
		t.Fatalf("adopt Plan = %#v", adoptPlan)
	}
	if _, err := ApplyPlan(context.Background(), fixture.options, adoptPlan.ID); err != nil {
		t.Fatalf("ApplyPlan(adopt pending marketplace) error = %v", err)
	}
	manifest = fixture.loadManifest(t)
	if len(manifest.PendingMarketplaceSkills) != 0 || len(manifest.Bindings) != 0 || len(manifest.Skills) != 1 {
		t.Fatalf("manifest = %#v", manifest)
	}
	managed := manifest.Skills[0]
	if managed.ID != installPlan.SkillID || managed.Marketplace == nil || *managed.Marketplace != *installPlan.Marketplace {
		t.Fatalf("managed Skill = %#v", managed)
	}
}

func TestApplyMarketplaceInstallRollsBackCopyFailure(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.marketplaceInstallPlan(t, "reviewer")
	fixture.options.CopyAdoptDirectory = func(_, _ string) error {
		return errors.New("injected pending copy failure")
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "injected pending copy failure") {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if !result.Operation.RolledBack {
		t.Fatalf("operation = %#v", result.Operation)
	}
	if _, err := os.Stat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canonical Stat() error = %v", err)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 0 || len(manifest.Bindings) != 0 || len(manifest.PendingMarketplaceSkills) != 0 {
		t.Fatalf("manifest after rollback = %#v", manifest)
	}
	snapshotPath, err := store.NewSkillSnapshotStore(fixture.paths.SkillSnapshotsDir).Path(plan.ExpectedContentHash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(snapshotPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("snapshot Stat() error = %v", err)
	}
}

func TestApplyMarketplaceInstallExpiresAndCleansTamperedStagingWithoutRemoteValidator(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.marketplaceInstallPlan(t, "reviewer")
	writeTestFile(t, filepath.Join(plan.SourcePath, "SKILL.md"), "---\nname: reviewer\ndescription: tampered\n---\nchanged\n")

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	stored, loadErr := fixture.planStore.Load(plan.ID)
	if loadErr != nil || stored.Status != domain.PlanStatusExpired {
		t.Fatalf("stored plan = %#v, %v", stored, loadErr)
	}
	if _, statErr := os.Stat(plan.SourcePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("staging Stat() error = %v", statErr)
	}
	if _, statErr := os.Stat(plan.TargetPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("canonical Stat() error = %v", statErr)
	}
}

func TestApplyPlanAdoptsCandidateAndAuditsSuccess(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	rescanCalls := 0
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if _, err := os.Stat(plan.TargetPath); err != nil {
			t.Fatalf("rescan target Stat() error = %v", err)
		}
		return ScanSnapshot{ID: "snapshot-after-adopt"}, nil
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	operation := result.Operation
	if operation.Status != domain.OperationStatusSucceeded || operation.RolledBack {
		t.Fatalf("operation = %#v, want succeeded without rollback", operation)
	}
	if rescanCalls != 1 {
		t.Fatalf("rescan calls = %d, want 1", rescanCalls)
	}

	wantDocument, err := os.ReadFile(filepath.Join(plan.SourcePath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(source) error = %v", err)
	}
	gotDocument, err := os.ReadFile(filepath.Join(plan.TargetPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(target) error = %v", err)
	}
	if !reflect.DeepEqual(gotDocument, wantDocument) {
		t.Fatalf("target document = %q, want %q", gotDocument, wantDocument)
	}

	manifest, err := store.LoadAssetManifestWithPolicy(fixture.manifestPath, manifestPolicy(fixture.paths, nil))
	if err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
	wantSkill := store.ManagedSkill{
		ID:                 plan.SkillID,
		Name:               "reviewer",
		CanonicalPath:      plan.TargetPath,
		ContentHash:        plan.ExpectedContentHash,
		UpstreamState:      domain.SkillUpstreamDetached,
		CustomizationState: domain.SkillCustomizationClean,
	}
	if !reflect.DeepEqual(manifest.Skills, []store.ManagedSkill{wantSkill}) {
		t.Fatalf("manifest.Skills = %#v, want %#v", manifest.Skills, []store.ManagedSkill{wantSkill})
	}

	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusApplied || storedPlan.AppliedAt == nil {
		t.Fatalf("stored plan status = %q, appliedAt = %v", storedPlan.Status, storedPlan.AppliedAt)
	}

	storedOperation, err := fixture.auditStore.GetOperation(context.Background(), operation.ID)
	if err != nil {
		t.Fatalf("AuditStore.GetOperation() error = %v", err)
	}
	if storedOperation.Status != domain.OperationStatusSucceeded || len(storedOperation.Events) < 4 {
		t.Fatalf("stored operation = %#v, want succeeded with audit events", storedOperation)
	}
	if entries, err := os.ReadDir(fixture.paths.SharedSkillsDir); err != nil {
		t.Fatalf("ReadDir(shared skills) error = %v", err)
	} else if len(entries) != 1 || entries[0].Name() != "reviewer" {
		t.Fatalf("shared skills entries = %#v, want only reviewer", entries)
	}
}

func TestApplyPlanRegistersUnmanagedCanonicalDirectoryWithoutCopying(t *testing.T) {
	fixture := newApplyFixture(t)
	target := filepath.Join(fixture.paths.SharedSkillsDir, "reviewer")
	writeSkill(t, target, "reviewer", "Apply fixture", "1.0.0")
	parsed := ParseSkillDirectory(target)
	plan := domain.Plan{
		ID: "plan-register-reviewer", SkillID: "skill-reviewer", Kind: domain.PlanKindAdopt,
		Status: domain.PlanStatusDraft, SnapshotID: "snapshot-1", SourcePath: target, TargetPath: target,
		ExpectedContentHash: parsed.ContentHash, Risks: []string{"registers an existing canonical Skill directory"},
		Conflicts: []domain.PlanConflict{}, CanApply: true,
		CreatedAt: fixture.now.Add(-time.Minute), ExpiresAt: fixture.now.Add(time.Minute),
		Actions: []domain.PlanAction{{
			ID: "action-register-reviewer", Order: 0, Kind: "register_canonical_candidate",
			Description: "Register canonical Skill in managed inventory", SourcePath: target, TargetPath: target,
			ExpectedContentHash: parsed.ContentHash,
		}},
	}
	var err error
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		t.Fatalf("calculatePlanHash() error = %v", err)
	}
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save() error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(register canonical candidate) error = %v", err)
	}
	if got := ParseSkillDirectory(target).ContentHash; got != parsed.ContentHash {
		t.Fatalf("canonical content hash = %q, want unchanged %q", got, parsed.ContentHash)
	}
	manifest, err := store.LoadAssetManifestWithPolicy(fixture.manifestPath, manifestPolicy(fixture.paths, nil))
	if err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
	if len(manifest.Skills) != 1 || manifest.Skills[0].ID != plan.SkillID || manifest.Skills[0].CanonicalPath != target {
		t.Fatalf("manifest.Skills = %#v, want registered canonical Skill", manifest.Skills)
	}
	if len(manifest.Bindings) != 0 {
		t.Fatalf("manifest.Bindings = %#v, want no enabled Harness", manifest.Bindings)
	}
}

func TestApplyPlanEditsManagedSkillAndUpdatesManifest(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	stagingPath, parsed, err := stageEditedSkill(
		fixture.paths.PlanDir,
		managed.CanonicalPath,
		"---\nname: reviewer\ndescription: Edited\n---\nnew body\n",
	)
	if err != nil {
		t.Fatalf("stageEditedSkill() error = %v", err)
	}
	plan := domain.Plan{
		ID:                  "plan-edit-reviewer",
		SkillID:             managed.ID,
		Kind:                domain.PlanKindEdit,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		SourcePath:          stagingPath,
		TargetPath:          managed.CanonicalPath,
		ExpectedContentHash: managed.ContentHash,
		ResultContentHash:   parsed.ContentHash,
		Risks:               []string{"updates canonical Skill"},
		Conflicts:           []domain.PlanConflict{},
		CanApply:            true,
		CreatedAt:           fixture.now.Add(-time.Minute),
		ExpiresAt:           fixture.now.Add(time.Minute),
		Actions: []domain.PlanAction{{
			ID:                  "action-edit-reviewer",
			Order:               0,
			Kind:                "replace_directory",
			SourcePath:          stagingPath,
			TargetPath:          managed.CanonicalPath,
			ExpectedContentHash: managed.ContentHash,
		}},
	}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save() error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(edit) error = %v", err)
	}
	document, err := os.ReadFile(filepath.Join(managed.CanonicalPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(SKILL.md) error = %v", err)
	}
	if !strings.Contains(string(document), "new body") {
		t.Fatalf("document = %q, want edited body", document)
	}
	got := fixture.loadManifest(t).Skills[0]
	if got.ContentHash != parsed.ContentHash || got.CustomizationState != domain.SkillCustomizationModified {
		t.Fatalf("managed Skill = %#v, want edited hash and modified state", got)
	}
}

func TestApplyPlanCopiesPluginComponentAsIndependentSkill(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	plan.ID = "plan-copy-reviewer"
	plan.Kind = domain.PlanKindCopy
	plan.OriginPluginID = "plugin-one"
	plan.Provenance = domain.SkillProvenance{
		Kind: domain.ProvenanceKindPlugin, RepositoryID: "github:acme/plugin",
		RepositoryLabel: "acme/plugin", RepositoryURL: "https://github.com/acme/plugin",
		Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
	}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save(copy) error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(copy) error = %v", err)
	}
	parsed := ParseSkillDirectory(plan.TargetPath)
	if parsed.ContentHash != plan.ExpectedContentHash {
		t.Fatalf("copied hash = %q, want %q", parsed.ContentHash, plan.ExpectedContentHash)
	}
	managed := fixture.loadManifest(t).Skills
	if len(managed) != 1 || managed[0].ID != plan.SkillID || managed[0].CanonicalPath != plan.TargetPath ||
		managed[0].OriginPluginID != "plugin-one" || managed[0].UpstreamState != domain.SkillUpstreamDetached ||
		managed[0].Provenance == nil || managed[0].Provenance.RepositoryID != "github:acme/plugin" {
		t.Fatalf("manifest Skills = %#v, want independent copied Skill", managed)
	}
}

func TestApplyPlanUpdatesCanonicalSkillAndAdvancesBaseSnapshot(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	provenance := domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
	manifest := fixture.loadManifest(t)
	manifest.Skills[0].Provenance = &provenance
	manifest.Skills[0].UpstreamState = domain.SkillUpstreamTracked
	manifest.Skills[0].CustomizationState = domain.SkillCustomizationModified
	fixture.saveManifest(t, manifest)
	if err := os.MkdirAll(fixture.paths.PlanDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(PlanDir) error = %v", err)
	}
	incomingPath, err := os.MkdirTemp(fixture.paths.PlanDir, ".incoming-")
	if err != nil {
		t.Fatalf("MkdirTemp(incoming) error = %v", err)
	}
	stagingPath, err := os.MkdirTemp(fixture.paths.PlanDir, ".update-")
	if err != nil {
		t.Fatalf("MkdirTemp(update) error = %v", err)
	}
	writeTestFile(t, filepath.Join(incomingPath, "SKILL.md"), "---\nname: reviewer\ndescription: Upstream v2\n---\nincoming\n")
	writeTestFile(t, filepath.Join(stagingPath, "SKILL.md"), "---\nname: reviewer\ndescription: Merged v2\n---\nmerged\n")
	incoming := ParseSkillDirectory(incomingPath)
	result := ParseSkillDirectory(stagingPath)
	plan := domain.Plan{
		ID:                  "plan-update-reviewer",
		SkillID:             managed.ID,
		Kind:                domain.PlanKindUpdate,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		SourcePath:          stagingPath,
		TargetPath:          managed.CanonicalPath,
		ExpectedContentHash: managed.ContentHash,
		ResultContentHash:   result.ContentHash,
		IncomingPath:        incomingPath,
		IncomingContentHash: incoming.ContentHash,
		TargetRevision:      "revision-v2",
		UpdateStrategy:      domain.SkillUpdateMerge,
		Risks:               []string{"updates canonical Skill"},
		Conflicts:           []domain.PlanConflict{},
		CanApply:            true,
		CreatedAt:           fixture.now.Add(-time.Minute),
		ExpiresAt:           fixture.now.Add(time.Minute),
		Actions: []domain.PlanAction{{
			ID:                  "action-update-reviewer",
			Order:               0,
			Kind:                "replace_directory",
			SourcePath:          stagingPath,
			TargetPath:          managed.CanonicalPath,
			ExpectedContentHash: managed.ContentHash,
		}},
	}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save(update) error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(update) error = %v", err)
	}
	got := fixture.loadManifest(t).Skills[0]
	if got.ContentHash != result.ContentHash || got.BaseContentHash != incoming.ContentHash ||
		got.UpstreamRevision != "revision-v2" || got.UpstreamState != domain.SkillUpstreamTracked ||
		got.CustomizationState != domain.SkillCustomizationModified {
		t.Fatalf("managed Skill = %#v, want merged v2 lifecycle", got)
	}
	snapshotPath, err := store.NewSkillSnapshotStore(fixture.paths.SkillSnapshotsDir).Path(incoming.ContentHash)
	if err != nil {
		t.Fatalf("Path(incoming snapshot) error = %v", err)
	}
	if parsed := ParseSkillDirectory(snapshotPath); parsed.ContentHash != incoming.ContentHash {
		t.Fatalf("snapshot hash = %q, want %q", parsed.ContentHash, incoming.ContentHash)
	}
}

func TestApplyPlanReconnectsDetachedSkillAndRestoresTrackedCleanState(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	provenance := domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
	manifest := fixture.loadManifest(t)
	manifest.Skills[0].Provenance = &provenance
	manifest.Skills[0].UpstreamState = domain.SkillUpstreamDetached
	manifest.Skills[0].CustomizationState = domain.SkillCustomizationModified
	fixture.saveManifest(t, manifest)
	if err := os.MkdirAll(fixture.paths.PlanDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(PlanDir) error = %v", err)
	}
	incomingPath, err := os.MkdirTemp(fixture.paths.PlanDir, ".incoming-")
	if err != nil {
		t.Fatalf("MkdirTemp(incoming) error = %v", err)
	}
	stagingPath, err := os.MkdirTemp(fixture.paths.PlanDir, ".update-")
	if err != nil {
		t.Fatalf("MkdirTemp(update) error = %v", err)
	}
	if err := copyApplyDirectoryContents(managed.CanonicalPath, incomingPath); err != nil {
		t.Fatalf("copy incoming error = %v", err)
	}
	if err := copyApplyDirectoryContents(managed.CanonicalPath, stagingPath); err != nil {
		t.Fatalf("copy staging error = %v", err)
	}
	plan := domain.Plan{
		ID: "plan-reconnect-reviewer", SkillID: managed.ID, Kind: domain.PlanKindUpdate,
		Status: domain.PlanStatusDraft, SnapshotID: "snapshot-1", SourcePath: stagingPath,
		TargetPath: managed.CanonicalPath, ExpectedContentHash: managed.ContentHash,
		ResultContentHash: managed.ContentHash, IncomingPath: incomingPath,
		IncomingContentHash: managed.ContentHash, TargetRevision: "revision-latest",
		UpdateStrategy: domain.SkillUpdateStrategy("reconnect_upstream"), Risks: []string{"overwrites local content"},
		Conflicts: []domain.PlanConflict{}, CanApply: true,
		CreatedAt: fixture.now.Add(-time.Minute), ExpiresAt: fixture.now.Add(time.Minute),
		Actions: []domain.PlanAction{{ID: "action-reconnect-reviewer", Order: 0, Kind: "replace_directory", SourcePath: stagingPath, TargetPath: managed.CanonicalPath, ExpectedContentHash: managed.ContentHash}},
	}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save(reconnect) error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(reconnect) error = %v", err)
	}
	got := fixture.loadManifest(t).Skills[0]
	if got.UpstreamState != domain.SkillUpstreamTracked || got.CustomizationState != domain.SkillCustomizationClean ||
		got.BaseContentHash != managed.ContentHash || got.UpstreamRevision != "revision-latest" {
		t.Fatalf("managed Skill = %#v, want tracked clean reconnect", got)
	}
}

func TestApplyPlanDetachPreservesCustomizationState(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	provenance := domain.SkillProvenance{Kind: domain.ProvenanceKindGit, RepositoryID: "git:test", RepositoryURL: "/repo", Revision: "main", SourcePath: "skills/reviewer"}
	manifest := fixture.loadManifest(t)
	manifest.Skills[0].Provenance = &provenance
	manifest.Skills[0].UpstreamState = domain.SkillUpstreamTracked
	manifest.Skills[0].CustomizationState = domain.SkillCustomizationClean
	manifest.Skills[0].BaseContentHash = managed.ContentHash
	fixture.saveManifest(t, manifest)
	plan := domain.Plan{
		ID: "plan-detach-reviewer", SkillID: managed.ID, Kind: domain.PlanKindUpdate,
		Status: domain.PlanStatusDraft, SnapshotID: "snapshot-1",
		SourcePath: managed.CanonicalPath, TargetPath: managed.CanonicalPath,
		ExpectedContentHash: managed.ContentHash, ResultContentHash: managed.ContentHash,
		UpdateStrategy: domain.SkillUpdateKeepLocalDetach, Risks: []string{"stops upstream tracking"},
		Conflicts: []domain.PlanConflict{}, CanApply: true,
		CreatedAt: fixture.now.Add(-time.Minute), ExpiresAt: fixture.now.Add(time.Minute),
		Actions: []domain.PlanAction{{ID: "action-detach-reviewer", Order: 0, Kind: "detach_upstream", SourcePath: managed.CanonicalPath, TargetPath: managed.CanonicalPath, ExpectedContentHash: managed.ContentHash}},
	}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save(detach) error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(detach) error = %v", err)
	}
	got := fixture.loadManifest(t).Skills[0]
	if got.UpstreamState != domain.SkillUpstreamDetached || got.CustomizationState != domain.SkillCustomizationClean {
		t.Fatalf("managed Skill = %#v, want detached with preserved clean state", got)
	}
}

func TestApplyPlanPersistsPinnedProvenanceAndManagedScanUsesManifestEvidence(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	repositoryRoot := filepath.Dir(plan.SourcePath)
	writeGitRepositoryMetadata(t, repositoryRoot, "https://github.com/acme/skills.git", "main")
	parsed := ParseSkillDirectory(plan.SourcePath)
	provenance, diagnostics := ResolveSkillProvenance(
		ProvenanceOptions{HomeDir: fixture.paths.HomeDir},
		plan.SourcePath,
		parsed,
	)
	if len(diagnostics) != 0 || provenance.RepositoryID == "" {
		t.Fatalf("ResolveSkillProvenance() = %#v, diagnostics %#v", provenance, diagnostics)
	}
	plan.Provenance = provenance
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 1 || manifest.Skills[0].Provenance == nil {
		t.Fatalf("manifest.Skills = %#v, want persisted provenance", manifest.Skills)
	}
	if !reflect.DeepEqual(*manifest.Skills[0].Provenance, plan.Provenance) {
		t.Fatalf("manifest provenance = %#v, want %#v", *manifest.Skills[0].Provenance, plan.Provenance)
	}

	if err := os.RemoveAll(filepath.Join(repositoryRoot, ".git")); err != nil {
		t.Fatalf("RemoveAll(source metadata) error = %v", err)
	}
	snapshot := Scan(ScanOptions{Paths: fixture.paths, Manifest: manifest})
	managed := assetByID(t, snapshot, plan.SkillID)
	want := plan.Provenance
	want.EvidenceKind = domain.SourceEvidenceSkillKingManifest
	if !reflect.DeepEqual(managed.Provenance, want) {
		t.Fatalf("managed provenance = %#v, want %#v", managed.Provenance, want)
	}
}

func TestValidateApplySourceFreshAcceptsDisplayOnlyCatalogMatch(t *testing.T) {
	sourcePath := filepath.Join(t.TempDir(), "reviewer")
	writeTestFile(t, filepath.Join(sourcePath, "SKILL.md"), "---\nname: reviewer\n---\n")
	parsed := ParseSkillDirectory(sourcePath)
	plan := domain.Plan{
		Kind: domain.PlanKindAdopt, SourcePath: sourcePath, ExpectedContentHash: parsed.ContentHash,
		Provenance: domain.SkillProvenance{
			Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/skills",
			RepositoryLabel: "acme/skills", RepositoryURL: "https://github.com/acme/skills",
			Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
			SourceURL:    "https://github.com/acme/skills/tree/" + strings.Repeat("a", 40) + "/skills/reviewer",
			EvidenceKind: domain.SourceEvidenceCatalogMatch,
		},
	}

	if err := validateApplySourceFresh(ApplyOptions{Paths: platform.Paths{HomeDir: t.TempDir()}}, plan); err != nil {
		t.Fatalf("validateApplySourceFresh() error = %v", err)
	}
}

func TestApplyPlanPersistsCatalogMatchAsDetachedProvenance(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	plan.Provenance = domain.SkillProvenance{
		Kind: domain.ProvenanceKindGitHub, RepositoryID: "github:acme/skills",
		RepositoryLabel: "acme/skills", RepositoryURL: "https://github.com/acme/skills",
		Revision: strings.Repeat("a", 40), SourcePath: "skills/reviewer",
		SourceURL:    "https://github.com/acme/skills/tree/" + strings.Repeat("a", 40) + "/skills/reviewer",
		EvidenceKind: domain.SourceEvidenceCatalogMatch,
	}
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(catalog match) error = %v", err)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 1 || manifest.Skills[0].Provenance == nil {
		t.Fatalf("manifest Skills = %#v", manifest.Skills)
	}
	managed := manifest.Skills[0]
	if managed.UpstreamState != domain.SkillUpstreamDetached ||
		managed.Provenance.RepositoryID != "github:acme/skills" ||
		managed.Provenance.EvidenceKind != domain.SourceEvidenceCatalogMatch ||
		managed.Provenance.Revision != strings.Repeat("a", 40) ||
		managed.Provenance.SourcePath != "skills/reviewer" {
		t.Fatalf("managed Skill = %#v", managed)
	}
}

func TestApplyPlanRejectsPinnedProvenanceChangeWithoutMutation(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	repositoryRoot := filepath.Dir(plan.SourcePath)
	writeGitRepositoryMetadata(t, repositoryRoot, "https://github.com/acme/skills.git", "main")
	parsed := ParseSkillDirectory(plan.SourcePath)
	provenance, diagnostics := ResolveSkillProvenance(
		ProvenanceOptions{HomeDir: fixture.paths.HomeDir},
		plan.SourcePath,
		parsed,
	)
	if len(diagnostics) != 0 || provenance.RepositoryID == "" {
		t.Fatalf("ResolveSkillProvenance() = %#v, diagnostics %#v", provenance, diagnostics)
	}
	plan.Provenance = provenance
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	headPath := filepath.Join(repositoryRoot, ".git", "HEAD")
	if err := os.WriteFile(headPath, []byte("ref: refs/heads/next\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(HEAD) error = %v", err)
	}
	wantHead, err := os.ReadFile(headPath)
	if err != nil {
		t.Fatalf("ReadFile(HEAD) error = %v", err)
	}
	wantSource, err := os.ReadFile(filepath.Join(plan.SourcePath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(source) error = %v", err)
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan(changed provenance) error = %v, want ErrApplySourceStale", err)
	}
	if result.Operation.ID != "" {
		t.Fatalf("operation = %#v, want no operation", result.Operation)
	}
	if _, err := os.Lstat(fixture.manifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(filepath.Join(fixture.paths.DataDir, "runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock directory Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("target Lstat() error = %v, want not exist", err)
	}
	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusExpired {
		t.Fatalf("stored plan status = %q, want expired", storedPlan.Status)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 0 {
		t.Fatalf("operations = %#v, want no audit writes", operations)
	}
	gotHead, err := os.ReadFile(headPath)
	if err != nil {
		t.Fatalf("ReadFile(HEAD after apply) error = %v", err)
	}
	if !reflect.DeepEqual(gotHead, wantHead) {
		t.Fatalf("external metadata changed = %q, want %q", gotHead, wantHead)
	}
	gotSource, err := os.ReadFile(filepath.Join(plan.SourcePath, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(source after apply) error = %v", err)
	}
	if !reflect.DeepEqual(gotSource, wantSource) {
		t.Fatal("source changed after stale provenance rejection")
	}
}

func TestApplyPlanExpiresWhenProvenanceChangesAfterLock(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	repositoryRoot := filepath.Dir(plan.SourcePath)
	writeGitRepositoryMetadata(t, repositoryRoot, "https://github.com/acme/skills.git", "main")
	parsed := ParseSkillDirectory(plan.SourcePath)
	provenance, diagnostics := ResolveSkillProvenance(
		ProvenanceOptions{HomeDir: fixture.paths.HomeDir},
		plan.SourcePath,
		parsed,
	)
	if len(diagnostics) != 0 || provenance.RepositoryID == "" {
		t.Fatalf("ResolveSkillProvenance() = %#v, diagnostics %#v", provenance, diagnostics)
	}
	plan.Provenance = provenance
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	lockPath := filepath.Join(fixture.paths.DataDir, "runtime", "apply.lock")
	headPath := filepath.Join(repositoryRoot, ".git", "HEAD")
	nowCalls := 0
	changedAfterLock := false
	fixture.options.Now = func() time.Time {
		nowCalls++
		if nowCalls == 3 {
			if _, err := os.Stat(lockPath); err != nil {
				t.Fatalf("lock-window hook Stat(lock) error = %v", err)
			}
			if err := os.WriteFile(headPath, []byte("ref: refs/heads/next\n"), 0o644); err != nil {
				t.Fatalf("lock-window hook WriteFile(HEAD) error = %v", err)
			}
			changedAfterLock = true
		}
		return fixture.now
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan(lock-window stale) error = %v, want ErrApplySourceStale", err)
	}
	if !changedAfterLock || result.Operation.ID == "" {
		t.Fatalf("lock-window hook = %t, operation = %#v", changedAfterLock, result.Operation)
	}
	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusExpired {
		t.Fatalf("stored plan status = %q, want expired", storedPlan.Status)
	}
	if _, err := os.Lstat(lockPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock Lstat() error = %v, want released", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("target Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(fixture.manifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest Lstat() error = %v, want not exist", err)
	}
}

func TestManagedScanLegacyManifestProvenanceIgnoresExternalManagerErrors(t *testing.T) {
	home := t.TempDir()
	managerRoot := filepath.Join(home, "Library", "Application Support", "skill-manager")
	sharedRoot := filepath.Join(managerRoot, "shared")
	canonicalPath := filepath.Join(sharedRoot, "reviewer")
	writeSkill(t, canonicalPath, "reviewer", "legacy managed", "1.0.0")
	parsed := ParseSkillDirectory(canonicalPath)
	manifestPath := filepath.Join(managerRoot, "manifest.json")
	writeProvenanceTestFile(t, manifestPath, "not-json")

	snapshot := Scan(ScanOptions{
		Paths: platform.Paths{HomeDir: home, SharedSkillsDir: sharedRoot},
		Manifest: store.AssetManifest{
			SchemaVersion: store.AssetManifestSchemaVersion,
			Skills: []store.ManagedSkill{{
				ID:            "managed-1",
				Name:          "reviewer",
				CanonicalPath: canonicalPath,
				ContentHash:   parsed.ContentHash,
			}},
		},
	})

	managed := assetByID(t, snapshot, "managed-1")
	if managed.ManagementState != domain.ManagementStateManaged ||
		managed.Provenance.Kind != domain.ProvenanceKindLocalUnknown ||
		managed.Provenance.EvidenceKind != domain.SourceEvidenceSkillKingManifest {
		t.Fatalf("managed asset = %#v", managed)
	}
	for _, diagnostic := range snapshot.Diagnostics {
		if diagnostic.Code == "source_evidence_unreadable" {
			t.Fatalf("managed scan consulted external manager: %#v", diagnostic)
		}
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("ReadFile(manager manifest) error = %v", err)
	}
	if string(data) != "not-json" {
		t.Fatalf("manager manifest = %q, want unchanged", data)
	}
}

func TestPinnedProvenanceMatchesRepositoryRevisionAndSourcePath(t *testing.T) {
	pinned := domain.SkillProvenance{
		RepositoryID: "github:acme/skills",
		Revision:     "main",
		SourcePath:   "skills/reviewer",
	}
	for _, field := range []string{"repository", "revision", "source path"} {
		t.Run(field, func(t *testing.T) {
			current := pinned
			switch field {
			case "repository":
				current.RepositoryID = "github:other/skills"
			case "revision":
				current.Revision = "next"
			case "source path":
				current.SourcePath = "skills/other"
			}
			if pinnedProvenanceMatches(pinned, current) {
				t.Fatalf("pinnedProvenanceMatches() = true after %s changed", field)
			}
		})
	}
	equivalent := pinned
	equivalent.RepositoryID = "GitHub:ACME/Skills"
	equivalent.SourcePath = `skills\reviewer\.`
	if !pinnedProvenanceMatches(pinned, equivalent) {
		t.Fatalf("pinnedProvenanceMatches() = false for equivalent provenance: %#v", equivalent)
	}
}

func TestApplyPlanAdoptsUserHarnessCandidateAndReplacesSourceWithOwnedSymlink(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.takeoverAdoptPlan(t, "reviewer")

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(user takeover) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded || result.Operation.RolledBack {
		t.Fatalf("operation = %#v, want succeeded without rollback", result.Operation)
	}
	assertSymlinkTo(t, plan.SourcePath, plan.TargetPath)
	if parsed := ParseSkillDirectory(plan.TargetPath); parsed.ContentHash != plan.ExpectedContentHash {
		t.Fatalf("canonical hash = %q, want %q", parsed.ContentHash, plan.ExpectedContentHash)
	}

	manifest := fixture.loadManifestUnchecked(t)
	if len(manifest.Skills) != 1 || len(manifest.Bindings) != 1 {
		t.Fatalf("manifest = %#v, want one managed Skill and one binding", manifest)
	}
	wantBinding := store.ManagedBinding{
		Harness:    domain.HarnessCodex,
		Scope:      domain.ScopeUser,
		Path:       plan.SourcePath,
		SourcePath: plan.TargetPath,
	}
	if !reflect.DeepEqual(manifest.Bindings[0], wantBinding) {
		t.Fatalf("manifest binding = %#v, want %#v", manifest.Bindings[0], wantBinding)
	}
}

func TestApplyPlanAdoptsCandidateBehindExistingHarnessSymlink(t *testing.T) {
	fixture := newApplyFixture(t)
	plan, userLink := fixture.symlinkTakeoverAdoptPlan(t, "reviewer")

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(existing symlink takeover) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded || result.Operation.RolledBack {
		t.Fatalf("operation = %#v, want succeeded without rollback", result.Operation)
	}
	assertSymlinkTo(t, userLink, plan.TargetPath)
	if parsed := ParseSkillDirectory(plan.SourcePath); parsed.ContentHash != plan.ExpectedContentHash {
		t.Fatalf("external source hash = %q, want unchanged %q", parsed.ContentHash, plan.ExpectedContentHash)
	}
	manifest := fixture.loadManifestUnchecked(t)
	if len(manifest.Bindings) != 1 || manifest.Bindings[0].Path != userLink || manifest.Bindings[0].SourcePath != plan.TargetPath {
		t.Fatalf("manifest bindings = %#v, want migrated user link", manifest.Bindings)
	}
}

func TestApplyPlanUserHarnessTakeoverRestoresOriginalDirectoryOnFailure(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.takeoverAdoptPlan(t, "reviewer")
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		return ScanSnapshot{}, errors.New("injected rescan failure")
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "injected rescan failure") {
		t.Fatalf("ApplyPlan(user takeover rollback) error = %v, want injected failure", err)
	}
	if !result.Operation.RolledBack {
		t.Fatalf("operation = %#v, want rollback", result.Operation)
	}
	info, err := os.Lstat(plan.SourcePath)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("restored source info = %v, error = %v, want real directory", info, err)
	}
	if parsed := ParseSkillDirectory(plan.SourcePath); parsed.ContentHash != plan.ExpectedContentHash {
		t.Fatalf("restored source hash = %q, want %q", parsed.ContentHash, plan.ExpectedContentHash)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canonical target Lstat() error = %v, want removed by rollback", err)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 0 || len(manifest.Bindings) != 0 {
		t.Fatalf("rolled-back manifest = %#v, want empty", manifest)
	}
}

func TestApplyPlanUserHarnessTakeoverRollsBackWhenManagedSymlinkDisappears(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.takeoverAdoptPlan(t, "reviewer")
	rescanCalls := 0
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if rescanCalls == 1 {
			if err := os.Remove(plan.SourcePath); err != nil {
				return ScanSnapshot{}, err
			}
		}
		return ScanSnapshot{}, nil
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplyPostcondition) {
		t.Fatalf("ApplyPlan(missing takeover symlink) error = %v, want ErrApplyPostcondition", err)
	}
	if !result.Operation.RolledBack {
		t.Fatalf("operation = %#v, want rollback", result.Operation)
	}
	info, err := os.Lstat(plan.SourcePath)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("restored source info = %v, error = %v, want real directory", info, err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canonical target Lstat() error = %v, want removed by rollback", err)
	}
}

func TestApplyExecutorImplementsServicePlanExecutor(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	executor := NewApplyExecutor(fixture.options)
	var _ PlanExecutor = executor

	result, err := executor.Apply(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("ApplyExecutor.Apply() error = %v", err)
	}
	if result.Operation.PlanID != plan.ID || result.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("ApplyExecutor.Apply() result = %#v", result)
	}
}

func TestApplyPlanBindsCanonicalSkillAndUpdatesManifest(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "create_symlink")

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(bind) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("operation status = %q, want succeeded", result.Operation.Status)
	}
	assertSymlinkTo(t, plan.TargetPath, managed.CanonicalPath)

	manifest := fixture.loadManifestUnchecked(t)
	wantBinding := store.ManagedBinding{
		Harness:    plan.Harness,
		Scope:      plan.Scope,
		Path:       plan.TargetPath,
		SourcePath: managed.CanonicalPath,
	}
	if !reflect.DeepEqual(manifest.Bindings, []store.ManagedBinding{wantBinding}) {
		t.Fatalf("manifest.Bindings = %#v, want %#v", manifest.Bindings, []store.ManagedBinding{wantBinding})
	}
}

func TestApplyPlanBindIsIdempotentForOwnedSameSourceSymlink(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "ensure_symlink")
	manifest := fixture.loadManifest(t)
	manifest.Bindings = []store.ManagedBinding{{
		Harness:    plan.Harness,
		Scope:      plan.Scope,
		Path:       plan.TargetPath,
		SourcePath: managed.CanonicalPath,
	}}
	fixture.saveManifest(t, manifest)
	if err := os.MkdirAll(filepath.Dir(plan.TargetPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(binding root) error = %v", err)
	}
	if err := os.Symlink(managed.CanonicalPath, plan.TargetPath); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	if _, err := ApplyPlan(context.Background(), fixture.options, plan.ID); err != nil {
		t.Fatalf("ApplyPlan(idempotent bind) error = %v", err)
	}
	assertSymlinkTo(t, plan.TargetPath, managed.CanonicalPath)
	got := fixture.loadManifestUnchecked(t)
	if len(got.Bindings) != 1 || !reflect.DeepEqual(got.Bindings[0], manifest.Bindings[0]) {
		t.Fatalf("manifest.Bindings = %#v, want one unchanged binding", got.Bindings)
	}
}

func TestApplyPlanBindRejectsUnsafeCurrentTargets(t *testing.T) {
	tests := []struct {
		name   string
		create func(*testing.T, string, string)
	}{
		{
			name: "real directory",
			create: func(t *testing.T, target, _ string) {
				t.Helper()
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatalf("MkdirAll(target) error = %v", err)
				}
			},
		},
		{
			name: "foreign symlink",
			create: func(t *testing.T, target, root string) {
				t.Helper()
				foreign := filepath.Join(root, "foreign")
				if err := os.MkdirAll(foreign, 0o755); err != nil {
					t.Fatalf("MkdirAll(foreign) error = %v", err)
				}
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatalf("MkdirAll(target parent) error = %v", err)
				}
				if err := os.Symlink(foreign, target); err != nil {
					t.Fatalf("Symlink(foreign) error = %v", err)
				}
			},
		},
		{
			name: "broken symlink",
			create: func(t *testing.T, target, root string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatalf("MkdirAll(target parent) error = %v", err)
				}
				if err := os.Symlink(filepath.Join(root, "missing"), target); err != nil {
					t.Fatalf("Symlink(broken) error = %v", err)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newApplyFixture(t)
			managed := fixture.managedSkill(t, "reviewer")
			plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "create_symlink")
			test.create(t, plan.TargetPath, fixture.root)

			_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
			if !errors.Is(err, ErrApplyTargetConflict) {
				t.Fatalf("ApplyPlan(bind conflict) error = %v, want ErrApplyTargetConflict", err)
			}
			if len(fixture.loadManifest(t).Bindings) != 0 {
				t.Fatal("conflicting bind changed manifest")
			}
		})
	}
}

func TestApplyPlanBindRejectsTargetOutsideRegistryDirectRoot(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "create_symlink")
	plan.TargetPath = filepath.Join(fixture.paths.HomeDir, ".claude", "skills", managed.Name)
	plan.Actions[0].TargetPath = plan.TargetPath
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrUnsafeApplyPlan) {
		t.Fatalf("ApplyPlan(unsafe bind target) error = %v, want ErrUnsafeApplyPlan", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unsafe target Lstat() error = %v, want not exist", err)
	}
}

func TestApplyPlanBindPassesStrictRescanWithSymlinkManifest(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "create_symlink")
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		_, err := store.LoadAssetManifestWithPolicy(
			fixture.manifestPath,
			manifestPolicy(fixture.paths, nil),
		)
		return ScanSnapshot{}, err
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(strict rescan) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("operation status = %q, want succeeded", result.Operation.Status)
	}
	if resolved, err := filepath.EvalSymlinks(plan.TargetPath); err != nil || canonicalPath(resolved) != canonicalPath(plan.SourcePath) {
		t.Fatalf("binding target = %q, error = %v, want %q", resolved, err, plan.SourcePath)
	}
	if bindings := fixture.loadManifest(t).Bindings; len(bindings) != 1 {
		t.Fatalf("manifest bindings = %#v, want one", bindings)
	}
}

func TestApplyPlanRejectsExpiredPlanWithCASStatusUpdate(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	plan.ExpiresAt = fixture.now
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrPlanExpired) {
		t.Fatalf("ApplyPlan(expired) error = %v, want ErrPlanExpired", err)
	}
	stored, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if stored.Status != domain.PlanStatusExpired {
		t.Fatalf("expired plan status = %q, want expired", stored.Status)
	}
}

func TestApplyPlanMarksPlanExpiredWhenItExpiresAfterLockAcquisition(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	calls := 0
	fixture.options.Now = func() time.Time {
		calls++
		if calls >= 4 {
			return plan.ExpiresAt
		}
		return fixture.now
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrPlanExpired) {
		t.Fatalf("ApplyPlan(expired after lock) error = %v, want ErrPlanExpired", err)
	}
	stored, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if stored.Status != domain.PlanStatusExpired {
		t.Fatalf("plan status = %q, want expired", stored.Status)
	}
}

func TestApplyPlanValidatesPendingCanApplyAndPlanHash(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(domain.Plan) domain.Plan
		wantErr error
	}{
		{
			name: "not pending",
			mutate: func(plan domain.Plan) domain.Plan {
				plan.Status = domain.PlanStatusApplied
				return plan
			},
			wantErr: ErrPlanNotPending,
		},
		{
			name: "cannot apply",
			mutate: func(plan domain.Plan) domain.Plan {
				plan.CanApply = false
				plan.Conflicts = []domain.PlanConflict{{Code: "conflict", Path: plan.TargetPath}}
				return plan
			},
			wantErr: ErrPlanCannotApply,
		},
		{
			name: "hash mismatch",
			mutate: func(plan domain.Plan) domain.Plan {
				plan.TargetPath += "-tampered"
				plan.Actions[0].TargetPath = plan.TargetPath
				return plan
			},
			wantErr: ErrPlanHashMismatch,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newApplyFixture(t)
			plan := fixture.adoptPlan(t, "reviewer")
			plan = test.mutate(plan)
			if test.wantErr != ErrPlanHashMismatch {
				plan.PlanHash = fixture.planHash(t, plan)
			}
			fixture.replacePlan(t, plan)

			_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ApplyPlan() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestApplyPlanRejectsStaleSourceWithoutAuditOrLock(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	if err := os.WriteFile(filepath.Join(plan.SourcePath, "extra.txt"), []byte("changed"), 0o644); err != nil {
		t.Fatalf("WriteFile(extra.txt) error = %v", err)
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan(stale) error = %v, want ErrApplySourceStale", err)
	}
	if result.Operation.ID != "" {
		t.Fatalf("operation = %#v, want no operation", result.Operation)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale target Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(fixture.manifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(filepath.Join(fixture.paths.DataDir, "runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock directory Lstat() error = %v, want not exist", err)
	}
	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusExpired {
		t.Fatalf("stale plan status = %q, want expired", storedPlan.Status)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 0 {
		t.Fatalf("operations = %#v, want no audit writes", operations)
	}
}

func TestApplyPlanAdoptRejectsSourceChangedAfterInitialValidation(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	fixture.options.CopyAdoptDirectory = func(sourcePath, targetPath string) error {
		if err := os.WriteFile(filepath.Join(sourcePath, "changed.txt"), []byte("changed after validation"), 0o644); err != nil {
			return err
		}
		return copyApplyDirectoryContents(sourcePath, targetPath)
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan(source changed during adopt) error = %v, want ErrApplySourceStale", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("changed adopt target Lstat() error = %v, want not exist", err)
	}
	if skills := fixture.loadManifest(t).Skills; len(skills) != 0 {
		t.Fatalf("manifest skills = %#v, want empty", skills)
	}
}

func TestApplyPlanRejectsManifestPathTamperingAfterLock(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	outside := filepath.Join(fixture.root, "outside", "unsafe")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("MkdirAll(outside) error = %v", err)
	}
	if err := store.SaveAssetManifest(fixture.manifestPath, store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "skill-unsafe",
			Name:          "unsafe",
			CanonicalPath: outside,
			ContentHash:   "sha256:unsafe",
		}},
		Bindings: []store.ManagedBinding{},
	}); err != nil {
		t.Fatalf("SaveAssetManifest(tampered) error = %v", err)
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "canonical path must be a child of shared skills root") {
		t.Fatalf("ApplyPlan(tampered manifest) error = %v, want policy rejection", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("tampered manifest target Lstat() error = %v, want not exist", err)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 1 {
		t.Fatalf("tampered manifest operations = %#v, want one", operations)
	}
	for _, event := range operations[0].Events {
		if event.Kind == "backup" || event.Kind == "adopt" {
			t.Fatalf("tampered manifest events = %#v, policy rejection happened after mutation started", operations[0].Events)
		}
	}
}

func TestApplyPlanCancellationStillCompletesRollbackAudit(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	ctx, cancel := context.WithCancel(context.Background())
	rescanCalls := 0
	fixture.options.Rescan = func(rescanCtx context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if rescanCalls == 1 {
			cancel()
			return ScanSnapshot{}, context.Canceled
		}
		if err := rescanCtx.Err(); err != nil {
			return ScanSnapshot{}, fmt.Errorf("rollback rescan inherited cancellation: %w", err)
		}
		deadline, ok := rescanCtx.Deadline()
		if !ok || time.Until(deadline) > 10*time.Second {
			return ScanSnapshot{}, errors.New("rollback rescan context has no short deadline")
		}
		return ScanSnapshot{ID: "snapshot-after-canceled-rollback"}, nil
	}

	_, err := ApplyPlan(ctx, fixture.options, plan.ID)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ApplyPlan(canceled) error = %v, want context.Canceled", err)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled target Lstat() error = %v, want rolled back", err)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 1 || operations[0].Status == domain.OperationStatusRunning ||
		operations[0].CompletedAt == nil || !operations[0].RolledBack {
		t.Fatalf("canceled operation = %#v, want completed rolled-back failure", operations)
	}
}

func TestApplyPlanAdoptRejectsPostRescanCanonicalHashMismatch(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	rescanCalls := 0
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if rescanCalls == 1 {
			if err := os.WriteFile(filepath.Join(plan.TargetPath, "changed.txt"), []byte("changed during rescan"), 0o644); err != nil {
				return ScanSnapshot{}, err
			}
		}
		return ScanSnapshot{}, nil
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "postcondition") {
		t.Fatalf("ApplyPlan(adopt postcondition) error = %v, want postcondition failure", err)
	}
}

func TestApplyPlanBindRejectsPostRescanDrift(t *testing.T) {
	tests := []struct {
		name     string
		sabotage func(*testing.T, *applyFixture, domain.Plan, store.ManagedSkill)
	}{
		{
			name: "target symlink missing",
			sabotage: func(t *testing.T, _ *applyFixture, plan domain.Plan, _ store.ManagedSkill) {
				t.Helper()
				if err := os.Remove(plan.TargetPath); err != nil {
					t.Fatalf("Remove(binding) error = %v", err)
				}
			},
		},
		{
			name: "manifest binding missing",
			sabotage: func(t *testing.T, fixture *applyFixture, _ domain.Plan, managed store.ManagedSkill) {
				t.Helper()
				fixture.saveManifest(t, store.AssetManifest{
					SchemaVersion: store.AssetManifestSchemaVersion,
					Skills:        []store.ManagedSkill{managed},
					Bindings:      []store.ManagedBinding{},
				})
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newApplyFixture(t)
			managed := fixture.managedSkill(t, "reviewer")
			plan := fixture.bindingPlan(t, domain.PlanKindBind, managed, "create_symlink")
			rescanCalls := 0
			fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
				rescanCalls++
				if rescanCalls == 1 {
					test.sabotage(t, fixture, plan, managed)
				}
				return ScanSnapshot{}, nil
			}

			_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
			if err == nil || !strings.Contains(err.Error(), "postcondition") {
				t.Fatalf("ApplyPlan(bind postcondition) error = %v, want postcondition failure", err)
			}
		})
	}
}

func TestApplyPlanUnbindRejectsPostRescanDrift(t *testing.T) {
	tests := []struct {
		name     string
		sabotage func(*testing.T, domain.Plan)
	}{
		{
			name: "target recreated",
			sabotage: func(t *testing.T, plan domain.Plan) {
				t.Helper()
				if err := os.Symlink(plan.SourcePath, plan.TargetPath); err != nil {
					t.Fatalf("Symlink(recreated target) error = %v", err)
				}
			},
		},
		{
			name: "canonical missing",
			sabotage: func(t *testing.T, plan domain.Plan) {
				t.Helper()
				if err := os.RemoveAll(plan.SourcePath); err != nil {
					t.Fatalf("RemoveAll(canonical) error = %v", err)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newApplyFixture(t)
			managed := fixture.managedSkill(t, "reviewer")
			plan := fixture.bindingPlan(t, domain.PlanKindUnbind, managed, "remove_symlink")
			manifest := fixture.loadManifest(t)
			manifest.Bindings = []store.ManagedBinding{{
				Harness:    plan.Harness,
				Scope:      plan.Scope,
				Path:       plan.TargetPath,
				SourcePath: managed.CanonicalPath,
			}}
			fixture.saveManifest(t, manifest)
			if err := os.MkdirAll(filepath.Dir(plan.TargetPath), 0o755); err != nil {
				t.Fatalf("MkdirAll(binding root) error = %v", err)
			}
			if err := os.Symlink(managed.CanonicalPath, plan.TargetPath); err != nil {
				t.Fatalf("Symlink(binding) error = %v", err)
			}
			rescanCalls := 0
			fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
				rescanCalls++
				if rescanCalls == 1 {
					test.sabotage(t, plan)
				}
				return ScanSnapshot{}, nil
			}

			_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
			if err == nil || !strings.Contains(err.Error(), "postcondition") {
				t.Fatalf("ApplyPlan(unbind postcondition) error = %v, want postcondition failure", err)
			}
		})
	}
}

func TestApplyPlanReturnsAndAuditsObservableReleaseError(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	lockPath := filepath.Join(fixture.paths.DataDir, "runtime", "apply.lock")
	rescanCalls := 0
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if rescanCalls == 1 {
			if err := os.WriteFile(lockPath, []byte("not-json\n"), 0o600); err != nil {
				return ScanSnapshot{}, err
			}
		}
		return ScanSnapshot{}, nil
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "decode apply lock for release") {
		t.Fatalf("ApplyPlan(release failure) error = %v, want release error", err)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 1 || operations[0].Status != domain.OperationStatusFailed {
		t.Fatalf("release failure operations = %#v, want one failed operation", operations)
	}
	found := false
	for _, event := range operations[0].Events {
		if event.Kind == "unlock" && !event.Succeeded && strings.Contains(event.Message, "decode apply lock for release") {
			found = true
		}
	}
	if !found {
		t.Fatalf("release failure events = %#v, want failed unlock event", operations[0].Events)
	}
}

func TestApplyPlanHonorsGlobalLockWithoutConsumingPlan(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	release, err := fixture.options.Lock.Acquire("other-operation")
	if err != nil {
		t.Fatalf("Acquire(other operation) error = %v", err)
	}
	t.Cleanup(func() { _ = release() })

	_, err = ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, store.ErrApplyLocked) {
		t.Fatalf("ApplyPlan(locked) error = %v, want ErrApplyLocked", err)
	}
	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusDraft {
		t.Fatalf("locked plan status = %q, want draft", storedPlan.Status)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 1 || operations[0].Status != domain.OperationStatusFailed {
		t.Fatalf("locked operations = %#v, want one completed failure audit", operations)
	}
}

func TestApplyPlanRollsBackAfterRescanFailureAndAuditsRestore(t *testing.T) {
	fixture := newApplyFixture(t)
	plan := fixture.adoptPlan(t, "reviewer")
	rescanCalls := 0
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		rescanCalls++
		if rescanCalls == 1 {
			return ScanSnapshot{}, errors.New("injected rescan failure")
		}
		return ScanSnapshot{ID: "snapshot-after-rollback"}, nil
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "injected rescan failure") {
		t.Fatalf("ApplyPlan(injected failure) error = %v", err)
	}
	if rescanCalls != 2 {
		t.Fatalf("rescan calls = %d, want apply and rollback rescans", rescanCalls)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rolled back target Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Lstat(fixture.manifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rolled back manifest Lstat() error = %v, want not exist", err)
	}
	storedPlan, err := fixture.planStore.Load(plan.ID)
	if err != nil {
		t.Fatalf("PlanStore.Load() error = %v", err)
	}
	if storedPlan.Status != domain.PlanStatusFailed {
		t.Fatalf("rolled back plan status = %q, want failed", storedPlan.Status)
	}
	operations, err := fixture.auditStore.ListOperations(context.Background())
	if err != nil {
		t.Fatalf("AuditStore.ListOperations() error = %v", err)
	}
	if len(operations) != 1 || operations[0].Status != domain.OperationStatusFailed ||
		!operations[0].RolledBack || operations[0].Failure == nil {
		t.Fatalf("rollback operation = %#v, want audited rolled-back failure", operations)
	}
	eventKinds := map[string]bool{}
	for _, event := range operations[0].Events {
		eventKinds[event.Kind] = true
	}
	for _, kind := range []string{"backup", "adopt", "manifest", "rollback", "rollback_rescan", "failure"} {
		if !eventKinds[kind] {
			t.Fatalf("audit events = %#v, missing %q", operations[0].Events, kind)
		}
	}
}

func TestApplyPlanUnbindsOnlyOwnedCanonicalSymlink(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindUnbind, managed, "remove_symlink")
	manifest := fixture.loadManifest(t)
	manifest.Bindings = []store.ManagedBinding{{
		Harness:    plan.Harness,
		Scope:      plan.Scope,
		Path:       plan.TargetPath,
		SourcePath: managed.CanonicalPath,
	}}
	fixture.saveManifest(t, manifest)
	if err := os.MkdirAll(filepath.Dir(plan.TargetPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(binding root) error = %v", err)
	}
	if err := os.Symlink(managed.CanonicalPath, plan.TargetPath); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(unbind) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("operation status = %q, want succeeded", result.Operation.Status)
	}
	if _, err := os.Lstat(plan.TargetPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unbind target Lstat() error = %v, want not exist", err)
	}
	if _, err := os.Stat(managed.CanonicalPath); err != nil {
		t.Fatalf("canonical source Stat() error = %v", err)
	}
	if bindings := fixture.loadManifest(t).Bindings; len(bindings) != 0 {
		t.Fatalf("manifest.Bindings = %#v, want empty", bindings)
	}
}

func TestApplyPlanUnbindRequiresExactManifestOwnership(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.bindingPlan(t, domain.PlanKindUnbind, managed, "remove_symlink")
	if err := os.MkdirAll(filepath.Dir(plan.TargetPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(binding root) error = %v", err)
	}
	if err := os.Symlink(managed.CanonicalPath, plan.TargetPath); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	_, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if !errors.Is(err, ErrApplyBindingNotOwned) {
		t.Fatalf("ApplyPlan(unowned unbind) error = %v, want ErrApplyBindingNotOwned", err)
	}
	assertSymlinkTo(t, plan.TargetPath, managed.CanonicalPath)
	if _, err := os.Stat(managed.CanonicalPath); err != nil {
		t.Fatalf("canonical source Stat() error = %v", err)
	}
}

func TestApplyDeleteRemovesOwnedBindingsCanonicalAndManifestEntry(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.deletePlan(t, managed)
	external := filepath.Join(fixture.root, "external", "reviewer")
	writeSkill(t, external, "reviewer", "External source", "1.0.0")

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(delete) error = %v", err)
	}
	if result.Operation.Status != domain.OperationStatusSucceeded || result.Operation.RolledBack {
		t.Fatalf("operation = %#v", result.Operation)
	}
	for _, action := range plan.Actions[:len(plan.Actions)-1] {
		if _, err := os.Lstat(action.TargetPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("binding %q still exists: %v", action.TargetPath, err)
		}
	}
	if _, err := os.Stat(managed.CanonicalPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canonical still exists: %v", err)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 0 || len(manifest.Bindings) != 0 {
		t.Fatalf("manifest = %#v, want empty", manifest)
	}
	if _, err := os.Stat(external); err != nil {
		t.Fatalf("external source was changed: %v", err)
	}
}

func TestApplyDeleteRollsBackWhenRescanFails(t *testing.T) {
	fixture := newApplyFixture(t)
	managed := fixture.managedSkill(t, "reviewer")
	plan := fixture.deletePlan(t, managed)
	fixture.options.Rescan = func(context.Context) (ScanSnapshot, error) {
		return ScanSnapshot{}, errors.New("injected rescan failure")
	}

	result, err := ApplyPlan(context.Background(), fixture.options, plan.ID)
	if err == nil || !strings.Contains(err.Error(), "injected rescan failure") {
		t.Fatalf("ApplyPlan(delete) error = %v", err)
	}
	if !result.Operation.RolledBack {
		t.Fatalf("operation = %#v, want rollback", result.Operation)
	}
	if _, err := os.Stat(managed.CanonicalPath); err != nil {
		t.Fatalf("canonical was not restored: %v", err)
	}
	for _, action := range plan.Actions[:len(plan.Actions)-1] {
		assertSymlinkTo(t, action.TargetPath, managed.CanonicalPath)
	}
	manifest := fixture.loadManifest(t)
	if len(manifest.Skills) != 1 || len(manifest.Bindings) != 2 {
		t.Fatalf("manifest after rollback = %#v", manifest)
	}
}

type applyFixture struct {
	root         string
	paths        platform.Paths
	manifestPath string
	planStore    *store.PlanStore
	auditStore   *store.AuditStore
	options      ApplyOptions
	now          time.Time
}

func newApplyFixture(t *testing.T) *applyFixture {
	t.Helper()
	root := t.TempDir()
	paths := platform.Paths{
		HomeDir:           filepath.Join(root, "home"),
		DataDir:           filepath.Join(root, "data"),
		SharedSkillsDir:   filepath.Join(root, "data", "shared", "skills"),
		SkillSnapshotsDir: filepath.Join(root, "data", "snapshots", "skills"),
		ManifestDir:       filepath.Join(root, "data", "manifests"),
		PlanDir:           filepath.Join(root, "data", "manifests", "plans"),
		BackupDir:         filepath.Join(root, "data", "backups"),
		DatabaseFile:      filepath.Join(root, "data", "skill-king.db"),
	}
	for _, path := range []string{paths.HomeDir, paths.DataDir, paths.SharedSkillsDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", path, err)
		}
	}
	db, err := store.OpenSQLite(paths.DatabaseFile)
	if err != nil {
		t.Fatalf("OpenSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	now := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	planStore := store.NewPlanStore(paths.PlanDir)
	fixture := &applyFixture{
		root:         root,
		paths:        paths,
		manifestPath: filepath.Join(paths.ManifestDir, "assets.json"),
		planStore:    planStore,
		auditStore:   auditStore,
		now:          now,
	}
	fixture.options = ApplyOptions{
		Paths:       paths,
		Registry:    harness.NewRegistry(),
		PlanStore:   planStore,
		BackupStore: store.NewBackupStore(paths.BackupDir, []string{root}),
		AuditStore:  auditStore,
		Lock:        store.NewApplyLock(filepath.Join(paths.DataDir, "runtime", "apply.lock")),
		Rescan:      func(context.Context) (ScanSnapshot, error) { return ScanSnapshot{}, nil },
		Now:         func() time.Time { return now },
	}
	return fixture
}

func (fixture *applyFixture) adoptPlan(t *testing.T, name string) domain.Plan {
	t.Helper()
	source := filepath.Join(fixture.root, "candidates", name)
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatalf("MkdirAll(source) error = %v", err)
	}
	document := "---\nname: " + name + "\ndescription: Apply fixture\nversion: 1.0.0\n---\n\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(source, "SKILL.md"), []byte(document), 0o644); err != nil {
		t.Fatalf("WriteFile(SKILL.md) error = %v", err)
	}
	parsed := ParseSkillDirectory(source)
	if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 {
		t.Fatalf("ParseSkillDirectory() = %#v, want valid hash", parsed)
	}
	plan := domain.Plan{
		ID:                  "plan-adopt-" + name,
		SkillID:             "skill-" + name,
		Kind:                domain.PlanKindAdopt,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		SourcePath:          source,
		TargetPath:          filepath.Join(fixture.paths.SharedSkillsDir, name),
		ExpectedContentHash: parsed.ContentHash,
		Risks:               []string{"writes a new canonical skill directory"},
		Conflicts:           []domain.PlanConflict{},
		CanApply:            true,
		CreatedAt:           fixture.now.Add(-time.Minute),
		ExpiresAt:           fixture.now.Add(time.Minute),
	}
	plan.Actions = []domain.PlanAction{{
		ID:                  "action-adopt-" + name,
		Order:               0,
		Kind:                "copy_directory",
		Description:         "Copy candidate into canonical inventory",
		SourcePath:          plan.SourcePath,
		TargetPath:          plan.TargetPath,
		ExpectedContentHash: plan.ExpectedContentHash,
	}}
	var err error
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		t.Fatalf("calculatePlanHash() error = %v", err)
	}
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save() error = %v", err)
	}
	return plan
}

func (fixture *applyFixture) marketplaceInstallPlan(t *testing.T, name string) domain.Plan {
	t.Helper()
	stagedPath := filepath.Join(fixture.paths.PlanDir, ".marketplace-"+name)
	writeSkill(t, stagedPath, name, "Marketplace fixture", "1.0.0")
	marketplaceHash, err := store.HashMarketplaceSkillDirectory(stagedPath)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := CreateMarketplaceInstallPlan(PlanOptions{
		Snapshot:  ScanSnapshot{ID: "snapshot-1"},
		Paths:     fixture.paths,
		Registry:  fixture.options.Registry,
		Manifest:  store.AssetManifest{SchemaVersion: store.AssetManifestSchemaVersion, Skills: []store.ManagedSkill{}, Bindings: []store.ManagedBinding{}},
		PlanStore: fixture.planStore,
		Now:       fixture.options.Now,
	}, MarketplaceInstallPlanRequest{
		StagedPath: stagedPath,
		Identity: domain.MarketplaceIdentity{
			CatalogSource: "skills.sh", CatalogItemID: "skillssh:acme/skills:" + name,
			Repository: "acme/skills", Revision: strings.Repeat("a", 40), SourcePath: "skills/" + name,
			ContentHash: marketplaceHash,
		},
		IntentExpiresAt: fixture.now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("CreateMarketplaceInstallPlan() error = %v", err)
	}
	return plan
}

func (fixture *applyFixture) takeoverAdoptPlan(t *testing.T, name string) domain.Plan {
	t.Helper()
	plan := fixture.adoptPlan(t, name)
	userSource := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", name)
	if err := os.MkdirAll(filepath.Dir(userSource), 0o755); err != nil {
		t.Fatalf("MkdirAll(user source parent) error = %v", err)
	}
	if err := os.Rename(plan.SourcePath, userSource); err != nil {
		t.Fatalf("Rename(candidate, user source) error = %v", err)
	}
	plan.SourcePath = userSource
	plan.Harness = domain.HarnessCodex
	plan.Scope = domain.ScopeUser
	plan.Risks = append(plan.Risks, "replaces the discovered user Skill directory with a managed symlink")
	plan.Actions[0].SourcePath = userSource
	plan.Actions = append(plan.Actions, domain.PlanAction{
		ID:                  "action-replace-" + name,
		Order:               1,
		Kind:                "replace_directory_with_symlink",
		Description:         "Replace discovered user Skill directory with managed symlink",
		SourcePath:          plan.TargetPath,
		TargetPath:          userSource,
		ExpectedContentHash: plan.ExpectedContentHash,
	})
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)
	return plan
}

func (fixture *applyFixture) symlinkTakeoverAdoptPlan(t *testing.T, name string) (domain.Plan, string) {
	t.Helper()
	plan := fixture.adoptPlan(t, name)
	userLink := filepath.Join(fixture.paths.HomeDir, ".agents", "skills", name)
	if err := os.MkdirAll(filepath.Dir(userLink), 0o755); err != nil {
		t.Fatalf("MkdirAll(user link parent) error = %v", err)
	}
	if err := os.Symlink(plan.SourcePath, userLink); err != nil {
		t.Fatalf("Symlink(user source) error = %v", err)
	}
	plan.Harness = domain.HarnessCodex
	plan.Scope = domain.ScopeUser
	plan.Risks = append(plan.Risks, "replaces the discovered user Skill symlink with a managed symlink")
	plan.Actions = append(plan.Actions, domain.PlanAction{
		ID:                  "action-replace-link-" + name,
		Order:               1,
		Kind:                "replace_directory_with_symlink",
		Description:         "Replace discovered user Skill symlink with managed symlink",
		SourcePath:          plan.TargetPath,
		TargetPath:          userLink,
		ExpectedContentHash: plan.ExpectedContentHash,
	})
	plan.PlanHash = fixture.planHash(t, plan)
	fixture.replacePlan(t, plan)
	return plan, userLink
}

func (fixture *applyFixture) managedSkill(t *testing.T, name string) store.ManagedSkill {
	t.Helper()
	canonicalPath := filepath.Join(fixture.paths.SharedSkillsDir, name)
	if err := os.MkdirAll(canonicalPath, 0o755); err != nil {
		t.Fatalf("MkdirAll(canonical) error = %v", err)
	}
	document := "---\nname: " + name + "\ndescription: Managed fixture\nversion: 1.0.0\n---\n\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(canonicalPath, "SKILL.md"), []byte(document), 0o644); err != nil {
		t.Fatalf("WriteFile(SKILL.md) error = %v", err)
	}
	parsed := ParseSkillDirectory(canonicalPath)
	if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 {
		t.Fatalf("ParseSkillDirectory() = %#v, want valid hash", parsed)
	}
	managed := store.ManagedSkill{
		ID:            "skill-" + name,
		Name:          name,
		CanonicalPath: canonicalPath,
		ContentHash:   parsed.ContentHash,
	}
	fixture.saveManifest(t, store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills:        []store.ManagedSkill{managed},
		Bindings:      []store.ManagedBinding{},
	})
	return managed
}

func (fixture *applyFixture) deletePlan(t *testing.T, managed store.ManagedSkill) domain.Plan {
	t.Helper()
	targets := []struct {
		harness domain.HarnessKind
		path    string
	}{
		{harness: domain.HarnessCodex, path: filepath.Join(fixture.paths.HomeDir, ".agents", "skills", managed.Name)},
		{harness: domain.HarnessClaudeCode, path: filepath.Join(fixture.paths.HomeDir, ".claude", "skills", managed.Name)},
	}
	manifest := fixture.loadManifest(t)
	plan := domain.Plan{
		ID: "plan-delete-" + managed.Name, SkillID: managed.ID, Kind: domain.PlanKindDelete,
		Status: domain.PlanStatusDraft, SnapshotID: "snapshot-1", SourcePath: managed.CanonicalPath,
		TargetPath: managed.CanonicalPath, ExpectedContentHash: managed.ContentHash,
		Risks: []string{"deletes the managed Skill"}, Conflicts: []domain.PlanConflict{}, CanApply: true,
		CreatedAt: fixture.now.Add(-time.Minute), ExpiresAt: fixture.now.Add(time.Minute),
	}
	for index, target := range targets {
		makeSymlink(t, managed.CanonicalPath, target.path)
		manifest.Bindings = append(manifest.Bindings, store.ManagedBinding{
			Harness: target.harness, Scope: domain.ScopeUser, Path: target.path, SourcePath: managed.CanonicalPath,
		})
		plan.Actions = append(plan.Actions, domain.PlanAction{
			ID: fmt.Sprintf("action-delete-binding-%d", index), Order: index, Kind: "remove_symlink",
			Description: "Remove owned harness symlink", SourcePath: managed.CanonicalPath,
			TargetPath: target.path, ExpectedContentHash: managed.ContentHash,
		})
	}
	plan.Actions = append(plan.Actions, domain.PlanAction{
		ID: "action-delete-canonical", Order: len(plan.Actions), Kind: "delete_directory",
		Description: "Delete canonical Skill", SourcePath: managed.CanonicalPath,
		TargetPath: managed.CanonicalPath, ExpectedContentHash: managed.ContentHash,
	})
	fixture.saveManifest(t, manifest)
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save(delete) error = %v", err)
	}
	return plan
}

func (fixture *applyFixture) bindingPlan(
	t *testing.T,
	kind domain.PlanKind,
	managed store.ManagedSkill,
	actionKind string,
) domain.Plan {
	t.Helper()
	roots, _, ok := fixture.options.Registry.SkillRoots(domain.HarnessCodex, fixture.paths, nil)
	if !ok {
		t.Fatal("Codex registry missing")
	}
	root, ok := selectedDirectRoot(roots, domain.ScopeUser)
	if !ok {
		t.Fatal("Codex user direct root missing")
	}
	plan := domain.Plan{
		ID:                  "plan-" + string(kind) + "-" + managed.Name,
		SkillID:             managed.ID,
		Kind:                kind,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeUser,
		SourcePath:          managed.CanonicalPath,
		TargetPath:          filepath.Join(root.Path, managed.Name),
		ExpectedContentHash: managed.ContentHash,
		Risks:               []string{"changes a harness binding"},
		Conflicts:           []domain.PlanConflict{},
		CanApply:            true,
		CreatedAt:           fixture.now.Add(-time.Minute),
		ExpiresAt:           fixture.now.Add(time.Minute),
	}
	plan.Actions = []domain.PlanAction{{
		ID:                  "action-" + string(kind) + "-" + managed.Name,
		Order:               0,
		Kind:                actionKind,
		Description:         "Apply harness binding",
		SourcePath:          plan.SourcePath,
		TargetPath:          plan.TargetPath,
		ExpectedContentHash: plan.ExpectedContentHash,
	}}
	plan.PlanHash = fixture.planHash(t, plan)
	if err := fixture.planStore.Save(plan); err != nil {
		t.Fatalf("PlanStore.Save() error = %v", err)
	}
	return plan
}

func (fixture *applyFixture) saveManifest(t *testing.T, manifest store.AssetManifest) {
	t.Helper()
	if err := store.SaveAssetManifestWithPolicy(fixture.manifestPath, manifest, manifestPolicy(fixture.paths, fixture.options.Project)); err != nil {
		t.Fatalf("SaveAssetManifestWithPolicy() error = %v", err)
	}
}

func (fixture *applyFixture) loadManifest(t *testing.T) store.AssetManifest {
	t.Helper()
	manifest, err := store.LoadAssetManifestWithPolicy(fixture.manifestPath, manifestPolicy(fixture.paths, fixture.options.Project))
	if err != nil {
		t.Fatalf("LoadAssetManifestWithPolicy() error = %v", err)
	}
	return manifest
}

func (fixture *applyFixture) loadManifestUnchecked(t *testing.T) store.AssetManifest {
	t.Helper()
	manifest, err := store.LoadAssetManifest(fixture.manifestPath)
	if err != nil {
		t.Fatalf("LoadAssetManifest() error = %v", err)
	}
	return manifest
}

func (fixture *applyFixture) planHash(t *testing.T, plan domain.Plan) string {
	t.Helper()
	hash, err := calculatePlanHash(plan)
	if err != nil {
		t.Fatalf("calculatePlanHash() error = %v", err)
	}
	return hash
}

func (fixture *applyFixture) replacePlan(t *testing.T, plan domain.Plan) {
	t.Helper()
	if err := fixture.planStore.Update(plan, domain.PlanStatusDraft); err != nil {
		t.Fatalf("PlanStore.Update() error = %v", err)
	}
}

func assertSymlinkTo(t *testing.T, path, wantTarget string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("Lstat(%q) error = %v", path, err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%q mode = %v, want symlink", path, info.Mode())
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q) error = %v", path, err)
	}
	if canonicalPath(resolved) != canonicalPath(wantTarget) {
		t.Fatalf("symlink %q resolves to %q, want %q", path, resolved, wantTarget)
	}
}
