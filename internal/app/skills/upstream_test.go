package skills

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestErrorsNewUpstreamWrapsSentinel(t *testing.T) {
	err := errorsNewUpstream("repository unavailable")
	if !errors.Is(err, ErrUpstreamUnavailable) {
		t.Fatalf("errors.Is(%v, ErrUpstreamUnavailable) = false", err)
	}
}

func TestGitUpstreamFetcherFetchesNestedSkillAtRevision(t *testing.T) {
	repository := t.TempDir()
	runGitTestCommand(t, repository, "init")
	runGitTestCommand(t, repository, "config", "user.email", "test@example.com")
	runGitTestCommand(t, repository, "config", "user.name", "Test")
	writeTestFile(t, filepath.Join(repository, "skills", "reviewer", "SKILL.md"), "---\nname: reviewer\n---\nupstream\n")
	runGitTestCommand(t, repository, "add", ".")
	runGitTestCommand(t, repository, "commit", "-m", "initial")
	revision := strings.TrimSpace(runGitTestCommand(t, repository, "rev-parse", "HEAD"))

	snapshot, err := (GitUpstreamFetcher{}).Fetch(domain.SkillProvenance{
		Kind:          domain.ProvenanceKindGit,
		RepositoryURL: repository,
		Revision:      revision,
		SourcePath:    "skills/reviewer",
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if snapshot.Revision != revision || snapshot.ContentHash == "" {
		t.Fatalf("snapshot = %#v, want revision and content hash", snapshot)
	}
	parsed := ParseSkillDirectory(snapshot.Directory)
	if parsed.Name != "reviewer" || !strings.Contains(parsed.Document.Raw, "upstream") {
		t.Fatalf("parsed snapshot = %#v", parsed)
	}
	if _, err := os.Lstat(filepath.Join(snapshot.Directory, ".git")); !os.IsNotExist(err) {
		t.Fatalf("Lstat(.git) error = %v, want not exist", err)
	}
}

func runGitTestCommand(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", dir}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v error = %v: %s", args, err, output)
	}
	return string(output)
}
