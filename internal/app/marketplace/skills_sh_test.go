// TC-020: Skill 商城热门/搜索与 GitHub 不可变安全准入校验
package marketplace

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSkillsShPopularNormalizesGitHubItemsAndDropsUnsupportedSources(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Fatalf("path = %q, want /", r.URL.Path)
		}
		_, _ = w.Write([]byte(`<script>self.__next_f.push([1,"{\"initialSkills\":[{\"source\":\"mode-io/skills\",\"skillId\":\"mode-switch\",\"name\":\"Mode Switch\",\"description\":\"Switch execution modes.\",\"installs\":128},{\"source\":\"unsupported.example\",\"skillId\":\"bad\",\"name\":\"Bad\",\"installs\":999}]}"])</script>`))
	}))
	defer server.Close()

	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	page, err := adapter.Popular(context.Background(), PageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("Popular() error = %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(page.Items))
	}
	item := page.Items[0]
	if item.ID != "skillssh:mode-io/skills:mode-switch" {
		t.Fatalf("id = %q", item.ID)
	}
	if item.Repository != "mode-io/skills" || item.SkillID != "mode-switch" {
		t.Fatalf("source = %q %q", item.Repository, item.SkillID)
	}
	if item.CatalogURL != server.URL+"/mode-io/skills/mode-switch" {
		t.Fatalf("catalogURL = %q", item.CatalogURL)
	}
	if item.Installs != 128 || item.TrustLevel != TrustIndexed {
		t.Fatalf("item = %#v", item)
	}
	if page.CacheStatus != CacheFresh || page.FetchedAt.IsZero() {
		t.Fatalf("page metadata = %#v", page)
	}
}

func TestSkillsShPopularHydratesDescriptionFromStructuredDetailMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(`<script>initialSkills=[{"source":"mode-io/skills","skillId":"mode-switch","name":"Mode Switch","installs":128}]</script>`))
		case "/mode-io/skills/mode-switch":
			_, _ = w.Write([]byte(`<script type="application/ld+json">{"@type":"SoftwareApplication","name":"Mode Switch","description":"Switch execution modes without losing task context."}</script>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page, err := NewSkillsShAdapter(server.Client(), server.URL).Popular(context.Background(), PageRequest{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got := page.Items[0].Description; got != "Switch execution modes without losing task context." {
		t.Fatalf("description = %q", got)
	}
}

func TestSkillsShPopularPaginatesOneCachedLeaderboardSnapshot(t *testing.T) {
	homepageCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		homepageCalls++
		_, _ = w.Write([]byte(`<script>initialSkills=[
{"source":"acme/skills","skillId":"one","name":"One","description":"First.","installs":2},
{"source":"acme/skills","skillId":"two","name":"Two","description":"Second.","installs":1}
]</script>`))
	}))
	defer server.Close()

	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	first, err := adapter.Popular(context.Background(), PageRequest{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	second, err := adapter.Popular(context.Background(), PageRequest{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatal(err)
	}
	if first.Items[0].Name != "One" || second.Items[0].Name != "Two" {
		t.Fatalf("pages = %#v %#v", first.Items, second.Items)
	}
	if homepageCalls != 1 {
		t.Fatalf("homepage calls = %d, want 1", homepageCalls)
	}
}

func TestSkillsShDescriptionHydrationFallsBackWithoutBlankCards(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`<script>initialSkills=[{"source":"mode-io/skills","skillId":"mode-switch","name":"Mode Switch","installs":128}]</script>`))
			return
		}
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer server.Close()

	page, err := NewSkillsShAdapter(server.Client(), server.URL).Popular(context.Background(), PageRequest{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got := page.Items[0].Description; got == "" {
		t.Fatal("description is blank")
	}
}

func TestSkillsShSearchEscapesQueryAndPaginatesNormalizedResults(t *testing.T) {
	var received url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/search" {
			http.NotFound(w, r)
			return
		}
		received = r.URL.Query()
		_ = json.NewEncoder(w).Encode(map[string]any{"skills": []map[string]any{
			{"source": "vercel-labs/agent-skills", "skillId": "web-design", "name": "Web Design", "description": "Review web interfaces.", "installs": 55},
			{"source": "mode-io/skills", "skillId": "trace", "name": "Trace", "installs": "12"},
		}})
	}))
	defer server.Close()

	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	page, err := adapter.Search(context.Background(), "web design", PageRequest{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if received.Get("q") != "web design" || received.Get("limit") != "2" {
		t.Fatalf("query = %v", received)
	}
	if len(page.Items) != 1 || page.Items[0].Name != "Trace" {
		t.Fatalf("items = %#v", page.Items)
	}
	if page.NextOffset == nil || *page.NextOffset != 2 || !page.HasMore {
		t.Fatalf("pagination = %#v", page)
	}
}

func TestSkillsShSearchRejectsShortQueries(t *testing.T) {
	adapter := NewSkillsShAdapter(http.DefaultClient, "https://skills.sh")
	_, err := adapter.Search(context.Background(), " a ", PageRequest{})
	if err == nil || !strings.Contains(err.Error(), "at least 2") {
		t.Fatalf("error = %v", err)
	}
}

func TestSkillsShFindItemLoadsOnlyExactDetail(t *testing.T) {
	searchCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/search" {
			searchCalls++
			http.Error(w, "search must not run", http.StatusInternalServerError)
			return
		}
		if r.URL.Path != "/mode-io/skills/mode-switch" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`<script type="application/ld+json">{"@type":"SoftwareApplication","name":"Mode Switch","description":"Switch modes.","interactionStatistic":{"userInteractionCount":8}}</script>
<a href="https://github.com/mode-io/skills/tree/main/skills/mode-switch">Source</a>`))
	}))
	defer server.Close()
	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	item, err := adapter.FindItem(context.Background(), "skillssh:mode-io/skills:mode-switch")
	if err != nil {
		t.Fatal(err)
	}
	if item.Repository != "mode-io/skills" || item.SkillID != "mode-switch" {
		t.Fatalf("item = %#v", item)
	}
	if item.Name != "Mode Switch" || item.Description != "Switch modes." || item.Installs != 8 ||
		item.SourcePathHint != "skills/mode-switch" {
		t.Fatalf("item metadata = %#v", item)
	}
	if searchCalls != 0 {
		t.Fatalf("search calls = %d, want 0", searchCalls)
	}
	if _, err := adapter.FindItem(context.Background(), "other:mode-io/skills:mode-switch"); !errors.Is(err, ErrMarketplaceItemNotFound) {
		t.Fatalf("invalid namespace error = %v", err)
	}
}

func TestSkillsShFindItemResolvesExactSourcePath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/microsoft/azure-skills/azure-ai":
			_, _ = w.Write([]byte(`<script type="application/ld+json">{"@type":"SoftwareApplication","name":"azure-ai","description":"Azure AI services.","interactionStatistic":{"userInteractionCount":458982}}</script>
<a href="https://github.com/other/repo/blob/main/skills/azure-ai/README.md">ignore</a>
<a href="https://github.com/microsoft/azure-skills/blob/HEAD/.github/plugins/azure-skills/skills/azure-ai/references/sdk/python.md">Python</a>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	item, err := NewSkillsShAdapter(server.Client(), server.URL).FindItem(
		context.Background(),
		"skillssh:microsoft/azure-skills:azure-ai",
	)
	if err != nil {
		t.Fatal(err)
	}
	if item.SourcePathHint != ".github/plugins/azure-skills/skills/azure-ai" {
		t.Fatalf("SourcePathHint = %q", item.SourcePathHint)
	}
}

func TestSkillsShReturnsTypedUpstreamErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer server.Close()

	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	_, err := adapter.Popular(context.Background(), PageRequest{})
	var upstream *UpstreamError
	if !AsUpstreamError(err, &upstream) || upstream.StatusCode != http.StatusBadGateway {
		t.Fatalf("error = %#v", err)
	}
}

func TestSkillsShRejectsMalformedPayloads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte("<html>no payload</html>"))
			return
		}
		_, _ = w.Write([]byte(`{"skills":"not-an-array"}`))
	}))
	defer server.Close()

	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	if _, err := adapter.Popular(context.Background(), PageRequest{}); err == nil {
		t.Fatal("Popular() error = nil")
	}
	if _, err := adapter.Search(context.Background(), "vue", PageRequest{}); err == nil {
		t.Fatal("Search() error = nil")
	}
}

func TestNormalizeRepositoryRejectsNonCanonicalGitHubLabels(t *testing.T) {
	for _, value := range []string{"owner/repo", "openai/skills-1", "a/repo.name"} {
		if got, ok := normalizeGitHubRepository(value); !ok || got != value {
			t.Errorf("normalizeGitHubRepository(%q) = %q, %v", value, got, ok)
		}
	}
	for _, value := range []string{"", "owner", "owner/repo/skill", "-owner/repo", "owner /repo", "https://github.com/owner/repo"} {
		if got, ok := normalizeGitHubRepository(value); ok {
			t.Errorf("normalizeGitHubRepository(%q) = %q, true", value, got)
		}
	}
}

func TestNormalizePageRequestAppliesBounds(t *testing.T) {
	request := normalizePageRequest(PageRequest{Limit: 500, Offset: -4})
	if request.Limit != 60 || request.Offset != 0 {
		t.Fatalf("request = %#v", request)
	}
	if got := normalizePageRequest(PageRequest{}); got.Limit != 20 {
		t.Fatalf("default request = %#v", got)
	}
}

func TestCatalogPageFetchedAtUsesAdapterClock(t *testing.T) {
	want := time.Date(2026, 7, 17, 1, 2, 3, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<script>initialSkills=[{"source":"mode-io/skills","skillId":"mode-switch","name":"Mode Switch","installs":1}]</script>`))
	}))
	defer server.Close()
	adapter := NewSkillsShAdapter(server.Client(), server.URL)
	adapter.now = func() time.Time { return want }
	page, err := adapter.Popular(context.Background(), PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !page.FetchedAt.Equal(want) {
		t.Fatalf("fetchedAt = %s", page.FetchedAt)
	}
}
