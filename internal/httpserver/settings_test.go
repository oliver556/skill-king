package httpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	appsettings "github.com/oliver556/skill-king/internal/app/settings"
	"github.com/oliver556/skill-king/internal/platform"
)

func newTestSettingsPaths(t *testing.T) platform.Paths {
	t.Helper()
	root := t.TempDir()
	data := filepath.Join(root, "data")
	return platform.Paths{
		HomeDir:                filepath.Join(root, "home"),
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

func TestSettingsRoutes(t *testing.T) {
	paths := newTestSettingsPaths(t)
	toolService := &fakeToolService{}
	settingsSvc, err := appsettings.NewService(appsettings.Options{
		Paths:       paths,
		ToolsBridge: toolService,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	router := NewRouterWithSettingsAndDoctor("", settingsSvc, nil, toolService)

	t.Run("get default settings", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var snap appsettings.Snapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
			t.Fatal(err)
		}
		if snap.General.Locale != appsettings.LocaleZhCN || len(snap.Harnesses) != 6 {
			t.Fatalf("unexpected snapshot: %+v", snap)
		}
		if snap.Storage.SharedSkillsDir != paths.SharedSkillsDir {
			t.Fatalf("storage path mismatch: %+v", snap.Storage)
		}
	})

	t.Run("put valid settings", func(t *testing.T) {
		customDir := filepath.Join(t.TempDir(), "codex-custom")
		if err := os.MkdirAll(customDir, 0o755); err != nil {
			t.Fatal(err)
		}
		payload := map[string]any{
			"general": map[string]any{
				"locale": "en",
				"theme":  "dark",
			},
			"harnesses": []map[string]any{
				{"id": "codex", "enabled": false, "customPath": customDir},
			},
			"backup": map[string]any{
				"retentionDays": 60,
				"maxBackups":    80,
			},
		}
		raw, _ := json.Marshal(payload)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var snap appsettings.Snapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
			t.Fatal(err)
		}
		if snap.General.Locale != appsettings.LocaleEn || snap.Backup.RetentionDays != 60 {
			t.Fatalf("updated snapshot mismatch: %+v", snap)
		}
	})

	t.Run("put invalid json returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewBufferString(`{"general":`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("put unknown field returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewBufferString(`{"secretApiKey":"leak"}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("put disabling autoBackup returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewBufferString(`{"backup":{"autoBackup":false}}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("nil settings service returns 503", func(t *testing.T) {
		nilRouter := NewRouterWithSettingsAndDoctor("", nil, nil, nil)
		rec := httptest.NewRecorder()
		nilRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})
}
