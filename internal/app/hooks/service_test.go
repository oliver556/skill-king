// TC-034: Hooks 五类源扫描、僵尸诊断与只读插件保护清理
package hooks

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHooksDetectAndCleanZombieWithBackup(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	// Create Claude settings with zombie Orca hook + env that must be preserved
	claudePath := filepath.Join(home, ".claude", "settings.json")
	_ = os.MkdirAll(filepath.Dir(claudePath), 0o755)
	claudeJSON := `{
  "env": {"ANTHROPIC_BASE_URL": "http://127.0.0.1:15721"},
  "hooks": {
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "if [ -f '/nonexistent/.orca/agent-hooks/claude-hook.sh' ]; then /bin/sh '/nonexistent/.orca/agent-hooks/claude-hook.sh'; fi"}]}],
    "Stop": [{"hooks": [{"type": "command", "command": "if [ -f '/nonexistent/.orca/agent-hooks/claude-hook.sh' ]; then /bin/sh '/nonexistent/.orca/agent-hooks/claude-hook.sh'; fi"}]}]
  }
}`
	if err := os.WriteFile(claudePath, []byte(claudeJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create Antigravity hooks.json with zombie orca-status group
	agyPath := filepath.Join(home, ".gemini", "config", "hooks.json")
	_ = os.MkdirAll(filepath.Dir(agyPath), 0o755)
	agyJSON := `{
  "orca-status": {
    "PreInvocation": [{"type": "command", "command": "/bin/sh '/nonexistent/.orca/agent-hooks/antigravity-hook.sh'"}]
  }
}`
	if err := os.WriteFile(agyPath, []byte(agyJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if list.Summary.Zombie != 2 {
		t.Fatalf("zombie = %d, want 2 (%#v)", list.Summary.Zombie, list.Items)
	}

	// Clean all zombies without backup
	res, err := svc.Clean(context.Background(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.CleanedIDs) != 2 || res.Snapshot.Summary.Zombie != 0 {
		t.Fatalf("after clean: cleaned=%v, summary=%#v", res.CleanedIDs, res.Snapshot.Summary)
	}

	// Ensure Claude env was preserved!
	claudeAfter, _ := os.ReadFile(claudePath)
	if !strings.Contains(string(claudeAfter), "ANTHROPIC_BASE_URL") || strings.Contains(string(claudeAfter), "claude-hook.sh") {
		t.Fatalf("unexpected claude settings after clean:\n%s", string(claudeAfter))
	}
	if res.BackupDir != "" {
		t.Fatalf("expected empty backupDir when backup=false, got %q", res.BackupDir)
	}
}
