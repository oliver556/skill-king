// REQ-017: 统一设置持久化校验与安全备份策略保护
package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

var ErrInvalidSettings = errors.New("invalid settings")

type Locale string

const (
	LocaleZhCN Locale = "zh-CN"
	LocaleEn   Locale = "en"
)

func (l Locale) Valid() bool {
	return l == LocaleZhCN || l == LocaleEn
}

type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

func (t Theme) Valid() bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeDark
}

type GeneralSettings struct {
	Locale                    Locale `json:"locale"`
	Theme                     Theme  `json:"theme"`
	AutoCheckUpdates          bool   `json:"autoCheckUpdates"`
	OpenBrowserOnStart        bool   `json:"openBrowserOnStart"`
	ScanOnStartup             bool   `json:"scanOnStartup"`
	OnboardingDoctorCompleted bool   `json:"onboardingDoctorCompleted"`
}

type GeneralSettingsPatch struct {
	Locale                    *Locale `json:"locale,omitempty"`
	Theme                     *Theme  `json:"theme,omitempty"`
	AutoCheckUpdates          *bool   `json:"autoCheckUpdates,omitempty"`
	OpenBrowserOnStart        *bool   `json:"openBrowserOnStart,omitempty"`
	ScanOnStartup             *bool   `json:"scanOnStartup,omitempty"`
	OnboardingDoctorCompleted *bool   `json:"onboardingDoctorCompleted,omitempty"`
}

type HarnessSetting struct {
	ID          domain.HarnessKind `json:"id"`
	Label       string             `json:"label"`
	Enabled     bool               `json:"enabled"`
	CustomPath  string             `json:"customPath,omitempty"`
	DefaultPath string             `json:"defaultPath"`
}

type HarnessSettingPatch struct {
	ID         domain.HarnessKind `json:"id"`
	Enabled    *bool              `json:"enabled,omitempty"`
	CustomPath *string            `json:"customPath,omitempty"`
}

type BackupPolicy struct {
	AutoBackup         bool `json:"autoBackup"`
	ConfirmBeforeApply bool `json:"confirmBeforeApply"`
	RetentionDays      int  `json:"retentionDays"`
	MaxBackups         int  `json:"maxBackups"`
}

type BackupPolicyPatch struct {
	AutoBackup         *bool `json:"autoBackup,omitempty"`
	ConfirmBeforeApply *bool `json:"confirmBeforeApply,omitempty"`
	RetentionDays      *int  `json:"retentionDays,omitempty"`
	MaxBackups         *int  `json:"maxBackups,omitempty"`
}

type StoragePaths struct {
	DataDir                string `json:"dataDir"`
	SharedSkillsDir        string `json:"sharedSkillsDir"`
	PluginPackagesDir      string `json:"pluginPackagesDir"`
	PluginInstallationsDir string `json:"pluginInstallationsDir"`
	ManifestDir            string `json:"manifestDir"`
	BackupDir              string `json:"backupDir"`
	DatabaseFile           string `json:"databaseFile"`
	MarketplaceCacheDir    string `json:"marketplaceCacheDir"`
	LogFile                string `json:"logFile"`
	SettingsFile           string `json:"settingsFile"`
}

type Snapshot struct {
	General   GeneralSettings          `json:"general"`
	Harnesses []HarnessSetting         `json:"harnesses"`
	Backup    BackupPolicy             `json:"backup"`
	Storage   StoragePaths             `json:"storage"`
	Tools     *domain.ToolSettingsView `json:"tools,omitempty"`
	UpdatedAt *time.Time               `json:"updatedAt,omitempty"`
}

type UpdateRequest struct {
	General   *GeneralSettingsPatch `json:"general,omitempty"`
	Harnesses []HarnessSettingPatch `json:"harnesses,omitempty"`
	Backup    *BackupPolicyPatch    `json:"backup,omitempty"`
	Tools     *domain.ToolSettings  `json:"tools,omitempty"`
}

// ToolSettingsBridge integrates with existing /api/tools/settings without creating an import cycle.
type ToolSettingsBridge interface {
	GetSettings(context.Context) domain.ToolSettingsView
	UpdateSettings(context.Context, domain.ToolSettings) (domain.ToolSettingsView, error)
}

type persistedHarness struct {
	ID         domain.HarnessKind `json:"id"`
	Enabled    bool               `json:"enabled"`
	CustomPath string             `json:"customPath,omitempty"`
}

type persistedState struct {
	SchemaVersion int                `json:"schemaVersion"`
	General       GeneralSettings    `json:"general"`
	Harnesses     []persistedHarness `json:"harnesses"`
	Backup        BackupPolicy       `json:"backup"`
	UpdatedAt     *time.Time         `json:"updatedAt,omitempty"`
}

type Service struct {
	mu          sync.RWMutex
	paths       platform.Paths
	filePath    string
	registry    harness.Registry
	toolsBridge ToolSettingsBridge
	now         func() time.Time
	state       persistedState
}

type Options struct {
	Paths       platform.Paths
	Registry    *harness.Registry
	ToolsBridge ToolSettingsBridge
	Now         func() time.Time
}

func NewService(opts Options) (*Service, error) {
	registry := harness.NewRegistry()
	if opts.Registry != nil {
		registry = *opts.Registry
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	filePath := filepath.Join(opts.Paths.DataDir, "settings.json")
	svc := &Service{
		paths:       opts.Paths,
		filePath:    filePath,
		registry:    registry,
		toolsBridge: opts.ToolsBridge,
		now:         now,
		state:       defaultPersistedState(registry),
	}
	if err := svc.loadFromDisk(); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *Service) Get(ctx context.Context) Snapshot {
	s.mu.RLock()
	state := clonePersistedState(s.state)
	s.mu.RUnlock()
	return s.buildSnapshot(ctx, state)
}

func (s *Service) Update(ctx context.Context, req UpdateRequest) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := clonePersistedState(s.state)

	if req.General != nil {
		if req.General.Locale != nil {
			if !req.General.Locale.Valid() {
				return Snapshot{}, fmt.Errorf("%w: unsupported locale %q", ErrInvalidSettings, *req.General.Locale)
			}
			next.General.Locale = *req.General.Locale
		}
		if req.General.Theme != nil {
			if !req.General.Theme.Valid() {
				return Snapshot{}, fmt.Errorf("%w: unsupported theme %q", ErrInvalidSettings, *req.General.Theme)
			}
			next.General.Theme = *req.General.Theme
		}
		if req.General.AutoCheckUpdates != nil {
			next.General.AutoCheckUpdates = *req.General.AutoCheckUpdates
		}
		if req.General.OpenBrowserOnStart != nil {
			next.General.OpenBrowserOnStart = *req.General.OpenBrowserOnStart
		}
		if req.General.ScanOnStartup != nil {
			next.General.ScanOnStartup = *req.General.ScanOnStartup
		}
		if req.General.OnboardingDoctorCompleted != nil {
			next.General.OnboardingDoctorCompleted = *req.General.OnboardingDoctorCompleted
		}
	}

	if req.Backup != nil {
		if req.Backup.AutoBackup != nil && !*req.Backup.AutoBackup {
			return Snapshot{}, fmt.Errorf("%w: autoBackup cannot be disabled", ErrInvalidSettings)
		}
		if req.Backup.ConfirmBeforeApply != nil && !*req.Backup.ConfirmBeforeApply {
			return Snapshot{}, fmt.Errorf("%w: confirmBeforeApply cannot be disabled", ErrInvalidSettings)
		}
		if req.Backup.RetentionDays != nil {
			days := *req.Backup.RetentionDays
			if days < 1 || days > 365 {
				return Snapshot{}, fmt.Errorf("%w: retentionDays must be between 1 and 365", ErrInvalidSettings)
			}
			next.Backup.RetentionDays = days
		}
		if req.Backup.MaxBackups != nil {
			maxCount := *req.Backup.MaxBackups
			if maxCount < 1 || maxCount > 500 {
				return Snapshot{}, fmt.Errorf("%w: maxBackups must be between 1 and 500", ErrInvalidSettings)
			}
			next.Backup.MaxBackups = maxCount
		}
	}
	next.Backup.AutoBackup = true
	next.Backup.ConfirmBeforeApply = true

	if len(req.Harnesses) > 0 {
		indexByID := make(map[domain.HarnessKind]int, len(next.Harnesses))
		for i, item := range next.Harnesses {
			indexByID[item.ID] = i
		}
		for _, patch := range req.Harnesses {
			idx, ok := indexByID[patch.ID]
			if !ok {
				return Snapshot{}, fmt.Errorf("%w: unknown harness %q", ErrInvalidSettings, patch.ID)
			}
			if patch.Enabled != nil {
				next.Harnesses[idx].Enabled = *patch.Enabled
			}
			if patch.CustomPath != nil {
				trimmed := strings.TrimSpace(*patch.CustomPath)
				if trimmed == "" {
					next.Harnesses[idx].CustomPath = ""
				} else {
					validated, err := validateCustomHarnessPath(trimmed)
					if err != nil {
						return Snapshot{}, fmt.Errorf("%w: harness %s customPath: %v", ErrInvalidSettings, patch.ID, err)
					}
					next.Harnesses[idx].CustomPath = validated
				}
			}
		}
	}

	var updatedTools *domain.ToolSettingsView
	if req.Tools != nil {
		if _, err := req.Tools.Normalized(); err != nil {
			return Snapshot{}, fmt.Errorf("%w: %v", ErrInvalidSettings, err)
		}
		if s.toolsBridge != nil {
			view, err := s.toolsBridge.UpdateSettings(ctx, *req.Tools)
			if err != nil {
				return Snapshot{}, fmt.Errorf("%w: %v", ErrInvalidSettings, err)
			}
			updatedTools = &view
		}
	}

	now := s.now().UTC()
	next.UpdatedAt = &now
	if err := s.saveToDisk(next); err != nil {
		return Snapshot{}, err
	}
	s.state = next

	snap := s.buildSnapshot(ctx, clonePersistedState(next))
	if updatedTools != nil {
		snap.Tools = updatedTools
	}
	return snap, nil
}

func (s *Service) HarnessSettings() []HarnessSetting {
	s.mu.RLock()
	state := clonePersistedState(s.state)
	s.mu.RUnlock()
	return s.buildHarnessList(state.Harnesses)
}

func (s *Service) Paths() platform.Paths {
	return s.paths
}

func (s *Service) buildSnapshot(ctx context.Context, state persistedState) Snapshot {
	snap := Snapshot{
		General:   state.General,
		Harnesses: s.buildHarnessList(state.Harnesses),
		Backup:    state.Backup,
		Storage: StoragePaths{
			DataDir:                s.paths.DataDir,
			SharedSkillsDir:        s.paths.SharedSkillsDir,
			PluginPackagesDir:      s.paths.PluginPackagesDir,
			PluginInstallationsDir: s.paths.PluginInstallationsDir,
			ManifestDir:            s.paths.ManifestDir,
			BackupDir:              s.paths.BackupDir,
			DatabaseFile:           s.paths.DatabaseFile,
			MarketplaceCacheDir:    s.paths.MarketplaceCacheDir,
			LogFile:                s.paths.LogFile,
			SettingsFile:           s.filePath,
		},
		UpdatedAt: state.UpdatedAt,
	}
	if s.toolsBridge != nil {
		view := s.toolsBridge.GetSettings(ctx)
		snap.Tools = &view
	}
	return snap
}

func (s *Service) buildHarnessList(saved []persistedHarness) []HarnessSetting {
	byID := make(map[domain.HarnessKind]persistedHarness, len(saved))
	for _, h := range saved {
		byID[h.ID] = h
	}
	harnesses := s.registry.Harnesses()
	out := make([]HarnessSetting, 0, len(harnesses))
	for _, kind := range harnesses {
		item, ok := byID[kind]
		enabled := true
		customPath := ""
		if ok {
			enabled = item.Enabled
			customPath = item.CustomPath
		}
		out = append(out, HarnessSetting{
			ID:          kind,
			Label:       HarnessLabel(kind),
			Enabled:     enabled,
			CustomPath:  customPath,
			DefaultPath: DefaultHarnessAssetPath(kind, s.paths, s.registry),
		})
	}
	return out
}

func (s *Service) loadFromDisk() error {
	data, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read settings file: %w", err)
	}
	var loaded persistedState
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("parse settings file: %w", err)
	}
	merged := defaultPersistedState(s.registry)
	if loaded.General.Locale.Valid() {
		merged.General.Locale = loaded.General.Locale
	}
	if loaded.General.Theme.Valid() {
		merged.General.Theme = loaded.General.Theme
	}
	merged.General.AutoCheckUpdates = loaded.General.AutoCheckUpdates
	merged.General.OpenBrowserOnStart = loaded.General.OpenBrowserOnStart
	merged.General.ScanOnStartup = loaded.General.ScanOnStartup
	merged.General.OnboardingDoctorCompleted = loaded.General.OnboardingDoctorCompleted

	if loaded.Backup.RetentionDays >= 1 && loaded.Backup.RetentionDays <= 365 {
		merged.Backup.RetentionDays = loaded.Backup.RetentionDays
	}
	if loaded.Backup.MaxBackups >= 1 && loaded.Backup.MaxBackups <= 500 {
		merged.Backup.MaxBackups = loaded.Backup.MaxBackups
	}
	merged.Backup.AutoBackup = true
	merged.Backup.ConfirmBeforeApply = true

	savedByID := make(map[domain.HarnessKind]persistedHarness, len(loaded.Harnesses))
	for _, h := range loaded.Harnesses {
		savedByID[h.ID] = h
	}
	for i := range merged.Harnesses {
		if saved, ok := savedByID[merged.Harnesses[i].ID]; ok {
			merged.Harnesses[i].Enabled = saved.Enabled
			merged.Harnesses[i].CustomPath = strings.TrimSpace(saved.CustomPath)
		}
	}
	merged.UpdatedAt = loaded.UpdatedAt
	s.state = merged
	return nil
}

func (s *Service) saveToDisk(state persistedState) error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	state.SchemaVersion = 1
	payload, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}
	payload = append(payload, '\n')
	if err := store.AtomicWriteFile(s.filePath, payload, 0o600); err != nil {
		return fmt.Errorf("write settings file: %w", err)
	}
	return nil
}

func defaultPersistedState(registry harness.Registry) persistedState {
	harnesses := registry.Harnesses()
	items := make([]persistedHarness, 0, len(harnesses))
	for _, kind := range harnesses {
		items = append(items, persistedHarness{
			ID:      kind,
			Enabled: true,
		})
	}
	return persistedState{
		SchemaVersion: 1,
		General: GeneralSettings{
			Locale:                    LocaleZhCN,
			Theme:                     ThemeSystem,
			AutoCheckUpdates:          true,
			OpenBrowserOnStart:        true,
			ScanOnStartup:             true,
			OnboardingDoctorCompleted: false,
		},
		Harnesses: items,
		Backup: BackupPolicy{
			AutoBackup:         true,
			ConfirmBeforeApply: true,
			RetentionDays:      30,
			MaxBackups:         50,
		},
	}
}

func clonePersistedState(in persistedState) persistedState {
	out := in
	out.Harnesses = append([]persistedHarness(nil), in.Harnesses...)
	if in.UpdatedAt != nil {
		ts := *in.UpdatedAt
		out.UpdatedAt = &ts
	}
	return out
}

func validateCustomHarnessPath(raw string) (string, error) {
	expanded := raw
	if strings.HasPrefix(raw, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			expanded = filepath.Join(home, raw[2:])
		}
	}
	if !filepath.IsAbs(expanded) {
		return "", fmt.Errorf("must be an absolute path: %q", raw)
	}
	cleaned := filepath.Clean(expanded)
	info, err := os.Stat(cleaned)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("directory does not exist: %q", cleaned)
		}
		return "", fmt.Errorf("cannot access path %q: %w", cleaned, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path must be a directory: %q", cleaned)
	}
	if _, err := os.ReadDir(cleaned); err != nil {
		return "", fmt.Errorf("directory is not readable: %q", cleaned)
	}
	return cleaned, nil
}

func HarnessLabel(kind domain.HarnessKind) string {
	switch kind {
	case domain.HarnessCodex:
		return "Codex"
	case domain.HarnessClaudeCode:
		return "Claude Code"
	case domain.HarnessCursor:
		return "Cursor"
	case domain.HarnessOpenCode:
		return "OpenCode"
	case domain.HarnessOpenClaw:
		return "OpenClaw"
	case domain.HarnessAntigravity:
		return "Antigravity"
	default:
		return string(kind)
	}
}

func DefaultHarnessAssetPath(kind domain.HarnessKind, paths platform.Paths, registry harness.Registry) string {
	roots, _, ok := registry.SkillRoots(kind, paths, nil)
	if ok {
		for _, root := range roots {
			if root.Relation == domain.LocationRelationDirect {
				return root.Path
			}
		}
		if len(roots) > 0 {
			return roots[0].Path
		}
	}
	switch kind {
	case domain.HarnessOpenClaw:
		return filepath.Join(paths.HomeDir, ".openclaw", "skills")
	default:
		return filepath.Join(paths.HomeDir, "."+string(kind), "skills")
	}
}

func DefaultHarnessConfigPath(kind domain.HarnessKind, paths platform.Paths) string {
	switch kind {
	case domain.HarnessCodex:
		return filepath.Join(paths.HomeDir, ".codex")
	case domain.HarnessClaudeCode:
		return filepath.Join(paths.HomeDir, ".claude")
	case domain.HarnessCursor:
		return filepath.Join(paths.HomeDir, ".cursor")
	case domain.HarnessOpenCode:
		return filepath.Join(paths.HomeDir, ".config", "opencode")
	case domain.HarnessOpenClaw:
		return filepath.Join(paths.HomeDir, ".openclaw")
	case domain.HarnessAntigravity:
		return filepath.Join(paths.HomeDir, ".gemini", "config")
	default:
		return filepath.Join(paths.HomeDir, "."+string(kind))
	}
}
