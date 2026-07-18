package marketplace

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type archiveEntry struct {
	name     string
	body     string
	typeflag byte
}

func TestGitHubResolverPinsRevisionAndResolvesExactSkillDirectory(t *testing.T) {
	archive := buildTarGz(t,
		archiveEntry{name: "repo-deadbeef/skills/mode-switch/SKILL.md", body: "---\nname: mode-switch\ndescription: Switch modes.\n---\nBody\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/skills/mode-switch/reference.md", body: "Reference\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/skills/other/SKILL.md", body: "---\nname: other\n---\n", typeflag: tar.TypeReg},
	)
	server := githubFixtureServer(t, archive, false)
	defer server.Close()

	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{
		APIBaseURL: server.URL,
	})
	resolved, err := resolver.Resolve(context.Background(), CatalogItem{
		Repository: "mode-io/skills", SkillID: "mode-switch",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if resolved.Revision != "deadbeef" || resolved.SourcePath != "skills/mode-switch" {
		t.Fatalf("source = %#v", resolved)
	}
	if resolved.RepositoryURL != "https://github.com/mode-io/skills" {
		t.Fatalf("repositoryURL = %q", resolved.RepositoryURL)
	}
	if resolved.SourceURL != "https://github.com/mode-io/skills/tree/deadbeef/skills/mode-switch" {
		t.Fatalf("sourceURL = %q", resolved.SourceURL)
	}
	if !strings.Contains(resolved.Document, "Switch modes") {
		t.Fatalf("document = %q", resolved.Document)
	}
	if len(resolved.Files) != 2 || resolved.Files[0].Path != "SKILL.md" || resolved.Files[1].Path != "reference.md" {
		t.Fatalf("files = %#v", resolved.Files)
	}
	if !strings.HasPrefix(resolved.ContentHash, "sha256:") || resolved.TotalBytes == 0 {
		t.Fatalf("content = %#v", resolved)
	}
}

func TestGitHubResolverUsesUniqueFrontmatterNameFallback(t *testing.T) {
	archive := buildTarGz(t,
		archiveEntry{name: "repo-deadbeef/packages/unrelated/SKILL.md", body: "---\nname: requested-skill\n---\nBody\n", typeflag: tar.TypeReg},
	)
	server := githubFixtureServer(t, archive, false)
	defer server.Close()
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})

	resolved, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "requested-skill"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.SourcePath != "packages/unrelated" {
		t.Fatalf("sourcePath = %q", resolved.SourcePath)
	}
}

func TestGitHubResolverRejectsAmbiguousSkills(t *testing.T) {
	archive := buildTarGz(t,
		archiveEntry{name: "repo-deadbeef/a/duplicate/SKILL.md", body: "---\nname: duplicate\n---\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/b/duplicate/SKILL.md", body: "---\nname: duplicate\n---\n", typeflag: tar.TypeReg},
	)
	server := githubFixtureServer(t, archive, false)
	defer server.Close()
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})

	_, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "duplicate"})
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("error = %v", err)
	}
}

func TestGitHubResolverUsesExactSourcePathHint(t *testing.T) {
	archive := buildTarGz(t,
		archiveEntry{name: "repo-deadbeef/skills/azure-ai/SKILL.md", body: "---\nname: azure-ai\n---\nroot copy\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/.github/plugins/azure-skills/skills/azure-ai/SKILL.md", body: "---\nname: azure-ai\n---\nplugin copy\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/.github/plugins/azure-skills/skills/azure-ai/references/guide.md", body: "guide\n", typeflag: tar.TypeReg},
	)
	server := githubFixtureServer(t, archive, false)
	defer server.Close()
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})

	resolved, err := resolver.Resolve(context.Background(), CatalogItem{
		Repository:     "mode-io/skills",
		SkillID:        "azure-ai",
		SourcePathHint: ".github/plugins/azure-skills/skills/azure-ai",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.SourcePath != ".github/plugins/azure-skills/skills/azure-ai" {
		t.Fatalf("SourcePath = %q", resolved.SourcePath)
	}
	if len(resolved.Files) != 2 || resolved.Files[1].Path != "references/guide.md" {
		t.Fatalf("Files = %#v", resolved.Files)
	}
}

func TestGitHubResolverRejectsPrivateRepository(t *testing.T) {
	server := githubFixtureServer(t, nil, true)
	defer server.Close()
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})

	_, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/private", SkillID: "secret"})
	if err == nil || !strings.Contains(err.Error(), "public") {
		t.Fatalf("error = %v", err)
	}
}

func TestGitHubResolverRejectsUnsafeMembersInsideSkill(t *testing.T) {
	tests := []struct {
		name  string
		entry archiveEntry
		want  string
	}{
		{name: "symlink", entry: archiveEntry{name: "repo-deadbeef/skills/safe/link", body: "../../outside", typeflag: tar.TypeSymlink}, want: "unsupported file type"},
		{name: "fifo", entry: archiveEntry{name: "repo-deadbeef/skills/safe/pipe", typeflag: tar.TypeFifo}, want: "unsupported file type"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			archive := buildTarGz(t,
				archiveEntry{name: "repo-deadbeef/skills/safe/SKILL.md", body: "---\nname: safe\n---\n", typeflag: tar.TypeReg},
				test.entry,
			)
			server := githubFixtureServer(t, archive, false)
			defer server.Close()
			resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})
			_, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "safe"})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestGitHubResolverRejectsSelectedSkillOverLimits(t *testing.T) {
	archive := buildTarGz(t,
		archiveEntry{name: "repo-deadbeef/skills/large/SKILL.md", body: "---\nname: large\n---\n", typeflag: tar.TypeReg},
		archiveEntry{name: "repo-deadbeef/skills/large/data.txt", body: strings.Repeat("x", 32), typeflag: tar.TypeReg},
	)
	server := githubFixtureServer(t, archive, false)
	defer server.Close()
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL, MaxFileBytes: 24})

	_, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "large"})
	if err == nil || !strings.Contains(err.Error(), "file size") {
		t.Fatalf("error = %v", err)
	}
}

func TestGitHubResolverContentHashIsDeterministicAcrossArchiveOrder(t *testing.T) {
	entries := []archiveEntry{
		{name: "repo-deadbeef/skills/hash/SKILL.md", body: "---\nname: hash\n---\n", typeflag: tar.TypeReg},
		{name: "repo-deadbeef/skills/hash/b.txt", body: "b", typeflag: tar.TypeReg},
		{name: "repo-deadbeef/skills/hash/a.txt", body: "a", typeflag: tar.TypeReg},
	}
	resolve := func(entries []archiveEntry) string {
		server := githubFixtureServer(t, buildTarGz(t, entries...), false)
		defer server.Close()
		resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{APIBaseURL: server.URL})
		resolved, err := resolver.Resolve(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "hash"})
		if err != nil {
			t.Fatal(err)
		}
		return resolved.ContentHash
	}
	first := resolve(entries)
	second := resolve([]archiveEntry{entries[2], entries[0], entries[1]})
	if first != second {
		t.Fatalf("hashes differ: %q != %q", first, second)
	}
}

func TestGitHubResolverStagesOnlyValidatedSkillDirectory(t *testing.T) {
	resolver := NewGitHubResolver(nil, GitHubResolverOptions{CloneRepository: func(_ context.Context, _, destination string) (string, error) {
		writeCheckoutFile(t, destination, "README.md", "not selected")
		writeCheckoutFile(t, destination, "skills/mode-switch/SKILL.md", "---\nname: mode-switch\n---\nBody\n")
		writeCheckoutFile(t, destination, "skills/mode-switch/references/guide.md", "Guide\n")
		writeCheckoutFile(t, destination, "skills/other/SKILL.md", "---\nname: other\n---\n")
		return "deadbeef", nil
	}})
	root := t.TempDir()

	resolved, stagedPath, err := resolver.Stage(context.Background(), CatalogItem{
		Repository: "mode-io/skills", SkillID: "mode-switch",
	}, root)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(stagedPath) != root {
		t.Fatalf("stagedPath = %q", stagedPath)
	}
	if got, err := os.ReadFile(filepath.Join(stagedPath, "references", "guide.md")); err != nil || string(got) != "Guide\n" {
		t.Fatalf("guide = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(stagedPath, "README.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unselected README stat error = %v", err)
	}
	if got, err := hashStagedMarketplaceSkill(stagedPath); err != nil || got != resolved.ContentHash {
		t.Fatalf("staged hash = %q, %v; want %q", got, err, resolved.ContentHash)
	}
}

func TestGitHubResolverStageUsesSingleShallowCloneSnapshot(t *testing.T) {
	apiCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		apiCalls++
		http.Error(w, "API must not run during Stage", http.StatusInternalServerError)
	}))
	defer server.Close()
	cloneCalls := 0
	resolver := NewGitHubResolver(server.Client(), GitHubResolverOptions{
		APIBaseURL: server.URL,
		CloneRepository: func(_ context.Context, repository, destination string) (string, error) {
			cloneCalls++
			if repository != "mode-io/skills" {
				t.Fatalf("repository = %q", repository)
			}
			writeCheckoutFile(t, destination, "skills/mode-switch/SKILL.md", "---\nname: mode-switch\ndescription: Switch modes.\n---\nBody\n")
			writeCheckoutFile(t, destination, "skills/mode-switch/references/guide.md", "Guide\n")
			writeCheckoutFile(t, destination, "skills/other/SKILL.md", "---\nname: other\n---\n")
			return "deadbeef", nil
		},
	})

	resolved, stagedPath, err := resolver.Stage(context.Background(), CatalogItem{
		Repository: "mode-io/skills", SkillID: "mode-switch", SourcePathHint: "skills/mode-switch",
	}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if cloneCalls != 1 || apiCalls != 0 {
		t.Fatalf("clone calls = %d, API calls = %d", cloneCalls, apiCalls)
	}
	if resolved.Revision != "deadbeef" || resolved.SourcePath != "skills/mode-switch" {
		t.Fatalf("resolved = %#v", resolved)
	}
	if got, err := os.ReadFile(filepath.Join(stagedPath, "references", "guide.md")); err != nil || string(got) != "Guide\n" {
		t.Fatalf("guide = %q, %v", got, err)
	}
}

func TestGitHubResolverStageRefreshesAndReusesRepositoryCache(t *testing.T) {
	cacheRoot := t.TempDir()
	syncCalls := 0
	resolver := NewGitHubResolver(nil, GitHubResolverOptions{
		RepositoryCacheDir: cacheRoot,
		SyncRepository: func(_ context.Context, repository, cachePath string) (string, error) {
			syncCalls++
			if repository != "mode-io/skills" {
				t.Fatalf("repository = %q", repository)
			}
			writeCheckoutFile(t, cachePath, "skills/mode-switch/SKILL.md", "---\nname: mode-switch\n---\nBody\n")
			return "deadbeef", nil
		},
	})
	item := CatalogItem{Repository: "mode-io/skills", SkillID: "mode-switch", SourcePathHint: "skills/mode-switch"}
	for range 2 {
		_, stagedPath, err := resolver.Stage(context.Background(), item, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(stagedPath, "SKILL.md")); err != nil {
			t.Fatal(err)
		}
	}
	if syncCalls != 2 {
		t.Fatalf("sync calls = %d, want one refresh per install", syncCalls)
	}
	entries, err := os.ReadDir(cacheRoot)
	if err != nil || len(entries) != 1 {
		t.Fatalf("cache entries = %#v, %v", entries, err)
	}
}

func TestGitHubResolverSyncsRepositoryOnceWithinCatalogMatchBatch(t *testing.T) {
	cacheRoot := t.TempDir()
	syncCalls := 0
	resolver := NewGitHubResolver(nil, GitHubResolverOptions{
		RepositoryCacheDir: cacheRoot,
		SyncRepository: func(_ context.Context, _ string, cachePath string) (string, error) {
			syncCalls++
			writeCheckoutFile(t, cachePath, "skills/one/SKILL.md", "---\nname: one\n---\n")
			writeCheckoutFile(t, cachePath, "skills/two/SKILL.md", "---\nname: two\n---\n")
			return strings.Repeat("a", 40), nil
		},
	})
	ctx := newRepositorySyncSessionContext(context.Background())
	for _, name := range []string{"one", "two"} {
		if _, _, err := resolver.Stage(ctx, CatalogItem{Repository: "acme/skills", SkillID: name}, t.TempDir()); err != nil {
			t.Fatal(err)
		}
	}
	if syncCalls != 1 {
		t.Fatalf("sync calls = %d, want one per catalog match batch", syncCalls)
	}
}

func writeCheckoutFile(t *testing.T, root, relative, body string) {
	t.Helper()
	target := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGitHubResolverRemovesFailedStage(t *testing.T) {
	resolver := NewGitHubResolver(nil, GitHubResolverOptions{CloneRepository: func(_ context.Context, _, destination string) (string, error) {
		writeCheckoutFile(t, destination, "skills/safe/SKILL.md", "---\nname: safe\n---\n")
		link := filepath.Join(destination, "skills", "safe", "link")
		if err := os.Symlink("../../outside", link); err != nil {
			t.Fatal(err)
		}
		return "deadbeef", nil
	}})
	root := t.TempDir()

	if _, _, err := resolver.Stage(context.Background(), CatalogItem{Repository: "mode-io/skills", SkillID: "safe"}, root); err == nil {
		t.Fatal("Stage() error = nil")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("staging root contains %#v", entries)
	}
}

func githubFixtureServer(t *testing.T, archive []byte, private bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/mode-io/skills", "/repos/mode-io/private":
			_ = json.NewEncoder(w).Encode(map[string]any{"private": private, "default_branch": "main"})
		case "/repos/mode-io/skills/commits/main":
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": "deadbeef"})
		case "/repos/mode-io/skills/tarball/deadbeef":
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
}

func buildTarGz(t *testing.T, entries ...archiveEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, entry := range entries {
		typeflag := entry.typeflag
		if typeflag == 0 {
			typeflag = tar.TypeReg
		}
		header := &tar.Header{Name: entry.name, Mode: 0o600, Size: int64(len(entry.body)), Typeflag: typeflag}
		if typeflag == tar.TypeSymlink {
			header.Linkname = entry.body
			header.Size = 0
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if typeflag == tar.TypeReg {
			if _, err := tarWriter.Write([]byte(entry.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
