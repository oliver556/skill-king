// REQ-012: MCP Server 五端扫描、Secret 脱敏与断链一键修复
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type MCPIssue struct {
	Harness          string `json:"harness"`
	ConfigPath       string `json:"configPath"`
	Reason           string `json:"reason"`
	CurrentCommand   string `json:"currentCommand,omitempty"`
	SuggestedCommand string `json:"suggestedCommand,omitempty"`
}

type MCPServerItem struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Transport    string            `json:"transport"` // "stdio" | "http"
	Command      string            `json:"command,omitempty"`
	Args         []string          `json:"args,omitempty"`
	URL          string            `json:"url,omitempty"`
	SourceType   string            `json:"sourceType"`   // "builtin" | "external_app" | "local_tool" | "global_cli" | "npx_cache" | "remote" | "user"
	SourceLabel  string            `json:"sourceLabel"`  // e.g. "外部应用 · Dimo.app", "内置 · ChatGPT"
	SourceDetail string            `json:"sourceDetail,omitempty"`
	ConfigPaths  map[string]string `json:"configPaths,omitempty"`
	MaskedEnv    map[string]string `json:"maskedEnv,omitempty"`
	Bindings     map[string]bool   `json:"bindings"`
	Health       string            `json:"health"` // "healthy" | "broken_path" | "drift"
	HealthNote   string            `json:"healthNote"`
	Issues       []MCPIssue        `json:"issues"`
}

type MCPSummary struct {
	Total   int `json:"total"`
	Healthy int `json:"healthy"`
	Issues  int `json:"issues"`
}

type MCPListResponse struct {
	Servers []MCPServerItem `json:"servers"`
	Summary MCPSummary      `json:"summary"`
}

type UpsertServerRequest struct {
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	URL       string            `json:"url"`
	Env       map[string]string `json:"env"`
	Targets   map[string]bool   `json:"targets"`
}

type Service struct {
	mu      sync.Mutex
	homeDir string
	dataDir string
	look    func(string) (string, error)
	now     func() time.Time
}

func NewService(homeDir, dataDir string) *Service {
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	return &Service{
		homeDir: homeDir,
		dataDir: dataDir,
		look:    exec.LookPath,
		now:     time.Now,
	}
}

type rawEntry struct {
	Harness    string
	ConfigPath string
	Name       string
	Transport  string
	Command    string
	Args       []string
	URL        string
	EnvKeys    []string
}

func (s *Service) List(_ context.Context) (MCPListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := []rawEntry{}
	entries = append(entries, s.scanJSONServers("antigravity", filepath.Join(s.homeDir, ".gemini", "config", "mcp_config.json"), "mcpServers")...)
	entries = append(entries, s.scanJSONServers("claude", filepath.Join(s.homeDir, ".claude.json"), "mcpServers")...)
	entries = append(entries, s.scanJSONServers("cursor", filepath.Join(s.homeDir, ".cursor", "mcp.json"), "mcpServers")...)
	entries = append(entries, s.scanOpenCodeServers()...)
	entries = append(entries, s.scanCodexTOMLServers(filepath.Join(s.homeDir, ".codex", "config.toml"))...)

	byName := map[string]*MCPServerItem{}
	order := []string{}

	for _, e := range entries {
		item, ok := byName[e.Name]
		if !ok {
			item = &MCPServerItem{
				ID:          e.Name,
				Name:        e.Name,
				Transport:   e.Transport,
				Command:     e.Command,
				Args:        e.Args,
				URL:         e.URL,
				ConfigPaths: map[string]string{},
				MaskedEnv:   map[string]string{},
				Bindings:    map[string]bool{},
				Health:      "healthy",
				Issues:      []MCPIssue{},
			}
			byName[e.Name] = item
			order = append(order, e.Name)
		}
		item.Bindings[e.Harness] = true
		if e.ConfigPath != "" {
			item.ConfigPaths[e.Harness] = e.ConfigPath
		}
		if item.Command == "" && e.Command != "" {
			item.Command = e.Command
			item.Args = e.Args
		}
		if item.URL == "" && e.URL != "" {
			item.URL = e.URL
		}
		for _, k := range e.EnvKeys {
			item.MaskedEnv[k] = "••••••••"
		}
		if issue := s.checkEntryHealth(e); issue != nil {
			item.Issues = append(item.Issues, *issue)
			item.Health = "broken_path"
		}
	}

	sort.Strings(order)
	servers := make([]MCPServerItem, 0, len(order))
	summary := MCPSummary{}
	for _, name := range order {
		it := byName[name]
		if len(it.MaskedEnv) == 0 {
			it.MaskedEnv = nil
		}
		if len(it.Issues) > 0 {
			it.HealthNote = it.Issues[0].Reason
			summary.Issues++
		} else {
			it.HealthNote = "可执行路径与配置正常"
			summary.Healthy++
		}
		it.SourceType, it.SourceLabel, it.SourceDetail = inferMCPSource(it)
		summary.Total++
		servers = append(servers, *it)
	}
	return MCPListResponse{Servers: servers, Summary: summary}, nil
}

var appBundleRe = regexp.MustCompile(`/Applications/([^/]+\.app)`)
var localShareRe = regexp.MustCompile(`/\.local/share/([^/]+)`)
var agyPluginRe = regexp.MustCompile(`/\.gemini/config/plugins/([^/]+)`)

func inferMCPSource(it *MCPServerItem) (string, string, string) {
	combined := it.Command + " " + strings.Join(it.Args, " ")

	if it.Transport == "http" || (it.Command == "" && it.URL != "") {
		host := it.URL
		if idx := strings.Index(host, "://"); idx >= 0 {
			host = host[idx+3:]
		}
		if slash := strings.Index(host, "/"); slash >= 0 {
			host = host[:slash]
		}
		if host == "" {
			host = "HTTP"
		}
		return "remote", "远程服务 · " + host, "通过 HTTP/SSE 接入的远程 MCP 服务"
	}

	if m := appBundleRe.FindStringSubmatch(combined); len(m) >= 2 {
		appName := m[1]
		lower := strings.ToLower(appName)
		switch {
		case strings.Contains(lower, "chatgpt") || strings.Contains(lower, "codex"):
			return "builtin", "内置 · Codex / ChatGPT", fmt.Sprintf("来自 /Applications/%s（Codex 桌面端内置运行时）", appName)
		case strings.Contains(lower, "claude") || strings.Contains(lower, "cursor") || strings.Contains(lower, "antigravity") || strings.Contains(lower, "opencode"):
			base := strings.TrimSuffix(appName, ".app")
			return "builtin", "内置 · " + base, fmt.Sprintf("来自 /Applications/%s 客户端内置组件", appName)
		default:
			return "external_app", "外部应用 · " + appName, fmt.Sprintf("由外部桌面应用 /Applications/%s 自动注入", appName)
		}
	}

	if strings.Contains(combined, "/.npm/_npx/") {
		return "npx_cache", "npx 临时缓存", "指向 npx 临时缓存目录，缓存清理后易失效，建议改用全局命令"
	}

	if m := agyPluginRe.FindStringSubmatch(combined); len(m) >= 2 {
		return "local_tool", "插件 · " + m[1], fmt.Sprintf("来自 Antigravity 插件 %s", m[1])
	}

	if m := localShareRe.FindStringSubmatch(combined); len(m) >= 2 {
		return "local_tool", "本地工具 · " + m[1], fmt.Sprintf("来自本地安装目录 ~/.local/share/%s", m[1])
	}

	baseCmd := filepath.Base(strings.TrimSpace(it.Command))
	if baseCmd == "npx" || baseCmd == "uvx" || baseCmd == "bunx" {
		return "global_cli", "按需运行 · " + baseCmd, fmt.Sprintf("通过 %s 动态拉取并运行", baseCmd)
	}

	if it.Command != "" && (!strings.Contains(it.Command, "/") || strings.Contains(it.Command, "/.nvm/") || strings.HasPrefix(it.Command, "/opt/homebrew/") || strings.HasPrefix(it.Command, "/usr/local/bin/")) {
		return "global_cli", "全局 CLI", "来自本机 PATH 全局安装的命令行工具"
	}

	return "user", "用户自定义", "手动配置的本地 MCP 服务"
}

func (s *Service) FixIssue(ctx context.Context, serverID, harness string) (MCPListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if harness == "" {
		harness = "antigravity"
	}
	cfgPath, rootKey, ok := s.jsonConfigTarget(harness)
	if !ok {
		return MCPListResponse{}, fmt.Errorf("automatic fix currently supports JSON clients (got %q)", harness)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return MCPListResponse{}, err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return MCPListResponse{}, err
	}
	section, _ := doc[rootKey].(map[string]any)
	if section == nil {
		return MCPListResponse{}, errors.New("mcp section not found")
	}
	entry, _ := section[serverID].(map[string]any)
	if entry == nil {
		return MCPListResponse{}, fmt.Errorf("mcp server %q not found in %s", serverID, harness)
	}

	// Backup before write
	_ = s.backupFile(cfgPath, harness)

	if cmdStr, ok := entry["command"].(string); ok && cmdStr != "" {
		base := filepath.Base(cmdStr)
		if _, err := s.look(base); err == nil {
			entry["command"] = base
		}
	}
	section[serverID] = entry
	doc[rootKey] = section

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return MCPListResponse{}, err
	}
	if err := os.WriteFile(cfgPath, append(out, '\n'), 0o644); err != nil {
		return MCPListResponse{}, err
	}
	s.mu.Unlock()
	res, listErr := s.List(ctx)
	s.mu.Lock()
	return res, listErr
}

func (s *Service) UpsertServer(ctx context.Context, req UpsertServerRequest) (MCPListResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return MCPListResponse{}, errors.New("server name is required")
	}
	s.mu.Lock()
	for harness, enabled := range req.Targets {
		if !enabled {
			continue
		}
		cfgPath, rootKey, ok := s.jsonConfigTarget(harness)
		if !ok {
			continue
		}
		doc := map[string]any{}
		if raw, err := os.ReadFile(cfgPath); err == nil {
			_ = s.backupFile(cfgPath, harness)
			_ = json.Unmarshal(raw, &doc)
		}
		section, _ := doc[rootKey].(map[string]any)
		if section == nil {
			section = map[string]any{}
		}
		entry := map[string]any{}
		if req.Transport == "http" && strings.TrimSpace(req.URL) != "" {
			entry["url"] = strings.TrimSpace(req.URL)
		} else {
			entry["command"] = strings.TrimSpace(req.Command)
			if len(req.Args) > 0 {
				entry["args"] = req.Args
			}
		}
		if len(req.Env) > 0 {
			entry["env"] = req.Env
		}
		section[name] = entry
		doc[rootKey] = section
		_ = os.MkdirAll(filepath.Dir(cfgPath), 0o755)
		if out, err := json.MarshalIndent(doc, "", "  "); err == nil {
			_ = os.WriteFile(cfgPath, append(out, '\n'), 0o644)
		}
	}
	s.mu.Unlock()
	return s.List(ctx)
}

func (s *Service) DeleteServer(ctx context.Context, serverID string, skipBackup bool) (MCPListResponse, error) {
	name := strings.TrimSpace(serverID)
	if name == "" {
		return MCPListResponse{}, errors.New("server id is required")
	}
	s.mu.Lock()
	removed := 0
	for _, harness := range []string{"antigravity", "claude", "cursor", "opencode"} {
		cfgPath, rootKey, ok := s.jsonConfigTarget(harness)
		if !ok {
			continue
		}
		raw, err := os.ReadFile(cfgPath)
		if err != nil {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			continue
		}
		section, _ := doc[rootKey].(map[string]any)
		if section == nil {
			continue
		}
		if _, exists := section[name]; !exists {
			continue
		}
		if !skipBackup {
			_ = s.backupFile(cfgPath, harness)
		}
		delete(section, name)
		doc[rootKey] = section
		if out, err := json.MarshalIndent(doc, "", "  "); err == nil {
			if err := os.WriteFile(cfgPath, append(out, '\n'), 0o644); err == nil {
				removed++
			}
		}
	}

	// Also remove matching [mcp_servers.<name>] block from Codex config.toml if present.
	codexPath := filepath.Join(s.homeDir, ".codex", "config.toml")
	if raw, err := os.ReadFile(codexPath); err == nil {
		updated, changed := removeTomlMCPServer(string(raw), name)
		if changed {
			if !skipBackup {
				_ = s.backupFile(codexPath, "codex")
			}
			if err := os.WriteFile(codexPath, []byte(updated), 0o644); err == nil {
				removed++
			}
		}
	}
	s.mu.Unlock()

	if removed == 0 {
		return MCPListResponse{}, fmt.Errorf("mcp server %q not found in any editable client config", name)
	}
	return s.List(ctx)
}

func removeTomlMCPServer(content, name string) (string, bool) {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	skipping := false
	changed := false
	targetPlain := "mcp_servers." + name
	targetQuoted := `mcp_servers."` + name + `"`

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			header := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if header == targetPlain || header == targetQuoted ||
				strings.HasPrefix(header, targetPlain+".") || strings.HasPrefix(header, targetQuoted+".") {
				skipping = true
				changed = true
				continue
			}
			skipping = false
		}
		if !skipping {
			out = append(out, line)
		}
	}
	if !changed {
		return content, false
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n", true
}

func (s *Service) jsonConfigTarget(harness string) (path string, rootKey string, ok bool) {
	switch harness {
	case "antigravity":
		return filepath.Join(s.homeDir, ".gemini", "config", "mcp_config.json"), "mcpServers", true
	case "claude":
		return filepath.Join(s.homeDir, ".claude.json"), "mcpServers", true
	case "cursor":
		return filepath.Join(s.homeDir, ".cursor", "mcp.json"), "mcpServers", true
	case "opencode":
		return filepath.Join(s.homeDir, ".config", "opencode", "opencode.json"), "mcp", true
	default:
		return "", "", false
	}
}

func (s *Service) backupFile(src, harness string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dir := filepath.Join(s.dataDir, "backups", "mcp-"+s.now().UTC().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, harness+"-"+filepath.Base(src)+".bak"), raw, 0o644)
}

func (s *Service) checkEntryHealth(e rawEntry) *MCPIssue {
	if e.Transport == "http" || e.Command == "" {
		return nil
	}
	if filepath.IsAbs(e.Command) {
		if _, err := os.Stat(e.Command); err != nil {
			suggested := ""
			base := filepath.Base(e.Command)
			if _, lookErr := s.look(base); lookErr == nil {
				suggested = base
			}
			return &MCPIssue{
				Harness:          e.Harness,
				ConfigPath:       e.ConfigPath,
				Reason:           fmt.Sprintf("%s 中指向的可执行路径不存在：%s", e.Harness, e.Command),
				CurrentCommand:   e.Command,
				SuggestedCommand: suggested,
			}
		}
		return nil
	}
	if _, err := s.look(e.Command); err != nil {
		return &MCPIssue{
			Harness:        e.Harness,
			ConfigPath:     e.ConfigPath,
			Reason:         fmt.Sprintf("%s 中命令 %q 未在 PATH 中找到", e.Harness, e.Command),
			CurrentCommand: e.Command,
		}
	}
	return nil
}

func (s *Service) scanJSONServers(harness, path, rootKey string) []rawEntry {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}
	section, _ := doc[rootKey].(map[string]any)
	if section == nil {
		return nil
	}
	out := make([]rawEntry, 0, len(section))
	for name, val := range section {
		m, ok := val.(map[string]any)
		if !ok {
			continue
		}
		entry := rawEntry{Harness: harness, ConfigPath: path, Name: name, Transport: "stdio"}
		if u, ok := m["url"].(string); ok && u != "" {
			entry.Transport = "http"
			entry.URL = u
		}
		if u, ok := m["serverUrl"].(string); ok && u != "" {
			entry.Transport = "http"
			entry.URL = u
		}
		if cmd, ok := m["command"].(string); ok {
			entry.Command = cmd
		} else if arr, ok := m["command"].([]any); ok && len(arr) > 0 {
			if first, ok := arr[0].(string); ok {
				entry.Command = first
			}
			for _, a := range arr[1:] {
				if s, ok := a.(string); ok {
					entry.Args = append(entry.Args, s)
				}
			}
		}
		if arr, ok := m["args"].([]any); ok {
			for _, a := range arr {
				if s, ok := a.(string); ok {
					entry.Args = append(entry.Args, s)
				}
			}
		}
		if envMap, ok := m["env"].(map[string]any); ok {
			for k := range envMap {
				entry.EnvKeys = append(entry.EnvKeys, k)
			}
		}
		out = append(out, entry)
	}
	return out
}

func (s *Service) scanOpenCodeServers() []rawEntry {
	res := s.scanJSONServers("opencode", filepath.Join(s.homeDir, ".config", "opencode", "opencode.json"), "mcp")
	if len(res) == 0 {
		res = s.scanJSONServers("opencode", filepath.Join(s.homeDir, ".config", "opencode", "opencode.jsonc"), "mcp")
	}
	return res
}

var (
	tomlHeaderRe  = regexp.MustCompile(`^\s*\[mcp_servers\.([^\]]+)\]\s*$`)
	tomlCommandRe = regexp.MustCompile(`^\s*command\s*=\s*"([^"]+)"`)
	tomlURLRe     = regexp.MustCompile(`^\s*url\s*=\s*"([^"]+)"`)
)

func (s *Service) scanCodexTOMLServers(path string) []rawEntry {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := strings.Split(string(raw), "\n")
	byName := map[string]*rawEntry{}
	var current *rawEntry

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			if m := tomlHeaderRe.FindStringSubmatch(trimmed); len(m) == 2 {
				rawKey := strings.Trim(m[1], `"`)
				if strings.HasSuffix(rawKey, ".env") {
					baseName := strings.TrimSuffix(rawKey, ".env")
					current = byName[baseName]
					continue
				}
				entry := &rawEntry{Harness: "codex", ConfigPath: path, Name: rawKey, Transport: "stdio"}
				byName[rawKey] = entry
				current = entry
			} else {
				current = nil
			}
			continue
		}
		if current == nil {
			continue
		}
		if m := tomlCommandRe.FindStringSubmatch(trimmed); len(m) == 2 {
			current.Command = m[1]
		} else if m := tomlURLRe.FindStringSubmatch(trimmed); len(m) == 2 {
			current.Transport = "http"
			current.URL = m[1]
		}
	}

	out := make([]rawEntry, 0, len(byName))
	for _, v := range byName {
		out = append(out, *v)
	}
	return out
}
