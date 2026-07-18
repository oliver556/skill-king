package marketplace

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/store"
	"gopkg.in/yaml.v3"
)

const defaultGitHubAPIBaseURL = "https://api.github.com"

type GitHubResolverOptions struct {
	APIBaseURL         string
	MaxArchiveBytes    int64
	MaxExpandedBytes   int64
	MaxEntries         int
	MaxFiles           int
	MaxFileBytes       int64
	MaxTotalBytes      int64
	CloneRepository    GitHubCloneFunc
	RepositoryCacheDir string
	SyncRepository     GitHubSyncFunc
}

type GitHubCloneFunc func(context.Context, string, string) (string, error)
type GitHubSyncFunc func(context.Context, string, string) (string, error)

type GitHubResolver struct {
	client             *http.Client
	apiBaseURL         string
	maxArchiveBytes    int64
	maxExpandedBytes   int64
	maxEntries         int
	maxFiles           int
	maxFileBytes       int64
	maxTotalBytes      int64
	cloneRepository    GitHubCloneFunc
	repositoryCacheDir string
	syncRepository     GitHubSyncFunc
	cacheMu            sync.Mutex
}

type repositorySyncSessionContextKey struct{}

type repositorySyncSession struct {
	mu        sync.Mutex
	revisions map[string]string
}

func newRepositorySyncSessionContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, repositorySyncSessionContextKey{}, &repositorySyncSession{
		revisions: map[string]string{},
	})
}

func repositorySyncRevision(ctx context.Context, repository string) string {
	session, _ := ctx.Value(repositorySyncSessionContextKey{}).(*repositorySyncSession)
	if session == nil {
		return ""
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.revisions[repository]
}

func rememberRepositorySync(ctx context.Context, repository, revision string) {
	session, _ := ctx.Value(repositorySyncSessionContextKey{}).(*repositorySyncSession)
	if session == nil {
		return
	}
	session.mu.Lock()
	session.revisions[repository] = revision
	session.mu.Unlock()
}

type githubRepositoryResponse struct {
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch"`
}

type githubCommitResponse struct {
	SHA string `json:"sha"`
}

type archiveMember struct {
	path     string
	typeflag byte
	body     []byte
	size     int64
}

type skillFrontmatter struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

func NewGitHubResolver(client *http.Client, options GitHubResolverOptions) *GitHubResolver {
	if client == nil {
		client = http.DefaultClient
	}
	baseURL := strings.TrimRight(options.APIBaseURL, "/")
	if baseURL == "" {
		baseURL = defaultGitHubAPIBaseURL
	}
	resolver := &GitHubResolver{
		client: client, apiBaseURL: baseURL,
		maxArchiveBytes:    positiveOr(options.MaxArchiveBytes, 32<<20),
		maxExpandedBytes:   positiveOr(options.MaxExpandedBytes, 128<<20),
		maxEntries:         int(positiveOr(int64(options.MaxEntries), 10_000)),
		maxFiles:           int(positiveOr(int64(options.MaxFiles), 256)),
		maxFileBytes:       positiveOr(options.MaxFileBytes, 4<<20),
		maxTotalBytes:      positiveOr(options.MaxTotalBytes, 16<<20),
		cloneRepository:    options.CloneRepository,
		repositoryCacheDir: filepath.Clean(options.RepositoryCacheDir),
		syncRepository:     options.SyncRepository,
	}
	if strings.TrimSpace(options.RepositoryCacheDir) == "" {
		resolver.repositoryCacheDir = ""
	}
	if resolver.cloneRepository == nil {
		resolver.cloneRepository = clonePublicGitHubRepository
	}
	if resolver.syncRepository == nil {
		resolver.syncRepository = syncPublicGitHubRepository
	}
	return resolver
}

func (r *GitHubResolver) Resolve(ctx context.Context, item CatalogItem) (ResolvedSkill, error) {
	resolved, _, err := r.resolveWithFiles(ctx, item)
	return resolved, err
}

func (r *GitHubResolver) Stage(ctx context.Context, item CatalogItem, stagingRoot string) (ResolvedSkill, string, error) {
	if !filepath.IsAbs(stagingRoot) {
		return ResolvedSkill{}, "", fmt.Errorf("staging root must be absolute")
	}
	if err := os.MkdirAll(stagingRoot, 0o700); err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("create staging root: %w", err)
	}
	repository, ok := normalizeGitHubRepository(item.Repository)
	if !ok {
		return ResolvedSkill{}, "", fmt.Errorf("invalid GitHub repository %q", item.Repository)
	}
	checkoutPath, err := os.MkdirTemp(stagingRoot, ".marketplace-checkout-")
	if err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("create GitHub checkout path: %w", err)
	}
	if err := os.Remove(checkoutPath); err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("prepare GitHub checkout path: %w", err)
	}
	defer func() { _ = os.RemoveAll(checkoutPath) }()
	revision, err := r.materializeRepository(ctx, repository, checkoutPath)
	if err != nil {
		return ResolvedSkill{}, "", err
	}
	if !validRevision(revision) {
		return ResolvedSkill{}, "", fmt.Errorf("GitHub clone returned invalid immutable revision")
	}
	members, err := r.readCheckoutMembers(checkoutPath)
	if err != nil {
		return ResolvedSkill{}, "", err
	}
	resolved, files, err := r.resolveArchive(
		repository,
		revision,
		strings.TrimSpace(item.SkillID),
		strings.TrimSpace(item.SourcePathHint),
		members,
	)
	if err != nil {
		return ResolvedSkill{}, "", err
	}
	stagedPath, err := os.MkdirTemp(stagingRoot, ".marketplace-skill-")
	if err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("create Skill staging directory: %w", err)
	}
	failed := true
	defer func() {
		if failed {
			_ = os.RemoveAll(stagedPath)
		}
	}()
	for _, file := range files {
		relative := strings.TrimPrefix(file.path, resolved.SourcePath+"/")
		target := filepath.Join(stagedPath, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return ResolvedSkill{}, "", fmt.Errorf("create staged Skill directory: %w", err)
		}
		if err := store.AtomicWriteFile(target, file.body, 0o600); err != nil {
			return ResolvedSkill{}, "", fmt.Errorf("write staged Skill file: %w", err)
		}
	}
	stagedHash, err := hashStagedMarketplaceSkill(stagedPath)
	if err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("verify staged Skill hash: %w", err)
	}
	if stagedHash != resolved.ContentHash {
		return ResolvedSkill{}, "", fmt.Errorf("verify staged Skill hash: got %q, want %q", stagedHash, resolved.ContentHash)
	}
	failed = false
	return resolved, stagedPath, nil
}

func (r *GitHubResolver) materializeRepository(ctx context.Context, repository, destination string) (string, error) {
	if r.repositoryCacheDir == "" {
		return r.cloneRepository(ctx, repository, destination)
	}
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()
	if err := os.MkdirAll(r.repositoryCacheDir, 0o700); err != nil {
		return "", fmt.Errorf("create GitHub repository cache: %w", err)
	}
	cachePath := filepath.Join(r.repositoryCacheDir, repositoryCacheKey(repository))
	revision := repositorySyncRevision(ctx, repository)
	if revision == "" {
		var err error
		revision, err = r.syncRepository(ctx, repository, cachePath)
		if err != nil {
			return "", err
		}
		rememberRepositorySync(ctx, repository, revision)
	}
	if err := copyCachedRepository(cachePath, destination); err != nil {
		return "", fmt.Errorf("materialize cached GitHub repository: %w", err)
	}
	return revision, nil
}

func repositoryCacheKey(repository string) string {
	hash := sha256.Sum256([]byte(repository))
	return hex.EncodeToString(hash[:8])
}

func syncPublicGitHubRepository(ctx context.Context, repository, cachePath string) (string, error) {
	if _, err := os.Stat(filepath.Join(cachePath, ".git")); err == nil {
		fetchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		command := exec.CommandContext(fetchCtx, "git", "-c", "credential.helper=", "-C", cachePath, "fetch", "--depth", "1", "--no-tags", "origin")
		command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		if _, fetchErr := command.CombinedOutput(); fetchErr == nil {
			revision, resolveErr := gitOutput(fetchCtx, cachePath, "rev-parse", "FETCH_HEAD")
			if resolveErr != nil {
				return "", resolveErr
			}
			if output, resetErr := exec.CommandContext(fetchCtx, "git", "-C", cachePath, "reset", "--hard", "--quiet", revision).CombinedOutput(); resetErr != nil {
				return "", fmt.Errorf("reset cached GitHub repository: %w: %s", resetErr, strings.TrimSpace(string(output)))
			}
			if output, cleanErr := exec.CommandContext(fetchCtx, "git", "-C", cachePath, "clean", "-ffd", "--quiet").CombinedOutput(); cleanErr != nil {
				return "", fmt.Errorf("clean cached GitHub repository: %w: %s", cleanErr, strings.TrimSpace(string(output)))
			}
			return revision, nil
		}
		_ = os.RemoveAll(cachePath)
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o700); err != nil {
		return "", err
	}
	return clonePublicGitHubRepository(ctx, repository, cachePath)
}

func gitOutput(ctx context.Context, repositoryPath string, args ...string) (string, error) {
	commandArgs := append([]string{"-C", repositoryPath}, args...)
	output, err := exec.CommandContext(ctx, "git", commandArgs...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("inspect cached GitHub repository: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return strings.TrimSpace(string(output)), nil
}

func copyCachedRepository(source, destination string) error {
	return filepath.WalkDir(source, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, current)
		if err != nil {
			return err
		}
		if relative == "." {
			return os.MkdirAll(destination, 0o700)
		}
		if relative == ".git" {
			return filepath.SkipDir
		}
		target := filepath.Join(destination, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			return os.MkdirAll(target, 0o700)
		case info.Mode().IsRegular():
			return copyCachedFile(current, target, info.Mode().Perm())
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(current)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		default:
			return fmt.Errorf("unsupported cached repository entry: %s", relative)
		}
	})
}

func copyCachedFile(source, target string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}

func clonePublicGitHubRepository(ctx context.Context, repository, destination string) (string, error) {
	cloneCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(
		cloneCtx,
		"git", "-c", "credential.helper=", "clone", "--depth", "1", "--no-tags", "--single-branch", "--quiet",
		"https://github.com/"+repository+".git", destination,
	)
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if output, err := command.CombinedOutput(); err != nil {
		return "", fmt.Errorf("clone public GitHub repository: %w: %s", err, strings.TrimSpace(string(output)))
	}
	output, err := exec.CommandContext(cloneCtx, "git", "-C", destination, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("resolve cloned GitHub revision: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func (r *GitHubResolver) readCheckoutMembers(root string) ([]archiveMember, error) {
	members := make([]archiveMember, 0)
	var expanded int64
	err := filepath.WalkDir(root, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		relative = filepath.ToSlash(relative)
		if relative == ".git" {
			return filepath.SkipDir
		}
		if len(members) >= r.maxEntries {
			return fmt.Errorf("GitHub checkout exceeds entry limit")
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		member := archiveMember{path: relative, size: info.Size()}
		switch {
		case entry.IsDir():
			member.typeflag = tar.TypeDir
		case info.Mode().IsRegular():
			member.typeflag = tar.TypeReg
			if info.Size() < 0 || info.Size() > r.maxExpandedBytes-expanded {
				return fmt.Errorf("GitHub checkout exceeds expanded size limit")
			}
			expanded += info.Size()
			if info.Size() <= r.maxFileBytes {
				member.body, err = os.ReadFile(current)
				if err != nil {
					return err
				}
			}
		case info.Mode()&os.ModeSymlink != 0:
			member.typeflag = tar.TypeSymlink
		default:
			member.typeflag = tar.TypeFifo
		}
		members = append(members, member)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read GitHub checkout: %w", err)
	}
	return members, nil
}

func (r *GitHubResolver) resolveWithFiles(ctx context.Context, item CatalogItem) (ResolvedSkill, []archiveMember, error) {
	repository, ok := normalizeGitHubRepository(item.Repository)
	if !ok {
		return ResolvedSkill{}, nil, fmt.Errorf("invalid GitHub repository %q", item.Repository)
	}
	var metadata githubRepositoryResponse
	if err := r.getJSON(ctx, "/repos/"+repository, "load GitHub repository", &metadata); err != nil {
		return ResolvedSkill{}, nil, err
	}
	if metadata.Private || metadata.DefaultBranch == "" {
		return ResolvedSkill{}, nil, fmt.Errorf("GitHub repository must be public")
	}
	var commit githubCommitResponse
	if err := r.getJSON(ctx, "/repos/"+repository+"/commits/"+url.PathEscape(metadata.DefaultBranch), "resolve GitHub revision", &commit); err != nil {
		return ResolvedSkill{}, nil, err
	}
	if !validRevision(commit.SHA) {
		return ResolvedSkill{}, nil, fmt.Errorf("GitHub returned invalid immutable revision")
	}
	members, err := r.getArchive(ctx, "/repos/"+repository+"/tarball/"+commit.SHA)
	if err != nil {
		return ResolvedSkill{}, nil, err
	}
	return r.resolveArchive(
		repository,
		commit.SHA,
		strings.TrimSpace(item.SkillID),
		strings.TrimSpace(item.SourcePathHint),
		members,
	)
}

func (r *GitHubResolver) getJSON(ctx context.Context, requestPath, operation string, target any) error {
	request, err := r.request(ctx, requestPath)
	if err != nil {
		return err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return &UpstreamError{Operation: operation, URL: request.URL.String(), Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &UpstreamError{Operation: operation, URL: request.URL.String(), StatusCode: response.StatusCode}
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(target); err != nil {
		return &UpstreamError{Operation: operation, URL: request.URL.String(), Err: err}
	}
	return nil
}

func (r *GitHubResolver) getArchive(ctx context.Context, requestPath string) ([]archiveMember, error) {
	request, err := r.request(ctx, requestPath)
	if err != nil {
		return nil, err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, &UpstreamError{Operation: "download GitHub archive", URL: request.URL.String(), Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, &UpstreamError{Operation: "download GitHub archive", URL: request.URL.String(), StatusCode: response.StatusCode}
	}
	compressed := &io.LimitedReader{R: response.Body, N: r.maxArchiveBytes + 1}
	gzipReader, err := gzip.NewReader(compressed)
	if err != nil {
		return nil, fmt.Errorf("open GitHub archive: %w", err)
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)
	members := make([]archiveMember, 0)
	var expanded int64
	for {
		header, nextErr := tarReader.Next()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			return nil, fmt.Errorf("read GitHub archive: %w", nextErr)
		}
		if len(members) >= r.maxEntries {
			return nil, fmt.Errorf("GitHub archive exceeds entry limit")
		}
		relative, normalizeErr := normalizeArchivePath(header.Name)
		if normalizeErr != nil {
			return nil, normalizeErr
		}
		if relative == "" {
			continue
		}
		member := archiveMember{path: relative, typeflag: header.Typeflag, size: header.Size}
		if header.Typeflag == tar.TypeReg || header.Typeflag == tar.TypeRegA {
			if header.Size < 0 || header.Size > r.maxExpandedBytes-expanded {
				return nil, fmt.Errorf("GitHub archive exceeds expanded size limit")
			}
			expanded += header.Size
			if header.Size <= r.maxFileBytes {
				member.body, err = io.ReadAll(io.LimitReader(tarReader, header.Size+1))
				if err != nil {
					return nil, fmt.Errorf("read archive member %q: %w", relative, err)
				}
			}
		}
		members = append(members, member)
	}
	if compressed.N <= 0 {
		return nil, fmt.Errorf("GitHub archive exceeds download size limit")
	}
	return members, nil
}

func (r *GitHubResolver) request(ctx context.Context, requestPath string) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, r.apiBaseURL+requestPath, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "skill-king/0.1")
	return request, nil
}

func (r *GitHubResolver) resolveArchive(
	repository string,
	revision string,
	skillID string,
	sourcePathHint string,
	members []archiveMember,
) (ResolvedSkill, []archiveMember, error) {
	if skillID == "" {
		return ResolvedSkill{}, nil, fmt.Errorf("skill ID is required")
	}
	type candidate struct {
		directory   string
		frontmatter skillFrontmatter
		document    string
	}
	candidates := make([]candidate, 0)
	for _, member := range members {
		if path.Base(member.path) != "SKILL.md" || !regularType(member.typeflag) || member.size > r.maxFileBytes {
			continue
		}
		frontmatter, err := parseMarketplaceFrontmatter(string(member.body))
		if err != nil {
			continue
		}
		candidates = append(candidates, candidate{directory: path.Dir(member.path), frontmatter: frontmatter, document: string(member.body)})
	}
	selected := []candidate{}
	if sourcePathHint != "" {
		if !validSkillsShSourcePath(sourcePathHint, skillID) {
			return ResolvedSkill{}, nil, fmt.Errorf("invalid exact Skill path %q", sourcePathHint)
		}
		selected = filterCandidates(candidates, func(value candidate) bool { return value.directory == sourcePathHint })
		if len(selected) != 1 || selected[0].frontmatter.Name != skillID {
			return ResolvedSkill{}, nil, fmt.Errorf("exact Skill path %q does not contain declared Skill %q", sourcePathHint, skillID)
		}
	} else {
		selected = filterCandidates(candidates, func(value candidate) bool { return path.Base(value.directory) == skillID })
		if len(selected) == 0 {
			selected = filterCandidates(candidates, func(value candidate) bool { return value.frontmatter.Name == skillID })
		}
	}
	if len(selected) == 0 {
		return ResolvedSkill{}, nil, fmt.Errorf("Skill %q not found in GitHub repository", skillID)
	}
	if len(selected) != 1 {
		return ResolvedSkill{}, nil, fmt.Errorf("ambiguous Skill %q in GitHub repository", skillID)
	}

	root := selected[0].directory
	files := make([]archiveMember, 0)
	var totalBytes int64
	for _, member := range members {
		if member.path != root && !strings.HasPrefix(member.path, root+"/") {
			continue
		}
		if member.path == root || member.typeflag == tar.TypeDir {
			continue
		}
		if !regularType(member.typeflag) {
			return ResolvedSkill{}, nil, fmt.Errorf("unsupported file type in Skill: %s", member.path)
		}
		if member.size > r.maxFileBytes || int64(len(member.body)) != member.size {
			return ResolvedSkill{}, nil, fmt.Errorf("Skill file size exceeds limit: %s", member.path)
		}
		if len(files) >= r.maxFiles {
			return ResolvedSkill{}, nil, fmt.Errorf("Skill exceeds file count limit")
		}
		if member.size > r.maxTotalBytes-totalBytes {
			return ResolvedSkill{}, nil, fmt.Errorf("Skill exceeds total size limit")
		}
		totalBytes += member.size
		files = append(files, member)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	hash := sha256.New()
	fileList := make([]SkillFile, 0, len(files))
	for _, file := range files {
		relative := strings.TrimPrefix(file.path, root+"/")
		writeMarketplaceHashField(hash, relative)
		writeMarketplaceHashField(hash, string(file.body))
		fileList = append(fileList, SkillFile{Path: relative, Size: file.size})
	}
	repositoryURL := "https://github.com/" + repository
	return ResolvedSkill{
		Repository: repository, RepositoryURL: repositoryURL, Revision: revision,
		SourcePath: root, SourceURL: repositoryURL + "/tree/" + url.PathEscape(revision) + "/" + escapePath(root),
		ContentHash: "sha256:" + hex.EncodeToString(hash.Sum(nil)), Name: selected[0].frontmatter.Name,
		Description: selected[0].frontmatter.Description, Document: selected[0].document,
		Files: fileList, TotalBytes: totalBytes, TrustLevel: TrustSourceVerified,
		ResolutionStatus: ResolutionResolved,
	}, files, nil
}

func hashStagedMarketplaceSkill(root string) (string, error) {
	return store.HashMarketplaceSkillDirectory(root)
}

func parseMarketplaceFrontmatter(document string) (skillFrontmatter, error) {
	normalized := strings.ReplaceAll(document, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return skillFrontmatter{}, fmt.Errorf("SKILL.md frontmatter missing")
	}
	remainder := normalized[4:]
	end := strings.Index(remainder, "\n---")
	if end < 0 {
		return skillFrontmatter{}, fmt.Errorf("SKILL.md frontmatter unterminated")
	}
	var frontmatter skillFrontmatter
	if err := yaml.Unmarshal([]byte(remainder[:end]), &frontmatter); err != nil {
		return skillFrontmatter{}, err
	}
	frontmatter.Name = strings.TrimSpace(frontmatter.Name)
	frontmatter.Description = strings.TrimSpace(frontmatter.Description)
	if frontmatter.Name == "" {
		return skillFrontmatter{}, fmt.Errorf("SKILL.md name missing")
	}
	return frontmatter, nil
}

func normalizeArchivePath(value string) (string, error) {
	if strings.HasPrefix(value, "/") || strings.Contains(value, "\\") {
		return "", fmt.Errorf("archive path is unsafe: %q", value)
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("archive path escapes root: %q", value)
	}
	parts := strings.Split(cleaned, "/")
	if len(parts) < 2 {
		return "", nil
	}
	return strings.Join(parts[1:], "/"), nil
}

func filterCandidates[T any](values []T, keep func(T) bool) []T {
	filtered := make([]T, 0)
	for _, value := range values {
		if keep(value) {
			filtered = append(filtered, value)
		}
	}
	return filtered
}

func regularType(value byte) bool { return value == tar.TypeReg || value == tar.TypeRegA }

func validRevision(value string) bool {
	if len(value) < 7 || len(value) > 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func positiveOr(value, fallback int64) int64 {
	if value > 0 {
		return value
	}
	return fallback
}

func escapePath(value string) string {
	parts := strings.Split(value, "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	return strings.Join(parts, "/")
}

func writeMarketplaceHashField(writer io.Writer, value string) {
	_, _ = fmt.Fprintf(writer, "%d:", len(value))
	_, _ = io.WriteString(writer, value)
}
