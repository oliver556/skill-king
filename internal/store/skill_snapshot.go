package store

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type SkillSnapshotStore struct {
	root string
}

func NewSkillSnapshotStore(root string) *SkillSnapshotStore {
	return &SkillSnapshotStore{root: root}
}

func (s *SkillSnapshotStore) Path(contentHash string) (string, error) {
	if !filepath.IsAbs(s.root) {
		return "", fmt.Errorf("skill snapshot root must be absolute: %q", s.root)
	}
	digest := strings.TrimPrefix(contentHash, "sha256:")
	if len(digest) != 64 {
		return "", fmt.Errorf("invalid skill snapshot hash %q", contentHash)
	}
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != 32 {
		return "", fmt.Errorf("invalid skill snapshot hash %q", contentHash)
	}
	return filepath.Join(filepath.Clean(s.root), digest), nil
}

func (s *SkillSnapshotStore) Save(sourcePath, contentHash string) (string, error) {
	targetPath, err := s.Path(contentHash)
	if err != nil {
		return "", err
	}
	if info, err := os.Lstat(targetPath); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("skill snapshot target is not a directory: %q", targetPath)
		}
		return targetPath, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect skill snapshot %q: %w", targetPath, err)
	}
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return "", fmt.Errorf("inspect skill snapshot source %q: %w", sourcePath, err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("skill snapshot source is not a directory: %q", sourcePath)
	}
	if err := os.MkdirAll(s.root, 0o700); err != nil {
		return "", fmt.Errorf("create skill snapshot root: %w", err)
	}
	temporaryPath, err := os.MkdirTemp(s.root, ".snapshot-")
	if err != nil {
		return "", fmt.Errorf("create skill snapshot staging directory: %w", err)
	}
	if err := os.Remove(temporaryPath); err != nil {
		return "", fmt.Errorf("prepare skill snapshot staging directory: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(temporaryPath)
		}
	}()
	if err := copyBackupPath(sourcePath, temporaryPath); err != nil {
		return "", fmt.Errorf("copy skill snapshot: %w", err)
	}
	if err := os.Rename(temporaryPath, targetPath); err != nil {
		if _, inspectErr := os.Lstat(targetPath); inspectErr == nil {
			return targetPath, nil
		}
		return "", fmt.Errorf("activate skill snapshot: %w", err)
	}
	keep = true
	return targetPath, nil
}
