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
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oliver556/skill-king/internal/store"
	"gopkg.in/yaml.v3"
)

const defaultGitHubAPIBaseURL = "https://api.github.com"

type GitHubResolverOptions struct {
	APIBaseURL       string
	MaxArchiveBytes  int64
	MaxExpandedBytes int64
	MaxEntries       int
	MaxFiles         int
	MaxFileBytes     int64
	MaxTotalBytes    int64
}

type GitHubResolver struct {
	client           *http.Client
	apiBaseURL       string
	maxArchiveBytes  int64
	maxExpandedBytes int64
	maxEntries       int
	maxFiles         int
	maxFileBytes     int64
	maxTotalBytes    int64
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
	return &GitHubResolver{
		client: client, apiBaseURL: baseURL,
		maxArchiveBytes:  positiveOr(options.MaxArchiveBytes, 32<<20),
		maxExpandedBytes: positiveOr(options.MaxExpandedBytes, 128<<20),
		maxEntries:       int(positiveOr(int64(options.MaxEntries), 10_000)),
		maxFiles:         int(positiveOr(int64(options.MaxFiles), 256)),
		maxFileBytes:     positiveOr(options.MaxFileBytes, 4<<20),
		maxTotalBytes:    positiveOr(options.MaxTotalBytes, 16<<20),
	}
}

func (r *GitHubResolver) Resolve(ctx context.Context, item CatalogItem) (ResolvedSkill, error) {
	resolved, _, err := r.resolveWithFiles(ctx, item)
	return resolved, err
}

func (r *GitHubResolver) Stage(ctx context.Context, item CatalogItem, stagingRoot string) (ResolvedSkill, string, error) {
	if !filepath.IsAbs(stagingRoot) {
		return ResolvedSkill{}, "", fmt.Errorf("staging root must be absolute")
	}
	resolved, files, err := r.resolveWithFiles(ctx, item)
	if err != nil {
		return ResolvedSkill{}, "", err
	}
	if err := os.MkdirAll(stagingRoot, 0o700); err != nil {
		return ResolvedSkill{}, "", fmt.Errorf("create staging root: %w", err)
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
	return r.resolveArchive(repository, commit.SHA, strings.TrimSpace(item.SkillID), members)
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

func (r *GitHubResolver) resolveArchive(repository, revision, skillID string, members []archiveMember) (ResolvedSkill, []archiveMember, error) {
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
	exact := filterCandidates(candidates, func(value candidate) bool { return path.Base(value.directory) == skillID })
	selected := exact
	if len(selected) == 0 {
		selected = filterCandidates(candidates, func(value candidate) bool { return value.frontmatter.Name == skillID })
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
	files := make([]string, 0)
	err := filepath.WalkDir(root, func(filePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported staged file type: %s", filePath)
		}
		files = append(files, filePath)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	hash := sha256.New()
	for _, filePath := range files {
		relative, err := filepath.Rel(root, filePath)
		if err != nil {
			return "", err
		}
		content, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		writeMarketplaceHashField(hash, filepath.ToSlash(relative))
		writeMarketplaceHashField(hash, string(content))
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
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
