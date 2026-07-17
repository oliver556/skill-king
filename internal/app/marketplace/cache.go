package marketplace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const cacheVersion = 2

type CacheRecord struct {
	SavedAt time.Time
	Fresh   bool
}

type cacheEnvelope struct {
	Version int             `json:"version"`
	SavedAt time.Time       `json:"savedAt"`
	Payload json.RawMessage `json:"payload"`
}

type Cache struct {
	root string
	now  func() time.Time
}

func NewCache(root string) *Cache {
	return &Cache{root: filepath.Clean(root), now: time.Now}
}

func (c *Cache) Write(namespace, key string, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	envelope, err := json.Marshal(cacheEnvelope{Version: cacheVersion, SavedAt: c.now().UTC(), Payload: payload})
	if err != nil {
		return err
	}
	target := c.path(namespace, key)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(target), ".cache-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	keep := false
	defer func() {
		_ = temporary.Close()
		if !keep {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return err
	}
	if _, err := temporary.Write(envelope); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, target); err != nil {
		return err
	}
	keep = true
	return nil
}

func (c *Cache) Read(namespace, key string, maxAge time.Duration, target any) (CacheRecord, bool) {
	raw, err := os.ReadFile(c.path(namespace, key))
	if err != nil {
		return CacheRecord{}, false
	}
	var envelope cacheEnvelope
	if json.Unmarshal(raw, &envelope) != nil || envelope.Version != cacheVersion || envelope.SavedAt.IsZero() {
		return CacheRecord{}, false
	}
	if err := json.Unmarshal(envelope.Payload, target); err != nil {
		return CacheRecord{}, false
	}
	age := c.now().UTC().Sub(envelope.SavedAt)
	return CacheRecord{SavedAt: envelope.SavedAt, Fresh: age >= 0 && age <= maxAge}, true
}

func (c *Cache) path(namespace, key string) string {
	namespace = safeCacheNamespace(namespace)
	hash := sha256.Sum256([]byte(key))
	return filepath.Join(c.root, namespace, hex.EncodeToString(hash[:])+".json")
}

func safeCacheNamespace(value string) string {
	cleaned := filepath.Clean(value)
	if cleaned == "." || cleaned == ".." || filepath.IsAbs(cleaned) || filepath.Base(cleaned) != cleaned {
		return "invalid"
	}
	return cleaned
}
