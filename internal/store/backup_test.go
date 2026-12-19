package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupAndRestorePreserveFileDirectoryAndSymlink(t *testing.T) {
	root := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	filePath := filepath.Join(root, "settings.json")
	dirPath := filepath.Join(root, "skills")
	symlinkPath := filepath.Join(root, "current")

	writeTestFile(t, filePath, []byte("original settings"), 0o600)
	writeTestFile(t, filepath.Join(dirPath, "nested", "SKILL.md"), []byte("original skill"), 0o640)
	if err := os.Symlink("skills", symlinkPath); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	store := NewBackupStore(backupDir, []string{root})
	if err := store.Backup("operation-1", []string{filePath, dirPath, symlinkPath}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}

	writeTestFile(t, filePath, []byte("changed settings"), 0o600)
	if err := os.RemoveAll(dirPath); err != nil {
		t.Fatalf("RemoveAll(%q) error = %v", dirPath, err)
	}
	writeTestFile(t, filepath.Join(dirPath, "replacement.txt"), []byte("replacement"), 0o644)
	if err := os.Remove(symlinkPath); err != nil {
		t.Fatalf("Remove(%q) error = %v", symlinkPath, err)
	}
	writeTestFile(t, symlinkPath, []byte("not a symlink"), 0o644)

	if err := store.Restore("operation-1"); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}

	assertTestFile(t, filePath, "original settings")
	assertTestFile(t, filepath.Join(dirPath, "nested", "SKILL.md"), "original skill")
	if _, err := os.Stat(filepath.Join(dirPath, "replacement.txt")); !os.IsNotExist(err) {
		t.Fatalf("Stat(replacement) error = %v, want os.ErrNotExist", err)
	}
	info, err := os.Lstat(symlinkPath)
	if err != nil {
		t.Fatalf("Lstat(%q) error = %v", symlinkPath, err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("restored mode = %v, want symlink", info.Mode())
	}
	target, err := os.Readlink(symlinkPath)
	if err != nil {
		t.Fatalf("Readlink(%q) error = %v", symlinkPath, err)
	}
	if target != "skills" {
		t.Fatalf("Readlink() = %q, want %q", target, "skills")
	}
}

func TestBackupRecordsMissingTargetAndRestoreRemovesCreatedPath(t *testing.T) {
	backupDir := filepath.Join(t.TempDir(), "backups")
	allowedRoot := t.TempDir()
	target := filepath.Join(allowedRoot, "created-by-apply")
	store := NewBackupStore(backupDir, []string{allowedRoot})

	if err := store.Backup("operation-2", []string{target}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(backupDir, "operation-2", "metadata.json"))
	if err != nil {
		t.Fatalf("ReadFile(metadata.json) error = %v", err)
	}
	var metadata backupMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		t.Fatalf("Unmarshal(metadata.json) error = %v", err)
	}
	if len(metadata.Entries) != 1 || metadata.Entries[0].Existed {
		t.Fatalf("metadata entries = %#v, want one missing entry", metadata.Entries)
	}

	writeTestFile(t, filepath.Join(target, "new.txt"), []byte("new"), 0o644)
	if err := store.Restore("operation-2"); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("Lstat(%q) error = %v, want os.ErrNotExist", target, err)
	}
}

func TestBackupSymlinkDoesNotFollowTarget(t *testing.T) {
	root := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	target := filepath.Join(root, "target.txt")
	link := filepath.Join(root, "link.txt")
	writeTestFile(t, target, []byte("secret target content"), 0o600)
	if err := os.Symlink("target.txt", link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	store := NewBackupStore(backupDir, []string{root})
	if err := store.Backup("operation-3", []string{link}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatalf("Remove(target) error = %v", err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatalf("Remove(link) error = %v", err)
	}

	if err := store.Restore("operation-3"); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("Lstat(link) error = %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("restored mode = %v, want symlink", info.Mode())
	}
	if _, err := os.Stat(link); !os.IsNotExist(err) {
		t.Fatalf("Stat(dangling link) error = %v, want os.ErrNotExist", err)
	}
}

func TestBackupAllowsFinalSymlinkToTargetOutsideAllowedRoot(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	link := filepath.Join(allowedRoot, "managed-skill")
	if err := os.Symlink(outsideRoot, link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	store := NewBackupStore(backupDir, []string{allowedRoot})
	if err := store.Backup("operation-external-link", []string{link}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatalf("Remove(link) error = %v", err)
	}
	if err := store.Restore("operation-external-link"); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}

	target, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("Readlink() error = %v", err)
	}
	if target != outsideRoot {
		t.Fatalf("Readlink() = %q, want %q", target, outsideRoot)
	}
}

func TestBackupStoreRejectsUnsafeOperationIDs(t *testing.T) {
	allowedRoot := t.TempDir()
	store := NewBackupStore(t.TempDir(), []string{allowedRoot})
	target := filepath.Join(allowedRoot, "target")
	unsafeIDs := []string{"", ".", "..", "../escape", "nested/escape", `..\escape`, string(filepath.Separator) + "absolute"}

	for _, id := range unsafeIDs {
		t.Run(id, func(t *testing.T) {
			if err := store.Backup(id, []string{target}); err == nil {
				t.Fatal("Backup() error = nil, want invalid operation ID error")
			}
			if err := store.Restore(id); err == nil {
				t.Fatal("Restore() error = nil, want invalid operation ID error")
			}
		})
	}
}

func TestRestoreRejectsEscapingSnapshotPath(t *testing.T) {
	backupDir := filepath.Join(t.TempDir(), "backups")
	allowedRoot := t.TempDir()
	target := filepath.Join(allowedRoot, "target.txt")
	writeTestFile(t, target, []byte("original"), 0o600)
	store := NewBackupStore(backupDir, []string{allowedRoot})

	if err := store.Backup("operation-4", []string{target}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	metadataPath := filepath.Join(backupDir, "operation-4", "metadata.json")
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		t.Fatalf("ReadFile(metadata) error = %v", err)
	}
	var metadata backupMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		t.Fatalf("Unmarshal(metadata) error = %v", err)
	}
	metadata.Entries[0].SnapshotPath = "../../escape"
	data, err = json.Marshal(metadata)
	if err != nil {
		t.Fatalf("Marshal(metadata) error = %v", err)
	}
	if err := os.WriteFile(metadataPath, data, 0o600); err != nil {
		t.Fatalf("WriteFile(metadata) error = %v", err)
	}
	writeTestFile(t, target, []byte("changed"), 0o600)

	if err := store.Restore("operation-4"); err == nil {
		t.Fatal("Restore() error = nil, want escaping snapshot path error")
	}
	assertTestFile(t, target, "changed")
}

func TestBackupRejectsTargetsOutsideAllowedRoots(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	outsideTarget := filepath.Join(outsideRoot, "outside.txt")
	writeTestFile(t, outsideTarget, []byte("outside"), 0o600)
	store := NewBackupStore(filepath.Join(t.TempDir(), "backups"), []string{allowedRoot})

	if err := store.Backup("operation-outside", []string{outsideTarget}); err == nil {
		t.Fatal("Backup() error = nil, want target outside allowed roots error")
	}
	assertTestFile(t, outsideTarget, "outside")
}

func TestBackupRejectsFilesystemRootAllowedRootAndBackupDir(t *testing.T) {
	allowedRoot := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	store := NewBackupStore(backupDir, []string{allowedRoot})
	targetInBackupDir := filepath.Join(backupDir, "operation-other", "snapshot")

	tests := []struct {
		name   string
		target string
	}{
		{name: "filesystem root", target: string(filepath.Separator)},
		{name: "allowed root", target: allowedRoot},
		{name: "backup directory", target: backupDir},
		{name: "inside backup directory", target: targetInBackupDir},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := store.Backup("operation-unsafe-target", []string{test.target}); err == nil {
				t.Fatalf("Backup(%q) error = nil, want unsafe target error", test.target)
			}
		})
	}
}

func TestBackupRejectsNestedAllowedRootItselfRegardlessOfRootOrder(t *testing.T) {
	outerRoot := t.TempDir()
	nestedRoot := filepath.Join(outerRoot, "nested")
	if err := os.Mkdir(nestedRoot, 0o755); err != nil {
		t.Fatalf("Mkdir(nestedRoot) error = %v", err)
	}
	store := NewBackupStore(filepath.Join(t.TempDir(), "backups"), []string{outerRoot, nestedRoot})

	if err := store.Backup("operation-nested-root", []string{nestedRoot}); err == nil {
		t.Fatal("Backup() error = nil, want nested allowed root itself error")
	}
}

func TestBackupRejectsExistingTargetThroughSymlinkParent(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	writeTestFile(t, filepath.Join(outsideRoot, "existing.txt"), []byte("outside"), 0o600)
	if err := os.Symlink(outsideRoot, filepath.Join(allowedRoot, "escape")); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	store := NewBackupStore(filepath.Join(t.TempDir(), "backups"), []string{allowedRoot})

	if err := store.Backup("operation-symlink-existing", []string{filepath.Join(allowedRoot, "escape", "existing.txt")}); err == nil {
		t.Fatal("Backup() error = nil, want symlink parent escape error")
	}
	assertTestFile(t, filepath.Join(outsideRoot, "existing.txt"), "outside")
}

func TestBackupRejectsMissingTargetThroughSymlinkParent(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	if err := os.Symlink(outsideRoot, filepath.Join(allowedRoot, "escape")); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	store := NewBackupStore(filepath.Join(t.TempDir(), "backups"), []string{allowedRoot})
	target := filepath.Join(allowedRoot, "escape", "missing", "target.txt")

	if err := store.Backup("operation-symlink-missing", []string{target}); err == nil {
		t.Fatal("Backup() error = nil, want missing target symlink parent escape error")
	}
}

func TestRestoreRejectsTamperedTargetOutsideAllowedRoots(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	target := filepath.Join(allowedRoot, "target.txt")
	outsideTarget := filepath.Join(outsideRoot, "outside.txt")
	writeTestFile(t, target, []byte("original"), 0o600)
	writeTestFile(t, outsideTarget, []byte("do not delete"), 0o600)
	store := NewBackupStore(backupDir, []string{allowedRoot})

	if err := store.Backup("operation-tampered", []string{target}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	metadataPath := filepath.Join(backupDir, "operation-tampered", "metadata.json")
	metadata := readTestBackupMetadata(t, metadataPath)
	metadata.Entries[0].TargetPath = outsideTarget
	writeTestBackupMetadata(t, metadataPath, metadata)
	writeTestFile(t, target, []byte("changed"), 0o600)

	if err := store.Restore("operation-tampered"); err == nil {
		t.Fatal("Restore() error = nil, want tampered target error")
	}
	assertTestFile(t, outsideTarget, "do not delete")
	assertTestFile(t, target, "changed")
}

func TestRestoreRejectsTargetEscapingThroughChangedSymlinkParent(t *testing.T) {
	allowedRoot := t.TempDir()
	outsideRoot := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	parent := filepath.Join(allowedRoot, "parent")
	if err := os.Mkdir(parent, 0o755); err != nil {
		t.Fatalf("Mkdir(parent) error = %v", err)
	}
	target := filepath.Join(parent, "created-by-apply")
	store := NewBackupStore(backupDir, []string{allowedRoot})

	if err := store.Backup("operation-parent-changed", []string{target}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	if err := os.Remove(parent); err != nil {
		t.Fatalf("Remove(parent) error = %v", err)
	}
	if err := os.Symlink(outsideRoot, parent); err != nil {
		t.Fatalf("Symlink(parent) error = %v", err)
	}
	writeTestFile(t, filepath.Join(outsideRoot, "created-by-apply"), []byte("do not delete"), 0o600)

	if err := store.Restore("operation-parent-changed"); err == nil {
		t.Fatal("Restore() error = nil, want changed symlink parent escape error")
	}
	assertTestFile(t, filepath.Join(outsideRoot, "created-by-apply"), "do not delete")
}

func TestBackupInspectRecordPostStateAndDriftDetection(t *testing.T) {
	root := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	filePath := filepath.Join(root, "assets.json")
	dirPath := filepath.Join(root, "skill-alpha")
	createdPath := filepath.Join(root, "created-later")

	writeTestFile(t, filePath, []byte(`{"v":1}`), 0o600)
	writeTestFile(t, filepath.Join(dirPath, "SKILL.md"), []byte("v1 content"), 0o644)

	backupStore := NewBackupStore(backupDir, []string{root})
	if backupStore.HasBackup("op-inspect") {
		t.Fatal("HasBackup() = true before backup")
	}
	if _, err := backupStore.Inspect("op-inspect"); err == nil {
		t.Fatal("Inspect() error = nil for missing backup")
	}

	if err := backupStore.Backup("op-inspect", []string{filePath, dirPath, createdPath, dirPath}); err != nil {
		t.Fatalf("Backup() error = %v", err)
	}
	if !backupStore.HasBackup("op-inspect") {
		t.Fatal("HasBackup() = false after backup")
	}

	// Simulate post-apply mutations
	writeTestFile(t, filePath, []byte(`{"v":2}`), 0o600)
	writeTestFile(t, filepath.Join(dirPath, "SKILL.md"), []byte("v2 content"), 0o644)
	writeTestFile(t, filepath.Join(createdPath, "marker.txt"), []byte("created"), 0o644)

	if err := backupStore.RecordPostState("op-inspect"); err != nil {
		t.Fatalf("RecordPostState() error = %v", err)
	}

	info, err := backupStore.Inspect("op-inspect")
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	// Duplicate dirPath must be deduplicated
	if len(info.Entries) != 3 {
		t.Fatalf("len(info.Entries) = %d, want 3", len(info.Entries))
	}
	if info.Entries[0].BeforeState == nil || info.Entries[0].PostState == nil {
		t.Fatalf("expected BeforeState and PostState for entry 0: %#v", info.Entries[0])
	}
	if info.Entries[0].BeforeState.Equal(*info.Entries[0].PostState) {
		t.Fatal("expected BeforeState != PostState after mutation")
	}
	if info.Entries[2].Existed || info.Entries[2].BeforeState.Existed || !info.Entries[2].PostState.Existed {
		t.Fatalf("unexpected state for newly created path: %#v", info.Entries[2])
	}

	// Current state matches PostState before external modification
	currentDir, err := CaptureBackupPathState(dirPath)
	if err != nil {
		t.Fatalf("CaptureBackupPathState(dirPath) error = %v", err)
	}
	if !currentDir.Equal(*info.Entries[1].PostState) {
		t.Fatal("expected current dir state to match recorded PostState")
	}

	// External edit causes drift
	writeTestFile(t, filepath.Join(dirPath, "SKILL.md"), []byte("v3 external"), 0o644)
	driftedDir, err := CaptureBackupPathState(dirPath)
	if err != nil {
		t.Fatalf("CaptureBackupPathState(dirPath) after edit error = %v", err)
	}
	if driftedDir.Equal(*info.Entries[1].PostState) {
		t.Fatal("expected drifted dir state to differ from PostState")
	}
}

func readTestBackupMetadata(t *testing.T, path string) backupMetadata {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	var metadata backupMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		t.Fatalf("Unmarshal(%q) error = %v", path, err)
	}
	return metadata
}

func writeTestBackupMetadata(t *testing.T, path string, metadata backupMetadata) {
	t.Helper()
	data, err := json.Marshal(metadata)
	if err != nil {
		t.Fatalf("Marshal(metadata) error = %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func writeTestFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func TestBackupStoreAllowedFilesPermitsExactFileWithoutOpeningHomeDir(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backups")
	claudeCfg := filepath.Join(home, ".claude.json")
	otherHomeFile := filepath.Join(home, ".zshrc")
	writeTestFile(t, claudeCfg, []byte(`{"projects":{},"mcpServers":{}}`), 0o600)
	writeTestFile(t, otherHomeFile, []byte("export PATH=$PATH\n"), 0o600)

	bs := NewBackupStoreWithAllowedFiles(backupDir, nil, []string{claudeCfg})
	if err := bs.Backup("op-claude-ok", []string{claudeCfg}); err != nil {
		t.Fatalf("Backup(claudeCfg) error = %v", err)
	}
	if err := bs.Backup("op-zshrc-deny", []string{otherHomeFile}); err == nil {
		t.Fatal("Backup(otherHomeFile) succeeded, want rejection outside allowedFiles")
	}
}

func assertTestFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if string(data) != want {
		t.Fatalf("ReadFile(%q) = %q, want %q", path, data, want)
	}
}
