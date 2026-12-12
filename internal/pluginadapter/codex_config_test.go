package pluginadapter

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

func TestCodexMutationsRejectRunningDesktop(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "sk-codex-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	if err := os.MkdirAll(filepath.Join(home, "ipc"), 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(home, "ipc", "ipc.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	runner := &recordingRunner{results: []appruntime.CommandResult{{}, {}, {}}}
	adapter := NewCodex(CodexOptions{CodexHome: home, Runner: runner})

	for name, mutate := range map[string]func() error{
		"add":     func() error { return adapter.Add(context.Background(), "demo@community") },
		"remove":  func() error { return adapter.Remove(context.Background(), "demo@community") },
		"enabled": func() error { return adapter.SetEnabled(context.Background(), "demo@community", true) },
	} {
		err := mutate()
		if !errors.Is(err, ErrCodexDesktopRunning) || !strings.Contains(err.Error(), "quit Codex") {
			t.Errorf("%s error = %v", name, err)
		}
	}
	if len(runner.specs) != 0 {
		t.Fatalf("Codex commands = %+v, want none while Desktop is running", runner.specs)
	}
	if _, err := os.Stat(filepath.Join(home, "config.toml")); !os.IsNotExist(err) {
		t.Fatalf("config.toml was written while Desktop is running: %v", err)
	}
}

func TestCodexSetEnabledPreservesUnrelatedConfigurationAndCreatesBackup(t *testing.T) {
	home := t.TempDir()
	configPath := filepath.Join(home, "config.toml")
	original := "model = \"gpt-5\"\n\n[features]\napps = true\n"
	if err := os.WriteFile(configPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	adapter := NewCodex(CodexOptions{CodexHome: home})

	if err := adapter.SetEnabled(context.Background(), "demo@community", false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !(strings.Contains(text, `model = "gpt-5"`) || strings.Contains(text, `model = 'gpt-5'`)) || !strings.Contains(text, `apps = true`) || !strings.Contains(text, `enabled = false`) {
		t.Fatalf("config.toml = %s", text)
	}
	backups, err := filepath.Glob(configPath + ".bak-*")
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %v, err = %v", backups, err)
	}
}

func TestCodexSetEnabledRejectsInvalidConfigWithoutWriting(t *testing.T) {
	home := t.TempDir()
	configPath := filepath.Join(home, "config.toml")
	original := "[broken\n"
	if err := os.WriteFile(configPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	adapter := NewCodex(CodexOptions{CodexHome: home})

	if err := adapter.SetEnabled(context.Background(), "demo@community", true); err == nil {
		t.Fatal("SetEnabled() error = nil")
	}
	raw, _ := os.ReadFile(configPath)
	if string(raw) != original {
		t.Fatalf("config changed to %q", raw)
	}
}
