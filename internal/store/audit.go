package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

var ErrOperationNotFound = errors.New("operation not found")

type AuditStore struct {
	db *sql.DB
}

func NewAuditStore(db *sql.DB) (*AuditStore, error) {
	store := &AuditStore{db: db}
	if err := store.initialize(context.Background()); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *AuditStore) initialize(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin audit schema transaction: %w", err)
	}
	defer tx.Rollback()

	const schema = `
CREATE TABLE IF NOT EXISTS operations (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL,
    skill_id TEXT NOT NULL,
    plugin_id TEXT NOT NULL DEFAULT '',
    mcp_server_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    rolled_back INTEGER NOT NULL,
    started_at TEXT NOT NULL,
    completed_at TEXT,
    failure_code TEXT,
    failure_message TEXT,
    failure_detail TEXT
);
CREATE TABLE IF NOT EXISTS operation_events (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    id TEXT NOT NULL UNIQUE,
    operation_id TEXT NOT NULL REFERENCES operations(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    message TEXT NOT NULL,
    succeeded INTEGER NOT NULL,
    occurred_at TEXT NOT NULL,
    path TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS operation_events_operation_sequence
    ON operation_events(operation_id, sequence);
CREATE INDEX IF NOT EXISTS operations_started_at
    ON operations(started_at DESC, id DESC);`
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("initialize audit schema: %w", err)
	}
	if err := ensurePluginOperationColumn(ctx, tx); err != nil {
		return err
	}
	if err := ensureMCPOperationColumn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit audit schema transaction: %w", err)
	}
	return nil
}

func (s *AuditStore) StartOperation(ctx context.Context, operation domain.Operation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin start operation transaction: %w", err)
	}
	defer tx.Rollback()

	completedAt, failureCode, failureMessage, failureDetail := operationValues(operation)
	_, err = tx.ExecContext(ctx, `
INSERT INTO operations (
    id, plan_id, skill_id, plugin_id, mcp_server_id, kind, status, rolled_back, started_at, completed_at,
    failure_code, failure_message, failure_detail
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		operation.ID,
		operation.PlanID,
		operation.SkillID,
		operation.PluginID,
		operation.MCPServerID,
		string(operation.Kind),
		string(operation.Status),
		operation.RolledBack,
		formatAuditTime(operation.StartedAt),
		completedAt,
		failureCode,
		failureMessage,
		failureDetail,
	)
	if err != nil {
		return fmt.Errorf("insert operation %q: %w", operation.ID, err)
	}
	for _, event := range operation.Events {
		if err := insertOperationEvent(ctx, tx, event); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit start operation %q: %w", operation.ID, err)
	}
	return nil
}

func (s *AuditStore) AppendEvent(ctx context.Context, event domain.OperationEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin append event transaction: %w", err)
	}
	defer tx.Rollback()

	if err := insertOperationEvent(ctx, tx, event); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit event %q: %w", event.ID, err)
	}
	return nil
}

func (s *AuditStore) CompleteOperation(ctx context.Context, operation domain.Operation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin complete operation transaction: %w", err)
	}
	defer tx.Rollback()

	completedAt, failureCode, failureMessage, failureDetail := operationValues(operation)
	result, err := tx.ExecContext(ctx, `
UPDATE operations
SET plan_id = ?, skill_id = ?, plugin_id = ?, mcp_server_id = ?, kind = ?, status = ?, rolled_back = ?, started_at = ?,
    completed_at = ?, failure_code = ?, failure_message = ?, failure_detail = ?
WHERE id = ?`,
		operation.PlanID,
		operation.SkillID,
		operation.PluginID,
		operation.MCPServerID,
		string(operation.Kind),
		string(operation.Status),
		operation.RolledBack,
		formatAuditTime(operation.StartedAt),
		completedAt,
		failureCode,
		failureMessage,
		failureDetail,
		operation.ID,
	)
	if err != nil {
		return fmt.Errorf("update operation %q: %w", operation.ID, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read update result for operation %q: %w", operation.ID, err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: %s", ErrOperationNotFound, operation.ID)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit operation %q: %w", operation.ID, err)
	}
	return nil
}

func (s *AuditStore) ListOperations(ctx context.Context) ([]domain.Operation, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin list operations transaction: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, operationSelect+` ORDER BY started_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("query operations: %w", err)
	}
	operations := make([]domain.Operation, 0)
	for rows.Next() {
		operation, err := scanOperation(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		operations = append(operations, operation)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close operations rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate operations: %w", err)
	}

	for i := range operations {
		events, err := queryOperationEvents(ctx, tx, operations[i].ID)
		if err != nil {
			return nil, err
		}
		operations[i].Events = events
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit list operations transaction: %w", err)
	}
	return operations, nil
}

func (s *AuditStore) GetOperation(ctx context.Context, id string) (domain.Operation, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.Operation{}, fmt.Errorf("begin get operation transaction: %w", err)
	}
	defer tx.Rollback()

	operation, err := scanOperation(tx.QueryRowContext(ctx, operationSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Operation{}, fmt.Errorf("%w: %s", ErrOperationNotFound, id)
	}
	if err != nil {
		return domain.Operation{}, err
	}
	operation.Events, err = queryOperationEvents(ctx, tx, id)
	if err != nil {
		return domain.Operation{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Operation{}, fmt.Errorf("commit get operation %q transaction: %w", id, err)
	}
	return operation, nil
}

const operationSelect = `
SELECT id, plan_id, skill_id, plugin_id, mcp_server_id, kind, status, rolled_back, started_at, completed_at,
       failure_code, failure_message, failure_detail
FROM operations`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOperation(scanner rowScanner) (domain.Operation, error) {
	var operation domain.Operation
	var kind, status, startedAt string
	var rolledBack bool
	var completedAt, failureCode, failureMessage, failureDetail sql.NullString
	if err := scanner.Scan(
		&operation.ID,
		&operation.PlanID,
		&operation.SkillID,
		&operation.PluginID,
		&operation.MCPServerID,
		&kind,
		&status,
		&rolledBack,
		&startedAt,
		&completedAt,
		&failureCode,
		&failureMessage,
		&failureDetail,
	); err != nil {
		return domain.Operation{}, err
	}

	parsedStartedAt, err := parseAuditTime(startedAt)
	if err != nil {
		return domain.Operation{}, fmt.Errorf("parse operation %q start time: %w", operation.ID, err)
	}
	operation.Kind = domain.PlanKind(kind)
	operation.Status = domain.OperationStatus(status)
	operation.RolledBack = rolledBack
	operation.StartedAt = parsedStartedAt
	operation.Events = []domain.OperationEvent{}
	if completedAt.Valid {
		parsedCompletedAt, err := parseAuditTime(completedAt.String)
		if err != nil {
			return domain.Operation{}, fmt.Errorf("parse operation %q completion time: %w", operation.ID, err)
		}
		operation.CompletedAt = &parsedCompletedAt
	}
	if failureCode.Valid || failureMessage.Valid || failureDetail.Valid {
		operation.Failure = &domain.OperationFailure{Error: domain.OperationError{
			Code:    failureCode.String,
			Message: failureMessage.String,
			Detail:  failureDetail.String,
		}}
	}
	return operation, nil
}

func ensurePluginOperationColumn(ctx context.Context, tx *sql.Tx) error {
	var count int
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM pragma_table_info('operations') WHERE name = 'plugin_id'`,
	).Scan(&count); err != nil {
		return fmt.Errorf("inspect operations plugin_id column: %w", err)
	}
	if count != 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE operations ADD COLUMN plugin_id TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add operations plugin_id column: %w", err)
	}
	return nil
}

func ensureMCPOperationColumn(ctx context.Context, tx *sql.Tx) error {
	var count int
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM pragma_table_info('operations') WHERE name = 'mcp_server_id'`,
	).Scan(&count); err != nil {
		return fmt.Errorf("inspect operations mcp_server_id column: %w", err)
	}
	if count != 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE operations ADD COLUMN mcp_server_id TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add operations mcp_server_id column: %w", err)
	}
	return nil
}

func insertOperationEvent(ctx context.Context, tx *sql.Tx, event domain.OperationEvent) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO operation_events (id, operation_id, kind, message, succeeded, occurred_at, path)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.ID,
		event.OperationID,
		event.Kind,
		event.Message,
		event.Succeeded,
		formatAuditTime(event.OccurredAt),
		event.Path,
	)
	if err != nil {
		return fmt.Errorf("insert operation event %q: %w", event.ID, err)
	}
	return nil
}

func queryOperationEvents(ctx context.Context, tx *sql.Tx, operationID string) ([]domain.OperationEvent, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT id, operation_id, kind, message, succeeded, occurred_at, path
FROM operation_events
WHERE operation_id = ?
ORDER BY sequence`, operationID)
	if err != nil {
		return nil, fmt.Errorf("query events for operation %q: %w", operationID, err)
	}
	defer rows.Close()

	events := make([]domain.OperationEvent, 0)
	for rows.Next() {
		var event domain.OperationEvent
		var occurredAt string
		if err := rows.Scan(
			&event.ID,
			&event.OperationID,
			&event.Kind,
			&event.Message,
			&event.Succeeded,
			&occurredAt,
			&event.Path,
		); err != nil {
			return nil, fmt.Errorf("scan event for operation %q: %w", operationID, err)
		}
		parsedOccurredAt, err := parseAuditTime(occurredAt)
		if err != nil {
			return nil, fmt.Errorf("parse event %q time: %w", event.ID, err)
		}
		event.OccurredAt = parsedOccurredAt
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events for operation %q: %w", operationID, err)
	}
	return events, nil
}

func operationValues(operation domain.Operation) (completedAt, failureCode, failureMessage, failureDetail any) {
	if operation.CompletedAt != nil {
		completedAt = formatAuditTime(*operation.CompletedAt)
	}
	if operation.Failure != nil {
		failureCode = operation.Failure.Error.Code
		failureMessage = operation.Failure.Error.Message
		failureDetail = operation.Failure.Error.Detail
	}
	return completedAt, failureCode, failureMessage, failureDetail
}

func formatAuditTime(value time.Time) string {
	return value.Format(time.RFC3339Nano)
}

func parseAuditTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, value)
}
