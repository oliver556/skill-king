// TC-017: Slash Command 非法命令名 400 校验与 HTTP 路由回归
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

	appcommands "github.com/oliver556/skill-king/internal/app/commands"
)

type fakeCommandsService struct {
	listResp   appcommands.CommandsListResponse
	listErr    error
	saveResp   appcommands.CommandsListResponse
	saveErr    error
	deleteResp appcommands.CommandsListResponse
	deleteErr  error

	listCalls      int
	saveCalls      int
	lastSave       appcommands.SaveCommandRequest
	deleteCalls    int
	lastDeleteName string
}

func (f *fakeCommandsService) List(context.Context) (appcommands.CommandsListResponse, error) {
	f.listCalls++
	return f.listResp, f.listErr
}

func (f *fakeCommandsService) Save(_ context.Context, req appcommands.SaveCommandRequest) (appcommands.CommandsListResponse, error) {
	f.saveCalls++
	f.lastSave = req
	return f.saveResp, f.saveErr
}

func (f *fakeCommandsService) Delete(_ context.Context, name string) (appcommands.CommandsListResponse, error) {
	f.deleteCalls++
	f.lastDeleteName = name
	return f.deleteResp, f.deleteErr
}

func newCommandsRouter(svc CommandsService) http.Handler {
	return newRouterWithAllServicesAndGovernance("", nil, nil, nil, nil, nil, nil, nil, nil, nil, svc)
}

func TestCommandsRoutesServiceUnavailable(t *testing.T) {
	router := newCommandsRouter(nil)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "list", method: http.MethodGet, target: "/api/commands"},
		{name: "save", method: http.MethodPost, target: "/api/commands", body: `{"name":"review","body":"# review"}`},
		{name: "delete", method: http.MethodDelete, target: "/api/commands/review"},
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

func TestCommandsListRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeCommandsService{
			listResp: appcommands.CommandsListResponse{
				Items: []appcommands.CommandItem{{
					Name:    "review",
					Slash:   "/review",
					Body:    "Review changes carefully.",
					Targets: map[string]bool{"codex": true},
					InSync:  true,
				}},
				Summary: appcommands.CommandsSummary{Total: 1, Synced: 1, Drifted: 0},
			},
		}
		rec := httptest.NewRecorder()
		newCommandsRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/commands", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got appcommands.CommandsListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if svc.listCalls != 1 || got.Summary.Total != 1 || len(got.Items) != 1 || got.Items[0].Name != "review" {
			t.Fatalf("got = %+v, calls = %d", got, svc.listCalls)
		}
	})

	t.Run("downstream error returns 500", func(t *testing.T) {
		svc := &fakeCommandsService{listErr: errors.New("commands scan failed")}
		rec := httptest.NewRecorder()
		newCommandsRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/commands", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "commands_list_failed" || msg != "commands scan failed" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestCommandsSaveRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeCommandsService{
			saveResp: appcommands.CommandsListResponse{
				Items:   []appcommands.CommandItem{{Name: "ship", Slash: "/ship", Body: "Ship it"}},
				Summary: appcommands.CommandsSummary{Total: 1, Synced: 1},
			},
		}
		payload := `{"name":"ship","body":"Ship it","targets":{"codex":true,"claude":true}}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(payload))
		newCommandsRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.saveCalls != 1 || svc.lastSave.Name != "ship" || svc.lastSave.Body != "Ship it" {
			t.Fatalf("lastSave = %+v", svc.lastSave)
		}
		if !reflect.DeepEqual(svc.lastSave.Targets, map[string]bool{"codex": true, "claude": true}) {
			t.Fatalf("targets = %+v", svc.lastSave.Targets)
		}
	})

	t.Run("invalid json returns 400", func(t *testing.T) {
		svc := &fakeCommandsService{}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{not-json`))
		newCommandsRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		if svc.saveCalls != 0 {
			t.Fatalf("expected save not called on invalid JSON, got %d", svc.saveCalls)
		}
		code, _ := decodeErrorCode(t, rec.Body.Bytes())
		if code != "invalid_json" {
			t.Fatalf("error.code = %q, want invalid_json", code)
		}
	})

	t.Run("downstream error returns 400", func(t *testing.T) {
		svc := &fakeCommandsService{saveErr: errors.New("invalid command name")}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{"name":"bad/name","body":"hi"}`))
		newCommandsRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "command_save_failed" || msg != "invalid command name" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestCommandsDeleteRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeCommandsService{
			deleteResp: appcommands.CommandsListResponse{Items: []appcommands.CommandItem{}, Summary: appcommands.CommandsSummary{}},
		}
		rec := httptest.NewRecorder()
		newCommandsRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/commands/ship", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.deleteCalls != 1 || svc.lastDeleteName != "ship" {
			t.Fatalf("calls=%d name=%q", svc.deleteCalls, svc.lastDeleteName)
		}
	})

	t.Run("downstream error returns 400", func(t *testing.T) {
		svc := &fakeCommandsService{deleteErr: errors.New("invalid command name")}
		rec := httptest.NewRecorder()
		newCommandsRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/commands/bad%20name", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "command_delete_failed" || msg != "invalid command name" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestCommandsRoutesEndToEndCRUDAndSkipBackup(t *testing.T) {
	homeDir := t.TempDir()
	dataDir := t.TempDir()
	router := newCommandsRouter(appcommands.NewService(homeDir, dataDir))

	// Invalid command name via POST -> 400.
	badNameRec := httptest.NewRecorder()
	router.ServeHTTP(badNameRec, httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{"name":"bad name!","body":"content","targets":{"codex":true}}`)))
	if badNameRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid name status = %d, want 400; body = %s", badNameRec.Code, badNameRec.Body.String())
	}
	if code, _ := decodeErrorCode(t, badNameRec.Body.Bytes()); code != "command_save_failed" {
		t.Fatalf("error.code = %q, want command_save_failed", code)
	}

	// Invalid command name via DELETE -> 400.
	badDelRec := httptest.NewRecorder()
	router.ServeHTTP(badDelRec, httptest.NewRequest(http.MethodDelete, "/api/commands/bad%20name", nil))
	if badDelRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid delete name status = %d, want 400; body = %s", badDelRec.Code, badDelRec.Body.String())
	}

	// Create command via POST -> 200.
	saveRec := httptest.NewRecorder()
	router.ServeHTTP(saveRec, httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{"name":"daily-check","body":"Check PRs","targets":{"codex":true}}`)))
	if saveRec.Code != http.StatusOK {
		t.Fatalf("save status = %d, body = %s", saveRec.Code, saveRec.Body.String())
	}

	// List command via GET -> 200 and contains daily-check.
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/commands", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listed appcommands.CommandsListResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) != 1 || listed.Items[0].Name != "daily-check" {
		t.Fatalf("listed = %+v", listed)
	}

	// Delete with ?skipBackup=true does not create backups directory.
	delSkipRec := httptest.NewRecorder()
	router.ServeHTTP(delSkipRec, httptest.NewRequest(http.MethodDelete, "/api/commands/daily-check?skipBackup=true", nil))
	if delSkipRec.Code != http.StatusOK {
		t.Fatalf("delete skipBackup status = %d, body = %s", delSkipRec.Code, delSkipRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dataDir, "backups")); !os.IsNotExist(err) {
		t.Fatalf("expected no backups dir when skipBackup=true, stat err = %v", err)
	}

	// Re-create and delete with ?backup=false also skips backups.
	reSaveRec := httptest.NewRecorder()
	router.ServeHTTP(reSaveRec, httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{"name":"daily-check","body":"Check PRs","targets":{"codex":true}}`)))
	if reSaveRec.Code != http.StatusOK {
		t.Fatalf("resave status = %d", reSaveRec.Code)
	}
	delBackupFalseRec := httptest.NewRecorder()
	router.ServeHTTP(delBackupFalseRec, httptest.NewRequest(http.MethodDelete, "/api/commands/daily-check?backup=false", nil))
	if delBackupFalseRec.Code != http.StatusOK {
		t.Fatalf("delete backup=false status = %d", delBackupFalseRec.Code)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "backups")); !os.IsNotExist(err) {
		t.Fatalf("expected no backups dir when backup=false, stat err = %v", err)
	}

	// Re-create and delete with default backup=true creates a backup entry.
	reSave2Rec := httptest.NewRecorder()
	router.ServeHTTP(reSave2Rec, httptest.NewRequest(http.MethodPost, "/api/commands", strings.NewReader(`{"name":"daily-check","body":"Check PRs","targets":{"codex":true}}`)))
	if reSave2Rec.Code != http.StatusOK {
		t.Fatalf("resave2 status = %d", reSave2Rec.Code)
	}
	delDefaultRec := httptest.NewRecorder()
	router.ServeHTTP(delDefaultRec, httptest.NewRequest(http.MethodDelete, "/api/commands/daily-check", nil))
	if delDefaultRec.Code != http.StatusOK {
		t.Fatalf("delete default status = %d", delDefaultRec.Code)
	}
	entries, err := os.ReadDir(filepath.Join(dataDir, "backups"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected backup created by default delete, entries=%v err=%v", entries, err)
	}
}
