// REQ-025: Hooks 五类源扫描、僵尸诊断与只读插件保护清理
package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type HookItem struct {
	ID           string   `json:"id"`
	Harness      string   `json:"harness"`      // "claude" | "cursor" | "gemini" | "antigravity"
	HarnessLabel string   `json:"harnessLabel"`
	Group        string   `json:"group"`        // e.g. "orca-status", "claude-hook.sh", "agy-fast-snapshot"
	Source       string   `json:"source"`       // "Orca" | "插件: agy-fast" | "用户配置"
	ConfigPath   string   `json:"configPath"`
	ScriptPath   string   `json:"scriptPath,omitempty"`
	Events       []string `json:"events"`
	Command      string   `json:"command"`
	Status       string   `json:"status"`       // "healthy" | "zombie" | "disabled"
	Reason       string   `json:"reason,omitempty"`
	Removable    bool     `json:"removable"`
}

type HooksSummary struct {
	Total    int `json:"total"`
	Healthy  int `json:"healthy"`
	Zombie   int `json:"zombie"`
	Disabled int `json:"disabled"`
}

type HooksListResponse struct {
	Items   []HookItem   `json:"items"`
	Summary HooksSummary `json:"summary"`
}

type CleanResult struct {
	CleanedIDs []string          `json:"cleanedIds"`
	BackupDir  string            `json:"backupDir,omitempty"`
	Snapshot   HooksListResponse `json:"snapshot"`
}

type Service struct {
	homeDir string
	dataDir string
	now     func() time.Time
	mu      sync.Mutex
}

func NewService(homeDir, dataDir string) *Service {
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	return &Service{
		homeDir: homeDir,
		dataDir: dataDir,
		now:     time.Now,
	}
}

var (
	singleQuotedPathRe = regexp.MustCompile(`'(/[^']+)'`)
	doubleQuotedPathRe = regexp.MustCompile(`"(/[^"]+)"`)
	absPathRe          = regexp.MustCompile(`(?:^|\s)(/[A-Za-z0-9_.\-/]+\.(?:sh|mjs|js|cjs|py|rb|zsh|bash))`)
)

func (s *Service) List(_ context.Context) (HooksListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scanLocked(), nil
}

func (s *Service) Clean(_ context.Context, ids []string, backup bool) (CleanResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	before := s.scanLocked()
	targetSet := map[string]bool{}
	if len(ids) == 0 {
		for _, it := range before.Items {
			if it.Status == "zombie" && it.Removable {
				targetSet[it.ID] = true
			}
		}
	} else {
		for _, id := range ids {
			targetSet[id] = true
		}
	}

	toClean := make([]HookItem, 0)
	for _, it := range before.Items {
		if targetSet[it.ID] && it.Removable {
			toClean = append(toClean, it)
		}
	}
	if len(toClean) == 0 {
		return CleanResult{CleanedIDs: []string{}, Snapshot: before}, nil
	}

	// Group removals by configPath so each file is backed up & written once.
	byPath := map[string][]HookItem{}
	for _, it := range toClean {
		byPath[it.ConfigPath] = append(byPath[it.ConfigPath], it)
	}

	backupDir := ""
	if backup {
		backupDir = filepath.Join(s.dataDir, "backups", "hooks-"+s.now().UTC().Format("20060102-150405"))
	}
	cleanedIDs := []string{}

	for cfgPath, items := range byPath {
		raw, err := os.ReadFile(cfgPath)
		if err != nil {
			continue
		}
		if backup && backupDir != "" {
			if err := os.MkdirAll(backupDir, 0o755); err == nil {
				prefix := items[0].Harness
				_ = os.WriteFile(filepath.Join(backupDir, prefix+"-"+filepath.Base(cfgPath)+".bak"), raw, 0o644)
			}
		}

		updated, err := removeHooksFromFile(items[0].Harness, raw, items)
		if err != nil {
			return CleanResult{}, fmt.Errorf("clean hooks in %s: %w", cfgPath, err)
		}
		if err := os.WriteFile(cfgPath, updated, 0o644); err != nil {
			return CleanResult{}, err
		}
		for _, it := range items {
			cleanedIDs = append(cleanedIDs, it.ID)
		}
	}

	after := s.scanLocked()
	return CleanResult{
		CleanedIDs: cleanedIDs,
		BackupDir:  backupDir,
		Snapshot:   after,
	}, nil
}

func (s *Service) scanLocked() HooksListResponse {
	items := make([]HookItem, 0)

	// 1. Claude Code: ~/.claude/settings.json -> hooks.<Event>[].hooks[].command
	items = append(items, s.scanNestedEventHooks("claude", "Claude Code", filepath.Join(s.homeDir, ".claude", "settings.json"))...)

	// 2. Gemini CLI: ~/.gemini/settings.json -> hooks.<Event>[].hooks[].command
	items = append(items, s.scanNestedEventHooks("gemini", "Gemini CLI", filepath.Join(s.homeDir, ".gemini", "settings.json"))...)

	// 3. Cursor: ~/.cursor/hooks.json -> hooks.<Event>[].command
	items = append(items, s.scanFlatEventHooks("cursor", "Cursor", filepath.Join(s.homeDir, ".cursor", "hooks.json"))...)

	// 4. Antigravity: ~/.gemini/config/hooks.json -> <groupName>.<Event>[].command
	items = append(items, s.scanGroupedHooks("antigravity", "Antigravity", filepath.Join(s.homeDir, ".gemini", "config", "hooks.json"), "", true)...)

	// 5. Antigravity Plugins: ~/.gemini/config/plugins/*/hooks.json (read-only)
	pluginPattern := filepath.Join(s.homeDir, ".gemini", "config", "plugins", "*", "hooks.json")
	if matches, err := filepath.Glob(pluginPattern); err == nil {
		sort.Strings(matches)
		for _, p := range matches {
			pluginName := filepath.Base(filepath.Dir(p))
			items = append(items, s.scanGroupedHooks("antigravity", "Antigravity", p, pluginName, false)...)
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		// Zombies first so they are immediately visible!
		if (items[i].Status == "zombie") != (items[j].Status == "zombie") {
			return items[i].Status == "zombie"
		}
		if items[i].Harness != items[j].Harness {
			return items[i].Harness < items[j].Harness
		}
		return items[i].Group < items[j].Group
	})

	summary := HooksSummary{Total: len(items)}
	for _, it := range items {
		switch it.Status {
		case "zombie":
			summary.Zombie++
		case "disabled":
			summary.Disabled++
		default:
			summary.Healthy++
		}
	}
	return HooksListResponse{Items: items, Summary: summary}
}

type rawHookHit struct {
	event   string
	command string
}

func (s *Service) scanNestedEventHooks(harness, label, cfgPath string) []HookItem {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}
	hooksMap, ok := doc["hooks"].(map[string]any)
	if !ok {
		return nil
	}
	var hits []rawHookHit
	for event, val := range hooksMap {
		arr, ok := val.([]any)
		if !ok {
			continue
		}
		for _, elem := range arr {
			obj, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			if cmd, ok := obj["command"].(string); ok && strings.TrimSpace(cmd) != "" {
				hits = append(hits, rawHookHit{event: event, command: cmd})
			}
			if inner, ok := obj["hooks"].([]any); ok {
				for _, sub := range inner {
					if subObj, ok := sub.(map[string]any); ok {
						if cmd, ok := subObj["command"].(string); ok && strings.TrimSpace(cmd) != "" {
							hits = append(hits, rawHookHit{event: event, command: cmd})
						}
					}
				}
			}
		}
	}
	return aggregateHits(harness, label, cfgPath, hits, true)
}

func (s *Service) scanFlatEventHooks(harness, label, cfgPath string) []HookItem {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}
	hooksMap, ok := doc["hooks"].(map[string]any)
	if !ok {
		return nil
	}
	var hits []rawHookHit
	for event, val := range hooksMap {
		arr, ok := val.([]any)
		if !ok {
			continue
		}
		for _, elem := range arr {
			if obj, ok := elem.(map[string]any); ok {
				if cmd, ok := obj["command"].(string); ok && strings.TrimSpace(cmd) != "" {
					hits = append(hits, rawHookHit{event: event, command: cmd})
				}
			}
		}
	}
	return aggregateHits(harness, label, cfgPath, hits, true)
}

func (s *Service) scanGroupedHooks(harness, label, cfgPath, pluginName string, removable bool) []HookItem {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}
	items := make([]HookItem, 0)
	for groupName, val := range doc {
		groupObj, ok := val.(map[string]any)
		if !ok {
			continue
		}
		disabled := false
		if en, ok := groupObj["enabled"].(bool); ok && !en {
			disabled = true
		}
		events := []string{}
		firstCmd := ""
		scriptPath := ""
		for k, evVal := range groupObj {
			if k == "enabled" || k == "description" {
				continue
			}
			arr, ok := evVal.([]any)
			if !ok {
				continue
			}
			events = append(events, k)
			for _, elem := range arr {
				if obj, ok := elem.(map[string]any); ok {
					if cmd, ok := obj["command"].(string); ok && strings.TrimSpace(cmd) != "" {
						if firstCmd == "" {
							firstCmd = cmd
						}
						if scriptPath == "" {
							scriptPath = extractScriptPath(cmd)
						}
					}
				}
			}
		}
		if len(events) == 0 {
			continue
		}
		sort.Strings(events)
		status, reason := evaluateHookHealth(firstCmd, scriptPath, disabled, filepath.Dir(cfgPath))
		source := inferHookSource(groupName, firstCmd, scriptPath, pluginName)
		items = append(items, HookItem{
			ID:           fmt.Sprintf("%s:%s:%s", harness, filepath.Base(filepath.Dir(cfgPath)), groupName),
			Harness:      harness,
			HarnessLabel: label,
			Group:        groupName,
			Source:       source,
			ConfigPath:   cfgPath,
			ScriptPath:   scriptPath,
			Events:       events,
			Command:      firstCmd,
			Status:       status,
			Reason:       reason,
			Removable:    removable,
		})
	}
	return items
}

func aggregateHits(harness, label, cfgPath string, hits []rawHookHit, removable bool) []HookItem {
	type bucket struct {
		group      string
		scriptPath string
		command    string
		events     map[string]bool
	}
	buckets := map[string]*bucket{}
	for _, h := range hits {
		sp := extractScriptPath(h.command)
		key := sp
		group := ""
		if sp != "" {
			group = filepath.Base(sp)
		} else {
			key = h.command
			if len(key) > 48 {
				group = key[:48] + "…"
			} else {
				group = key
			}
		}
		b, ok := buckets[key]
		if !ok {
			b = &bucket{group: group, scriptPath: sp, command: h.command, events: map[string]bool{}}
			buckets[key] = b
		}
		b.events[h.event] = true
	}

	out := make([]HookItem, 0, len(buckets))
	for _, b := range buckets {
		evs := make([]string, 0, len(b.events))
		for e := range b.events {
			evs = append(evs, e)
		}
		sort.Strings(evs)
		status, reason := evaluateHookHealth(b.command, b.scriptPath, false, filepath.Dir(cfgPath))
		source := inferHookSource(b.group, b.command, b.scriptPath, "")
		out = append(out, HookItem{
			ID:           fmt.Sprintf("%s:%s", harness, b.group),
			Harness:      harness,
			HarnessLabel: label,
			Group:        b.group,
			Source:       source,
			ConfigPath:   cfgPath,
			ScriptPath:   b.scriptPath,
			Events:       evs,
			Command:      b.command,
			Status:       status,
			Reason:       reason,
			Removable:    removable,
		})
	}
	return out
}

func extractScriptPath(cmd string) string {
	for _, re := range []*regexp.Regexp{singleQuotedPathRe, doubleQuotedPathRe, absPathRe} {
		if m := re.FindStringSubmatch(cmd); len(m) >= 2 {
			p := m[1]
			// Ignore system shells like /bin/sh or /dev/null
			if p == "/bin/sh" || p == "/bin/bash" || p == "/bin/zsh" || strings.HasPrefix(p, "/dev/") {
				continue
			}
			return p
		}
	}
	return ""
}

func evaluateHookHealth(cmd, scriptPath string, disabled bool, baseDir string) (string, string) {
	if disabled {
		return "disabled", "已在配置中禁用"
	}
	if scriptPath != "" {
		if _, err := os.Stat(scriptPath); err != nil {
			return "zombie", fmt.Sprintf("引用的脚本路径不存在：%s", scriptPath)
		}
		return "healthy", ""
	}
	// Check relative script path like `node ./scripts/foo.mjs`
	fields := strings.Fields(cmd)
	for _, f := range fields {
		if strings.HasPrefix(f, "./") {
			candidate := filepath.Join(baseDir, strings.TrimPrefix(f, "./"))
			if _, err := os.Stat(candidate); err != nil {
				return "zombie", fmt.Sprintf("插件相对脚本不存在：%s", candidate)
			}
		}
	}
	return "healthy", ""
}

func inferHookSource(group, cmd, scriptPath, pluginName string) string {
	if pluginName != "" {
		return "插件: " + pluginName
	}
	combined := strings.ToLower(group + " " + cmd + " " + scriptPath)
	if strings.Contains(combined, "/.orca/") || strings.Contains(combined, "orca") {
		return "Orca 残留"
	}
	if strings.Contains(combined, "dimo") {
		return "Dimo"
	}
	return "用户配置"
}

func removeHooksFromFile(harness string, raw []byte, items []HookItem) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}

	if harness == "antigravity" {
		for _, it := range items {
			delete(doc, it.Group)
		}
		return marshalPretty(doc)
	}

	matchCommand := func(cmd string) bool {
		sp := extractScriptPath(cmd)
		for _, it := range items {
			if it.ScriptPath != "" && sp == it.ScriptPath {
				return true
			}
			if cmd == it.Command {
				return true
			}
		}
		return false
	}

	hooksMap, ok := doc["hooks"].(map[string]any)
	if !ok {
		return marshalPretty(doc)
	}
	for event, val := range hooksMap {
		arr, ok := val.([]any)
		if !ok {
			continue
		}
		keptArr := make([]any, 0, len(arr))
		for _, elem := range arr {
			obj, ok := elem.(map[string]any)
			if !ok {
				keptArr = append(keptArr, elem)
				continue
			}
			if cmd, ok := obj["command"].(string); ok && matchCommand(cmd) {
				continue
			}
			if inner, ok := obj["hooks"].([]any); ok {
				keptInner := make([]any, 0, len(inner))
				for _, sub := range inner {
					if subObj, ok := sub.(map[string]any); ok {
						if cmd, ok := subObj["command"].(string); ok && matchCommand(cmd) {
							continue
						}
					}
					keptInner = append(keptInner, sub)
				}
				if len(keptInner) == 0 {
					continue
				}
				obj["hooks"] = keptInner
			}
			keptArr = append(keptArr, obj)
		}
		if len(keptArr) == 0 {
			delete(hooksMap, event)
		} else {
			hooksMap[event] = keptArr
		}
	}
	if len(hooksMap) == 0 {
		delete(doc, "hooks")
	} else {
		doc["hooks"] = hooksMap
	}
	return marshalPretty(doc)
}

func marshalPretty(v any) ([]byte, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
