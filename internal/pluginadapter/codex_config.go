package pluginadapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pelletier/go-toml/v2"
)

func (adapter *Codex) SetEnabled(ctx context.Context, selector string, enabled bool) error {
	if !validSelector(selector) {
		return fmt.Errorf("invalid Plugin selector %q", selector)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if adapter.codexHome == "" {
		return errors.New("Codex home is required to change Plugin state")
	}
	if err := adapter.ensureDesktopStopped(ctx); err != nil {
		return err
	}
	if err := os.MkdirAll(adapter.codexHome, 0o700); err != nil {
		return err
	}
	configPath := filepath.Join(adapter.codexHome, "config.toml")
	lockPath := configPath + ".skill-king.lock"
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("lock Codex Plugin configuration: %w", err)
	}
	_ = lock.Close()
	defer os.Remove(lockPath)

	raw, mode, err := readCodexConfig(configPath)
	if err != nil {
		return err
	}
	config := map[string]any{}
	if len(raw) > 0 {
		if err := toml.Unmarshal(raw, &config); err != nil {
			return fmt.Errorf("parse Codex Plugin configuration: %w", err)
		}
	}
	plugins, _ := config["plugins"].(map[string]any)
	if plugins == nil {
		plugins = map[string]any{}
		config["plugins"] = plugins
	}
	entry, _ := plugins[selector].(map[string]any)
	if entry == nil {
		entry = map[string]any{}
		plugins[selector] = entry
	}
	entry["enabled"] = enabled

	encoded, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("encode Codex Plugin configuration: %w", err)
	}
	if len(raw) > 0 {
		backupPath := fmt.Sprintf("%s.bak-%d", configPath, time.Now().UTC().UnixNano())
		if err := os.WriteFile(backupPath, raw, mode); err != nil {
			return fmt.Errorf("back up Codex Plugin configuration: %w", err)
		}
	}
	return replaceFileAtomically(configPath, encoded, mode)
}

func readCodexConfig(path string) ([]byte, os.FileMode, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0o600, nil
	}
	if err != nil {
		return nil, 0, err
	}
	raw, err := os.ReadFile(path)
	return raw, info.Mode().Perm(), err
}

func replaceFileAtomically(path string, content []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".config.toml.skill-king-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(mode); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace Codex Plugin configuration: %w", err)
	}
	return nil
}
