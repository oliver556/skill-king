package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

var ErrToolOperationNotFound = errors.New("tool operation not found")

type ToolIdempotencyRecord struct {
	Key         string
	ToolID      domain.ToolID
	Action      domain.ToolAction
	OperationID string
}

type ToolStore struct{ db *sql.DB }

func NewToolStore(db *sql.DB) (*ToolStore, error) {
	store := &ToolStore{db: db}
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS tool_snapshots (
  tool_id TEXT PRIMARY KEY,
  payload TEXT NOT NULL,
  detected_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS tool_operations (
  id TEXT PRIMARY KEY,
  tool_id TEXT NOT NULL,
  action TEXT NOT NULL,
  status TEXT NOT NULL,
  payload TEXT NOT NULL,
  started_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS tool_operations_started ON tool_operations(started_at DESC, id DESC);
CREATE TABLE IF NOT EXISTS tool_idempotency_keys (
  key TEXT PRIMARY KEY,
  tool_id TEXT NOT NULL,
  action TEXT NOT NULL,
  operation_id TEXT NOT NULL REFERENCES tool_operations(id)
);
CREATE TABLE IF NOT EXISTS tool_settings (
  id TEXT PRIMARY KEY,
  payload TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`)
	if err != nil {
		return nil, fmt.Errorf("initialize tool store: %w", err)
	}
	return store, nil
}

func (s *ToolStore) SaveSnapshot(ctx context.Context, snapshot domain.ToolSnapshot) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO tool_snapshots(tool_id,payload,detected_at) VALUES(?,?,?) ON CONFLICT(tool_id) DO UPDATE SET payload=excluded.payload, detected_at=excluded.detected_at`, snapshot.Definition.ID, payload, snapshot.DetectedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *ToolStore) LoadSnapshots(ctx context.Context) ([]domain.ToolSnapshot, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM tool_snapshots ORDER BY tool_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.ToolSnapshot{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var snapshot domain.ToolSnapshot
		if err := json.Unmarshal(payload, &snapshot); err != nil {
			return nil, err
		}
		result = append(result, snapshot)
	}
	return result, rows.Err()
}

func (s *ToolStore) SaveOperation(ctx context.Context, operation domain.ToolOperation, idempotencyKey string) error {
	payload, err := json.Marshal(operation)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO tool_operations(id,tool_id,action,status,payload,started_at) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET status=excluded.status,payload=excluded.payload`, operation.ID, operation.ToolID, operation.Action, operation.Status, payload, operation.StartedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	if idempotencyKey != "" {
		_, err = tx.ExecContext(ctx, `INSERT INTO tool_idempotency_keys(key,tool_id,action,operation_id) VALUES(?,?,?,?) ON CONFLICT(key) DO NOTHING`, idempotencyKey, operation.ToolID, operation.Action, operation.ID)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *ToolStore) GetOperation(ctx context.Context, id string) (domain.ToolOperation, error) {
	var payload []byte
	err := s.db.QueryRowContext(ctx, `SELECT payload FROM tool_operations WHERE id=?`, id).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ToolOperation{}, ErrToolOperationNotFound
	}
	if err != nil {
		return domain.ToolOperation{}, err
	}
	var operation domain.ToolOperation
	if err := json.Unmarshal(payload, &operation); err != nil {
		return domain.ToolOperation{}, err
	}
	return operation, nil
}

func (s *ToolStore) ListOperations(ctx context.Context) ([]domain.ToolOperation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM tool_operations ORDER BY started_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.ToolOperation{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var operation domain.ToolOperation
		if err := json.Unmarshal(payload, &operation); err != nil {
			return nil, err
		}
		result = append(result, operation)
	}
	return result, rows.Err()
}

func (s *ToolStore) GetIdempotency(ctx context.Context, key string) (ToolIdempotencyRecord, bool, error) {
	var record ToolIdempotencyRecord
	record.Key = key
	err := s.db.QueryRowContext(ctx, `SELECT tool_id,action,operation_id FROM tool_idempotency_keys WHERE key=?`, key).Scan(&record.ToolID, &record.Action, &record.OperationID)
	if errors.Is(err, sql.ErrNoRows) {
		return ToolIdempotencyRecord{}, false, nil
	}
	return record, err == nil, err
}

func (s *ToolStore) InterruptActive(ctx context.Context, now time.Time) error {
	operations, err := s.ListOperations(ctx)
	if err != nil {
		return err
	}
	for _, operation := range operations {
		if !operation.Status.Active() {
			continue
		}
		operation.Status = domain.ToolOperationFailed
		operation.CompletedAt = &now
		operation.Failure = &domain.ToolOperationFailure{Code: "operation_interrupted", Message: "Tool operation was interrupted by a service restart"}
		if err := s.SaveOperation(ctx, operation, ""); err != nil {
			return err
		}
	}
	return nil
}

func (s *ToolStore) LoadSettings(ctx context.Context) (domain.ToolSettings, bool, error) {
	var payload []byte
	err := s.db.QueryRowContext(ctx, `SELECT payload FROM tool_settings WHERE id='default'`).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DefaultToolSettings(), false, nil
	}
	if err != nil {
		return domain.ToolSettings{}, false, err
	}
	var settings domain.ToolSettings
	if err := json.Unmarshal(payload, &settings); err != nil {
		return domain.ToolSettings{}, false, err
	}
	normalized, err := settings.Normalized()
	if err != nil {
		return domain.DefaultToolSettings(), true, nil
	}
	return normalized, true, nil
}

func (s *ToolStore) SaveSettings(ctx context.Context, settings domain.ToolSettings, now time.Time) error {
	normalized, err := settings.Normalized()
	if err != nil {
		return err
	}
	payload, err := json.Marshal(normalized)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO tool_settings(id,payload,updated_at) VALUES('default',?,?) ON CONFLICT(id) DO UPDATE SET payload=excluded.payload, updated_at=excluded.updated_at`, payload, now.UTC().Format(time.RFC3339Nano))
	return err
}
