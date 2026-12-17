// TC-011, TC-012: 受管 Skill 目录级三方合并更新与重叠/二进制冲突阻断
package skills

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMergeSkillDirectoriesCombinesNonOverlappingTextChanges(t *testing.T) {
	base, local, incoming, output := mergeFixture(t)
	writeTestFile(t, filepath.Join(base, "SKILL.md"), "one\ntwo\nthree\n")
	writeTestFile(t, filepath.Join(local, "SKILL.md"), "ONE\ntwo\nthree\n")
	writeTestFile(t, filepath.Join(incoming, "SKILL.md"), "one\ntwo\nTHREE\n")

	result, err := MergeSkillDirectories(context.Background(), base, local, incoming, output)
	if err != nil {
		t.Fatalf("MergeSkillDirectories() error = %v", err)
	}
	if len(result.Conflicts) != 0 {
		t.Fatalf("Conflicts = %#v, want none", result.Conflicts)
	}
	assertMergeFile(t, filepath.Join(output, "SKILL.md"), "ONE\ntwo\nTHREE\n")
	assertChange(t, result.Changes, "SKILL.md", SkillFileModified)
}

func TestMergeSkillDirectoriesReportsOverlappingTextConflictAndKeepsLocalOutput(t *testing.T) {
	base, local, incoming, output := mergeFixture(t)
	writeTestFile(t, filepath.Join(base, "SKILL.md"), "before\n")
	writeTestFile(t, filepath.Join(local, "SKILL.md"), "local\n")
	writeTestFile(t, filepath.Join(incoming, "SKILL.md"), "incoming\n")

	result, err := MergeSkillDirectories(context.Background(), base, local, incoming, output)
	if err != nil {
		t.Fatalf("MergeSkillDirectories() error = %v", err)
	}
	if len(result.Conflicts) != 1 || result.Conflicts[0].Path != "SKILL.md" {
		t.Fatalf("Conflicts = %#v, want SKILL.md", result.Conflicts)
	}
	assertMergeFile(t, filepath.Join(output, "SKILL.md"), "local\n")
	assertChange(t, result.Changes, "SKILL.md", SkillFileConflict)
}

func TestMergeSkillDirectoriesTreatsMultipleTextConflictHunksAsConflict(t *testing.T) {
	base, local, incoming, output := mergeFixture(t)
	writeTestFile(t, filepath.Join(base, "SKILL.md"), "one\nshared\nthree\n")
	writeTestFile(t, filepath.Join(local, "SKILL.md"), "local-one\nshared\nlocal-three\n")
	writeTestFile(t, filepath.Join(incoming, "SKILL.md"), "incoming-one\nshared\nincoming-three\n")

	result, err := MergeSkillDirectories(context.Background(), base, local, incoming, output)
	if err != nil {
		t.Fatalf("MergeSkillDirectories() error = %v", err)
	}
	assertChange(t, result.Changes, "SKILL.md", SkillFileConflict)
}

func TestMergeSkillDirectoriesAppliesIndependentDirectoryChanges(t *testing.T) {
	base, local, incoming, output := mergeFixture(t)
	writeTestFile(t, filepath.Join(base, "SKILL.md"), "same\n")
	writeTestFile(t, filepath.Join(local, "SKILL.md"), "same\n")
	writeTestFile(t, filepath.Join(incoming, "SKILL.md"), "updated\n")
	writeTestFile(t, filepath.Join(base, "remove.txt"), "remove\n")
	writeTestFile(t, filepath.Join(local, "remove.txt"), "remove\n")
	writeTestFile(t, filepath.Join(local, "local.txt"), "local\n")
	writeTestFile(t, filepath.Join(incoming, "incoming.txt"), "incoming\n")

	result, err := MergeSkillDirectories(context.Background(), base, local, incoming, output)
	if err != nil {
		t.Fatalf("MergeSkillDirectories() error = %v", err)
	}
	if len(result.Conflicts) != 0 {
		t.Fatalf("Conflicts = %#v, want none", result.Conflicts)
	}
	assertMergeFile(t, filepath.Join(output, "SKILL.md"), "updated\n")
	assertMergeFile(t, filepath.Join(output, "local.txt"), "local\n")
	assertMergeFile(t, filepath.Join(output, "incoming.txt"), "incoming\n")
	if _, err := os.Lstat(filepath.Join(output, "remove.txt")); !os.IsNotExist(err) {
		t.Fatalf("remove.txt error = %v, want missing", err)
	}
	assertChange(t, result.Changes, "incoming.txt", SkillFileAdded)
	assertChange(t, result.Changes, "remove.txt", SkillFileDeleted)
}

func TestMergeSkillDirectoriesReportsDeleteModifyAndBinaryConflicts(t *testing.T) {
	base, local, incoming, output := mergeFixture(t)
	writeTestFile(t, filepath.Join(base, "SKILL.md"), "base\n")
	writeTestFile(t, filepath.Join(local, "SKILL.md"), "local\n")
	writeBinaryTestFile(t, filepath.Join(base, "asset.bin"), []byte{0, 1, 2})
	writeBinaryTestFile(t, filepath.Join(local, "asset.bin"), []byte{0, 9, 2})
	writeBinaryTestFile(t, filepath.Join(incoming, "asset.bin"), []byte{0, 8, 2})

	result, err := MergeSkillDirectories(context.Background(), base, local, incoming, output)
	if err != nil {
		t.Fatalf("MergeSkillDirectories() error = %v", err)
	}
	if len(result.Conflicts) != 2 {
		t.Fatalf("Conflicts = %#v, want two", result.Conflicts)
	}
	assertChange(t, result.Changes, "SKILL.md", SkillFileConflict)
	assertChange(t, result.Changes, "asset.bin", SkillFileConflict)
}

func mergeFixture(t *testing.T) (string, string, string, string) {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "base")
	local := filepath.Join(root, "local")
	incoming := filepath.Join(root, "incoming")
	output := filepath.Join(root, "output")
	for _, path := range []string{base, local, incoming} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", path, err)
		}
	}
	return base, local, incoming, output
}

func writeBinaryTestFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func assertMergeFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if string(data) != want {
		t.Fatalf("ReadFile(%q) = %q, want %q", path, data, want)
	}
}

func assertChange(t *testing.T, changes []SkillFileChange, path string, kind SkillFileChangeKind) {
	t.Helper()
	for _, change := range changes {
		if change.Path == path && change.Kind == kind {
			return
		}
	}
	t.Fatalf("changes = %#v, want %s %s", changes, kind, path)
}
