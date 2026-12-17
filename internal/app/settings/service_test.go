// TC-025, TC-026: 统一设置持久化校验与禁止关闭自动备份保护
package settings

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
)

type stubToolBridge struct {
	view domain.ToolSettingsView
}

func (s *stubToolBridge) GetSettings(context.Context) domain.ToolSettingsView {
	if s.view.NPMRegistryMode == "" {
		return domain.ToolSettingsView{
			NPMRegistryMode:      domain.ToolRegistryOfficial,
			FallbackToOfficial:   true,
			EffectiveNPMRegistry: domain.OfficialNPMRegistry,
			OfficialNPMRegistry:  domain.OfficialNPMRegistry,
		}
	}
	return s.view
}

func (s *stubToolBridge) UpdateSettings(_ context.Context, next domain.ToolSettings) (domain.ToolSettingsView, error) {
	norm, err := next.Normalized()
	if err != nil {
		return domain.ToolSettingsView{}, err
	}
	s.view = domain.ToolSettingsView{
		NPMRegistryMode:      norm.NPMRegistryMode,
		CustomNPMRegistry:    norm.CustomNPMRegistry,
		FallbackToOfficial:   norm.FallbackToOfficial,
		EffectiveNPMRegistry: norm.EffectiveNPMRegistry(domain.OfficialNPMRegistry),
		OfficialNPMRegistry:  domain.OfficialNPMRegistry,
	}
	return s.view, nil
}

func testPaths(t *testing.T) platform.Paths {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	return platform.Paths{
		HomeDir:                home,
		DataDir:                data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		MarketplaceCacheDir:    filepath.Join(data, "cache", "marketplace"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
		RuntimeFile:            filepath.Join(data, "runtime", "runtime.json"),
		LogFile:                filepath.Join(data, "runtime", "server.log"),
	}
}

func ptr[T any](v T) *T { return &v }

func TestSettingsServiceDefaultsPersistAndReload(t *testing.T) {
	paths := testPaths(t)
	bridge := &stubToolBridge{}
	fixedNow := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

	svc, err := NewService(Options{
		Paths:       paths,
		ToolsBridge: bridge,
		Now:         func() time.Time { return fixedNow },
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	initial := svc.Get(context.Background())
	if initial.General.Locale != LocaleZhCN || initial.General.Theme != ThemeSystem {
		t.Fatalf("unexpected defaults: %+v", initial.General)
	}
	if len(initial.Harnesses) != 6 {
		t.Fatalf("harnesses count = %d, want 6", len(initial.Harnesses))
	}
	if !initial.Backup.AutoBackup || !initial.Backup.ConfirmBeforeApply || initial.Backup.RetentionDays != 30 {
		t.Fatalf("unexpected backup defaults: %+v", initial.Backup)
	}
	if initial.Storage.SharedSkillsDir != paths.SharedSkillsDir {
		t.Fatalf("storage.sharedSkillsDir = %q, want %q", initial.Storage.SharedSkillsDir, paths.SharedSkillsDir)
	}

	customDir := filepath.Join(t.TempDir(), "custom-codex")
	if err := os.MkdirAll(customDir, 0o755); err != nil {
		t.Fatal(err)
	}

	updated, err := svc.Update(context.Background(), UpdateRequest{
		General: &GeneralSettingsPatch{
			Locale:           ptr(LocaleEn),
			Theme:            ptr(ThemeDark),
			AutoCheckUpdates: ptr(false),
			ScanOnStartup:    ptr(false),
		},
		Harnesses: []HarnessSettingPatch{
			{ID: domain.HarnessCodex, Enabled: ptr(false), CustomPath: ptr(customDir)},
		},
		Backup: &BackupPolicyPatch{
			RetentionDays: ptr(90),
			MaxBackups:    ptr(120),
		},
		Tools: &domain.ToolSettings{
			NPMRegistryMode:    domain.ToolRegistryCustom,
			CustomNPMRegistry:  "https://registry.npmmirror.com/",
			FallbackToOfficial: true,
		},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.General.Locale != LocaleEn || updated.General.Theme != ThemeDark || updated.General.AutoCheckUpdates {
		t.Fatalf("updated general = %+v", updated.General)
	}
	if updated.Backup.RetentionDays != 90 || updated.Backup.MaxBackups != 120 {
		t.Fatalf("updated backup = %+v", updated.Backup)
	}
	if updated.Tools == nil || updated.Tools.NPMRegistryMode != domain.ToolRegistryCustom {
		t.Fatalf("updated tools = %+v", updated.Tools)
	}
	if updated.UpdatedAt == nil || !updated.UpdatedAt.Equal(fixedNow) {
		t.Fatalf("updatedAt = %v, want %v", updated.UpdatedAt, fixedNow)
	}

	// Verify file exists and reloads cleanly in a new Service instance.
	raw, err := os.ReadFile(filepath.Join(paths.DataDir, "settings.json"))
	if err != nil {
		t.Fatalf("read persisted settings: %v", err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "secret") || strings.Contains(strings.ToLower(string(raw)), "token") {
		t.Fatalf("settings.json should not contain secret fields: %s", raw)
	}

	reloadedSvc, err := NewService(Options{Paths: paths, ToolsBridge: bridge})
	if err != nil {
		t.Fatalf("reload NewService() error = %v", err)
	}
	reloaded := reloadedSvc.Get(context.Background())
	if reloaded.General.Locale != LocaleEn || reloaded.Backup.RetentionDays != 90 {
		t.Fatalf("reloaded mismatch: %+v", reloaded)
	}
	var codex HarnessSetting
	for _, h := range reloaded.Harnesses {
		if h.ID == domain.HarnessCodex {
			codex = h
		}
	}
	if codex.Enabled || codex.CustomPath != customDir {
		t.Fatalf("reloaded codex = %+v, want enabled=false customPath=%q", codex, customDir)
	}
}

func TestSettingsServiceValidation(t *testing.T) {
	paths := testPaths(t)
	svc, err := NewService(Options{Paths: paths})
	if err != nil {
		t.Fatal(err)
	}

	regularFile := filepath.Join(t.TempDir(), "not-a-dir.txt")
	if err := os.WriteFile(regularFile, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		req  UpdateRequest
	}{
		{
			name: "invalid locale",
			req:  UpdateRequest{General: &GeneralSettingsPatch{Locale: ptr(Locale("fr-FR"))}},
		},
		{
			name: "invalid theme",
			req:  UpdateRequest{General: &GeneralSettingsPatch{Theme: ptr(Theme("neon"))}},
		},
		{
			name: "disable autoBackup forbidden",
			req:  UpdateRequest{Backup: &BackupPolicyPatch{AutoBackup: ptr(false)}},
		},
		{
			name: "disable confirmBeforeApply forbidden",
			req:  UpdateRequest{Backup: &BackupPolicyPatch{ConfirmBeforeApply: ptr(false)}},
		},
		{
			name: "retention days out of range",
			req:  UpdateRequest{Backup: &BackupPolicyPatch{RetentionDays: ptr(0)}},
		},
		{
			name: "max backups out of range",
			req:  UpdateRequest{Backup: &BackupPolicyPatch{MaxBackups: ptr(501)}},
		},
		{
			name: "unknown harness",
			req:  UpdateRequest{Harnesses: []HarnessSettingPatch{{ID: "unknown_ai", Enabled: ptr(true)}}},
		},
		{
			name: "relative custom path",
			req:  UpdateRequest{Harnesses: []HarnessSettingPatch{{ID: domain.HarnessCodex, CustomPath: ptr("relative/path")}}},
		},
		{
			name: "missing custom path",
			req:  UpdateRequest{Harnesses: []HarnessSettingPatch{{ID: domain.HarnessCodex, CustomPath: ptr(filepath.Join(t.TempDir(), "does-not-exist"))}}},
		},
		{
			name: "file instead of dir custom path",
			req:  UpdateRequest{Harnesses: []HarnessSettingPatch{{ID: domain.HarnessCodex, CustomPath: ptr(regularFile)}}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Update(context.Background(), tc.req)
			if !errors.Is(err, ErrInvalidSettings) {
				t.Fatalf("Update(%s) err = %v, want ErrInvalidSettings", tc.name, err)
			}
		})
	}
}
