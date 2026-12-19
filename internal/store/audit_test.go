package store

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestAuditStoreSuccessfulOperationRoundTrip(t *testing.T) {
	store := newTestAuditStore(t)
	ctx := context.Background()
	operation := testOperation("operation-success")

	if err := store.StartOperation(ctx, operation); err != nil {
		t.Fatalf("StartOperation() error = %v", err)
	}
	event := domain.OperationEvent{
		ID:          "event-1",
		OperationID: operation.ID,
		Kind:        "backup",
		Message:     "backup created",
		Succeeded:   true,
		OccurredAt:  operation.StartedAt.Add(time.Second),
		Path:        "/tmp/backups/operation-success",
	}
	if err := store.AppendEvent(ctx, event); err != nil {
		t.Fatalf("AppendEvent() error = %v", err)
	}
	completedAt := operation.StartedAt.Add(2 * time.Second)
	operation.Status = domain.OperationStatusSucceeded
	operation.CompletedAt = &completedAt
	operation.Events = []domain.OperationEvent{event}
	if err := store.CompleteOperation(ctx, operation); err != nil {
		t.Fatalf("CompleteOperation() error = %v", err)
	}

	got, err := store.GetOperation(ctx, operation.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if !reflect.DeepEqual(got, operation) {
		t.Fatalf("GetOperation() = %#v, want %#v", got, operation)
	}

	operations, err := store.ListOperations(ctx)
	if err != nil {
		t.Fatalf("ListOperations() error = %v", err)
	}
	if !reflect.DeepEqual(operations, []domain.Operation{operation}) {
		t.Fatalf("ListOperations() = %#v, want %#v", operations, []domain.Operation{operation})
	}
}

func TestAuditStoreFailedOperationRoundTrip(t *testing.T) {
	store := newTestAuditStore(t)
	ctx := context.Background()
	operation := testOperation("operation-failure")
	if err := store.StartOperation(ctx, operation); err != nil {
		t.Fatalf("StartOperation() error = %v", err)
	}

	completedAt := operation.StartedAt.Add(time.Second)
	operation.Status = domain.OperationStatusFailed
	operation.RolledBack = true
	operation.CompletedAt = &completedAt
	operation.Failure = &domain.OperationFailure{Error: domain.OperationError{
		Code:    "apply_failed",
		Message: "apply failed",
		Detail:  "restored backup",
	}}
	if err := store.CompleteOperation(ctx, operation); err != nil {
		t.Fatalf("CompleteOperation() error = %v", err)
	}

	got, err := store.GetOperation(ctx, operation.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if !reflect.DeepEqual(got, operation) {
		t.Fatalf("GetOperation() = %#v, want %#v", got, operation)
	}
}

func TestAuditStorePluginOperationRoundTrip(t *testing.T) {
	store := newTestAuditStore(t)
	ctx := context.Background()
	operation := testOperation("plugin-operation")
	operation.SkillID = ""
	operation.PluginID = "codex:community:demo"
	operation.Kind = domain.PlanKindPluginEnable
	if err := store.StartOperation(ctx, operation); err != nil {
		t.Fatal(err)
	}
	completedAt := operation.StartedAt.Add(time.Second)
	operation.Status = domain.OperationStatusSucceeded
	operation.CompletedAt = &completedAt
	if err := store.CompleteOperation(ctx, operation); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetOperation(ctx, operation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, operation) {
		t.Fatalf("GetOperation() = %#v, want %#v", got, operation)
	}
}

func TestAuditStoreKeepsEventAppendOrder(t *testing.T) {
	store := newTestAuditStore(t)
	ctx := context.Background()
	operation := testOperation("operation-events")
	if err := store.StartOperation(ctx, operation); err != nil {
		t.Fatalf("StartOperation() error = %v", err)
	}

	occurredAt := operation.StartedAt.Add(time.Second)
	events := []domain.OperationEvent{
		{ID: "event-b", OperationID: operation.ID, Kind: "apply", Message: "second by ID", Succeeded: true, OccurredAt: occurredAt},
		{ID: "event-a", OperationID: operation.ID, Kind: "rescan", Message: "first by ID", Succeeded: true, OccurredAt: occurredAt},
	}
	for _, event := range events {
		if err := store.AppendEvent(ctx, event); err != nil {
			t.Fatalf("AppendEvent(%q) error = %v", event.ID, err)
		}
	}

	got, err := store.GetOperation(ctx, operation.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if !reflect.DeepEqual(got.Events, events) {
		t.Fatalf("events = %#v, want append order %#v", got.Events, events)
	}
}

func TestAuditSchemaContainsOnlyStructuralFields(t *testing.T) {
	store := newTestAuditStore(t)
	rows, err := store.db.Query(`SELECT name FROM pragma_table_info('operation_events') ORDER BY cid`)
	if err != nil {
		t.Fatalf("query operation_events columns: %v", err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatalf("Scan(column) error = %v", err)
		}
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err() = %v", err)
	}
	want := []string{"sequence", "id", "operation_id", "kind", "message", "succeeded", "occurred_at", "path"}
	if !reflect.DeepEqual(columns, want) {
		t.Fatalf("operation_events columns = %#v, want %#v", columns, want)
	}
}

func newTestAuditStore(t *testing.T) *AuditStore {
	t.Helper()
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatalf("OpenSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store, err := NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	return store
}

func testOperation(id string) domain.Operation {
	return domain.Operation{
		ID:        id,
		PlanID:    "plan-1",
		SkillID:   "skill-1",
		Kind:      domain.PlanKindAdopt,
		Status:    domain.OperationStatusRunning,
		StartedAt: time.Date(2026, time.July, 15, 10, 0, 0, 123456789, time.UTC),
		Events:    []domain.OperationEvent{},
	}
}

func TestAuditStorePersistsMCPServerIDAndMigratesLegacySchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy-mcp.db")
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite() error = %v", err)
	}
	defer db.Close()

	const legacySchema = `
CREATE TABLE operations (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL,
    skill_id TEXT NOT NULL,
    plugin_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    rolled_back INTEGER NOT NULL,
    started_at TEXT NOT NULL,
    completed_at TEXT,
    failure_code TEXT,
    failure_message TEXT,
    failure_detail TEXT
);`
	if _, err := db.Exec(legacySchema); err != nil {
		t.Fatalf("create legacy operations table: %v", err)
	}

	auditStore, err := NewAuditStore(db)
	if err != nil {
		t.Fatalf("NewAuditStore() error = %v", err)
	}
	now := time.Now().UTC()
	op := domain.Operation{
		ID:          "op-mcp-1",
		PlanID:      "plan-mcp-1",
		MCPServerID: "rea",
		Kind:        domain.PlanKindMCPAdopt,
		Status:      domain.OperationStatusSucceeded,
		StartedAt:   now,
		CompletedAt: &now,
		Events:      []domain.OperationEvent{},
	}
	if err := auditStore.StartOperation(context.Background(), op); err != nil {
		t.Fatalf("StartOperation() error = %v", err)
	}
	got, err := auditStore.GetOperation(context.Background(), op.ID)
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	if got.MCPServerID != "rea" || got.Kind != domain.PlanKindMCPAdopt {
		t.Fatalf("got = %+v", got)
	}
}
