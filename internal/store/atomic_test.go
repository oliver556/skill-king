package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type recordingAtomicFile struct {
	operations []string
}

func (file *recordingAtomicFile) Write(data []byte) (int, error) {
	file.operations = append(file.operations, "write")
	return len(data), nil
}

func (file *recordingAtomicFile) Chmod(fs.FileMode) error {
	file.operations = append(file.operations, "chmod")
	return nil
}

func (file *recordingAtomicFile) Sync() error {
	file.operations = append(file.operations, "sync")
	return nil
}

func TestPrepareAtomicFileChmodsBeforeSync(t *testing.T) {
	file := &recordingAtomicFile{}

	if err := prepareAtomicFile(file, []byte("content"), 0o640); err != nil {
		t.Fatalf("prepareAtomicFile() error = %v", err)
	}

	want := []string{"write", "chmod", "sync"}
	if !reflect.DeepEqual(file.operations, want) {
		t.Fatalf("operations = %v, want %v", file.operations, want)
	}
}

func TestAtomicWriteFileWritesContentAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "assets.json")

	if err := AtomicWriteFile(path, []byte("new content"), 0o640); err != nil {
		t.Fatalf("AtomicWriteFile() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(data), "new content"; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o640); got != want {
		t.Fatalf("mode = %o, want %o", got, want)
	}
}

func TestAtomicWriteFileReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "assets.json")
	if err := os.WriteFile(path, []byte("old content"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := AtomicWriteFile(path, []byte("replacement"), 0o644); err != nil {
		t.Fatalf("AtomicWriteFile() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(data), "replacement"; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func TestAtomicWriteFileCleansTemporaryFileAfterRenameFailure(t *testing.T) {
	dir := t.TempDir()
	destination := filepath.Join(dir, "assets.json")
	if err := os.Mkdir(destination, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	if err := AtomicWriteFile(destination, []byte("content"), 0o600); err == nil {
		t.Fatal("AtomicWriteFile() error = nil, want rename failure")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if got, want := len(entries), 1; got != want {
		t.Fatalf("directory entries = %d, want %d; entries = %v", got, want, entries)
	}
	if got, want := entries[0].Name(), "assets.json"; got != want {
		t.Fatalf("remaining entry = %q, want %q", got, want)
	}
}
