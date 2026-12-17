// TC-029: AI 客户端产品清单聚合（App/CLI 共存存在性去重）
package clientinventory

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestScanTreatsCodexAppAsInstalledWithoutCLI(t *testing.T) {
	home := "/Users/test"
	service := NewService(Dependencies{
		HomeDir: home,
		GOOS:    "darwin",
		FindExecutable: func(string) (string, error) {
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			if path == filepath.Join(home, "Applications", "Codex.app") {
				return fakeFileInfo{name: "Codex.app", directory: true}, nil
			}
			return nil, os.ErrNotExist
		},
	})

	list, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	codex := findClient(t, list.Clients, domain.HarnessCodex)
	if !codex.Installed {
		t.Fatalf("Codex installed = false, want true: %#v", codex)
	}
	if got := installation(codex, domain.ClientInstallationDesktopApp); !got.Installed || got.Path != filepath.Join(home, "Applications", "Codex.app") {
		t.Fatalf("Codex App installation = %#v", got)
	}
	if got := installation(codex, domain.ClientInstallationCLI); got.Installed {
		t.Fatalf("Codex CLI installed = true, want false: %#v", got)
	}
}

func TestScanAggregatesCLIProductsAndKeepsClaudeDesktopSeparate(t *testing.T) {
	service := NewService(Dependencies{
		HomeDir: "/Users/test",
		GOOS:    "darwin",
		FindExecutable: func(name string) (string, error) {
			if name == "claude" {
				return "/opt/homebrew/bin/claude", nil
			}
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			if path == "/Applications/Claude.app" {
				return fakeFileInfo{name: "Claude.app", directory: true}, nil
			}
			return nil, os.ErrNotExist
		},
	})

	list, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	claude := findClient(t, list.Clients, domain.HarnessClaudeCode)
	if !claude.Installed || !installation(claude, domain.ClientInstallationCLI).Installed {
		t.Fatalf("Claude Code client = %#v", claude)
	}
	if len(claude.Installations) != 1 {
		t.Fatalf("Claude Desktop must not count as Claude Code: %#v", claude.Installations)
	}
}

func TestScanDetectsCodexBundledInChatGPTApp(t *testing.T) {
	service := NewService(Dependencies{
		HomeDir: "/Users/test",
		GOOS:    "darwin",
		FindExecutable: func(string) (string, error) {
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			switch path {
			case "/Applications/ChatGPT.app":
				return fakeFileInfo{name: "ChatGPT.app", directory: true}, nil
			case "/Applications/ChatGPT.app/Contents/Resources/codex":
				return fakeFileInfo{name: "codex"}, nil
			default:
				return nil, os.ErrNotExist
			}
		},
	})

	list, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	codex := findClient(t, list.Clients, domain.HarnessCodex)
	app := installation(codex, domain.ClientInstallationDesktopApp)
	if !codex.Installed || !app.Installed || app.Path != "/Applications/ChatGPT.app" {
		t.Fatalf("Codex client = %#v", codex)
	}
}

func TestScanDetectsAntigravityAppsAndCLI(t *testing.T) {
	home := "/Users/test"
	service := NewService(Dependencies{
		HomeDir: home,
		GOOS:    "darwin",
		FindExecutable: func(name string) (string, error) {
			if name == "agy" {
				return "/usr/local/bin/agy", nil
			}
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			if path == filepath.Join(home, "Applications", "Antigravity Prism.app") {
				return fakeFileInfo{name: "Antigravity Prism.app", directory: true}, nil
			}
			return nil, os.ErrNotExist
		},
	})

	list, err := service.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	antigravity := findClient(t, list.Clients, domain.HarnessAntigravity)
	if !antigravity.Installed {
		t.Fatalf("Antigravity installed = false, want true: %#v", antigravity)
	}
	if got := installation(antigravity, domain.ClientInstallationDesktopApp); !got.Installed || got.Path != filepath.Join(home, "Applications", "Antigravity Prism.app") {
		t.Fatalf("Antigravity App installation = %#v", got)
	}
	if got := installation(antigravity, domain.ClientInstallationCLI); !got.Installed || got.Path != "/usr/local/bin/agy" {
		t.Fatalf("Antigravity CLI installation = %#v", got)
	}
}

type fakeFileInfo struct {
	name      string
	directory bool
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return 0 }
func (f fakeFileInfo) Mode() os.FileMode  { return 0 }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return f.directory }
func (f fakeFileInfo) Sys() any           { return nil }

func findClient(t *testing.T, clients []domain.ClientSnapshot, id domain.HarnessKind) domain.ClientSnapshot {
	t.Helper()
	for _, client := range clients {
		if client.ID == id {
			return client
		}
	}
	t.Fatalf("client %q not found", id)
	return domain.ClientSnapshot{}
}

func installation(client domain.ClientSnapshot, kind domain.ClientInstallationKind) domain.ClientInstallation {
	for _, candidate := range client.Installations {
		if candidate.Kind == kind {
			return candidate
		}
	}
	return domain.ClientInstallation{Kind: kind}
}
