package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillSnapshotStoreSavesImmutableContentAddressedDirectory(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(t.TempDir(), "skill")
	writeTestFile(t, filepath.Join(source, "SKILL.md"), []byte("---\nname: reviewer\n---\nbody\n"), 0o640)
	hash := "sha256:" + strings.Repeat("a", 64)
	store := NewSkillSnapshotStore(root)

	path, err := store.Save(source, hash)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if want := filepath.Join(root, strings.Repeat("a", 64)); path != want {
		t.Fatalf("Save() path = %q, want %q", path, want)
	}
	data, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "---\nname: reviewer\n---\nbody\n" {
		t.Fatalf("snapshot content = %q", data)
	}

	writeTestFile(t, filepath.Join(source, "SKILL.md"), []byte("changed"), 0o640)
	second, err := store.Save(source, hash)
	if err != nil {
		t.Fatalf("Save(existing) error = %v", err)
	}
	if second != path {
		t.Fatalf("Save(existing) path = %q, want %q", second, path)
	}
	data, err = os.ReadFile(filepath.Join(path, "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile(existing) error = %v", err)
	}
	if string(data) != "---\nname: reviewer\n---\nbody\n" {
		t.Fatalf("existing snapshot was mutated: %q", data)
	}
}

func TestSkillSnapshotStoreRejectsUnsafeHash(t *testing.T) {
	store := NewSkillSnapshotStore(t.TempDir())
	for _, hash := range []string{"", "sha256:short", "sha256:../../escape", strings.Repeat("z", 64)} {
		if _, err := store.Path(hash); err == nil {
			t.Errorf("Path(%q) error = nil", hash)
		}
	}
}
