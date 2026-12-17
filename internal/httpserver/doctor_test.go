package httpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appdoctor "github.com/oliver556/skill-king/internal/app/doctor"
	appsettings "github.com/oliver556/skill-king/internal/app/settings"
)

func TestDoctorRoutes(t *testing.T) {
	paths := newTestSettingsPaths(t)
	if err := os.MkdirAll(paths.HomeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.DataDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create a read-only Claude skills directory to assert error reporting over HTTP.
	claudeDir := filepath.Join(paths.HomeDir, ".claude", "skills")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(claudeDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(claudeDir, 0o755) })

	settingsSvc, err := appsettings.NewService(appsettings.Options{Paths: paths})
	if err != nil {
		t.Fatal(err)
	}
	doctorSvc := appdoctor.NewService(appdoctor.Options{
		Paths:           paths,
		HarnessSettings: settingsSvc,
		LookPath:        func(string) (string, error) { return "", errors.New("not found") },
	})
	router := NewRouterWithSettingsAndDoctor("", settingsSvc, doctorSvc, nil)

	t.Run("get doctor report", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/doctor", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var report appdoctor.Report
		if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		if len(report.Harnesses) != 6 || len(report.Storage) != 7 {
			t.Fatalf("unexpected counts harnesses=%d storage=%d", len(report.Harnesses), len(report.Storage))
		}
		if report.Summary.Errors < 1 {
			t.Fatalf("expected at least 1 error for unwritable claude dir, got summary=%+v", report.Summary)
		}
	})

	t.Run("post doctor run with empty body", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/doctor/run", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"sanitizedReport"`) {
			t.Fatalf("response missing sanitizedReport: %s", rec.Body.String())
		}
	})

	t.Run("post doctor run with invalid json returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/doctor/run", bytes.NewBufferString(`{"unexpected":true}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("nil doctor service returns 503", func(t *testing.T) {
		nilRouter := NewRouterWithSettingsAndDoctor("", nil, nil, nil)
		rec := httptest.NewRecorder()
		nilRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/doctor", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})
}
