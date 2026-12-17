package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	apphooks "github.com/oliver556/skill-king/internal/app/hooks"
)

type fakeHooksService struct {
	listResp  apphooks.HooksListResponse
	listErr   error
	cleanResp apphooks.CleanResult
	cleanErr  error

	listCalls  int
	cleanCalls int
	lastIDs    []string
	lastBackup bool
}

func (f *fakeHooksService) List(context.Context) (apphooks.HooksListResponse, error) {
	f.listCalls++
	return f.listResp, f.listErr
}

func (f *fakeHooksService) Clean(_ context.Context, ids []string, backup bool) (apphooks.CleanResult, error) {
	f.cleanCalls++
	f.lastIDs = append([]string(nil), ids...)
	f.lastBackup = backup
	return f.cleanResp, f.cleanErr
}

func newHooksRouter(svc HooksService) http.Handler {
	return newRouterWithAllServicesAndGovernance("", nil, nil, nil, nil, nil, nil, nil, nil, svc, nil)
}

func TestHooksRoutesServiceUnavailable(t *testing.T) {
	router := newHooksRouter(nil)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "list", method: http.MethodGet, target: "/api/hooks"},
		{name: "clean", method: http.MethodPost, target: "/api/hooks/clean", body: `{"ids":["h1"],"backup":true}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503; body = %s", rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "service_unavailable" {
				t.Fatalf("error.code = %q, want service_unavailable", code)
			}
		})
	}
}

func TestHooksListRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeHooksService{
			listResp: apphooks.HooksListResponse{
				Items: []apphooks.HookItem{{
					ID:        "claude:PreToolUse:0",
					Harness:   "claude",
					Group:     "check.sh",
					Status:    "zombie",
					Removable: true,
					Events:    []string{"PreToolUse"},
				}},
				Summary: apphooks.HooksSummary{Total: 1, Zombie: 1},
			},
		}
		rec := httptest.NewRecorder()
		newHooksRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/hooks", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got apphooks.HooksListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if svc.listCalls != 1 || got.Summary.Zombie != 1 || len(got.Items) != 1 {
			t.Fatalf("got = %+v, calls = %d", got, svc.listCalls)
		}
	})

	t.Run("downstream error returns 500", func(t *testing.T) {
		svc := &fakeHooksService{listErr: errors.New("hook scan failed")}
		rec := httptest.NewRecorder()
		newHooksRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/hooks", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "hooks_list_failed" || msg != "hook scan failed" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestHooksCleanRoute(t *testing.T) {
	t.Run("success with ids and backup", func(t *testing.T) {
		svc := &fakeHooksService{
			cleanResp: apphooks.CleanResult{
				CleanedIDs: []string{"h1", "h2"},
				BackupDir:  "/tmp/backup",
				Snapshot:   apphooks.HooksListResponse{Items: []apphooks.HookItem{}},
			},
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hooks/clean", strings.NewReader(`{"ids":["h1","h2"],"backup":true}`))
		newHooksRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.cleanCalls != 1 || !svc.lastBackup || !reflect.DeepEqual(svc.lastIDs, []string{"h1", "h2"}) {
			t.Fatalf("calls=%d backup=%v ids=%v", svc.cleanCalls, svc.lastBackup, svc.lastIDs)
		}
		var got apphooks.CleanResult
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.CleanedIDs, []string{"h1", "h2"}) {
			t.Fatalf("got = %+v", got)
		}
	})

	t.Run("empty ids array forwarded to service", func(t *testing.T) {
		svc := &fakeHooksService{
			cleanResp: apphooks.CleanResult{CleanedIDs: []string{}},
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hooks/clean", strings.NewReader(`{"ids":[],"backup":false}`))
		newHooksRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.cleanCalls != 1 || len(svc.lastIDs) != 0 || svc.lastBackup {
			t.Fatalf("calls=%d ids=%v backup=%v", svc.cleanCalls, svc.lastIDs, svc.lastBackup)
		}
	})

	t.Run("empty body defaults to empty ids and backup false", func(t *testing.T) {
		svc := &fakeHooksService{
			cleanResp: apphooks.CleanResult{CleanedIDs: []string{}},
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hooks/clean", nil)
		newHooksRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.cleanCalls != 1 || len(svc.lastIDs) != 0 || svc.lastBackup {
			t.Fatalf("calls=%d ids=%v backup=%v", svc.cleanCalls, svc.lastIDs, svc.lastBackup)
		}
	})

	t.Run("malformed or invalid json returns 400 without calling service", func(t *testing.T) {
		for _, payload := range []string{`{broken`, `{"ids":"not-an-array"}`, `{"ids":[]} trailing`} {
			svc := &fakeHooksService{
				cleanResp: apphooks.CleanResult{CleanedIDs: []string{}},
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/hooks/clean", strings.NewReader(payload))
			newHooksRouter(svc).ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("payload=%q status = %d, want 400; body = %s", payload, rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "invalid_json" {
				t.Fatalf("payload=%q error.code = %q, want invalid_json", payload, code)
			}
			if svc.cleanCalls != 0 {
				t.Fatalf("payload=%q expected 0 service calls, got %d", payload, svc.cleanCalls)
			}
		}
	})

	t.Run("downstream error returns 500", func(t *testing.T) {
		svc := &fakeHooksService{cleanErr: errors.New("write permission denied")}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hooks/clean", strings.NewReader(`{"ids":["h1"],"backup":true}`))
		newHooksRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "hooks_clean_failed" || msg != "write permission denied" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestHooksRoutesEndToEndScanAndCleanWithTempDir(t *testing.T) {
	homeDir := t.TempDir()
	dataDir := t.TempDir()

	liveScript := filepath.Join(homeDir, "live-hook.sh")
	if err := os.WriteFile(liveScript, []byte("#!/bin/sh\necho ok\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	missingScript := filepath.Join(homeDir, "missing-hook.sh")
	claudeDir := filepath.Join(homeDir, ".claude")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsJSON := `{
  "hooks": {
    "PreToolUse": [
      {"hooks": [{"type": "command", "command": "` + liveScript + `"}]},
      {"hooks": [{"type": "command", "command": "` + missingScript + `"}]}
    ]
  }
}`
	if err := os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(settingsJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	router := newHooksRouter(apphooks.NewService(homeDir, dataDir))

	// Scan via GET /api/hooks.
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/hooks", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listed apphooks.HooksListResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Summary.Total != 2 || listed.Summary.Healthy != 1 || listed.Summary.Zombie != 1 {
		t.Fatalf("unexpected summary = %+v, items = %+v", listed.Summary, listed.Items)
	}

	// Clean zombie hooks via POST /api/hooks/clean with backup=true.
	cleanRec := httptest.NewRecorder()
	router.ServeHTTP(cleanRec, httptest.NewRequest(http.MethodPost, "/api/hooks/clean", strings.NewReader(`{"ids":[],"backup":true}`)))
	if cleanRec.Code != http.StatusOK {
		t.Fatalf("clean status = %d, body = %s", cleanRec.Code, cleanRec.Body.String())
	}
	var result apphooks.CleanResult
	if err := json.Unmarshal(cleanRec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.CleanedIDs) != 1 || result.Snapshot.Summary.Zombie != 0 || result.Snapshot.Summary.Healthy != 1 {
		t.Fatalf("clean result = %+v", result)
	}
	if result.BackupDir == "" {
		t.Fatalf("expected BackupDir to be populated when backup=true")
	}
	if _, err := os.Stat(result.BackupDir); err != nil {
		t.Fatalf("expected backup dir to exist: %v", err)
	}
}
