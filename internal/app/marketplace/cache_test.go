package marketplace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheWritesAndReadsVersionedPayload(t *testing.T) {
	now := time.Date(2026, 7, 17, 3, 4, 5, 0, time.UTC)
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	want := CatalogPage{Items: []CatalogItem{{ID: "one", Name: "One"}}, FetchedAt: now, CacheStatus: CacheFresh}
	if err := cache.Write("popular", "20:0", want); err != nil {
		t.Fatal(err)
	}

	var got CatalogPage
	record, ok := cache.Read("popular", "20:0", time.Hour, &got)
	if !ok || !record.Fresh || !record.SavedAt.Equal(now) {
		t.Fatalf("record = %#v, ok = %v", record, ok)
	}
	if len(got.Items) != 1 || got.Items[0].ID != "one" {
		t.Fatalf("payload = %#v", got)
	}
	entries, err := os.ReadDir(filepath.Join(cache.root, "popular"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || filepath.Ext(entries[0].Name()) != ".json" {
		t.Fatalf("entries = %#v", entries)
	}
}

func TestCacheReportsStaleAndRejectsCorruptPayload(t *testing.T) {
	now := time.Date(2026, 7, 17, 3, 4, 5, 0, time.UTC)
	cache := NewCache(t.TempDir())
	cache.now = func() time.Time { return now }
	if err := cache.Write("search", "vue", CatalogPage{}); err != nil {
		t.Fatal(err)
	}
	cache.now = func() time.Time { return now.Add(2 * time.Hour) }
	var page CatalogPage
	record, ok := cache.Read("search", "vue", time.Hour, &page)
	if !ok || record.Fresh {
		t.Fatalf("record = %#v, ok = %v", record, ok)
	}

	path := cache.path("search", "broken")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.Read("search", "broken", time.Hour, &page); ok {
		t.Fatal("corrupt cache returned ok")
	}
}

func TestCacheRejectsLegacyVersionWithoutHydratedDescriptions(t *testing.T) {
	cache := NewCache(t.TempDir())
	path := cache.path("popular", "20:0")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(CatalogPage{Items: []CatalogItem{{ID: "one", Description: ""}}})
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := json.Marshal(cacheEnvelope{Version: 1, SavedAt: time.Now().UTC(), Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, legacy, 0o600); err != nil {
		t.Fatal(err)
	}

	var page CatalogPage
	if _, ok := cache.Read("popular", "20:0", time.Hour, &page); ok {
		t.Fatal("legacy cache without hydrated descriptions returned ok")
	}
}
