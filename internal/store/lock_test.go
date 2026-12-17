// TC-014: 跨进程文件锁、原子写与安全备份边界
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestApplyLockAcquireWritesMetadataAndReleaseRemovesLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "locks", "apply.lock")
	lock := NewApplyLock(path)

	release, err := lock.Acquire("operation-123")
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var metadata struct {
		OperationID string    `json:"operationId"`
		PID         int       `json:"pid"`
		Time        time.Time `json:"time"`
		Token       string    `json:"token"`
	}
	if err := json.Unmarshal(data, &metadata); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if metadata.OperationID != "operation-123" {
		t.Fatalf("operationId = %q, want %q", metadata.OperationID, "operation-123")
	}
	if metadata.PID != os.Getpid() {
		t.Fatalf("pid = %d, want %d", metadata.PID, os.Getpid())
	}
	if metadata.Time.IsZero() {
		t.Fatal("time is zero")
	}
	if metadata.Token == "" {
		t.Fatal("token is empty")
	}

	if err := release(); err != nil {
		t.Fatalf("release() error = %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Stat() after release error = %v, want os.ErrNotExist", err)
	}
}

func TestApplyLockAcquireExistingLockReturnsSentinel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apply.lock")
	lock := NewApplyLock(path)
	release, err := lock.Acquire("operation-1")
	if err != nil {
		t.Fatalf("first Acquire() error = %v", err)
	}
	t.Cleanup(func() { _ = release() })

	if _, err := lock.Acquire("operation-2"); !errors.Is(err, ErrApplyLocked) {
		t.Fatalf("second Acquire() error = %v, want ErrApplyLocked", err)
	}
}

func TestApplyLockRejectsUnsafeOperationIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apply.lock")
	lock := NewApplyLock(path)
	tests := []string{
		"",
		".",
		"..",
		"../escape",
		"nested/escape",
		`..\escape`,
		string(filepath.Separator) + "absolute",
	}

	for _, operationID := range tests {
		t.Run(operationID, func(t *testing.T) {
			if _, err := lock.Acquire(operationID); err == nil {
				t.Fatal("Acquire() error = nil, want invalid operation ID error")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("Stat() error = %v, want os.ErrNotExist", err)
			}
		})
	}
}

func TestApplyLockDoesNotStealCrashLeftLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apply.lock")
	metadata := []byte(`{"operationId":"crashed-operation","pid":999999,"time":"2020-01-01T00:00:00Z","token":"stale-token"}`)
	if err := os.WriteFile(path, metadata, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := NewApplyLock(path).Acquire("operation-2"); !errors.Is(err, ErrApplyLocked) {
		t.Fatalf("Acquire() error = %v, want ErrApplyLocked", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != string(metadata) {
		t.Fatalf("lock contents = %q, want %q", got, metadata)
	}
}

func TestApplyLockReleaseDoesNotRemoveReplacementLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apply.lock")
	release, err := NewApplyLock(path).Acquire("operation-1")
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	replacement := []byte(`{"operationId":"operation-2","pid":456,"time":"2026-07-15T00:00:00Z","token":"replacement-token"}`)
	if err := os.WriteFile(path, replacement, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := release(); err != nil {
		t.Fatalf("release() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() replacement error = %v", err)
	}
	if string(got) != string(replacement) {
		t.Fatalf("replacement lock contents = %q, want %q", got, replacement)
	}
}
