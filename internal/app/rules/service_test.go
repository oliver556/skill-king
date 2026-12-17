// TC-032, TC-033: Rules 五端扫描、未纳管块采纳排序、Diff 预览与托管区块安全同步
package rules

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRulesAdoptAndSyncPreservesUnmanagedBlocks(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	codexPath := filepath.Join(home, ".codex", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(codexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := "## 回复规范\n\n中文短句回复。\n\n<!-- CODEGRAPH_START -->\nCodeGraph keep me\n<!-- CODEGRAPH_END -->\n"
	if err := os.WriteFile(codexPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	snap, err := svc.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Targets) != 5 {
		t.Fatalf("targets = %d, want 5", len(snap.Targets))
	}
	if len(snap.Targets[0].DiscoveredBlocks) != 2 {
		t.Fatalf("discovered = %#v, want 2", snap.Targets[0].DiscoveredBlocks)
	}

	// Reverse adopt into base
	snap, err = svc.AdoptBlocks(context.Background(), "codex", []AdoptDecision{
		{BlockID: "blk-2", Title: "## 回复规范", Choice: "base", MergedText: "中文短句回复，保留命令与路径。"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Rules) != 1 || snap.Rules[0].Scope != "base" {
		t.Fatalf("rules = %#v", snap.Rules)
	}

	// Forward sync to codex & claude
	res, err := svc.SyncTargets(context.Background(), []string{"codex", "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.SyncedTargets) != 2 {
		t.Fatalf("synced = %v", res.SyncedTargets)
	}

	codexAfter, _ := os.ReadFile(codexPath)
	if !strings.Contains(string(codexAfter), ManagedStartMarker) || !strings.Contains(string(codexAfter), "CodeGraph keep me") {
		t.Fatalf("codexAfter missing managed or unmanaged block:\n%s", string(codexAfter))
	}
	// The adopted "## 回复规范" section must be deduplicated (not appear twice outside the managed block)
	if strings.Count(string(codexAfter), "## 回复规范") != 1 {
		t.Fatalf("expected adopted section to be deduplicated, got:\n%s", string(codexAfter))
	}
	claudeAfter, err := os.ReadFile(filepath.Join(home, ".claude", "CLAUDE.md"))
	if err != nil || !strings.Contains(string(claudeAfter), "中文短句回复，保留命令与路径。") {
		t.Fatalf("claudeAfter = %q, err = %v", string(claudeAfter), err)
	}
}

func TestRulesSyncDeduplicatesPreambleAndPreservesOtherSections(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	codexPath := filepath.Join(home, ".codex", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(codexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := "# 全局配置\n\n每次回复我时，请称呼我为\"小李总\"\n\n---\n\n## 回复规范\n\n中文短句回复。\n\n<!-- andrej-karpathy-skills_START -->\n## 防御性编程约束\n少写废话。\n<!-- andrej-karpathy-skills_END -->\n"
	if err := os.WriteFile(codexPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	_, err := svc.AdoptBlocks(context.Background(), "codex", []AdoptDecision{
		{BlockID: "blk-1", Title: "## 本地自定义规则", Choice: "base", MergedText: "# 全局配置\n每次回复我时，请称呼我为\"小李总\"\n---"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.SyncTargets(context.Background(), []string{"codex"}); err != nil {
		t.Fatal(err)
	}
	afterBytes, _ := os.ReadFile(codexPath)
	after := string(afterBytes)
	if strings.Count(after, "小李总") != 1 {
		t.Fatalf("expected 小李总 once after dedup sync, got:\n%s", after)
	}
	if !strings.Contains(after, "## 回复规范") || !strings.Contains(after, "andrej-karpathy-skills_START") {
		t.Fatalf("unadopted sections should be preserved:\n%s", after)
	}
}

func TestRulesReorderAffectsSyncOutputOrder(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	svc := NewService(home, data)

	r1, err := svc.SaveRule(context.Background(), RuleItem{
		ID: "rule-a", Scope: "base", Title: "规则一", Body: "内容一",
		Targets: map[string]bool{"codex": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := svc.SaveRule(context.Background(), RuleItem{
		ID: "rule-b", Scope: "base", Title: "规则二", Body: "内容二",
		Targets: map[string]bool{"codex": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	snap, err := svc.ReorderRules(context.Background(), "base", []string{r2.ID, r1.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Rules) != 2 || snap.Rules[0].ID != r2.ID || snap.Rules[1].ID != r1.ID {
		t.Fatalf("unexpected order after reorder: %#v", snap.Rules)
	}

	if _, err := svc.SyncTargets(context.Background(), []string{"codex"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(home, ".codex", "AGENTS.md"))
	content := string(raw)
	if strings.Index(content, "## 规则二") >= strings.Index(content, "## 规则一") {
		t.Fatalf("expected 规则二 before 规则一, got:\n%s", content)
	}
}

func TestRulesTargetCustomInterleavedOrder(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	svc := NewService(home, data)

	_, _ = svc.SaveRule(context.Background(), RuleItem{ID: "b1", Scope: "base", Title: "基线一", Body: "B1", Targets: map[string]bool{"codex": true, "antigravity": true}})
	_, _ = svc.SaveRule(context.Background(), RuleItem{ID: "b2", Scope: "base", Title: "基线二", Body: "B2", Targets: map[string]bool{"codex": true, "antigravity": true}})
	_, _ = svc.SaveRule(context.Background(), RuleItem{ID: "h1", Scope: "harness", Harness: "Codex CLI", Title: "专属一", Body: "H1", Targets: map[string]bool{"codex": true}})
	_, _ = svc.SaveRule(context.Background(), RuleItem{ID: "h2", Scope: "harness", Harness: "Codex CLI", Title: "专属二", Body: "H2", Targets: map[string]bool{"codex": true}})

	// Interleave Codex: b1 -> h1 -> h2 -> b2
	snap, err := svc.ReorderTargetRules(context.Background(), "codex", []string{"b1", "h1", "h2", "b2"})
	if err != nil {
		t.Fatal(err)
	}
	if !snap.Targets[0].CustomOrder || strings.Join(snap.Targets[0].EffectiveOrder, ",") != "b1,h1,h2,b2" {
		t.Fatalf("codex effectiveOrder = %v, custom=%v", snap.Targets[0].EffectiveOrder, snap.Targets[0].CustomOrder)
	}

	if _, err := svc.SyncTargets(context.Background(), []string{"codex"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(home, ".codex", "AGENTS.md"))
	content := string(raw)
	iB1 := strings.Index(content, "## 基线一")
	iH1 := strings.Index(content, "## 专属一")
	iH2 := strings.Index(content, "## 专属二")
	iB2 := strings.Index(content, "## 基线二")
	if !(iB1 < iH1 && iH1 < iH2 && iH2 < iB2) {
		t.Fatalf("expected interleaved order B1 < H1 < H2 < B2, got:\n%s", content)
	}

	// Reset back to default (base before harness)
	snap, err = svc.ReorderTargetRules(context.Background(), "codex", nil)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Targets[0].CustomOrder || strings.Join(snap.Targets[0].EffectiveOrder, ",") != "b1,b2,h1,h2" {
		t.Fatalf("after reset effectiveOrder = %v, custom=%v", snap.Targets[0].EffectiveOrder, snap.Targets[0].CustomOrder)
	}
}

func TestRulesAdoptDiscardDeletesBlockWithBackup(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	geminiPath := filepath.Join(home, ".gemini", "GEMINI.md")
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := ManagedStartMarker + "\n## 全局配置\n\n小李总\n" + ManagedEndMarker + "\n\n<!-- CODEGRAPH_START -->\n## CodeGraph\nOld english block\n<!-- CODEGRAPH_END -->\n\n## Keep Me\nStill here\n"
	if err := os.WriteFile(geminiPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	_, err := svc.AdoptBlocks(context.Background(), "antigravity", []AdoptDecision{
		{BlockID: "blk-1", Title: "CodeGraph", Choice: "discard", MergedText: "<!-- CODEGRAPH_START -->\n## CodeGraph\nOld english block\n<!-- CODEGRAPH_END -->"},
	})
	if err != nil {
		t.Fatal(err)
	}

	afterBytes, _ := os.ReadFile(geminiPath)
	after := string(afterBytes)
	if strings.Contains(after, "Old english block") {
		t.Fatalf("expected discarded block to be removed, got:\n%s", after)
	}
	if !strings.Contains(after, "小李总") || !strings.Contains(after, "## Keep Me") {
		t.Fatalf("expected managed and other unmanaged blocks preserved, got:\n%s", after)
	}
	backups, _ := os.ReadDir(filepath.Join(data, "backups"))
	if len(backups) == 0 {
		t.Fatalf("expected backup directory to be created before discard")
	}
}
