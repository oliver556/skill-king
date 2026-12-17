// TC-018, TC-019: MCP Server 五端扫描、maskedEnv 脱敏与 broken_path 一键修复
package mcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMCPDetectsBrokenPathAndFixesIt(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	agyPath := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if err := os.MkdirAll(filepath.Dir(agyPath), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `{"mcpServers":{"codegraph":{"command":"/nonexistent/_npx/codegraph","args":["serve","--mcp"],"env":{"API_TOKEN":"secret"}}}}`
	if err := os.WriteFile(agyPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) {
		if name == "codegraph" {
			return "/usr/local/bin/codegraph", nil
		}
		return "", os.ErrNotExist
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 || list.Servers[0].Health != "broken_path" {
		t.Fatalf("servers = %#v", list.Servers)
	}
	if list.Servers[0].MaskedEnv["API_TOKEN"] != "••••••••" {
		t.Fatalf("env not masked: %#v", list.Servers[0].MaskedEnv)
	}

	fixed, err := svc.FixIssue(context.Background(), "codegraph", "antigravity")
	if err != nil {
		t.Fatal(err)
	}
	if len(fixed.Servers) != 1 || fixed.Servers[0].Health != "healthy" || fixed.Servers[0].Command != "codegraph" {
		t.Fatalf("fixed = %#v", fixed.Servers)
	}
}
