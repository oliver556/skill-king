// TC-023, TC-024: 操作历史手动回滚 Plan/Apply 闭环与 external_modification 冲突阻止
package skills

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type rollbackFixture struct {
	root        string
	paths       platform.Paths
	service     *Service
	planStore   *store.PlanStore
	auditStore  *store.AuditStore
	backupStore *store.BackupStore
	skillPath   string
	skillID     string
	now         time.Time
}

func newRollbackFixture(t *testing.T) *rollbackFixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks(TempDir) error = %v", err)
	}
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	paths := platform.Paths{
		HomeDir:                home,
		DataDir:                data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		SkillSnapshotsDir:      filepath.Join(data, "snapshots", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
	}
	for _, dir := range []string{
		paths.SharedSkillsDir,
		paths.SkillSnapshotsDir,
		paths.ManifestDir,
		paths.PlanDir,
		paths.BackupDir,
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", dir, err)
		}
	}

	skillPath := filepath.Join(paths.SharedSkillsDir, "alpha")
	v1Doc := "---\nname: alpha\ndescription: v1 description\n---\n# Alpha v1\n"
	writeRollbackTestFile(t, filepath.Join(skillPath, "SKILL.md"), v1Doc)
	parsed := ParseSkillDirectory(skillPath)
	if parsed.ContentHash == "" {
		t.Fatal("expected non-empty content hash for alpha skill")
	}

	skillID := "skill-alpha-1"
	manifestPath := filepath.Join(paths.ManifestDir, "assets.json")
	if err := store.SaveAssetManifest(manifestPath, store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            skillID,
			Name:          "alpha",
			CanonicalPath: skillPath,
			ContentHash:   parsed.ContentHash,
		}},
	}); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}

	db, err := sql.Open("sqlite", paths.DatabaseFile)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	planStore := store.NewPlanStore(paths.PlanDir)
	backupStore := store.NewBackupStore(paths.BackupDir, backupAllowedRoots(paths, nil))
	lock := store.NewApplyLock(filepath.Join(data, "runtime", "apply.lock"))

	fixture := &rollbackFixture{
		root:        root,
		paths:       paths,
		planStore:   planStore,
		auditStore:  auditStore,
		backupStore: backupStore,
		skillPath:   skillPath,
		skillID:     skillID,
		now:         time.Date(2026, time.July, 20, 12, 0, 0, 0, time.UTC),
	}

	var svc *Service
	executor := NewApplyExecutor(ApplyOptions{
		Paths:       paths,
		Registry:    harness.NewRegistry(),
		PlanStore:   planStore,
		BackupStore: backupStore,
		AuditStore:  auditStore,
		Lock:        lock,
		Rescan: func(context.Context) (ScanSnapshot, error) {
			return svc.Scan(nil)
		},
		Now: func() time.Time { return fixture.now },
	})
	svc = NewServiceWithOptions(paths, ServiceOptions{
		PlanStore:   planStore,
		AuditStore:  auditStore,
		BackupStore: backupStore,
		Executor:    executor,
		Now:         func() time.Time { return fixture.now },
	})
	fixture.service = svc
	if _, err := svc.Scan(nil); err != nil {
		t.Fatalf("initial Scan() error = %v", err)
	}
	return fixture
}

func (f *rollbackFixture) applyEdit(t *testing.T, newDoc string, skipBackup bool) PlanApplyResult {
	t.Helper()
	detail, err := f.service.Detail(f.skillID)
	if err != nil {
		t.Fatalf("Detail(%q) error = %v", f.skillID, err)
	}
	plan, err := f.service.CreatePlan(PlanRequest{
		Kind:                domain.PlanKindEdit,
		SkillID:             f.skillID,
		ExpectedContentHash: detail.ContentHash,
		DocumentRaw:         newDoc,
	})
	if err != nil {
		t.Fatalf("CreatePlan(edit) error = %v", err)
	}
	ctx := context.Background()
	if skipBackup {
		ctx = WithSkipBackup(ctx, true)
	}
	result, err := f.service.ApplyPlan(ctx, plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(edit) error = %v", err)
	}
	return result
}

func TestManualRollbackRestoresContentAndRecordsAuditOperation(t *testing.T) {
	f := newRollbackFixture(t)
	v2Doc := "---\nname: alpha\ndescription: v2 updated\n---\n# Alpha v2\n"
	editResult := f.applyEdit(t, v2Doc, false)

	// Confirm v2 is on disk and operation is marked rollbackable
	gotV2 := readRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md"))
	if gotV2 != v2Doc {
		t.Fatalf("SKILL.md after edit = %q, want %q", gotV2, v2Doc)
	}
	listedOp, err := f.service.GetOperation(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if !listedOp.CanRollback || listedOp.BackupPath == "" {
		t.Fatalf("expected CanRollback=true and BackupPath set, got %#v", listedOp)
	}

	// Create Rollback Plan
	rollbackPlan, err := f.service.CreateRollbackPlan(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("CreateRollbackPlan() error = %v", err)
	}
	if rollbackPlan.Kind != domain.PlanKindRollback {
		t.Fatalf("plan.Kind = %q, want rollback", rollbackPlan.Kind)
	}
	if rollbackPlan.RollbackOperationID != editResult.Operation.ID {
		t.Fatalf("plan.RollbackOperationID = %q, want %q", rollbackPlan.RollbackOperationID, editResult.Operation.ID)
	}
	if !rollbackPlan.CanApply || len(rollbackPlan.Conflicts) != 0 {
		t.Fatalf("expected CanApply=true and 0 conflicts, got canApply=%v conflicts=%#v", rollbackPlan.CanApply, rollbackPlan.Conflicts)
	}
	if len(rollbackPlan.Actions) < 2 {
		t.Fatalf("expected at least 2 rollback actions (skill dir + manifest), got %d", len(rollbackPlan.Actions))
	}

	// Apply Rollback Plan via standard ApplyPlan pipeline
	f.now = f.now.Add(time.Minute)
	applyResult, err := f.service.ApplyPlan(context.Background(), rollbackPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(rollback) error = %v", err)
	}
	if applyResult.Operation.Kind != domain.PlanKindRollback || applyResult.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("rollback operation = %#v, want succeeded rollback", applyResult.Operation)
	}

	// Verify file content is genuinely restored to v1
	restoredDoc := readRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md"))
	if !strings.Contains(restoredDoc, "# Alpha v1") {
		t.Fatalf("restored SKILL.md = %q, want v1 content", restoredDoc)
	}

	// Verify original operation is now marked rolled back and cannot be rolled back again
	origOp, err := f.service.GetOperation(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("GetOperation(orig) error = %v", err)
	}
	if !origOp.RolledBack || origOp.CanRollback {
		t.Fatalf("expected original operation RolledBack=true CanRollback=false, got %#v", origOp)
	}

	if _, err := f.service.CreateRollbackPlan(context.Background(), editResult.Operation.ID); !errors.Is(err, ErrOperationAlreadyRolledBack) {
		t.Fatalf("CreateRollbackPlan(already rolled back) error = %v, want ErrOperationAlreadyRolledBack", err)
	}

	// Verify audit list contains the new rollback operation
	page, err := f.service.ListOperations(context.Background(), OperationQuery{Limit: 10})
	if err != nil {
		t.Fatalf("ListOperations() error = %v", err)
	}
	if len(page.Operations) != 2 || page.Operations[0].Kind != domain.PlanKindRollback {
		t.Fatalf("expected newest operation to be rollback, got %#v", page.Operations)
	}
}

func TestManualRollbackRejectsOperationWithoutBackup(t *testing.T) {
	f := newRollbackFixture(t)
	v2Doc := "---\nname: alpha\ndescription: v2 no backup\n---\n# Alpha v2\n"
	editResult := f.applyEdit(t, v2Doc, true)

	op, err := f.service.GetOperation(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if op.CanRollback || op.BackupPath != "" {
		t.Fatalf("expected CanRollback=false when backup skipped, got %#v", op)
	}

	_, err = f.service.CreateRollbackPlan(context.Background(), editResult.Operation.ID)
	if !errors.Is(err, ErrRollbackBackupUnavailable) {
		t.Fatalf("CreateRollbackPlan() error = %v, want ErrRollbackBackupUnavailable", err)
	}
}

func TestManualRollbackBlocksExternalModificationConflict(t *testing.T) {
	f := newRollbackFixture(t)
	v2Doc := "---\nname: alpha\ndescription: v2 updated\n---\n# Alpha v2\n"
	editResult := f.applyEdit(t, v2Doc, false)

	// Simulate an external user edit after the operation completed
	v3External := "---\nname: alpha\ndescription: external user edit\n---\n# External Edit\n"
	writeRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md"), v3External)

	rollbackPlan, err := f.service.CreateRollbackPlan(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("CreateRollbackPlan() error = %v", err)
	}
	if rollbackPlan.CanApply {
		t.Fatal("expected rollbackPlan.CanApply = false when target was externally modified")
	}
	if len(rollbackPlan.Conflicts) == 0 || rollbackPlan.Conflicts[0].Code != "external_modification" {
		t.Fatalf("expected external_modification conflict, got %#v", rollbackPlan.Conflicts)
	}
	if filepath.Clean(rollbackPlan.Conflicts[0].Path) != filepath.Clean(f.skillPath) {
		t.Fatalf("conflict path = %q, want %q", rollbackPlan.Conflicts[0].Path, f.skillPath)
	}

	// Applying the conflicted plan must fail and preserve external changes
	_, err = f.service.ApplyPlan(context.Background(), rollbackPlan.ID)
	if !errors.Is(err, ErrPlanCannotApply) {
		t.Fatalf("ApplyPlan(conflicted rollback) error = %v, want ErrPlanCannotApply", err)
	}
	if got := readRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md")); got != v3External {
		t.Fatalf("external edit was overwritten! got %q, want %q", got, v3External)
	}
}

func TestManualRollbackRejectsExternalModificationAfterPlanCreation(t *testing.T) {
	f := newRollbackFixture(t)
	v2Doc := "---\nname: alpha\ndescription: v2 updated\n---\n# Alpha v2\n"
	editResult := f.applyEdit(t, v2Doc, false)

	// Plan created while filesystem is clean
	rollbackPlan, err := f.service.CreateRollbackPlan(context.Background(), editResult.Operation.ID)
	if err != nil {
		t.Fatalf("CreateRollbackPlan() error = %v", err)
	}
	if !rollbackPlan.CanApply {
		t.Fatalf("expected CanApply=true before external edit, got conflicts=%#v", rollbackPlan.Conflicts)
	}

	// External edit happens between plan preview and confirm click
	v3Late := "---\nname: alpha\ndescription: late external edit\n---\n# Late External\n"
	writeRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md"), v3Late)

	_, err = f.service.ApplyPlan(context.Background(), rollbackPlan.ID)
	if !errors.Is(err, ErrApplySourceStale) {
		t.Fatalf("ApplyPlan(stale rollback) error = %v, want ErrApplySourceStale", err)
	}
	if got := readRollbackTestFile(t, filepath.Join(f.skillPath, "SKILL.md")); got != v3Late {
		t.Fatalf("late external edit was overwritten! got %q, want %q", got, v3Late)
	}
}

func writeRollbackTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func readRollbackTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	return string(data)
}
