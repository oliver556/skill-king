package skills

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/oliver556/skill-king/internal/domain"
)

const (
	maxGitMarkerSize     int64 = 4 << 10
	maxGitCommonDirSize  int64 = 4 << 10
	maxGitConfigSize     int64 = 256 << 10
	maxGitHEADSize       int64 = 4 << 10
	maxGitConfigLineSize       = 16 << 10
)

type gitProvenanceAdapter struct {
	mu    sync.Mutex
	cache map[string]gitRepositoryCacheEntry
}

type gitRepositoryCacheEntry struct {
	repository  gitRepository
	found       bool
	diagnostics []domain.SkillDiagnostic
}

type gitRepository struct {
	root       string
	gitDir     string
	configPath string
	remote     string
	revision   string
}

func newGitProvenanceAdapter() *gitProvenanceAdapter {
	return &gitProvenanceAdapter{cache: make(map[string]gitRepositoryCacheEntry)}
}

func (adapter *gitProvenanceAdapter) Resolve(
	root string,
	_ ParsedSkill,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	repository, found, diagnostics := adapter.findGitRepository(root)
	if !found {
		return domain.SkillProvenance{}, false, diagnostics
	}

	provenance, ok := provenanceFromGitHubReference(
		repository.remote,
		domain.ProvenanceKindGitHub,
		domain.SourceEvidenceGitRemote,
	)
	if !ok {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_git_remote_unsupported",
			repository.configPath,
			fmt.Errorf("Git origin remote is not a supported GitHub URL"),
		))
		return domain.SkillProvenance{}, false, diagnostics
	}

	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	relativePath, err := filepath.Rel(repository.root, realRoot)
	if err != nil || relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_unreadable",
			root,
			fmt.Errorf("Skill path cannot be resolved relative to Git worktree"),
		))
		return domain.SkillProvenance{}, false, diagnostics
	}
	if relativePath != "." {
		provenance.SourcePath = filepath.ToSlash(relativePath)
	}
	provenance.Revision = repository.revision
	return provenance, true, diagnostics
}

func (adapter *gitProvenanceAdapter) findGitRepository(
	root string,
) (gitRepository, bool, []domain.SkillDiagnostic) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	current, err := filepath.Abs(realRoot)
	if err != nil {
		return gitRepository{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			root,
			err,
		)}
	}

	adapter.mu.Lock()
	defer adapter.mu.Unlock()
	visited := []string{}
	for {
		if cached, ok := adapter.cache[current]; ok {
			adapter.cacheGitRepositoryResult(visited, cached)
			return cached.repository, cached.found, cached.diagnostics
		}
		visited = append(visited, current)
		marker := filepath.Join(current, ".git")
		info, statErr := os.Lstat(marker)
		if statErr == nil {
			gitDir, resolveErr := resolveGitDir(current, marker, info.IsDir())
			if resolveErr != nil {
				entry := gitRepositoryCacheEntry{diagnostics: []domain.SkillDiagnostic{provenanceDiagnostic(
					"source_evidence_unreadable",
					marker,
					resolveErr,
				)}}
				adapter.cacheGitRepositoryResult(visited, entry)
				return entry.repository, entry.found, entry.diagnostics
			}
			repository, found, diagnostics := readGitRepository(current, gitDir)
			entry := gitRepositoryCacheEntry{
				repository:  repository,
				found:       found,
				diagnostics: diagnostics,
			}
			adapter.cacheGitRepositoryResult(visited, entry)
			return repository, found, diagnostics
		}
		if !os.IsNotExist(statErr) {
			entry := gitRepositoryCacheEntry{diagnostics: []domain.SkillDiagnostic{provenanceDiagnostic(
				"source_evidence_unreadable",
				marker,
				statErr,
			)}}
			adapter.cacheGitRepositoryResult(visited, entry)
			return entry.repository, entry.found, entry.diagnostics
		}

		parent := filepath.Dir(current)
		if parent == current {
			adapter.cacheGitRepositoryResult(visited, gitRepositoryCacheEntry{})
			return gitRepository{}, false, nil
		}
		current = parent
	}
}

func (adapter *gitProvenanceAdapter) cacheGitRepositoryResult(
	directories []string,
	entry gitRepositoryCacheEntry,
) {
	for _, directory := range directories {
		adapter.cache[directory] = entry
	}
}

func resolveGitDir(repositoryRoot, marker string, directory bool) (string, error) {
	if directory {
		return marker, nil
	}
	raw, err := readBoundedRegularFile(marker, maxGitMarkerSize, repositoryRoot)
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(string(raw))
	if !strings.HasPrefix(line, "gitdir:") {
		return "", fmt.Errorf("Git marker file does not contain a gitdir pointer")
	}
	gitDir := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if gitDir == "" {
		return "", fmt.Errorf("Git marker file contains an empty gitdir pointer")
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(repositoryRoot, gitDir)
	}
	return filepath.Clean(gitDir), nil
}

func readGitRepository(root, gitDir string) (gitRepository, bool, []domain.SkillDiagnostic) {
	configPath, configBoundary, err := gitConfigPath(gitDir)
	if err != nil {
		return gitRepository{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			filepath.Join(gitDir, "commondir"),
			err,
		)}
	}
	remote, err := readGitOrigin(configPath, configBoundary)
	if err != nil {
		return gitRepository{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			configPath,
			err,
		)}
	}
	if remote == "" {
		return gitRepository{}, false, nil
	}

	revision, revisionErr := readGitRevision(filepath.Join(gitDir, "HEAD"), gitDir)
	diagnostics := []domain.SkillDiagnostic{}
	if revisionErr != nil {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_unreadable",
			filepath.Join(gitDir, "HEAD"),
			revisionErr,
		))
	}
	return gitRepository{
		root:       root,
		gitDir:     gitDir,
		configPath: configPath,
		remote:     remote,
		revision:   revision,
	}, true, diagnostics
}

func gitConfigPath(gitDir string) (string, string, error) {
	commonDirPath := filepath.Join(gitDir, "commondir")
	raw, err := readBoundedRegularFile(commonDirPath, maxGitCommonDirSize, gitDir)
	if err != nil {
		if os.IsNotExist(err) {
			return filepath.Join(gitDir, "config"), gitDir, nil
		}
		return "", "", err
	}
	commonDir := strings.TrimSpace(string(raw))
	if commonDir == "" {
		return "", "", fmt.Errorf("Git commondir is empty")
	}
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(gitDir, commonDir)
	}
	commonDir = filepath.Clean(commonDir)
	return filepath.Join(commonDir, "config"), commonDir, nil
}

func readGitOrigin(path, boundary string) (string, error) {
	raw, err := readBoundedRegularFile(path, maxGitConfigSize, boundary)
	if err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 4<<10), maxGitConfigLineSize)
	inOrigin := false
	originURL := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.TrimSpace(line[1 : len(line)-1])
			inOrigin = strings.EqualFold(section, `remote "origin"`)
			continue
		}
		if !inOrigin || line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && originURL == "" && strings.EqualFold(strings.TrimSpace(key), "url") {
			originURL = strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return originURL, nil
}

func readGitRevision(path, boundary string) (string, error) {
	raw, err := readBoundedRegularFile(path, maxGitHEADSize, boundary)
	if err != nil {
		return "", err
	}
	value := strings.TrimSuffix(string(raw), "\n")
	value = strings.TrimSuffix(value, "\r")
	if strings.ContainsAny(value, "\r\n") {
		return "", fmt.Errorf("Git HEAD must contain exactly one line")
	}
	revision := strings.TrimSpace(value)
	if revision == "" {
		return "", fmt.Errorf("Git HEAD is empty")
	}
	if strings.HasPrefix(revision, "ref:") {
		ref := strings.TrimSpace(strings.TrimPrefix(revision, "ref:"))
		if !strings.HasPrefix(ref, "refs/heads/") {
			return "", fmt.Errorf("Git HEAD symbolic ref is not a local branch")
		}
		revision = strings.TrimPrefix(ref, "refs/heads/")
		if !validGitSymbolicRevision(revision) {
			return "", fmt.Errorf("Git HEAD symbolic ref is invalid")
		}
	} else if !validDetachedRevision(revision) {
		return "", fmt.Errorf("detached Git HEAD must be a 40 or 64 character hexadecimal object ID")
	}
	return revision, nil
}

func validDetachedRevision(revision string) bool {
	if len(revision) != 40 && len(revision) != 64 {
		return false
	}
	for _, character := range revision {
		isDigit := character >= '0' && character <= '9'
		isLowerHex := character >= 'a' && character <= 'f'
		isUpperHex := character >= 'A' && character <= 'F'
		if !isDigit && !isLowerHex && !isUpperHex {
			return false
		}
	}
	return true
}

func validGitSymbolicRevision(revision string) bool {
	if revision == "" || revision == "@" || strings.HasPrefix(revision, "/") ||
		strings.HasSuffix(revision, "/") || strings.HasSuffix(revision, ".") ||
		strings.Contains(revision, "//") || strings.Contains(revision, "..") ||
		strings.Contains(revision, "@{") {
		return false
	}
	for _, character := range revision {
		if character <= ' ' || character == 0x7f || strings.ContainsRune(`~^:?*[\`, character) {
			return false
		}
	}
	for _, part := range strings.Split(revision, "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") ||
			strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}
