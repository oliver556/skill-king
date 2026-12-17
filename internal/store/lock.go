// REQ-010: 跨进程 Apply 文件锁互斥保护
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrApplyLocked = errors.New("apply locked")

type ApplyLock struct {
	path string
}

type applyLockMetadata struct {
	OperationID string    `json:"operationId"`
	PID         int       `json:"pid"`
	Time        time.Time `json:"time"`
	Token       string    `json:"token"`
}

func NewApplyLock(path string) *ApplyLock {
	return &ApplyLock{path: path}
}

func (l *ApplyLock) Acquire(operationID string) (func() error, error) {
	if err := validateOperationID(operationID); err != nil {
		return nil, err
	}
	token, err := newLockToken()
	if err != nil {
		return nil, err
	}
	metadata := applyLockMetadata{
		OperationID: operationID,
		PID:         os.Getpid(),
		Time:        time.Now().UTC(),
		Token:       token,
	}
	data, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("encode apply lock: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return nil, fmt.Errorf("create apply lock directory: %w", err)
	}

	file, err := os.OpenFile(l.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%w: %s", ErrApplyLocked, l.path)
	}
	if err != nil {
		return nil, fmt.Errorf("create apply lock: %w", err)
	}
	keep := false
	defer func() {
		_ = file.Close()
		if !keep {
			_ = os.Remove(l.path)
		}
	}()

	if _, err := file.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("write apply lock: %w", err)
	}
	if err := file.Sync(); err != nil {
		return nil, fmt.Errorf("sync apply lock: %w", err)
	}
	ownedFile, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat apply lock: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close apply lock: %w", err)
	}
	keep = true

	release := func() error {
		return releaseApplyLock(l.path, token, ownedFile)
	}
	return release, nil
}

func releaseApplyLock(path, token string, ownedFile os.FileInfo) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open apply lock for release: %w", err)
	}
	defer file.Close()

	currentFile, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat apply lock for release: %w", err)
	}
	if !os.SameFile(ownedFile, currentFile) {
		return nil
	}
	var metadata applyLockMetadata
	if err := json.NewDecoder(file).Decode(&metadata); err != nil {
		return fmt.Errorf("decode apply lock for release: %w", err)
	}
	if metadata.Token != token {
		return nil
	}

	pathFile, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat current apply lock: %w", err)
	}
	if !os.SameFile(currentFile, pathFile) {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove apply lock: %w", err)
	}
	return nil
}

func newLockToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate apply lock token: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

func validateOperationID(operationID string) error {
	isEmptyOrDot := operationID == "" || operationID == "." || operationID == ".."
	hasPathSyntax := filepath.IsAbs(operationID) || strings.ContainsAny(operationID, `/\`)
	hasNUL := strings.ContainsRune(operationID, 0)
	if isEmptyOrDot || hasPathSyntax || hasNUL {
		return fmt.Errorf("invalid operation ID %q", operationID)
	}
	return nil
}
