package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const backupMetadataVersion = 1

type BackupStore struct {
	backupDir    string
	allowedRoots []string
}

type backupMetadata struct {
	Version     int           `json:"version"`
	OperationID string        `json:"operationId"`
	Entries     []backupEntry `json:"entries"`
}

type backupEntry struct {
	TargetPath   string `json:"targetPath"`
	SnapshotPath string `json:"snapshotPath,omitempty"`
	Existed      bool   `json:"existed"`
}

func NewBackupStore(backupDir string, allowedRoots []string) *BackupStore {
	return &BackupStore{
		backupDir:    backupDir,
		allowedRoots: append([]string(nil), allowedRoots...),
	}
}

func (s *BackupStore) Backup(operationID string, paths []string) error {
	operationDir, err := s.operationDir(operationID)
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := s.validateTargetPath(path); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(s.backupDir, 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}
	if err := os.Mkdir(operationDir, 0o700); err != nil {
		return fmt.Errorf("create backup for operation %q: %w", operationID, err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(operationDir)
		}
	}()

	metadata := backupMetadata{
		Version:     backupMetadataVersion,
		OperationID: operationID,
		Entries:     make([]backupEntry, 0, len(paths)),
	}
	for index, targetPath := range paths {
		entry := backupEntry{TargetPath: targetPath}
		_, err := os.Lstat(targetPath)
		if errors.Is(err, os.ErrNotExist) {
			metadata.Entries = append(metadata.Entries, entry)
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect backup target %q: %w", targetPath, err)
		}

		entry.Existed = true
		entry.SnapshotPath = filepath.ToSlash(filepath.Join("snapshots", fmt.Sprintf("%06d", index)))
		snapshotPath, err := secureSnapshotPath(operationDir, entry.SnapshotPath)
		if err != nil {
			return err
		}
		if err := copyBackupPath(targetPath, snapshotPath); err != nil {
			return fmt.Errorf("snapshot %q: %w", targetPath, err)
		}
		metadata.Entries = append(metadata.Entries, entry)
	}

	if err := writeBackupMetadata(filepath.Join(operationDir, "metadata.json"), metadata); err != nil {
		return err
	}
	keep = true
	return nil
}

func (s *BackupStore) Restore(operationID string) error {
	operationDir, err := s.operationDir(operationID)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(operationDir, "metadata.json"))
	if err != nil {
		return fmt.Errorf("read backup metadata for operation %q: %w", operationID, err)
	}
	var metadata backupMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return fmt.Errorf("decode backup metadata for operation %q: %w", operationID, err)
	}
	if metadata.Version != backupMetadataVersion {
		return fmt.Errorf("unsupported backup metadata version %d", metadata.Version)
	}
	if metadata.OperationID != operationID {
		return fmt.Errorf("backup metadata operation ID %q does not match %q", metadata.OperationID, operationID)
	}

	snapshotPaths := make([]string, len(metadata.Entries))
	for index, entry := range metadata.Entries {
		if err := s.validateTargetPath(entry.TargetPath); err != nil {
			return fmt.Errorf("validate restore target: %w", err)
		}
		if !entry.Existed {
			if entry.SnapshotPath != "" {
				return fmt.Errorf("missing backup target %q has snapshot path", entry.TargetPath)
			}
			continue
		}
		snapshotPath, err := secureSnapshotPath(operationDir, entry.SnapshotPath)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(snapshotPath); err != nil {
			return fmt.Errorf("inspect snapshot for %q: %w", entry.TargetPath, err)
		}
		snapshotPaths[index] = snapshotPath
	}

	for index := len(metadata.Entries) - 1; index >= 0; index-- {
		entry := metadata.Entries[index]
		if err := os.RemoveAll(entry.TargetPath); err != nil {
			return fmt.Errorf("remove current target %q: %w", entry.TargetPath, err)
		}
		if !entry.Existed {
			continue
		}
		if err := copyBackupPath(snapshotPaths[index], entry.TargetPath); err != nil {
			return fmt.Errorf("restore target %q: %w", entry.TargetPath, err)
		}
	}
	return nil
}

func (s *BackupStore) validateTargetPath(targetPath string) error {
	if !filepath.IsAbs(targetPath) {
		return fmt.Errorf("backup target path must be absolute: %q", targetPath)
	}
	cleanTarget := filepath.Clean(targetPath)
	if isFilesystemRoot(cleanTarget) {
		return fmt.Errorf("backup target cannot be filesystem root: %q", targetPath)
	}

	resolvedTarget, err := resolveBackupTargetPath(cleanTarget)
	if err != nil {
		return fmt.Errorf("resolve backup target %q: %w", targetPath, err)
	}
	if isFilesystemRoot(resolvedTarget) {
		return fmt.Errorf("backup target resolves to filesystem root: %q", targetPath)
	}

	resolvedBackupDir, err := resolveBackupPath(s.backupDir)
	if err != nil {
		return fmt.Errorf("resolve backup directory %q: %w", s.backupDir, err)
	}
	if pathWithinOrEqual(filepath.Clean(s.backupDir), cleanTarget) || pathWithinOrEqual(resolvedBackupDir, resolvedTarget) {
		return fmt.Errorf("backup target is inside backup directory: %q", targetPath)
	}

	resolvedRoots := make([]string, 0, len(s.allowedRoots))
	for _, allowedRoot := range s.allowedRoots {
		if !filepath.IsAbs(allowedRoot) {
			return fmt.Errorf("allowed backup root must be absolute: %q", allowedRoot)
		}
		resolvedRoot, err := resolveBackupPath(allowedRoot)
		if err != nil {
			return fmt.Errorf("resolve allowed backup root %q: %w", allowedRoot, err)
		}
		resolvedRoots = append(resolvedRoots, resolvedRoot)
	}
	for _, resolvedRoot := range resolvedRoots {
		if resolvedTarget == resolvedRoot {
			return fmt.Errorf("backup target cannot be allowed root itself: %q", targetPath)
		}
	}
	for _, resolvedRoot := range resolvedRoots {
		if pathWithin(resolvedRoot, resolvedTarget) {
			return nil
		}
	}
	return fmt.Errorf("backup target is outside allowed roots: %q", targetPath)
}

func resolveBackupTargetPath(path string) (string, error) {
	cleanPath := filepath.Clean(path)
	info, err := os.Lstat(cleanPath)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		resolvedParent, err := resolveBackupPath(filepath.Dir(cleanPath))
		if err != nil {
			return "", err
		}
		return filepath.Join(resolvedParent, filepath.Base(cleanPath)), nil
	}
	return resolveBackupPath(cleanPath)
}

func resolveBackupPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be absolute: %q", path)
	}
	current := filepath.Clean(path)
	missingParts := make([]string, 0)
	for {
		_, err := os.Lstat(current)
		if err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if err != nil {
				return "", err
			}
			for index := len(missingParts) - 1; index >= 0; index-- {
				resolved = filepath.Join(resolved, missingParts[index])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missingParts = append(missingParts, filepath.Base(current))
		current = parent
	}
}

func isFilesystemRoot(path string) bool {
	cleanPath := filepath.Clean(path)
	return filepath.Dir(cleanPath) == cleanPath
}

func pathWithin(root, path string) bool {
	relativePath, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relativePath != "." && relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) && !filepath.IsAbs(relativePath)
}

func pathWithinOrEqual(root, path string) bool {
	return filepath.Clean(root) == filepath.Clean(path) || pathWithin(root, path)
}

func (s *BackupStore) operationDir(operationID string) (string, error) {
	isEmptyOrDot := operationID == "" || operationID == "." || operationID == ".."
	hasPathSyntax := filepath.IsAbs(operationID) || strings.ContainsAny(operationID, `/\`)
	hasNUL := strings.ContainsRune(operationID, 0)
	if isEmptyOrDot || hasPathSyntax || hasNUL {
		return "", fmt.Errorf("invalid operation ID %q", operationID)
	}
	return filepath.Join(s.backupDir, operationID), nil
}

func secureSnapshotPath(operationDir, relativePath string) (string, error) {
	if relativePath == "" || filepath.IsAbs(relativePath) || strings.ContainsRune(relativePath, 0) || strings.Contains(relativePath, `\`) {
		return "", fmt.Errorf("invalid snapshot path %q", relativePath)
	}
	cleanPath := filepath.Clean(filepath.FromSlash(relativePath))
	if cleanPath == "." || cleanPath == ".." || strings.HasPrefix(cleanPath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid snapshot path %q", relativePath)
	}
	fullPath := filepath.Join(operationDir, cleanPath)
	relativeToOperation, err := filepath.Rel(operationDir, fullPath)
	if err != nil || relativeToOperation == ".." || strings.HasPrefix(relativeToOperation, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("snapshot path escapes operation directory: %q", relativePath)
	}
	return fullPath, nil
}

func writeBackupMetadata(path string, metadata backupMetadata) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("encode backup metadata: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create backup metadata: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write backup metadata: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync backup metadata: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close backup metadata: %w", err)
	}
	return nil
}

func copyBackupPath(sourcePath, targetPath string) error {
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(sourcePath)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		return os.Symlink(target, targetPath)
	}
	if info.IsDir() {
		if err := os.MkdirAll(targetPath, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(sourcePath)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyBackupPath(filepath.Join(sourcePath, entry.Name()), filepath.Join(targetPath, entry.Name())); err != nil {
				return err
			}
		}
		return os.Chmod(targetPath, info.Mode().Perm())
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("unsupported backup file type %v", info.Mode().Type())
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		_ = target.Close()
		if !keep {
			_ = os.Remove(targetPath)
		}
	}()
	if _, err := io.Copy(target, source); err != nil {
		return err
	}
	if err := target.Sync(); err != nil {
		return err
	}
	if err := target.Close(); err != nil {
		return err
	}
	keep = true
	return nil
}
