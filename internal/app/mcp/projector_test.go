package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCodexTOMLLosslessSectionPatchPreservesCommentsAndOtherSections(t *testing.T) {
	original := `# Top-level Codex comment
model = "gpt-5.4"

# Keep plugin config untouched
[plugins."superpowers@personal-local"]
enabled = true

# Existing server comment
[mcp_servers.codegraph]
command = "codegraph"
args = ["serve", "--mcp"]

[mcp_servers.codegraph.env]
LOG_LEVEL = "info"
`
	def := ServerDefinition{
		Transport: "stdio",
		Command:   "npx",
		Args:      []string{"-y", "rea-mcp"},
		Env:       map[string]string{"REA_TOKEN": "tok_123"},
		TimeoutMs: 30000,
	}

	// 1. Add new server "rea"
	patched, err := RenderCodexTOMLPatch([]byte(original), "rea", &def)
	if err != nil {
		t.Fatalf("RenderCodexTOMLPatch(add) error = %v", err)
	}
	patchedStr := string(patched)
	for _, mustKeep := range []string{
		"# Top-level Codex comment",
		`model = "gpt-5.4"`,
		"# Keep plugin config untouched",
		`[plugins."superpowers@personal-local"]`,
		"# Existing server comment",
		"[mcp_servers.codegraph]",
		"[mcp_servers.rea]",
		`command = "npx"`,
		`args = ["-y", "rea-mcp"]`,
		"[mcp_servers.rea.env]",
		`REA_TOKEN = "tok_123"`,
	} {
		if !strings.Contains(patchedStr, mustKeep) {
			t.Fatalf("patched TOML missing %q:\n%s", mustKeep, patchedStr)
		}
	}

	// 2. Parse back via readCodexTOML
	entries, err := parseCodexTOMLBytes("/tmp/config.toml", patched)
	if err != nil {
		t.Fatalf("parseCodexTOMLBytes error = %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("parsed entries = %d, want 2: %+v", len(entries), entries)
	}
	var reaEntry rawEntry
	for _, e := range entries {
		if e.Name == "rea" {
			reaEntry = e
		}
	}
	if reaEntry.Command != "npx" || !reflect.DeepEqual(reaEntry.Args, []string{"-y", "rea-mcp"}) || reaEntry.Env["REA_TOKEN"] != "tok_123" || reaEntry.TimeoutMs != 30000 {
		t.Fatalf("reaEntry = %+v", reaEntry)
	}

	// 3. Remove "rea" and ensure comments + codegraph remain intact
	removed, err := RenderCodexTOMLPatch(patched, "rea", nil)
	if err != nil {
		t.Fatalf("RenderCodexTOMLPatch(remove) error = %v", err)
	}
	removedStr := string(removed)
	if strings.Contains(removedStr, "mcp_servers.rea") {
		t.Fatalf("removed TOML still contains rea:\n%s", removedStr)
	}
	if !strings.Contains(removedStr, "# Top-level Codex comment") || !strings.Contains(removedStr, "[mcp_servers.codegraph]") || !strings.Contains(removedStr, `LOG_LEVEL = "info"`) {
		t.Fatalf("removal damaged unrelated sections:\n%s", removedStr)
	}

	// 4. Dotted server name uses quoted TOML header
	dotted, err := RenderCodexTOMLPatch(removed, "my.dotted", &ServerDefinition{Transport: "http", URL: "https://mcp.example.com"})
	if err != nil {
		t.Fatalf("RenderCodexTOMLPatch(dotted) error = %v", err)
	}
	if !strings.Contains(string(dotted), `[mcp_servers."my.dotted"]`) {
		t.Fatalf("expected quoted table header, got:\n%s", string(dotted))
	}
}

func TestJSONProjectorsPreserveUnrelatedFieldsAndMapOfficialSchemas(t *testing.T) {
	home := t.TempDir()

	// Claude Code ~/.claude.json with projects & oauthAccount
	claudePath := HarnessConfigPath(home, HarnessClaude)
	claudeSeed := `{
  "oauthAccount": {"emailAddress": "dev@example.com"},
  "projects": {"/work/demo": {"allowedTools": ["Bash"], "mcpServers": {"proj-only": {"command": "local"}}}},
  "mcpServers": {}
}`
	if err := os.WriteFile(claudePath, []byte(claudeSeed), 0o600); err != nil {
		t.Fatal(err)
	}

	// Gemini CLI ~/.gemini/settings.json with theme & hooks
	geminiPath := HarnessConfigPath(home, HarnessGemini)
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	geminiSeed := `{
  "theme": "GitHub",
  "selectedAuthType": "oauth-personal",
  "hooks": {"BeforeTool": [{"command": "echo hi"}]}
}`
	if err := os.WriteFile(geminiPath, []byte(geminiSeed), 0o600); err != nil {
		t.Fatal(err)
	}

	stdioDef := ServerDefinition{
		Transport: "stdio",
		Command:   "npx",
		Args:      []string{"-y", "rea-mcp"},
		Env:       map[string]string{"TOKEN": "secret_xyz"},
	}
	httpDef := ServerDefinition{
		Transport: "http",
		URL:       "https://mcp.example.com/v1",
		Headers:   map[string]string{"Authorization": "Bearer abc"},
	}

	// Claude projection preserves projects & oauthAccount
	claudeMut := renderHarnessMutation(home, HarnessClaude, "rea", &stdioDef)
	if claudeMut.Conflict != nil {
		t.Fatalf("claude conflict = %+v", claudeMut.Conflict)
	}
	var claudeDoc map[string]any
	if err := json.Unmarshal(claudeMut.AfterBytes, &claudeDoc); err != nil {
		t.Fatal(err)
	}
	if claudeDoc["projects"] == nil || claudeDoc["oauthAccount"] == nil {
		t.Fatalf("claude top-level fields lost: %s", string(claudeMut.AfterBytes))
	}

	// Gemini projection preserves theme & hooks and writes httpUrl for HTTP MCP
	geminiMut := renderHarnessMutation(home, HarnessGemini, "remote-srv", &httpDef)
	if geminiMut.Conflict != nil {
		t.Fatalf("gemini conflict = %+v", geminiMut.Conflict)
	}
	var geminiDoc map[string]any
	if err := json.Unmarshal(geminiMut.AfterBytes, &geminiDoc); err != nil {
		t.Fatal(err)
	}
	if geminiDoc["theme"] != "GitHub" || geminiDoc["hooks"] == nil {
		t.Fatalf("gemini unrelated fields lost: %s", string(geminiMut.AfterBytes))
	}
	geminiServers := geminiDoc["mcpServers"].(map[string]any)
	remoteEntry := geminiServers["remote-srv"].(map[string]any)
	if remoteEntry["httpUrl"] != "https://mcp.example.com/v1" {
		t.Fatalf("gemini httpUrl = %v", remoteEntry)
	}

	// OpenCode official schema: mcp.<name> with type="local", command=[cmd,...args], environment, enabled=true
	ocMut := renderHarnessMutation(home, HarnessOpenCode, "rea", &stdioDef)
	if ocMut.Conflict != nil {
		t.Fatalf("opencode conflict = %+v", ocMut.Conflict)
	}
	var ocDoc map[string]any
	if err := json.Unmarshal(ocMut.AfterBytes, &ocDoc); err != nil {
		t.Fatal(err)
	}
	ocMCP := ocDoc["mcp"].(map[string]any)["rea"].(map[string]any)
	if ocMCP["type"] != "local" || ocMCP["enabled"] != true {
		t.Fatalf("opencode entry = %+v", ocMCP)
	}
	if _, hasEnv := ocMCP["environment"]; !hasEnv {
		t.Fatalf("opencode must map env -> environment: %+v", ocMCP)
	}
	cmdArr, ok := ocMCP["command"].([]any)
	if !ok || len(cmdArr) != 3 || cmdArr[0] != "npx" || cmdArr[1] != "-y" || cmdArr[2] != "rea-mcp" {
		t.Fatalf("opencode command array = %+v", ocMCP["command"])
	}
}

func TestOpenCodeJSONCIsReadOnlyAndBlocksSilentCommentStripping(t *testing.T) {
	home := t.TempDir()
	jsoncPath := openCodeJSONCPath(home)
	if err := os.MkdirAll(filepath.Dir(jsoncPath), 0o755); err != nil {
		t.Fatal(err)
	}
	commented := `{
  // Keep my OpenCode comments!
  "mcp": {
    "remote-docs": {
      "type": "remote",
      "url": "https://docs.example.com/mcp", /* inline comment */
      "enabled": true,
    }
  }
}
`
	if err := os.WriteFile(jsoncPath, []byte(commented), 0o644); err != nil {
		t.Fatal(err)
	}

	// Read-only scan succeeds and preserves URL (does not confuse https:// with // comment)
	entries, err := readJSONHarness(home, HarnessOpenCode)
	if err != nil {
		t.Fatalf("readJSONHarness(opencode jsonc) error = %v", err)
	}
	if len(entries) != 1 || entries[0].Name != "remote-docs" || entries[0].URL != "https://docs.example.com/mcp" || !entries[0].FromJSONC {
		t.Fatalf("entries = %+v", entries)
	}

	// Write mutation MUST return opencode_jsonc_migration_required conflict and NOT overwrite .jsonc
	mut := renderHarnessMutation(home, HarnessOpenCode, "rea", &ServerDefinition{
		Transport: "stdio",
		Command:   "npx",
		Args:      []string{"-y", "rea-mcp"},
	})
	if mut.Conflict == nil || mut.Conflict.Code != "opencode_jsonc_migration_required" {
		t.Fatalf("expected opencode_jsonc_migration_required conflict, got %+v", mut.Conflict)
	}
	afterDisk, _ := os.ReadFile(jsoncPath)
	if string(afterDisk) != commented {
		t.Fatal("opencode.jsonc was modified unexpectedly")
	}
}
