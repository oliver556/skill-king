// REQ-011: Slash Command 跨五端扫描、漂移检测与带备份同步/删除
package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type CommandItem struct {
	Name        string            `json:"name"`
	Slash       string            `json:"slash"`
	Description string            `json:"description"`
	Body        string            `json:"body"`
	Targets     map[string]bool   `json:"targets"`
	Paths       map[string]string `json:"paths"`
	InSync      bool              `json:"inSync"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
}

type CommandsSummary struct {
	Total   int `json:"total"`
	Synced  int `json:"synced"`
	Drifted int `json:"drifted"`
}

type CommandsListResponse struct {
	Items   []CommandItem   `json:"items"`
	Summary CommandsSummary `json:"summary"`
}

type SaveCommandRequest struct {
	Name    string          `json:"name"`
	Body    string          `json:"body"`
	Targets map[string]bool `json:"targets"`
}

type clientCmdSpec struct {
	ID    string
	Label string
	Rel   string
}

var defaultClientCmdSpecs = []clientCmdSpec{
	{ID: "codex", Label: "Codex CLI", Rel: filepath.Join(".codex", "prompts")},
	{ID: "claude", Label: "Claude Code", Rel: filepath.Join(".claude", "commands")},
	{ID: "cursor", Label: "Cursor", Rel: filepath.Join(".cursor", "commands")},
	{ID: "opencode", Label: "OpenCode", Rel: filepath.Join(".config", "opencode", "commands")},
	{ID: "antigravity", Label: "Antigravity", Rel: filepath.Join(".gemini", "antigravity", "global_workflows")},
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

var validNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func (s *Service) List(_ context.Context) (CommandsListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scanLocked(), nil
}

func (s *Service) Save(_ context.Context, req SaveCommandRequest) (CommandsListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(strings.TrimPrefix(req.Name, "/"))
	name = strings.TrimSuffix(name, ".md")
	if name == "" || !validNameRe.MatchString(name) {
		return CommandsListResponse{}, errors.New("命令名称仅支持字母、数字、点、横线和下划线")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return CommandsListResponse{}, errors.New("命令内容不能为空")
	}

	backupDir := filepath.Join(s.dataDir, "backups", "commands-"+s.now().UTC().Format("20060102-150405"))
	content := body + "\n"

	for _, spec := range defaultClientCmdSpecs {
		dir := filepath.Join(s.homeDir, spec.Rel)
		fp := filepath.Join(dir, name+".md")
		want := req.Targets != nil && req.Targets[spec.ID]

		if want {
			if raw, err := os.ReadFile(fp); err == nil && string(raw) != content {
				if err := os.MkdirAll(backupDir, 0o755); err == nil {
					_ = os.WriteFile(filepath.Join(backupDir, spec.ID+"-"+name+".md.bak"), raw, 0o644)
				}
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return CommandsListResponse{}, err
			}
			if err := os.WriteFile(fp, []byte(content), 0o644); err != nil {
				return CommandsListResponse{}, err
			}
		} else {
			if raw, err := os.ReadFile(fp); err == nil {
				if err := os.MkdirAll(backupDir, 0o755); err == nil {
					_ = os.WriteFile(filepath.Join(backupDir, spec.ID+"-"+name+".md.bak"), raw, 0o644)
				}
				if err := os.Remove(fp); err != nil && !os.IsNotExist(err) {
					return CommandsListResponse{}, err
				}
			}
		}
	}

	return s.scanLocked(), nil
}

type skipBackupContextKey struct{}

func WithSkipBackup(ctx context.Context, skip bool) context.Context {
	return context.WithValue(ctx, skipBackupContextKey{}, skip)
}

func shouldSkipBackup(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	skip, _ := ctx.Value(skipBackupContextKey{}).(bool)
	return skip
}

func (s *Service) Delete(ctx context.Context, name string) (CommandsListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	clean := strings.TrimSpace(strings.TrimPrefix(name, "/"))
	clean = strings.TrimSuffix(clean, ".md")
	if clean == "" || !validNameRe.MatchString(clean) {
		return CommandsListResponse{}, fmt.Errorf("invalid command name %q", name)
	}

	skipBackup := shouldSkipBackup(ctx)
	backupDir := filepath.Join(s.dataDir, "backups", "commands-del-"+s.now().UTC().Format("20060102-150405"))
	for _, spec := range defaultClientCmdSpecs {
		fp := filepath.Join(s.homeDir, spec.Rel, clean+".md")
		if raw, err := os.ReadFile(fp); err == nil {
			if !skipBackup {
				if err := os.MkdirAll(backupDir, 0o755); err == nil {
					_ = os.WriteFile(filepath.Join(backupDir, spec.ID+"-"+clean+".md.bak"), raw, 0o644)
				}
			}
			_ = os.Remove(fp)
		}
	}
	return s.scanLocked(), nil
}

func (s *Service) scanLocked() CommandsListResponse {
	type agg struct {
		name      string
		body      string
		bodies    map[string]string
		targets   map[string]bool
		paths     map[string]string
		latestMod time.Time
	}
	byName := map[string]*agg{}

	for _, spec := range defaultClientCmdSpecs {
		dir := filepath.Join(s.homeDir, spec.Rel)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || strings.HasPrefix(ent.Name(), ".") || !strings.HasSuffix(strings.ToLower(ent.Name()), ".md") {
				continue
			}
			fp := filepath.Join(dir, ent.Name())
			raw, err := os.ReadFile(fp)
			if err != nil {
				continue
			}
			name := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
			content := strings.TrimSpace(string(raw))
			info, _ := ent.Info()

			a, ok := byName[name]
			if !ok {
				a = &agg{
					name:    name,
					body:    content,
					bodies:  map[string]string{},
					targets: map[string]bool{},
					paths:   map[string]string{},
				}
				byName[name] = a
			}
			a.targets[spec.ID] = true
			a.paths[spec.ID] = fp
			a.bodies[spec.ID] = content
			if info != nil && info.ModTime().After(a.latestMod) {
				a.latestMod = info.ModTime()
				a.body = content
			}
		}
	}

	items := make([]CommandItem, 0, len(byName))
	for _, a := range byName {
		inSync := true
		first := ""
		for _, b := range a.bodies {
			if first == "" {
				first = b
			} else if b != first {
				inSync = false
				break
			}
		}
		updatedAt := ""
		if !a.latestMod.IsZero() {
			updatedAt = a.latestMod.UTC().Format(time.RFC3339)
		}
		items = append(items, CommandItem{
			Name:        a.name,
			Slash:       "/" + a.name,
			Description: extractDescription(a.body),
			Body:        a.body,
			Targets:     a.targets,
			Paths:       a.paths,
			InSync:      inSync,
			UpdatedAt:   updatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	summary := CommandsSummary{Total: len(items)}
	for _, it := range items {
		if it.InSync {
			summary.Synced++
		} else {
			summary.Drifted++
		}
	}
	return CommandsListResponse{Items: items, Summary: summary}
}

func extractDescription(body string) string {
	lines := strings.Split(body, "\n")
	inFrontmatter := false
	for i, raw := range lines {
		t := strings.TrimSpace(raw)
		if i == 0 && t == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if t == "---" {
				inFrontmatter = false
				continue
			}
			if strings.HasPrefix(strings.ToLower(t), "description:") {
				desc := strings.TrimSpace(t[len("description:"):])
				if strings.HasPrefix(desc, `"`) && strings.HasSuffix(desc, `"`) {
					if unq, err := strconv.Unquote(desc); err == nil {
						return unq
					}
				}
				return strings.Trim(desc, `"'`)
			}
			continue
		}
		if t == "" {
			continue
		}
		clean := strings.TrimSpace(strings.TrimLeft(t, "#-* "))
		if clean != "" {
			runes := []rune(clean)
			if len(runes) > 80 {
				return string(runes[:80]) + "…"
			}
			return clean
		}
	}
	return "自定义斜杠命令"
}
