// REQ-023, REQ-024: Rules 五端扫描、未纳管块采纳排序、Diff 预览与托管区块同步
package rules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	ManagedStartMarker = "<!-- SKILL_KING_MANAGED_START -->"
	ManagedEndMarker   = "<!-- SKILL_KING_MANAGED_END -->"
)

var (
	commentBlockRe = regexp.MustCompile(`(?s)<!--\s*([A-Za-z0-9_-]+)_START\s*-->.*?<!--\s*[A-Za-z0-9_-]+_END\s*-->`)
)

type RuleItem struct {
	ID        string          `json:"id"`
	Scope     string          `json:"scope"` // "base" | "harness"
	Harness   string          `json:"harness,omitempty"`
	Order     int             `json:"order"`
	Title     string          `json:"title"`
	Summary   string          `json:"summary"`
	Body      string          `json:"body"`
	Targets   map[string]bool `json:"targets"`
	UpdatedAt string          `json:"updatedAt"`
}

type DiscoveredBlock struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Status        string `json:"status"` // "synced" | "conflict" | "local_only"
	MatchedRuleID string `json:"matchedRuleId,omitempty"`
	LocalText     string `json:"localText"`
	BaseText      string `json:"baseText,omitempty"`
}

type RuleTargetStatus struct {
	ID               string            `json:"id"`
	Label            string            `json:"label"`
	Path             string            `json:"path"`
	Exists           bool              `json:"exists"`
	Status           string            `json:"status"` // "synced" | "drift" | "unmanaged" | "missing"
	NeedsSync        bool              `json:"needsSync"`
	CustomOrder      bool              `json:"customOrder"`
	EffectiveOrder   []string          `json:"effectiveOrder"`
	Note             string            `json:"note"`
	ActiveRuleCount  int               `json:"activeRuleCount"`
	DiscoveredBlocks []DiscoveredBlock `json:"discoveredBlocks"`
}

type RulesSnapshot struct {
	Rules   []RuleItem         `json:"rules"`
	Targets []RuleTargetStatus `json:"targets"`
}

type DiffLine struct {
	Type string `json:"type"` // "meta" | "add" | "del" | "ctx"
	Text string `json:"text"`
}

type TargetDiffPreview struct {
	TargetID        string     `json:"targetId"`
	Label           string     `json:"label"`
	Path            string     `json:"path"`
	Status          string     `json:"status"`
	BackupPath      string     `json:"backupPath"`
	ActiveRuleCount int        `json:"activeRuleCount"`
	Lines           []DiffLine `json:"lines"`
}

type AdoptDecision struct {
	BlockID    string `json:"blockId"`
	Title      string `json:"title"`
	Choice     string `json:"choice"` // "base" | "harness" | "use_base" | "ignore"
	MergedText string `json:"mergedText"`
}

type SyncResult struct {
	SyncedTargets []string `json:"syncedTargets"`
	BackupDir     string   `json:"backupDir"`
}

type targetSpec struct {
	ID    string
	Label string
	Rel   string
}

var defaultTargetSpecs = []targetSpec{
	{ID: "codex", Label: "Codex CLI", Rel: ".codex/AGENTS.md"},
	{ID: "antigravity", Label: "Antigravity", Rel: ".gemini/GEMINI.md"},
	{ID: "claude", Label: "Claude Code", Rel: ".claude/CLAUDE.md"},
	{ID: "cursor", Label: "Cursor", Rel: ".cursor/rules/global.mdc"},
	{ID: "opencode", Label: "OpenCode", Rel: ".config/opencode/AGENTS.md"},
}

type persistedRules struct {
	Rules       []RuleItem          `json:"rules"`
	TargetOrder map[string][]string `json:"targetOrder,omitempty"`
}

type Service struct {
	mu      sync.Mutex
	homeDir string
	dataDir string
	now     func() time.Time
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

func (s *Service) storePath() string {
	return filepath.Join(s.dataDir, "shared", "rules", "rules.json")
}

func (s *Service) loadStateLocked() (persistedRules, error) {
	data, err := os.ReadFile(s.storePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return persistedRules{Rules: []RuleItem{}, TargetOrder: map[string][]string{}}, nil
		}
		return persistedRules{}, err
	}
	var payload persistedRules
	if err := json.Unmarshal(data, &payload); err != nil {
		return persistedRules{}, err
	}
	if payload.Rules == nil {
		payload.Rules = []RuleItem{}
	}
	if payload.TargetOrder == nil {
		payload.TargetOrder = map[string][]string{}
	}
	payload.Rules = normalizeRuleOrder(payload.Rules)
	return payload, nil
}

func (s *Service) loadRulesLocked() ([]RuleItem, error) {
	st, err := s.loadStateLocked()
	return st.Rules, err
}

func normalizeRuleOrder(items []RuleItem) []RuleItem {
	out := make([]RuleItem, len(items))
	copy(out, items)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Scope != out[j].Scope {
			return out[i].Scope == "base"
		}
		oi, oj := out[i].Order, out[j].Order
		if oi <= 0 && oj > 0 {
			return false
		}
		if oi > 0 && oj <= 0 {
			return true
		}
		if oi != oj {
			return oi < oj
		}
		return out[i].ID < out[j].ID
	})
	scopeCounts := map[string]int{}
	for i := range out {
		sc := out[i].Scope
		if sc != "harness" {
			sc = "base"
		}
		scopeCounts[sc]++
		out[i].Order = scopeCounts[sc]
	}
	return out
}

func (s *Service) saveStateLocked(st persistedRules) error {
	p := s.storePath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	st.Rules = normalizeRuleOrder(st.Rules)
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (s *Service) saveRulesLocked(items []RuleItem) error {
	st, _ := s.loadStateLocked()
	st.Rules = items
	return s.saveStateLocked(st)
}

func (s *Service) Snapshot(_ context.Context) (RulesSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	st, err := s.loadStateLocked()
	if err != nil {
		return RulesSnapshot{}, err
	}
	targets := make([]RuleTargetStatus, 0, len(defaultTargetSpecs))
	for _, spec := range defaultTargetSpecs {
		targets = append(targets, s.inspectTarget(spec, st.Rules, st.TargetOrder))
	}
	return RulesSnapshot{Rules: st.Rules, Targets: targets}, nil
}

func (s *Service) SaveRule(_ context.Context, input RuleItem) (RuleItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.loadRulesLocked()
	if err != nil {
		return RuleItem{}, err
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return RuleItem{}, errors.New("rule title is required")
	}
	scope := input.Scope
	if scope != "harness" {
		scope = "base"
	}
	if input.Targets == nil {
		input.Targets = map[string]bool{
			"codex": true, "antigravity": true, "claude": true, "cursor": true, "opencode": true,
		}
	}
	body := strings.TrimSpace(input.Body)
	summary := strings.TrimSpace(input.Summary)
	if summary == "" {
		summary = firstSummaryLine(body)
	}
	now := s.now().UTC().Format(time.RFC3339)

	if strings.TrimSpace(input.ID) == "" {
		input.ID = fmt.Sprintf("rule-%d", s.now().UnixNano())
	}
	item := RuleItem{
		ID:        input.ID,
		Scope:     scope,
		Harness:   strings.TrimSpace(input.Harness),
		Order:     input.Order,
		Title:     title,
		Summary:   summary,
		Body:      body,
		Targets:   input.Targets,
		UpdatedAt: now,
	}

	replaced := false
	for i := range items {
		if items[i].ID == item.ID {
			if item.Order <= 0 {
				item.Order = items[i].Order
			}
			items[i] = item
			replaced = true
			break
		}
	}
	if !replaced {
		maxOrder := 0
		for _, it := range items {
			if it.Scope == scope && it.Order > maxOrder {
				maxOrder = it.Order
			}
		}
		if item.Order <= 0 {
			item.Order = maxOrder + 1
		}
		items = append(items, item)
	}
	items = normalizeRuleOrder(items)
	if err := s.saveRulesLocked(items); err != nil {
		return RuleItem{}, err
	}
	return item, nil
}

func (s *Service) ReorderRules(_ context.Context, scope string, orderedIDs []string) (RulesSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if scope != "harness" {
		scope = "base"
	}
	items, err := s.loadRulesLocked()
	if err != nil {
		return RulesSnapshot{}, err
	}
	rank := make(map[string]int, len(orderedIDs))
	for i, id := range orderedIDs {
		rank[id] = i + 1
	}
	nextRank := len(orderedIDs) + 1
	for i := range items {
		if items[i].Scope != scope {
			continue
		}
		if r, ok := rank[items[i].ID]; ok {
			items[i].Order = r
		} else {
			items[i].Order = nextRank
			nextRank++
		}
	}
	items = normalizeRuleOrder(items)
	if err := s.saveRulesLocked(items); err != nil {
		return RulesSnapshot{}, err
	}
	st, _ := s.loadStateLocked()
	targets := make([]RuleTargetStatus, 0, len(defaultTargetSpecs))
	for _, spec := range defaultTargetSpecs {
		targets = append(targets, s.inspectTarget(spec, st.Rules, st.TargetOrder))
	}
	return RulesSnapshot{Rules: st.Rules, Targets: targets}, nil
}

func (s *Service) ReorderTargetRules(_ context.Context, targetID string, orderedIDs []string) (RulesSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := findTargetSpec(targetID); !ok {
		return RulesSnapshot{}, fmt.Errorf("unknown rule target %q", targetID)
	}
	st, err := s.loadStateLocked()
	if err != nil {
		return RulesSnapshot{}, err
	}
	if len(orderedIDs) == 0 {
		delete(st.TargetOrder, targetID)
	} else {
		clean := make([]string, 0, len(orderedIDs))
		seen := map[string]bool{}
		for _, id := range orderedIDs {
			id = strings.TrimSpace(id)
			if id != "" && !seen[id] {
				seen[id] = true
				clean = append(clean, id)
			}
		}
		if len(clean) == 0 {
			delete(st.TargetOrder, targetID)
		} else {
			st.TargetOrder[targetID] = clean
		}
	}
	if err := s.saveStateLocked(st); err != nil {
		return RulesSnapshot{}, err
	}
	targets := make([]RuleTargetStatus, 0, len(defaultTargetSpecs))
	for _, spec := range defaultTargetSpecs {
		targets = append(targets, s.inspectTarget(spec, st.Rules, st.TargetOrder))
	}
	return RulesSnapshot{Rules: st.Rules, Targets: targets}, nil
}

func (s *Service) DeleteRule(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.loadRulesLocked()
	if err != nil {
		return err
	}
	filtered := make([]RuleItem, 0, len(items))
	for _, it := range items {
		if it.ID != id {
			filtered = append(filtered, it)
		}
	}
	return s.saveRulesLocked(filtered)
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

func (s *Service) AdoptBlocks(ctx context.Context, targetID string, decisions []AdoptDecision) (RulesSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	spec, ok := findTargetSpec(targetID)
	if !ok {
		return RulesSnapshot{}, fmt.Errorf("unknown rule target %q", targetID)
	}
	items, err := s.loadRulesLocked()
	if err != nil {
		return RulesSnapshot{}, err
	}
	now := s.now().UTC().Format(time.RFC3339)
	discardRules := []RuleItem{}

	for idx, dec := range decisions {
		if dec.Choice == "ignore" || dec.Choice == "" {
			continue
		}
		cleanTitle := strings.TrimSpace(strings.TrimLeft(dec.Title, "#"))
		if cleanTitle == "" {
			cleanTitle = fmt.Sprintf("规则 %d", idx+1)
		}
		if dec.Choice == "discard" {
			discardRules = append(discardRules, RuleItem{
				Title: cleanTitle,
				Body:  strings.TrimSpace(dec.MergedText),
			})
			continue
		}
		body := strings.TrimSpace(dec.MergedText)
		if dec.Choice == "use_base" {
			// Keep existing base rule untouched
			continue
		}
		if body == "" {
			continue
		}

		// Find existing rule with same normalized title
		foundIdx := -1
		for i := range items {
			if strings.EqualFold(strings.TrimSpace(items[i].Title), cleanTitle) {
				foundIdx = i
				break
			}
		}

		if foundIdx >= 0 {
			items[foundIdx].Body = body
			items[foundIdx].Summary = firstSummaryLine(body)
			items[foundIdx].UpdatedAt = now
			if items[foundIdx].Targets == nil {
				items[foundIdx].Targets = map[string]bool{}
			}
			if dec.Choice == "base" {
				items[foundIdx].Scope = "base"
				items[foundIdx].Harness = ""
				for _, ts := range defaultTargetSpecs {
					items[foundIdx].Targets[ts.ID] = true
				}
			} else if dec.Choice == "harness" {
				items[foundIdx].Scope = "harness"
				items[foundIdx].Harness = spec.Label
				items[foundIdx].Targets[spec.ID] = true
			}
		} else {
			targets := map[string]bool{}
			scope := "base"
			harness := ""
			if dec.Choice == "harness" {
				scope = "harness"
				harness = spec.Label
				targets[spec.ID] = true
			} else {
				for _, ts := range defaultTargetSpecs {
					targets[ts.ID] = true
				}
			}
			items = append(items, RuleItem{
				ID:        fmt.Sprintf("rule-%d-%d", s.now().UnixNano(), idx),
				Scope:     scope,
				Harness:   harness,
				Title:     cleanTitle,
				Summary:   firstSummaryLine(body),
				Body:      body,
				Targets:   targets,
				UpdatedAt: now,
			})
		}
	}

	if err := s.saveRulesLocked(items); err != nil {
		return RulesSnapshot{}, err
	}

	// If any blocks were marked "discard", back up (unless skipped) and remove only those unmanaged blocks.
	if len(discardRules) > 0 {
		fullPath := filepath.Join(s.homeDir, spec.Rel)
		if raw, readErr := os.ReadFile(fullPath); readErr == nil {
			if !shouldSkipBackup(ctx) {
				backupDir := filepath.Join(s.dataDir, "backups", "rules-discard-"+s.now().UTC().Format("20060102-150405"))
				if err := os.MkdirAll(backupDir, 0o755); err == nil {
					_ = os.WriteFile(filepath.Join(backupDir, spec.ID+"-"+filepath.Base(fullPath)+".bak"), raw, 0o644)
				}
			}
			managed, unmanaged, hasBlock := extractManagedBlock(string(raw))
			keptUnmanaged, _ := stripAdoptedUnmanagedBlocks(unmanaged, discardRules)
			var next string
			if hasBlock && managed != "" {
				if keptUnmanaged != "" {
					next = managed + "\n\n" + keptUnmanaged + "\n"
				} else {
					next = managed + "\n"
				}
			} else if keptUnmanaged != "" {
				next = keptUnmanaged + "\n"
			}
			if err := os.WriteFile(fullPath, []byte(next), 0o644); err != nil {
				return RulesSnapshot{}, err
			}
		}
	}

	st, _ := s.loadStateLocked()
	targets := make([]RuleTargetStatus, 0, len(defaultTargetSpecs))
	for _, ts := range defaultTargetSpecs {
		targets = append(targets, s.inspectTarget(ts, st.Rules, st.TargetOrder))
	}
	return RulesSnapshot{Rules: st.Rules, Targets: targets}, nil
}

func (s *Service) PreviewDiff(_ context.Context, targetID string) (TargetDiffPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	spec, ok := findTargetSpec(targetID)
	if !ok {
		return TargetDiffPreview{}, fmt.Errorf("unknown rule target %q", targetID)
	}
	st, err := s.loadStateLocked()
	if err != nil {
		return TargetDiffPreview{}, err
	}
	fullPath := filepath.Join(s.homeDir, spec.Rel)
	existingBytes, readErr := os.ReadFile(fullPath)
	existing := ""
	exists := readErr == nil
	if exists {
		existing = string(existingBytes)
	}

	activeRules := activeRulesForTarget(spec.ID, st.Rules, st.TargetOrder)
	compiled := renderManagedBlock(activeRules)
	nextContent, removed := mergeManagedBlock(existing, compiled, activeRules)

	lines := buildUnifiedDiffLines(existing, nextContent, spec.Label, len(activeRules), removed)
	status := s.inspectTarget(spec, st.Rules, st.TargetOrder).Status
	return TargetDiffPreview{
		TargetID:        spec.ID,
		Label:           spec.Label,
		Path:            fullPath,
		Status:          status,
		BackupPath:      filepath.Join(s.dataDir, "backups", fmt.Sprintf("rules-%s-%s.bak", spec.ID, s.now().UTC().Format("20060102-150405"))),
		ActiveRuleCount: len(activeRules),
		Lines:           lines,
	}, nil
}

func (s *Service) SyncTargets(_ context.Context, targetIDs []string) (SyncResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	st, err := s.loadStateLocked()
	if err != nil {
		return SyncResult{}, err
	}
	selected := map[string]bool{}
	syncAll := len(targetIDs) == 0
	if syncAll {
		for _, ts := range defaultTargetSpecs {
			if s.inspectTarget(ts, st.Rules, st.TargetOrder).NeedsSync {
				selected[ts.ID] = true
			}
		}
	} else {
		for _, id := range targetIDs {
			selected[id] = true
		}
	}

	backupDir := filepath.Join(s.dataDir, "backups", "rules-"+s.now().UTC().Format("20060102-150405"))
	synced := []string{}

	for _, spec := range defaultTargetSpecs {
		if !selected[spec.ID] {
			continue
		}
		fullPath := filepath.Join(s.homeDir, spec.Rel)
		existing := ""
		if raw, err := os.ReadFile(fullPath); err == nil {
			existing = string(raw)
			if err := os.MkdirAll(backupDir, 0o755); err == nil {
				_ = os.WriteFile(filepath.Join(backupDir, spec.ID+"-"+filepath.Base(fullPath)+".bak"), raw, 0o644)
			}
		}

		activeRules := activeRulesForTarget(spec.ID, st.Rules, st.TargetOrder)
		compiled := renderManagedBlock(activeRules)
		nextContent, _ := mergeManagedBlock(existing, compiled, activeRules)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return SyncResult{}, err
		}
		if err := os.WriteFile(fullPath, []byte(nextContent), 0o644); err != nil {
			return SyncResult{}, err
		}
		synced = append(synced, spec.ID)
	}

	return SyncResult{SyncedTargets: synced, BackupDir: backupDir}, nil
}

func findTargetSpec(id string) (targetSpec, bool) {
	for _, s := range defaultTargetSpecs {
		if s.ID == id {
			return s, true
		}
	}
	return targetSpec{}, false
}

func activeRulesForTarget(targetID string, items []RuleItem, targetOrders map[string][]string) []RuleItem {
	out := make([]RuleItem, 0)
	for _, it := range items {
		if it.Targets != nil && it.Targets[targetID] {
			out = append(out, it)
		}
	}
	customOrder := targetOrders[targetID]
	rank := make(map[string]int, len(customOrder))
	for i, id := range customOrder {
		rank[id] = i + 1
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, okI := rank[out[i].ID]
		rj, okJ := rank[out[j].ID]
		if okI && okJ && ri != rj {
			return ri < rj
		}
		if okI != okJ {
			return okI
		}
		if out[i].Scope != out[j].Scope {
			return out[i].Scope == "base"
		}
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func renderManagedBlock(items []RuleItem) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(ManagedStartMarker)
	b.WriteString("\n")
	for i, it := range items {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("## ")
		b.WriteString(strings.TrimSpace(it.Title))
		b.WriteString("\n\n")
		b.WriteString(strings.TrimSpace(it.Body))
		b.WriteString("\n")
	}
	b.WriteString(ManagedEndMarker)
	return b.String()
}

func extractManagedBlock(content string) (managed string, unmanaged string, hasBlock bool) {
	startIdx := strings.Index(content, ManagedStartMarker)
	endIdx := strings.Index(content, ManagedEndMarker)
	if startIdx >= 0 && endIdx > startIdx {
		endAfter := endIdx + len(ManagedEndMarker)
		managed = strings.TrimSpace(content[startIdx:endAfter])
		before := strings.TrimSpace(content[:startIdx])
		after := strings.TrimSpace(content[endAfter:])
		parts := []string{}
		if before != "" {
			parts = append(parts, before)
		}
		if after != "" {
			parts = append(parts, after)
		}
		unmanaged = strings.Join(parts, "\n\n")
		return managed, unmanaged, true
	}
	return "", strings.TrimSpace(content), false
}

func mergeManagedBlock(existing, compiled string, activeRules []RuleItem) (string, []string) {
	_, unmanaged, _ := extractManagedBlock(existing)
	keptUnmanaged, removed := stripAdoptedUnmanagedBlocks(unmanaged, activeRules)
	if compiled == "" {
		if keptUnmanaged == "" {
			return "", removed
		}
		return keptUnmanaged + "\n", removed
	}
	if keptUnmanaged == "" {
		return compiled + "\n", removed
	}
	return compiled + "\n\n" + keptUnmanaged + "\n", removed
}

func stripAdoptedUnmanagedBlocks(unmanaged string, activeRules []RuleItem) (string, []string) {
	trimmed := strings.TrimSpace(unmanaged)
	if trimmed == "" || len(activeRules) == 0 {
		return trimmed, nil
	}

	removed := []string{}
	placeholders := map[string]string{}
	commentIdx := 0

	// Step 1: Check explicit <!-- XXX_START --> ... <!-- XXX_END --> blocks first.
	// Remove those adopted into activeRules; mask kept ones so ## splitting never splits inside them.
	masked := commentBlockRe.ReplaceAllStringFunc(trimmed, func(match string) string {
		blockText := strings.TrimSpace(match)
		title := extractCommentBlockTitle(blockText)
		if matchesActiveRule(title, blockText, activeRules) {
			removed = append(removed, blockText)
			return ""
		}
		commentIdx++
		key := fmt.Sprintf("__SK_COMMENT_BLOCK_%d__", commentIdx)
		placeholders[key] = blockText
		return "\n" + key + "\n"
	})

	// Step 2: Split remaining markdown into preamble, ## sections, and standalone preserved comment blocks.
	lines := strings.Split(masked, "\n")
	type section struct {
		title          string
		lines          []string
		isCommentBlock bool
	}
	var sections []section
	curTitle := ""
	var curLines []string
	flush := func() {
		raw := strings.TrimSpace(strings.Join(curLines, "\n"))
		if curTitle == "" && raw == "" {
			return
		}
		sections = append(sections, section{title: curTitle, lines: curLines})
		curTitle = ""
		curLines = nil
	}
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if _, isPlaceholder := placeholders[trimmedLine]; isPlaceholder {
			flush()
			sections = append(sections, section{lines: []string{trimmedLine}, isCommentBlock: true})
			continue
		}
		if strings.HasPrefix(trimmedLine, "## ") {
			flush()
			curTitle = trimmedLine
			curLines = []string{line}
		} else {
			curLines = append(curLines, line)
		}
	}
	flush()

	keptParts := make([]string, 0, len(sections))
	for _, sec := range sections {
		raw := strings.TrimSpace(strings.Join(sec.lines, "\n"))
		if raw == "" {
			continue
		}
		if sec.isCommentBlock {
			keptParts = append(keptParts, placeholders[raw])
			continue
		}
		secTitle := sec.title
		if secTitle == "" {
			secTitle = "## 本地自定义规则"
		}
		bodyWithoutHeading := raw
		if sec.title != "" {
			if idx := strings.Index(raw, "\n"); idx >= 0 {
				bodyWithoutHeading = strings.TrimSpace(raw[idx+1:])
			} else {
				bodyWithoutHeading = ""
			}
		}
		if matchesActiveRule(secTitle, bodyWithoutHeading, activeRules) || matchesActiveRule(secTitle, raw, activeRules) {
			removed = append(removed, strings.TrimSpace(raw))
			continue
		}
		keptParts = append(keptParts, strings.TrimSpace(raw))
	}

	return strings.TrimSpace(strings.Join(keptParts, "\n\n")), removed
}

func matchesActiveRule(sectionTitle, sectionBody string, activeRules []RuleItem) bool {
	normTitle := strings.ToLower(strings.TrimSpace(strings.TrimLeft(sectionTitle, "#")))
	normBody := normalizeNonEmptyLines(sectionBody)
	for _, r := range activeRules {
		rTitle := strings.ToLower(strings.TrimSpace(r.Title))
		if normTitle != "" && rTitle != "" && normTitle == rTitle {
			return true
		}
		if normBody != "" && normalizeNonEmptyLines(r.Body) == normBody {
			return true
		}
	}
	return false
}

func normalizeNonEmptyLines(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if t != "" {
			out = append(out, t)
		}
	}
	return strings.Join(out, "\n")
}

func (s *Service) inspectTarget(spec targetSpec, items []RuleItem, targetOrders map[string][]string) RuleTargetStatus {
	fullPath := filepath.Join(s.homeDir, spec.Rel)
	activeRules := activeRulesForTarget(spec.ID, items, targetOrders)
	effectiveOrder := make([]string, 0, len(activeRules))
	for _, r := range activeRules {
		effectiveOrder = append(effectiveOrder, r.ID)
	}
	hasCustomOrder := len(targetOrders[spec.ID]) > 0
	compiled := strings.TrimSpace(renderManagedBlock(activeRules))

	raw, err := os.ReadFile(fullPath)
	if err != nil {
		needsSync := len(activeRules) > 0
		note := "尚未分配托管规则"
		if needsSync {
			note = fmt.Sprintf("尚未创建全局规则文件，同步时将写入 %d 条托管规则", len(activeRules))
		}
		return RuleTargetStatus{
			ID:               spec.ID,
			Label:            spec.Label,
			Path:             fullPath,
			Exists:           false,
			Status:           "missing",
			NeedsSync:        needsSync,
			CustomOrder:      hasCustomOrder,
			EffectiveOrder:   effectiveOrder,
			Note:             note,
			ActiveRuleCount:  len(activeRules),
			DiscoveredBlocks: []DiscoveredBlock{},
		}
	}

	content := string(raw)
	managed, unmanaged, hasBlock := extractManagedBlock(content)
	blocks := parseUnmanagedBlocks(unmanaged, items)

	status := "synced"
	needsSync := false
	note := "已与通用基线同步"
	expected, removed := mergeManagedBlock(content, compiled, activeRules)
	if len(activeRules) > 0 && (!hasBlock || managed != compiled || len(removed) > 0 || strings.TrimSpace(expected) != strings.TrimSpace(content)) {
		status = "drift"
		needsSync = true
		if !hasBlock {
			note = fmt.Sprintf("待写入 %d 条托管规则（保留现有 %d 段本地内容）", len(activeRules), len(blocks))
		} else if len(removed) > 0 {
			note = fmt.Sprintf("检测到 %d 段已收编的旧重复内容，同步后将自动去重", len(removed))
		} else {
			note = "托管区块与最新基线存在差异，等待同步"
		}
	} else if len(activeRules) == 0 && hasBlock {
		status = "drift"
		needsSync = true
		note = "已取消此端全部托管规则，同步后将清理托管区"
	} else if len(activeRules) == 0 && len(blocks) > 0 {
		status = "unmanaged"
		needsSync = false
		note = fmt.Sprintf("未分配托管规则 · 本地有 %d 段规则可反向收编", len(blocks))
	}

	return RuleTargetStatus{
		ID:               spec.ID,
		Label:            spec.Label,
		Path:             fullPath,
		Exists:           true,
		Status:           status,
		NeedsSync:        needsSync,
		CustomOrder:      hasCustomOrder,
		EffectiveOrder:   effectiveOrder,
		Note:             note,
		ActiveRuleCount:  len(activeRules),
		DiscoveredBlocks: blocks,
	}
}

func parseUnmanagedBlocks(unmanaged string, baseRules []RuleItem) []DiscoveredBlock {
	trimmed := strings.TrimSpace(unmanaged)
	if trimmed == "" {
		return []DiscoveredBlock{}
	}

	blocks := []DiscoveredBlock{}
	idx := 0

	// 1. Extract explicit <!-- XXX_START --> ... <!-- XXX_END --> blocks first
	remainder := commentBlockRe.ReplaceAllStringFunc(trimmed, func(match string) string {
		idx++
		blockText := strings.TrimSpace(match)
		title := extractCommentBlockTitle(blockText)
		blocks = append(blocks, classifyBlock(fmt.Sprintf("blk-%d", idx), title, blockText, baseRules))
		return ""
	})

	// 2. Split remaining markdown by ## headings
	lines := strings.Split(strings.TrimSpace(remainder), "\n")
	curTitle := ""
	var curBody []string
	flush := func() {
		body := strings.TrimSpace(strings.Join(curBody, "\n"))
		if curTitle == "" && body == "" {
			return
		}
		idx++
		title := curTitle
		if title == "" {
			title = "## 本地自定义规则"
		}
		blocks = append(blocks, classifyBlock(fmt.Sprintf("blk-%d", idx), title, body, baseRules))
	}

	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "## ") {
			flush()
			curTitle = strings.TrimSpace(line)
			curBody = nil
		} else {
			curBody = append(curBody, line)
		}
	}
	flush()
	return blocks
}

func extractCommentBlockTitle(blockText string) string {
	lines := strings.Split(blockText, "\n")
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "## ") {
			return strings.TrimSpace(strings.TrimPrefix(t, "## "))
		}
	}
	firstLine := strings.TrimSpace(lines[0])
	clean := strings.TrimPrefix(firstLine, "<!--")
	clean = strings.TrimSuffix(clean, "-->")
	clean = strings.TrimSpace(clean)
	clean = strings.TrimSuffix(clean, "_START")
	clean = strings.TrimSuffix(clean, "-START")
	if clean != "" {
		return clean
	}
	return firstLine
}

func classifyBlock(id, title, localText string, rules []RuleItem) DiscoveredBlock {
	normTitle := strings.ToLower(strings.TrimSpace(strings.TrimLeft(title, "#")))
	for _, r := range rules {
		if strings.ToLower(strings.TrimSpace(r.Title)) == normTitle {
			if strings.TrimSpace(r.Body) == strings.TrimSpace(localText) {
				return DiscoveredBlock{
					ID: id, Title: title, Status: "synced",
					MatchedRuleID: r.ID, LocalText: localText, BaseText: r.Body,
				}
			}
			return DiscoveredBlock{
				ID: id, Title: title, Status: "conflict",
				MatchedRuleID: r.ID, LocalText: localText, BaseText: r.Body,
			}
		}
	}
	return DiscoveredBlock{
		ID: id, Title: title, Status: "local_only", LocalText: localText,
	}
}

func buildUnifiedDiffLines(before, after, label string, activeCount int, removedSegments []string) []DiffLine {
	oldManaged, _, hadManaged := extractManagedBlock(before)
	newManaged, keptUnmanaged, _ := extractManagedBlock(after)

	lines := []DiffLine{
		{Type: "meta", Text: fmt.Sprintf("@@ SKILL_KING_MANAGED 区块（%s · %d 条托管规则）@@", label, activeCount)},
	}
	if oldManaged == newManaged {
		for _, l := range strings.Split(newManaged, "\n") {
			if l != "" {
				lines = append(lines, DiffLine{Type: "ctx", Text: l})
			}
		}
	} else {
		if hadManaged && oldManaged != "" {
			for _, l := range strings.Split(oldManaged, "\n") {
				lines = append(lines, DiffLine{Type: "del", Text: l})
			}
		}
		if newManaged != "" {
			for _, l := range strings.Split(newManaged, "\n") {
				lines = append(lines, DiffLine{Type: "add", Text: l})
			}
		}
	}
	if len(removedSegments) > 0 {
		lines = append(lines, DiffLine{Type: "meta", Text: fmt.Sprintf("@@ 已收编去重（自动移除 %d 段围栏外旧重复内容，避免重复生效）@@", len(removedSegments))})
		for _, seg := range removedSegments {
			for _, l := range strings.Split(seg, "\n") {
				lines = append(lines, DiffLine{Type: "del", Text: l})
			}
		}
	}
	if keptUnmanaged != "" {
		lines = append(lines, DiffLine{Type: "meta", Text: "@@ 区块外原有内容（保持原样，不覆盖）@@"})
		uLines := strings.Split(keptUnmanaged, "\n")
		maxCtx := 12
		if len(uLines) < maxCtx {
			maxCtx = len(uLines)
		}
		for _, l := range uLines[:maxCtx] {
			lines = append(lines, DiffLine{Type: "ctx", Text: l})
		}
		if len(uLines) > maxCtx {
			lines = append(lines, DiffLine{Type: "ctx", Text: fmt.Sprintf("...（其余 %d 行未改动）", len(uLines)-maxCtx)})
		}
	}
	return lines
}

func firstSummaryLine(body string) string {
	for _, line := range strings.Split(body, "\n") {
		s := strings.TrimSpace(strings.TrimLeft(line, "#-* "))
		if s != "" {
			runes := []rune(s)
			if len(runes) > 64 {
				return string(runes[:64]) + "…"
			}
			return s
		}
	}
	return "自定义规则块"
}
