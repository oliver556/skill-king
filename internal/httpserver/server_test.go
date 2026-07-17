package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/version"
)

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouter("").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var got struct {
		OK          bool   `json:"ok"`
		Version     string `json:"version"`
		Service     string `json:"service"`
		APIRevision int    `json:"apiRevision"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Version != version.Version || got.Service != "skill-king" || got.APIRevision != 3 {
		t.Fatalf("health response = %#v", got)
	}
}

func TestOverview(t *testing.T) {
	type counts struct {
		Total       int `json:"total"`
		InUse       int `json:"inUse"`
		NeedsReview int `json:"needsReview"`
	}
	var got struct {
		Summary struct {
			Skills        counts `json:"skills"`
			SlashCommands counts `json:"slashCommands"`
			MCPServers    counts `json:"mcpServers"`
			HarnessRoots  int    `json:"harnessRoots"`
		} `json:"summary"`
		Queues []struct {
			Kind  string `json:"kind"`
			Count int    `json:"count"`
			Route string `json:"route"`
		} `json:"queues"`
		Harnesses []struct {
			ID       string `json:"id"`
			Enabled  bool   `json:"enabled"`
			Detected bool   `json:"detected"`
		} `json:"harnesses"`
	}

	recorder := httptest.NewRecorder()
	NewRouter("").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	zeroCounts := counts{}
	if got.Summary.Skills != zeroCounts || got.Summary.SlashCommands != zeroCounts || got.Summary.MCPServers != zeroCounts {
		t.Errorf("summary counts = %#v, want zero counts", got.Summary)
	}
	if got.Summary.HarnessRoots != 3 {
		t.Errorf("HarnessRoots = %d, want 3", got.Summary.HarnessRoots)
	}
	queueKinds := make([]string, len(got.Queues))
	for i, queue := range got.Queues {
		queueKinds[i] = queue.Kind
		if queue.Count != 0 || queue.Route == "" {
			t.Errorf("queue[%d] = %#v", i, queue)
		}
	}
	if want := []string{"skill", "slash_command", "mcp"}; !reflect.DeepEqual(queueKinds, want) {
		t.Errorf("queue kinds = %#v, want %#v", queueKinds, want)
	}
	harnessIDs := make([]string, len(got.Harnesses))
	harnessDetected := make([]bool, len(got.Harnesses))
	for i, harness := range got.Harnesses {
		harnessIDs[i] = harness.ID
		harnessDetected[i] = harness.Detected
		if !harness.Enabled {
			t.Errorf("harness[%d] enabled = false", i)
		}
	}
	if want := []string{"codex", "claude_code", "cursor"}; !reflect.DeepEqual(harnessIDs, want) {
		t.Errorf("harness IDs = %#v, want %#v", harnessIDs, want)
	}
	if want := []bool{true, false, false}; !reflect.DeepEqual(harnessDetected, want) {
		t.Errorf("harness detection = %#v, want %#v", harnessDetected, want)
	}
}

func TestStaticFilesAndSPAFallback(t *testing.T) {
	dist := t.TempDir()
	index := "<!doctype html><title>skill-king app</title>"
	asset := "console.log('skill-king')"
	writeTestFile(t, filepath.Join(dist, "index.html"), index)
	writeTestFile(t, filepath.Join(dist, "assets", "app.js"), asset)
	router := NewRouter(dist)

	t.Run("serves existing asset", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(recorder.Body.String()); got != asset {
			t.Fatalf("body = %q, want %q", got, asset)
		}
	})

	t.Run("falls back to index for client route", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/skills/example", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(recorder.Body.String()); got != index {
			t.Fatalf("body = %q, want index document", got)
		}
	})

	t.Run("does not use SPA fallback for unknown API", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
		var got struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.Error.Code != "not_found" {
			t.Fatalf("error code = %q, want not_found", got.Error.Code)
		}
	})
}

func TestMissingFrontendResponse(t *testing.T) {
	missingDist := filepath.Join(t.TempDir(), "missing-dist")
	recorder := httptest.NewRecorder()
	NewRouter(missingDist).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if got := recorder.Body.String(); !strings.Contains(got, "Frontend build missing.") {
		t.Fatalf("body does not explain missing frontend: %q", got)
	}
}

func writeTestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}
