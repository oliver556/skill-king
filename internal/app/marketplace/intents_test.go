package marketplace

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func testMarketplaceIdentity() domain.MarketplaceIdentity {
	return domain.MarketplaceIdentity{
		CatalogSource: "skills.sh",
		CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository:    "acme/skills",
		Revision:      strings.Repeat("a", 40),
		SourcePath:    "skills/reviewer",
		ContentHash:   "sha256:" + strings.Repeat("b", 64),
	}
}

func TestIntentStoreCreatesLoadsAndInvalidatesServerSideIntent(t *testing.T) {
	now := time.Date(2026, time.July, 17, 8, 0, 0, 0, time.UTC)
	store := NewIntentStore(IntentStoreOptions{
		Now:    func() time.Time { return now },
		Random: bytes.NewReader(bytes.Repeat([]byte{0x42}, 64)),
	})

	intent, err := store.Create(testMarketplaceIdentity())
	if err != nil {
		t.Fatal(err)
	}
	if intent.ID == "" || intent.ExpiresAt != now.Add(15*time.Minute) {
		t.Fatalf("intent = %#v", intent)
	}
	loaded, err := store.Load(intent.ID)
	if err != nil || loaded != intent {
		t.Fatalf("Load() = %#v, %v", loaded, err)
	}
	store.Invalidate(intent.ID)
	if _, err := store.Load(intent.ID); !errors.Is(err, ErrInstallIntentNotFound) {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestIntentStoreExpiresIntentAtDeadline(t *testing.T) {
	now := time.Date(2026, time.July, 17, 8, 0, 0, 0, time.UTC)
	store := NewIntentStore(IntentStoreOptions{
		Now:    func() time.Time { return now },
		Random: bytes.NewReader(bytes.Repeat([]byte{0x24}, 64)),
	})
	intent, err := store.Create(testMarketplaceIdentity())
	if err != nil {
		t.Fatal(err)
	}
	now = intent.ExpiresAt
	if _, err := store.Load(intent.ID); !errors.Is(err, ErrInstallIntentExpired) {
		t.Fatalf("Load() error = %v", err)
	}
	if _, err := store.Load(intent.ID); !errors.Is(err, ErrInstallIntentNotFound) {
		t.Fatalf("second Load() error = %v", err)
	}
}

func TestIntentStoreSupportsConcurrentLoads(t *testing.T) {
	store := NewIntentStore(IntentStoreOptions{
		Random: bytes.NewReader(bytes.Repeat([]byte{0x11}, 64)),
	})
	intent, err := store.Create(testMarketplaceIdentity())
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for range 16 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, loadErr := store.Load(intent.ID); loadErr != nil {
				t.Errorf("Load() error = %v", loadErr)
			}
		}()
	}
	wait.Wait()
}

func TestIntentStoreSupportsConcurrentCreates(t *testing.T) {
	store := NewIntentStore(IntentStoreOptions{
		Random: bytes.NewReader(bytes.Repeat([]byte{0x31}, 32*16)),
	})
	var wait sync.WaitGroup
	for range 16 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := store.Create(testMarketplaceIdentity()); err != nil {
				t.Errorf("Create() error = %v", err)
			}
		}()
	}
	wait.Wait()
}

func TestIntentStoreRejectsInvalidIdentity(t *testing.T) {
	store := NewIntentStore(IntentStoreOptions{})
	if _, err := store.Create(domain.MarketplaceIdentity{}); err == nil {
		t.Fatal("Create() error = nil")
	}
}
