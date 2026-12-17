package skills

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

type UpstreamSnapshot struct {
	Directory   string
	Revision    string
	ContentHash string
}

type UpstreamFetcher interface {
	Fetch(domain.SkillProvenance, string) (UpstreamSnapshot, error)
}

type GitUpstreamFetcher struct{}

func (GitUpstreamFetcher) Fetch(provenance domain.SkillProvenance, stagingRoot string) (UpstreamSnapshot, error) {
	if strings.TrimSpace(provenance.RepositoryURL) == "" {
		return UpstreamSnapshot{}, errorsNewUpstream("repository URL is required")
	}
	if !filepath.IsAbs(stagingRoot) {
		return UpstreamSnapshot{}, errorsNewUpstream("staging root must be absolute")
	}
	if err := os.MkdirAll(stagingRoot, 0o700); err != nil {
		return UpstreamSnapshot{}, err
	}
	checkoutPath, err := os.MkdirTemp(stagingRoot, ".checkout-")
	if err != nil {
		return UpstreamSnapshot{}, err
	}
	if err := os.Remove(checkoutPath); err != nil {
		return UpstreamSnapshot{}, err
	}
	keepCheckout := false
	defer func() {
		if !keepCheckout {
			_ = os.RemoveAll(checkoutPath)
		}
	}()
	if output, err := exec.Command("git", "clone", "--quiet", "--no-checkout", provenance.RepositoryURL, checkoutPath).CombinedOutput(); err != nil {
		return UpstreamSnapshot{}, fmt.Errorf("clone upstream repository: %w: %s", err, strings.TrimSpace(string(output)))
	}
	revision := strings.TrimSpace(provenance.Revision)
	if revision == "" || revision == "unknown" {
		revision = "HEAD"
	}
	if output, err := exec.Command("git", "-C", checkoutPath, "checkout", "--quiet", "--detach", revision).CombinedOutput(); err != nil {
		return UpstreamSnapshot{}, fmt.Errorf("checkout upstream revision %q: %w: %s", revision, err, strings.TrimSpace(string(output)))
	}
	resolvedRevision, err := exec.Command("git", "-C", checkoutPath, "rev-parse", "HEAD").Output()
	if err != nil {
		return UpstreamSnapshot{}, fmt.Errorf("resolve upstream revision: %w", err)
	}
	sourcePath, err := resolveUpstreamSourcePath(checkoutPath, provenance.SourcePath)
	if err != nil {
		return UpstreamSnapshot{}, err
	}
	incomingPath, err := os.MkdirTemp(stagingRoot, ".incoming-")
	if err != nil {
		return UpstreamSnapshot{}, err
	}
	if err := copyUpstreamSkill(sourcePath, incomingPath); err != nil {
		_ = os.RemoveAll(incomingPath)
		return UpstreamSnapshot{}, err
	}
	parsed := ParseSkillDirectory(incomingPath)
	if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 {
		_ = os.RemoveAll(incomingPath)
		return UpstreamSnapshot{}, errorsNewUpstream("upstream Skill is invalid")
	}
	_ = os.RemoveAll(checkoutPath)
	keepCheckout = true
	return UpstreamSnapshot{
		Directory:   incomingPath,
		Revision:    strings.TrimSpace(string(resolvedRevision)),
		ContentHash: parsed.ContentHash,
	}, nil
}

func resolveUpstreamSourcePath(repositoryRoot, sourcePath string) (string, error) {
	cleanSource := filepath.Clean(filepath.FromSlash(strings.TrimSpace(sourcePath)))
	if cleanSource == "" || cleanSource == "." {
		cleanSource = "."
	}
	if filepath.IsAbs(cleanSource) || cleanSource == ".." || strings.HasPrefix(cleanSource, ".."+string(filepath.Separator)) {
		return "", errorsNewUpstream("source path escapes repository")
	}
	path := filepath.Join(repositoryRoot, cleanSource)
	relative, err := filepath.Rel(repositoryRoot, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errorsNewUpstream("source path escapes repository")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", errorsNewUpstream("source path is not a directory")
	}
	if cleanSource == "." && !hasSkillDocument(path) {
		if single, ok := findSingleSkillSubdir(repositoryRoot); ok {
			return single, nil
		}
	}
	return path, nil
}

func hasSkillDocument(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "SKILL.md"))
	return err == nil && !info.IsDir()
}

func findSingleSkillSubdir(repositoryRoot string) (string, bool) {
	var found []string
	_ = filepath.WalkDir(repositoryRoot, func(current string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "SKILL.md" {
			found = append(found, filepath.Dir(current))
			if len(found) > 1 {
				return filepath.SkipAll
			}
		}
		return nil
	})
	if len(found) == 1 {
		return found[0], true
	}
	return "", false
}

func copyUpstreamSkill(sourcePath, targetPath string) error {
	entries, err := os.ReadDir(sourcePath)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}
		if err := copyApplyPath(filepath.Join(sourcePath, entry.Name()), filepath.Join(targetPath, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func errorsNewUpstream(message string) error {
	return fmt.Errorf("%w: %s", ErrUpstreamUnavailable, message)
}
