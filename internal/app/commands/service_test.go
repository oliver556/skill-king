// TC-016: Slash Command 五端扫描、漂移检测与带备份同步/删除
package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandsScanSaveAndDelete(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	// Seed existing cursor command
	cursorDir := filepath.Join(home, ".cursor", "commands")
	_ = os.MkdirAll(cursorDir, 0o755)
	if err := os.WriteFile(filepath.Join(cursorDir, "xhs-title.md"), []byte("# 小红书爆款标题\n生成 10 个标题"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if list.Summary.Total != 1 || list.Items[0].Slash != "/xhs-title" || !list.Items[0].Targets["cursor"] {
		t.Fatalf("unexpected list: %#v", list)
	}

	// Distribute to codex + claude + cursor
	afterSave, err := svc.Save(context.Background(), SaveCommandRequest{
		Name: "xhs-title",
		Body: "# 小红书爆款标题\n生成 15 个高点击标题",
		Targets: map[string]bool{
			"codex":  true,
			"claude": true,
			"cursor": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(afterSave.Items) != 1 || !afterSave.Items[0].Targets["codex"] || !afterSave.Items[0].Targets["claude"] || !afterSave.Items[0].InSync {
		t.Fatalf("unexpected afterSave: %#v", afterSave.Items)
	}
	rawCodex, err := os.ReadFile(filepath.Join(home, ".codex", "prompts", "xhs-title.md"))
	if err != nil || !strings.Contains(string(rawCodex), "15 个高点击标题") {
		t.Fatalf("codex prompt file = %q, err = %v", string(rawCodex), err)
	}

	// Delete across all clients
	afterDel, err := svc.Delete(context.Background(), "xhs-title")
	if err != nil {
		t.Fatal(err)
	}
	if afterDel.Summary.Total != 0 {
		t.Fatalf("expected 0 commands after delete, got %#v", afterDel)
	}
}
