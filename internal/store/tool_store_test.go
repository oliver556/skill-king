// TC-028: AI 工具 npm 镜像源配置与持久化存储
package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestToolStoreRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := NewToolStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	snapshot := domain.ToolSnapshot{Definition: domain.ToolDefinition{ID: domain.ToolCodex}, InstallState: domain.ToolInstallInstalled, DetectedAt: time.Now()}
	if err := store.SaveSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	op := domain.ToolOperation{ID: "op-1", PlanID: "plan-1", ToolID: domain.ToolCodex, Action: domain.ToolActionUpdate, Status: domain.ToolOperationQueued, BeforeSnapshot: snapshot, StartedAt: time.Now(), Events: []domain.ToolOperationEvent{}}
	if err := store.SaveOperation(ctx, op, "key-1"); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetOperation(ctx, "op-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ToolID != domain.ToolCodex || got.Status != domain.ToolOperationQueued {
		t.Fatalf("operation = %#v", got)
	}
	record, ok, err := store.GetIdempotency(ctx, "key-1")
	if err != nil || !ok || record.OperationID != "op-1" {
		t.Fatalf("record=%#v ok=%v err=%v", record, ok, err)
	}
}

func TestToolStoreInterruptsActiveOperations(t *testing.T) {
	db, _ := OpenSQLite(filepath.Join(t.TempDir(), "tools.db"))
	defer db.Close()
	store, _ := NewToolStore(db)
	op := domain.ToolOperation{ID: "op-1", ToolID: domain.ToolCodex, Action: domain.ToolActionUpdate, Status: domain.ToolOperationRunning, StartedAt: time.Now(), Events: []domain.ToolOperationEvent{}}
	if err := store.SaveOperation(context.Background(), op, "key"); err != nil {
		t.Fatal(err)
	}
	if err := store.InterruptActive(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
	got, _ := store.GetOperation(context.Background(), "op-1")
	if got.Status != domain.ToolOperationFailed || got.Failure == nil || got.Failure.Code != "operation_interrupted" {
		t.Fatalf("operation = %#v", got)
	}
}
