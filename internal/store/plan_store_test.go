package store

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestPlanStoreSaveAndLoadRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plans")
	store := NewPlanStore(dir)
	want := testPlan("plan-123")

	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "plan-123.json")); err != nil {
		t.Fatalf("Stat(<planDir>/<id>.json) error = %v", err)
	}

	got, err := store.Load(want.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}
}

func TestPlanStoreRejectsUnsafeIDs(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	tests := []string{
		"",
		".",
		"..",
		"../escape",
		"nested/escape",
		`..\escape`,
		string(filepath.Separator) + "absolute",
	}

	for _, id := range tests {
		t.Run(id, func(t *testing.T) {
			plan := testPlan(id)
			if err := store.Save(plan); err == nil {
				t.Fatal("Save() error = nil, want invalid plan ID error")
			}
			if _, err := store.Load(id); err == nil {
				t.Fatal("Load() error = nil, want invalid plan ID error")
			}
		})
	}
}

func TestPlanStoreLoadMissingReturnsSentinelError(t *testing.T) {
	store := NewPlanStore(t.TempDir())

	if _, err := store.Load("missing"); !errors.Is(err, ErrPlanNotFound) {
		t.Fatalf("Load() error = %v, want ErrPlanNotFound", err)
	}
}

func TestPlanStoreDoesNotOverwriteExistingPlan(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	original := testPlan("plan-123")
	if err := store.Save(original); err != nil {
		t.Fatalf("first Save() error = %v", err)
	}

	replacement := original
	replacement.SkillID = "replacement"
	if err := store.Save(replacement); !errors.Is(err, ErrPlanAlreadyExists) {
		t.Fatalf("second Save() error = %v, want ErrPlanAlreadyExists", err)
	}

	got, err := store.Load(original.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Fatalf("Load() after rejected overwrite = %#v, want %#v", got, original)
	}
}

func TestPlanStoreUpdateReplacesExistingPlanWithExpectedStatus(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	original := testPlan("plan-123")
	if err := store.Save(original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	updated := original
	updated.Status = domain.PlanStatusApplied
	updated.CanApply = false
	if err := store.Update(updated, domain.PlanStatusDraft); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := store.Load(original.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, updated) {
		t.Fatalf("Load() after Update() = %#v, want %#v", got, updated)
	}
}

func TestPlanStoreUpdateMissingReturnsSentinelWithoutCreatingPlan(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	plan := testPlan("missing")

	if err := store.Update(plan, domain.PlanStatusDraft); !errors.Is(err, ErrPlanNotFound) {
		t.Fatalf("Update() error = %v, want ErrPlanNotFound", err)
	}
	if _, err := os.Stat(filepath.Join(store.planDir, "missing.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Stat() error = %v, want os.ErrNotExist", err)
	}
}

func TestPlanStoreUpdateStatusMismatchReturnsSentinelWithoutChangingPlan(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	original := testPlan("plan-123")
	if err := store.Save(original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	updated := original
	updated.Status = domain.PlanStatusApplied
	if err := store.Update(updated, domain.PlanStatusFailed); !errors.Is(err, ErrPlanStatusMismatch) {
		t.Fatalf("Update() error = %v, want ErrPlanStatusMismatch", err)
	}

	got, err := store.Load(original.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Fatalf("Load() after rejected Update() = %#v, want %#v", got, original)
	}
}

func TestPlanStoreUpdateCannotChangePlanID(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	original := testPlan("plan-123")
	if err := store.Save(original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	updated := original
	updated.ID = "plan-456"
	if err := store.Update(updated, domain.PlanStatusDraft); !errors.Is(err, ErrPlanNotFound) {
		t.Fatalf("Update() error = %v, want ErrPlanNotFound", err)
	}

	got, err := store.Load(original.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Fatalf("original plan after rejected ID change = %#v, want %#v", got, original)
	}
}

func TestPlanStoreConcurrentUpdatesCompareStatusAtomically(t *testing.T) {
	store := NewPlanStore(t.TempDir())
	original := testPlan("plan-123")
	if err := store.Save(original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	updates := []domain.Plan{original, original}
	updates[0].Status = domain.PlanStatusApplied
	updates[1].Status = domain.PlanStatusFailed

	start := make(chan struct{})
	errorsByUpdate := make([]error, len(updates))
	var wait sync.WaitGroup
	for index, updated := range updates {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			errorsByUpdate[index] = store.Update(updated, domain.PlanStatusDraft)
		}()
	}
	close(start)
	wait.Wait()

	successes := 0
	mismatches := 0
	for _, err := range errorsByUpdate {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrPlanStatusMismatch):
			mismatches++
		default:
			t.Fatalf("Update() error = %v, want nil or ErrPlanStatusMismatch", err)
		}
	}
	if successes != 1 || mismatches != 1 {
		t.Fatalf("concurrent Update() results = %v, want one success and one status mismatch", errorsByUpdate)
	}
}

func testPlan(id string) domain.Plan {
	return domain.Plan{
		ID:                  id,
		SkillID:             "skill-1",
		Kind:                domain.PlanKindAdopt,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		PlanHash:            "sha256:plan",
		SourcePath:          "/candidate/reviewer",
		TargetPath:          "/data/shared/skills/reviewer",
		ExpectedContentHash: "sha256:source",
		Risks:               []string{"replaces canonical inventory"},
		Conflicts: []domain.PlanConflict{
			{
				Code:    "target_exists",
				Message: "target path already exists",
				Path:    "/data/shared/skills/reviewer",
			},
		},
		Actions: []domain.PlanAction{
			{
				ID:                  "action-1",
				Order:               1,
				Kind:                "copy",
				Description:         "copy candidate to canonical inventory",
				SourcePath:          "/candidate/reviewer",
				TargetPath:          "/data/shared/skills/reviewer",
				ExpectedContentHash: "sha256:source",
			},
		},
		CanApply:  false,
		CreatedAt: time.Date(2026, time.July, 15, 11, 0, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC),
	}
}
