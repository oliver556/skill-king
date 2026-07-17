package marketplace

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

const installIntentTTL = 15 * time.Minute

var (
	ErrInstallIntentNotFound = errors.New("install intent not found")
	ErrInstallIntentExpired  = errors.New("install intent expired")
)

type InstallIntent struct {
	ID string `json:"id"`
	domain.MarketplaceIdentity
	ExpiresAt time.Time `json:"expiresAt"`
}

type IntentStoreOptions struct {
	Now    func() time.Time
	Random io.Reader
}

type IntentStore struct {
	mu      sync.Mutex
	intents map[string]InstallIntent
	now     func() time.Time
	random  io.Reader
}

func NewIntentStore(options IntentStoreOptions) *IntentStore {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	random := options.Random
	if random == nil {
		random = rand.Reader
	}
	return &IntentStore{intents: make(map[string]InstallIntent), now: now, random: random}
}

func (store *IntentStore) Create(identity domain.MarketplaceIdentity) (InstallIntent, error) {
	if !identity.Valid() {
		return InstallIntent{}, errors.New("invalid marketplace identity")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	random := make([]byte, 32)
	if _, err := io.ReadFull(store.random, random); err != nil {
		return InstallIntent{}, fmt.Errorf("create install intent ID: %w", err)
	}
	intent := InstallIntent{
		ID:                  base64.RawURLEncoding.EncodeToString(random),
		MarketplaceIdentity: identity,
		ExpiresAt:           store.now().UTC().Add(installIntentTTL),
	}
	store.intents[intent.ID] = intent
	return intent, nil
}

func (store *IntentStore) Load(id string) (InstallIntent, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	intent, ok := store.intents[id]
	if !ok {
		return InstallIntent{}, ErrInstallIntentNotFound
	}
	if !store.now().Before(intent.ExpiresAt) {
		delete(store.intents, id)
		return InstallIntent{}, ErrInstallIntentExpired
	}
	return intent, nil
}

func (store *IntentStore) Invalidate(id string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.intents, id)
}
