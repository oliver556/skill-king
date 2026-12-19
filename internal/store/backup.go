// REQ-010, REQ-016: 写入前强制备份与恢复引擎
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const backupMetadataVersion = 1

var ErrBackupNotFound = errors.New("backup not found")

type BackupPathState struct {
	Existed       bool   `json:"existed"`
	Kind          string `json:"kind,omitempty"`
	SymlinkTarget string `json:"symlinkTarget,omitempty"`
	ContentHash   string `json:"contentHash,omitempty"`
}

func (s BackupPathState) Equal(other BackupPathState) bool {
	return s.Existed == other.Existed &&
		s.Kind == other.Kind &&
		s.SymlinkTarget == other.SymlinkTarget &&
		s.ContentHash == other.ContentHash
}

type BackupEntryInfo struct {
	TargetPath   string           `json:"targetPath"`
	SnapshotPath string           `json:"snapshotPath,omitempty"`
	Existed      bool             `json:"existed"`
	BeforeState  *BackupPathState `json:"beforeState,omitempty"`
	PostState    *BackupPathState `json:"postState,omitempty"`
}

type BackupInfo struct {
	OperationID string            `json:"operationId"`
	BackupDir   string            `json:"backupDir"`
	Entries     []BackupEntryInfo `json:"entries"`
}

type BackupStore struct {
	backupDir    string
	allowedRoots []string
	allowedFiles []string
}

type backupMetadata struct {
	Version     int           `json:"version"`
	OperationID string        `json:"operationId"`
	Entries     []backupEntry `json:"entries"`
}

type backupEntry struct {
	TargetPath   string           `json:"targetPath"`
	SnapshotPath string           `json:"snapshotPath,omitempty"`
	Existed      bool             `json:"existed"`
	BeforeState  *BackupPathState `json:"beforeState,omitempty"`
	PostState    *BackupPathState `json:"postState,omitempty"`
}

func NewBackupStore(backupDir string, allowedRoots []string) *BackupStore {
	return NewBackupStoreWithAllowedFiles(backupDir, allowedRoots, nil)
}

func NewBackupStoreWithAllowedFiles(backupDir string, allowedRoots []string, allowedFiles []string) *BackupStore {
	return &BackupStore{
		backupDir:    backupDir,
		allowedRoots: append([]string(nil), allowedRoots...),
		allowedFiles: append([]string(nil), allowedFiles...),
	}
}

func (s *BackupStore) Backup(operationID string, paths []string) error {
	operationDir, err := s.operationDir(operationID)
	if err != nil {
		return err
	}
	uniquePaths := make([]string, 0, len(paths))
	seenPaths := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		if err := s.validateTargetPath(path); err != nil {
			return err
		}
		cleaned := filepath.Clean(path)
		if _, exists := seenPaths[cleaned]; exists {
			continue
		}
		seenPaths[cleaned] = struct{}{}
		uniquePaths = append(uniquePaths, path)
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
		Entries:     make([]backupEntry, 0, len(uniquePaths)),
	}
	for index, targetPath := range uniquePaths {
		entry := backupEntry{TargetPath: targetPath}
		_, err := os.Lstat(targetPath)
		if errors.Is(err, os.ErrNotExist) {
			missing := BackupPathState{Existed: false}
			entry.BeforeState = &missing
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
		beforeState, err := CaptureBackupPathState(snapshotPath)
		if err != nil {
			return fmt.Errorf("fingerprint snapshot %q: %w", targetPath, err)
		}
		entry.BeforeState = &beforeState
		metadata.Entries = append(metadata.Entries, entry)
	}

	if err := writeBackupMetadata(filepath.Join(operationDir, "metadata.json"), metadata); err != nil {
		return err
	}
	keep = true
	return nil
}

func (s *BackupStore) Restore(operationID string) error {
	_, metadata, snapshotPaths, err := s.loadValidatedMetadata(operationID)
	if err != nil {
		return err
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

func (s *BackupStore) HasBackup(operationID string) bool {
	operationDir, err := s.operationDir(operationID)
	if err != nil {
		return false
	}
	info, err := os.Stat(filepath.Join(operationDir, "metadata.json"))
	return err == nil && !info.IsDir()
}

func (s *BackupStore) BackupDirForOperation(operationID string) (string, error) {
	return s.operationDir(operationID)
}

func (s *BackupStore) Inspect(operationID string) (BackupInfo, error) {
	operationDir, metadata, snapshotPaths, err := s.loadValidatedMetadata(operationID)
	if err != nil {
		return BackupInfo{}, err
	}
	entries := make([]BackupEntryInfo, 0, len(metadata.Entries))
	for index, entry := range metadata.Entries {
		beforeState := entry.BeforeState
		if beforeState == nil {
			if !entry.Existed {
				missing := BackupPathState{Existed: false}
				beforeState = &missing
			} else {
				captured, err := CaptureBackupPathState(snapshotPaths[index])
				if err != nil {
					return BackupInfo{}, fmt.Errorf("fingerprint snapshot for %q: %w", entry.TargetPath, err)
				}
				beforeState = &captured
			}
		}
		var postCopy *BackupPathState
		if entry.PostState != nil {
			copied := *entry.PostState
			postCopy = &copied
		}
		beforeCopy := *beforeState
		entries = append(entries, BackupEntryInfo{
			TargetPath:   entry.TargetPath,
			SnapshotPath: snapshotPaths[index],
			Existed:      entry.Existed,
			BeforeState:  &beforeCopy,
			PostState:    postCopy,
		})
	}
	return BackupInfo{
		OperationID: metadata.OperationID,
		BackupDir:   operationDir,
		Entries:     entries,
	}, nil
}

func (s *BackupStore) RecordPostState(operationID string) error {
	operationDir, metadata, _, err := s.loadValidatedMetadata(operationID)
	if err != nil {
		return err
	}
	for index := range metadata.Entries {
		state, err := CaptureBackupPathState(metadata.Entries[index].TargetPath)
		if err != nil {
			return fmt.Errorf("capture post-operation state for %q: %w", metadata.Entries[index].TargetPath, err)
		}
		metadata.Entries[index].PostState = &state
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("encode backup metadata: %w", err)
	}
	if err := AtomicWriteFile(filepath.Join(operationDir, "metadata.json"), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("update backup metadata: %w", err)
	}
	return nil
}

func (s *BackupStore) loadValidatedMetadata(operationID string) (string, backupMetadata, []string, error) {
	operationDir, err := s.operationDir(operationID)
	if err != nil {
		return "", backupMetadata{}, nil, err
	}
	data, err := os.ReadFile(filepath.Join(operationDir, "metadata.json"))
	if errors.Is(err, os.ErrNotExist) {
		return "", backupMetadata{}, nil, fmt.Errorf("%w: %s", ErrBackupNotFound, operationID)
	}
	if err != nil {
		return "", backupMetadata{}, nil, fmt.Errorf("read backup metadata for operation %q: %w", operationID, err)
	}
	var metadata backupMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return "", backupMetadata{}, nil, fmt.Errorf("decode backup metadata for operation %q: %w", operationID, err)
	}
	if metadata.Version != backupMetadataVersion {
		return "", backupMetadata{}, nil, fmt.Errorf("unsupported backup metadata version %d", metadata.Version)
	}
	if metadata.OperationID != operationID {
		return "", backupMetadata{}, nil, fmt.Errorf("backup metadata operation ID %q does not match %q", metadata.OperationID, operationID)
	}

	snapshotPaths := make([]string, len(metadata.Entries))
	for index, entry := range metadata.Entries {
		if err := s.validateTargetPath(entry.TargetPath); err != nil {
			return "", backupMetadata{}, nil, fmt.Errorf("validate restore target: %w", err)
		}
		if !entry.Existed {
			if entry.SnapshotPath != "" {
				return "", backupMetadata{}, nil, fmt.Errorf("missing backup target %q has snapshot path", entry.TargetPath)
			}
			continue
		}
		snapshotPath, err := secureSnapshotPath(operationDir, entry.SnapshotPath)
		if err != nil {
			return "", backupMetadata{}, nil, err
		}
		if _, err := os.Lstat(snapshotPath); err != nil {
			return "", backupMetadata{}, nil, fmt.Errorf("inspect snapshot for %q: %w", entry.TargetPath, err)
		}
		snapshotPaths[index] = snapshotPath
	}
	return operationDir, metadata, snapshotPaths, nil
}

func CaptureBackupPathState(targetPath string) (BackupPathState, error) {
	info, err := os.Lstat(targetPath)
	if errors.Is(err, os.ErrNotExist) {
		return BackupPathState{Existed: false}, nil
	}
	if err != nil {
		return BackupPathState{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(targetPath)
		if err != nil {
			return BackupPathState{}, err
		}
		sum := sha256.Sum256([]byte("symlink\x00" + target))
		return BackupPathState{
			Existed:       true,
			Kind:          "symlink",
			SymlinkTarget: target,
			ContentHash:   "sha256:" + hex.EncodeToString(sum[:]),
		}, nil
	}
	if info.Mode().IsRegular() {
		fileHash, err := hashRegularFile(targetPath)
		if err != nil {
			return BackupPathState{}, err
		}
		return BackupPathState{
			Existed:     true,
			Kind:        "file",
			ContentHash: "sha256:" + fileHash,
		}, nil
	}
	if info.IsDir() {
		hasher := sha256.New()
		if err := hashDirectoryTree(hasher, targetPath, ""); err != nil {
			return BackupPathState{}, err
		}
		return BackupPathState{
			Existed:     true,
			Kind:        "dir",
			ContentHash: "sha256:" + hex.EncodeToString(hasher.Sum(nil)),
		}, nil
	}
	return BackupPathState{}, fmt.Errorf("unsupported path type %v", info.Mode().Type())
}

func hashRegularFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func hashDirectoryTree(hasher io.Writer, rootPath, relPrefix string) error {
	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(rootPath, name)
		relPath := name
		if relPrefix != "" {
			relPath = relPrefix + "/" + name
		}
		info, err := os.Lstat(fullPath)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(fullPath)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(hasher, "symlink\x00%s\x00%s\n", relPath, target)
		case info.IsDir():
			_, _ = fmt.Fprintf(hasher, "dir\x00%s\n", relPath)
			if err := hashDirectoryTree(hasher, fullPath, relPath); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			fileHash, err := hashRegularFile(fullPath)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(hasher, "file\x00%s\x00%s\n", relPath, fileHash)
		default:
			return fmt.Errorf("unsupported file type %v at %q", info.Mode().Type(), fullPath)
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
	for _, allowedFile := range s.allowedFiles {
		if !filepath.IsAbs(allowedFile) {
			return fmt.Errorf("allowed backup file must be absolute: %q", allowedFile)
		}
		resolvedAllowedFile, err := resolveBackupTargetPath(filepath.Clean(allowedFile))
		if err != nil {
			return fmt.Errorf("resolve allowed backup file %q: %w", allowedFile, err)
		}
		if resolvedTarget == resolvedAllowedFile {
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
