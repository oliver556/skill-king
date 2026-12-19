// REQ-012: 6 端统一投影调度器、哈希校验与脱敏 Unified Diff 生成器
package mcp

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

type rawEntry struct {
	Harness    string
	ConfigPath string
	Name       string
	Transport  string
	Command    string
	Args       []string
	URL        string
	Cwd        string
	TimeoutMs  int
	Env        map[string]string
	Headers    map[string]string
	Disabled   bool
	FromJSONC  bool
}

func (e rawEntry) Definition() ServerDefinition {
	return ServerDefinition{
		Transport: normalizeTransport(e.Transport, e.Command, e.URL),
		Command:   strings.TrimSpace(e.Command),
		Args:      cloneStrings(e.Args),
		URL:       strings.TrimSpace(e.URL),
		Headers:   cloneStringMap(e.Headers),
		Env:       cloneStringMap(e.Env),
		Cwd:       strings.TrimSpace(e.Cwd),
		TimeoutMs: e.TimeoutMs,
	}
}

func HarnessConfigPath(homeDir, harness string) string {
	switch harness {
	case HarnessCodex:
		return filepath.Join(homeDir, ".codex", "config.toml")
	case HarnessAntigravity:
		return filepath.Join(homeDir, ".gemini", "config", "mcp_config.json")
	case HarnessClaude:
		return filepath.Join(homeDir, ".claude.json")
	case HarnessCursor:
		return filepath.Join(homeDir, ".cursor", "mcp.json")
	case HarnessOpenCode:
		return filepath.Join(homeDir, ".config", "opencode", "opencode.json")
	case HarnessGemini:
		return filepath.Join(homeDir, ".gemini", "settings.json")
	default:
		return ""
	}
}

func scanAllHarnesses(homeDir string) ([]rawEntry, []domain.PlanConflict) {
	entries := make([]rawEntry, 0, 16)
	var warnings []domain.PlanConflict
	for _, h := range AllHarnesses {
		var (
			items []rawEntry
			err   error
		)
		if h == HarnessCodex {
			items, err = readCodexTOML(HarnessConfigPath(homeDir, h))
		} else {
			items, err = readJSONHarness(homeDir, h)
		}
		if err != nil {
			warnings = append(warnings, domain.PlanConflict{
				Code:    "invalid_host_config",
				Message: err.Error(),
				Path:    HarnessConfigPath(homeDir, h),
			})
			continue
		}
		entries = append(entries, items...)
	}
	return entries, warnings
}

type fileMutation struct {
	Harness      string
	Path         string
	Kind         string // "created" | "modified" | "deleted" | "unchanged"
	BeforeBytes  []byte
	AfterBytes   []byte
	ExpectedHash string
	UnifiedDiff  string
	Conflict     *domain.PlanConflict
}

func fileBytesHash(path string) (raw []byte, existed bool, hash string, err error) {
	info, lerr := os.Lstat(path)
	if errors.Is(lerr, os.ErrNotExist) {
		return nil, false, "missing", nil
	}
	if lerr != nil {
		return nil, false, "", lerr
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, true, "", fmt.Errorf("host config %q is a symlink and cannot be overwritten directly", path)
	}
	if !info.Mode().IsRegular() {
		return nil, true, "", fmt.Errorf("host config %q is not a regular file", path)
	}
	data, rerr := os.ReadFile(path)
	if rerr != nil {
		return nil, true, "", rerr
	}
	sum := sha256.Sum256(data)
	return data, true, "sha256:" + hex.EncodeToString(sum[:]), nil
}

func renderHarnessMutation(homeDir, harness, serverName string, def *ServerDefinition) fileMutation {
	targetPath := HarnessConfigPath(homeDir, harness)
	if targetPath == "" {
		return fileMutation{
			Harness: harness,
			Conflict: &domain.PlanConflict{
				Code:    "unsupported_harness",
				Message: fmt.Sprintf("unsupported MCP harness %q", harness),
			},
		}
	}

	// Enforced decision #2: never strip comments from OpenCode .jsonc; require explicit migration to opencode.json.
	if harness == HarnessOpenCode {
		if jsoncPath, useJSONC := openCodeUsesJSONC(homeDir); useJSONC {
			return fileMutation{
				Harness: harness,
				Path:    jsoncPath,
				Kind:    "unchanged",
				Conflict: &domain.PlanConflict{
					Code:    "opencode_jsonc_migration_required",
					Message: fmt.Sprintf("检测到 OpenCode 使用带注释的配置文件 %s，为避免破坏注释请先手动迁移至 %s 后再执行同步", jsoncPath, targetPath),
					Path:    jsoncPath,
				},
			}
		}
	}

	before, existed, hash, err := fileBytesHash(targetPath)
	if err != nil {
		return fileMutation{
			Harness: harness,
			Path:    targetPath,
			Kind:    "unchanged",
			Conflict: &domain.PlanConflict{
				Code:    "unsafe_host_config",
				Message: err.Error(),
				Path:    targetPath,
			},
		}
	}

	if def == nil && !existed {
		return fileMutation{
			Harness:      harness,
			Path:         targetPath,
			Kind:         "unchanged",
			BeforeBytes:  nil,
			AfterBytes:   nil,
			ExpectedHash: "missing",
		}
	}

	var after []byte
	if harness == HarnessCodex {
		after, err = RenderCodexTOMLPatch(before, serverName, def)
	} else {
		after, err = RenderJSONHarnessPatch(harness, before, serverName, def)
	}
	if err != nil {
		return fileMutation{
			Harness:      harness,
			Path:         targetPath,
			Kind:         "unchanged",
			BeforeBytes:  before,
			ExpectedHash: hash,
			Conflict: &domain.PlanConflict{
				Code:    "invalid_host_config",
				Message: err.Error(),
				Path:    targetPath,
			},
		}
	}

	kind := "modified"
	if !existed {
		kind = "created"
	} else if bytes.Equal(before, after) {
		kind = "unchanged"
	}
	return fileMutation{
		Harness:      harness,
		Path:         targetPath,
		Kind:         kind,
		BeforeBytes:  before,
		AfterBytes:   after,
		ExpectedHash: hash,
		UnifiedDiff:  BuildRedactedUnifiedDiff(targetPath, string(before), string(after)),
	}
}

// BuildRedactedUnifiedDiff creates a clean, deterministic unified diff with all secrets redacted.
func BuildRedactedUnifiedDiff(path, before, after string) string {
	if before == after {
		return ""
	}
	beforeLines := splitLinesForDiff(before)
	afterLines := splitLinesForDiff(after)

	// Find common prefix and suffix to keep diffs focused on the changed section.
	prefix := 0
	for prefix < len(beforeLines) && prefix < len(afterLines) && beforeLines[prefix] == afterLines[prefix] {
		prefix++
	}
	beforeEnd := len(beforeLines)
	afterEnd := len(afterLines)
	for beforeEnd > prefix && afterEnd > prefix && beforeLines[beforeEnd-1] == afterLines[afterEnd-1] {
		beforeEnd--
		afterEnd--
	}

	const ctxLines = 2
	ctxStart := prefix - ctxLines
	if ctxStart < 0 {
		ctxStart = 0
	}
	ctxBeforeEnd := beforeEnd + ctxLines
	if ctxBeforeEnd > len(beforeLines) {
		ctxBeforeEnd = len(beforeLines)
	}
	ctxAfterEnd := afterEnd + ctxLines
	if ctxAfterEnd > len(afterLines) {
		ctxAfterEnd = len(afterLines)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n", path)
	fmt.Fprintf(&sb, "+++ %s\n", path)
	fmt.Fprintf(&sb, "@@ -%d,%d +%d,%d @@\n", ctxStart+1, ctxBeforeEnd-ctxStart, ctxStart+1, ctxAfterEnd-ctxStart)
	for i := ctxStart; i < prefix; i++ {
		sb.WriteString(" " + beforeLines[i] + "\n")
	}
	for i := prefix; i < beforeEnd; i++ {
		sb.WriteString("-" + beforeLines[i] + "\n")
	}
	for i := prefix; i < afterEnd; i++ {
		sb.WriteString("+" + afterLines[i] + "\n")
	}
	for i := beforeEnd; i < ctxBeforeEnd; i++ {
		sb.WriteString(" " + beforeLines[i] + "\n")
	}
	return RedactDiffText(strings.TrimRight(sb.String(), "\n"))
}

func splitLinesForDiff(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
