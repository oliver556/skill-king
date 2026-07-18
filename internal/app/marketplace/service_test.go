package marketplace

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeCatalog struct {
	popular   CatalogPage
	search    CatalogPage
	item      CatalogItem
	err       error
	query     string
	findCalls int
}

func (f *fakeCatalog) Popular(context.Context, PageRequest) (CatalogPage, error) {
	return f.popular, f.err
}

func (f *fakeCatalog) Search(_ context.Context, query string, _ PageRequest) (CatalogPage, error) {
	f.query = query
	return f.search, f.err
}

func (f *fakeCatalog) FindItem(context.Context, string) (CatalogItem, error) {
	f.findCalls++
	return f.item, f.err
}

type fakeResolver struct {
	resolved ResolvedSkill
	err      error
	item     CatalogItem
}

func (f *fakeResolver) Resolve(_ context.Context, item CatalogItem) (ResolvedSkill, error) {
	f.item = item
	return f.resolved, f.err
}

func TestServiceCachesFreshPopularPageAndFallsBackWhenUpstreamFails(t *testing.T) {
	now := time.Date(2026, 7, 17, 4, 0, 0, 0, time.UTC)
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	catalog := &fakeCatalog{popular: CatalogPage{Items: []CatalogItem{{ID: "one"}}, FetchedAt: now, CacheStatus: CacheFresh}}
	service := NewService(catalog, &fakeResolver{}, cache)

	fresh, err := service.Popular(context.Background(), PageRequest{Limit: 20})
	if err != nil || fresh.CacheStatus != CacheFresh {
		t.Fatalf("fresh = %#v, error = %v", fresh, err)
	}
	catalog.err = &UpstreamError{Operation: "popular", Err: errors.New("offline")}
	cache.now = func() time.Time { return now.Add(2 * time.Hour) }
	stale, err := service.Popular(context.Background(), PageRequest{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if stale.CacheStatus != CacheStale || len(stale.Items) != 1 || !stale.FetchedAt.Equal(now) {
		t.Fatalf("stale = %#v", stale)
	}
}

func TestServiceReturnsUpstreamErrorWithoutCachedPage(t *testing.T) {
	want := &UpstreamError{Operation: "popular", Err: errors.New("offline")}
	service := NewService(&fakeCatalog{err: want}, &fakeResolver{}, NewCache(t.TempDir()))
	_, err := service.Popular(context.Background(), PageRequest{})
	if !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
}

func TestServiceSearchUsesNormalizedQueryCacheKey(t *testing.T) {
	now := time.Date(2026, 7, 17, 4, 0, 0, 0, time.UTC)
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	catalog := &fakeCatalog{search: CatalogPage{Items: []CatalogItem{{ID: "vue"}}, FetchedAt: now, CacheStatus: CacheFresh}}
	service := NewService(catalog, &fakeResolver{}, cache)
	if _, err := service.Search(context.Background(), " Vue ", PageRequest{}); err != nil {
		t.Fatal(err)
	}
	if catalog.query != "Vue" {
		t.Fatalf("query = %q", catalog.query)
	}
	catalog.err = &UpstreamError{Operation: "search", Err: errors.New("offline")}
	cache.now = func() time.Time { return now.Add(16 * time.Minute) }
	page, err := service.Search(context.Background(), "Vue", PageRequest{})
	if err != nil || page.CacheStatus != CacheStale {
		t.Fatalf("page = %#v, error = %v", page, err)
	}
}

func TestServiceDetailResolvesCatalogItemAndCachesImmutableResult(t *testing.T) {
	now := time.Date(2026, 7, 17, 4, 0, 0, 0, time.UTC)
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	item := CatalogItem{ID: "skillssh:mode-io/skills:mode-switch", Repository: "mode-io/skills", SkillID: "mode-switch"}
	resolved := ResolvedSkill{Repository: item.Repository, Revision: "deadbeef", SourcePath: "skills/mode-switch", ContentHash: "sha256:abc", ResolutionStatus: ResolutionResolved}
	catalog := &fakeCatalog{item: item}
	resolver := &fakeResolver{resolved: resolved}
	service := NewService(catalog, resolver, cache)

	detail, err := service.Detail(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolver.item.ID != item.ID || detail.Item.ID != item.ID || detail.Resolved.Revision != "deadbeef" {
		t.Fatalf("detail = %#v", detail)
	}
	if detail.CacheStatus != CacheFresh || !detail.FetchedAt.Equal(now) {
		t.Fatalf("metadata = %#v", detail)
	}

	catalog.err = &UpstreamError{Operation: "detail", Err: errors.New("offline")}
	resolver.err = errors.New("should not run")
	cache.now = func() time.Time { return now.Add(25 * time.Hour) }
	stale, err := service.Detail(context.Background(), item.ID)
	if err != nil || stale.CacheStatus != CacheStale || stale.Resolved.Revision != "deadbeef" {
		t.Fatalf("stale = %#v, error = %v", stale, err)
	}
}

func TestServiceDetailDoesNotCacheResolutionFailure(t *testing.T) {
	item := CatalogItem{ID: "bad", Repository: "mode-io/skills", SkillID: "bad"}
	resolverErr := errors.New("ambiguous Skill")
	service := NewService(&fakeCatalog{item: item}, &fakeResolver{err: resolverErr}, NewCache(t.TempDir()))
	if _, err := service.Detail(context.Background(), item.ID); !errors.Is(err, resolverErr) {
		t.Fatalf("error = %v", err)
	}
}
