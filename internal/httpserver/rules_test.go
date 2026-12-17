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

	apprules "github.com/oliver556/skill-king/internal/app/rules"
)

type fakeRulesService struct {
	snapshotResp      apprules.RulesSnapshot
	snapshotErr       error
	saveResp          apprules.RuleItem
	saveErr           error
	deleteErr         error
	reorderResp       apprules.RulesSnapshot
	reorderErr        error
	targetOrderResp   apprules.RulesSnapshot
	targetOrderErr    error
	adoptResp         apprules.RulesSnapshot
	adoptErr          error
	diffResp          apprules.TargetDiffPreview
	diffErr           error
	syncResp          apprules.SyncResult
	syncErr           error

	snapshotCalls      int
	saveCalls          int
	lastSaved          apprules.RuleItem
	deleteCalls        int
	lastDeletedID      string
	reorderCalls       int
	lastReorderScope   string
	lastReorderIDs     []string
	targetOrderCalls   int
	lastTargetOrderID  string
	lastTargetOrderIDs []string
	adoptCalls         int
	lastAdoptTarget    string
	lastAdoptDecisions []apprules.AdoptDecision
	diffCalls          int
	lastDiffTarget     string
	syncCalls          int
	lastSyncTargets    []string
}

func (f *fakeRulesService) Snapshot(context.Context) (apprules.RulesSnapshot, error) {
	f.snapshotCalls++
	return f.snapshotResp, f.snapshotErr
}

func (f *fakeRulesService) SaveRule(_ context.Context, item apprules.RuleItem) (apprules.RuleItem, error) {
	f.saveCalls++
	f.lastSaved = item
	return f.saveResp, f.saveErr
}

func (f *fakeRulesService) DeleteRule(_ context.Context, id string) error {
	f.deleteCalls++
	f.lastDeletedID = id
	return f.deleteErr
}

func (f *fakeRulesService) ReorderRules(_ context.Context, scope string, ids []string) (apprules.RulesSnapshot, error) {
	f.reorderCalls++
	f.lastReorderScope = scope
	f.lastReorderIDs = append([]string(nil), ids...)
	return f.reorderResp, f.reorderErr
}

func (f *fakeRulesService) ReorderTargetRules(_ context.Context, targetID string, ids []string) (apprules.RulesSnapshot, error) {
	f.targetOrderCalls++
	f.lastTargetOrderID = targetID
	f.lastTargetOrderIDs = append([]string(nil), ids...)
	return f.targetOrderResp, f.targetOrderErr
}

func (f *fakeRulesService) AdoptBlocks(_ context.Context, targetID string, decisions []apprules.AdoptDecision) (apprules.RulesSnapshot, error) {
	f.adoptCalls++
	f.lastAdoptTarget = targetID
	f.lastAdoptDecisions = append([]apprules.AdoptDecision(nil), decisions...)
	return f.adoptResp, f.adoptErr
}

func (f *fakeRulesService) PreviewDiff(_ context.Context, targetID string) (apprules.TargetDiffPreview, error) {
	f.diffCalls++
	f.lastDiffTarget = targetID
	return f.diffResp, f.diffErr
}

func (f *fakeRulesService) SyncTargets(_ context.Context, targetIDs []string) (apprules.SyncResult, error) {
	f.syncCalls++
	f.lastSyncTargets = append([]string(nil), targetIDs...)
	return f.syncResp, f.syncErr
}

func newRulesRouter(svc RulesService) http.Handler {
	return newRouterWithAllServicesAndGovernance("", nil, nil, nil, nil, nil, nil, svc, nil, nil, nil)
}

func TestRulesRoutesServiceUnavailable(t *testing.T) {
	router := newRulesRouter(nil)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "snapshot", method: http.MethodGet, target: "/api/rules"},
		{name: "save", method: http.MethodPost, target: "/api/rules", body: `{"title":"base"}`},
		{name: "reorder", method: http.MethodPost, target: "/api/rules/reorder", body: `{"scope":"base","ids":["r1"]}`},
		{name: "delete", method: http.MethodDelete, target: "/api/rules/r1"},
		{name: "target order", method: http.MethodPost, target: "/api/rules/targets/codex/order", body: `{"ids":["r1"]}`},
		{name: "adopt", method: http.MethodPost, target: "/api/rules/targets/codex/adopt", body: `{"decisions":[]}`},
		{name: "diff", method: http.MethodGet, target: "/api/rules/targets/codex/diff"},
		{name: "sync", method: http.MethodPost, target: "/api/rules/sync", body: `{"targetIds":["codex"]}`},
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

func TestRulesRoutesHappyPaths(t *testing.T) {
	rule := apprules.RuleItem{
		ID:      "rule-1",
		Scope:   "base",
		Title:   "Coding Style",
		Body:    "Write tests.",
		Targets: map[string]bool{"codex": true},
	}
	snap := apprules.RulesSnapshot{
		Rules:   []apprules.RuleItem{rule},
		Targets: []apprules.RuleTargetStatus{{ID: "codex", Label: "Codex CLI", Status: "synced"}},
	}
	svc := &fakeRulesService{
		snapshotResp:    snap,
		saveResp:        rule,
		reorderResp:     snap,
		targetOrderResp: snap,
		adoptResp:       snap,
		diffResp: apprules.TargetDiffPreview{
			TargetID: "codex",
			Label:    "Codex CLI",
			Status:   "drift",
			Lines:    []apprules.DiffLine{{Type: "add", Text: "+Write tests."}},
		},
		syncResp: apprules.SyncResult{
			SyncedTargets: []string{"codex"},
			BackupDir:     "/tmp/rules-backup",
		},
	}
	router := newRulesRouter(svc)

	t.Run("GET /api/rules", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/rules", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got apprules.RulesSnapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Rules) != 1 || got.Rules[0].ID != "rule-1" {
			t.Fatalf("got = %+v", got)
		}
	})

	t.Run("POST /api/rules", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules", strings.NewReader(`{"id":"rule-1","scope":"base","title":"Coding Style","body":"Write tests.","targets":{"codex":true}}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.saveCalls != 1 || svc.lastSaved.Title != "Coding Style" || svc.lastSaved.Scope != "base" {
			t.Fatalf("lastSaved = %+v", svc.lastSaved)
		}
	})

	t.Run("POST /api/rules/reorder", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules/reorder", strings.NewReader(`{"scope":"base","ids":["rule-2","rule-1"]}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.reorderCalls != 1 || svc.lastReorderScope != "base" || !reflect.DeepEqual(svc.lastReorderIDs, []string{"rule-2", "rule-1"}) {
			t.Fatalf("scope=%q ids=%v", svc.lastReorderScope, svc.lastReorderIDs)
		}
	})

	t.Run("DELETE /api/rules/{id}", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/rules/rule-1", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.deleteCalls != 1 || svc.lastDeletedID != "rule-1" {
			t.Fatalf("calls=%d id=%q", svc.deleteCalls, svc.lastDeletedID)
		}
		var body map[string]bool
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !body["ok"] {
			t.Fatalf("body = %s, err = %v", rec.Body.String(), err)
		}
	})

	t.Run("POST /api/rules/targets/{targetId}/order", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules/targets/codex/order", strings.NewReader(`{"ids":["rule-1","rule-2"]}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.targetOrderCalls != 1 || svc.lastTargetOrderID != "codex" || !reflect.DeepEqual(svc.lastTargetOrderIDs, []string{"rule-1", "rule-2"}) {
			t.Fatalf("target=%q ids=%v", svc.lastTargetOrderID, svc.lastTargetOrderIDs)
		}
	})

	t.Run("POST /api/rules/targets/{targetId}/adopt", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules/targets/claude/adopt", strings.NewReader(`{"decisions":[{"blockId":"blk-1","title":"Tone","choice":"base","mergedText":"Be concise."}],"skipBackup":true}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.adoptCalls != 1 || svc.lastAdoptTarget != "claude" || len(svc.lastAdoptDecisions) != 1 || svc.lastAdoptDecisions[0].BlockID != "blk-1" {
			t.Fatalf("target=%q decisions=%+v", svc.lastAdoptTarget, svc.lastAdoptDecisions)
		}
	})

	t.Run("GET /api/rules/targets/{targetId}/diff", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/rules/targets/codex/diff", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.diffCalls != 1 || svc.lastDiffTarget != "codex" {
			t.Fatalf("calls=%d target=%q", svc.diffCalls, svc.lastDiffTarget)
		}
		var got apprules.TargetDiffPreview
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.TargetID != "codex" || len(got.Lines) != 1 {
			t.Fatalf("diff = %+v", got)
		}
	})

	t.Run("POST /api/rules/sync", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules/sync", strings.NewReader(`{"targetIds":["codex","claude"]}`))
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.syncCalls != 1 || !reflect.DeepEqual(svc.lastSyncTargets, []string{"codex", "claude"}) {
			t.Fatalf("calls=%d targets=%v", svc.syncCalls, svc.lastSyncTargets)
		}
		var got apprules.SyncResult
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.SyncedTargets, []string{"codex"}) {
			t.Fatalf("sync result = %+v", got)
		}
	})
}

func TestRulesRoutesInvalidJSON(t *testing.T) {
	svc := &fakeRulesService{}
	router := newRulesRouter(svc)

	strictRoutes := []struct {
		name   string
		target string
	}{
		{name: "save", target: "/api/rules"},
		{name: "reorder", target: "/api/rules/reorder"},
		{name: "target order", target: "/api/rules/targets/codex/order"},
		{name: "adopt", target: "/api/rules/targets/codex/adopt"},
	}
	for _, tc := range strictRoutes {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tc.target, strings.NewReader(`{invalid`))
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "invalid_json" {
				t.Fatalf("error.code = %q, want invalid_json", code)
			}
		})
	}
	if svc.saveCalls != 0 || svc.reorderCalls != 0 || svc.targetOrderCalls != 0 || svc.adoptCalls != 0 {
		t.Fatalf("expected no service calls on invalid JSON")
	}

	t.Run("sync malformed or invalid json returns 400 without calling service", func(t *testing.T) {
		for _, payload := range []string{`{invalid`, `{"targetIds":"codex"}`, `{"targetIds":["codex"]} extra`} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/rules/sync", strings.NewReader(payload))
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("payload=%q status = %d, want 400; body = %s", payload, rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "invalid_json" {
				t.Fatalf("payload=%q error.code = %q, want invalid_json", payload, code)
			}
		}
		if svc.syncCalls != 0 {
			t.Fatalf("expected 0 syncCalls on invalid JSON, got %d", svc.syncCalls)
		}
	})

	t.Run("sync empty body uses default targets", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/rules/sync", nil)
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.syncCalls != 1 || len(svc.lastSyncTargets) != 0 {
			t.Fatalf("syncCalls=%d lastSyncTargets=%v", svc.syncCalls, svc.lastSyncTargets)
		}
	})
}

func TestRulesRoutesErrorMapping(t *testing.T) {
	svc := &fakeRulesService{
		snapshotErr:    errors.New("snapshot failed"),
		saveErr:        errors.New("title required"),
		reorderErr:     errors.New("persist failed"),
		deleteErr:      errors.New("delete failed"),
		targetOrderErr: errors.New(`unknown rule target "ghost"`),
		adoptErr:       errors.New(`unknown rule target "ghost"`),
		diffErr:        errors.New(`unknown rule target "ghost"`),
		syncErr:        errors.New("sync io error"),
	}
	router := newRulesRouter(svc)

	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "snapshot", method: http.MethodGet, target: "/api/rules", wantStatus: http.StatusInternalServerError, wantCode: "rules_snapshot_failed"},
		{name: "save", method: http.MethodPost, target: "/api/rules", body: `{"title":""}`, wantStatus: http.StatusBadRequest, wantCode: "save_rule_failed"},
		{name: "reorder", method: http.MethodPost, target: "/api/rules/reorder", body: `{"scope":"base","ids":[]}`, wantStatus: http.StatusInternalServerError, wantCode: "reorder_rules_failed"},
		{name: "delete", method: http.MethodDelete, target: "/api/rules/nonexistent", wantStatus: http.StatusInternalServerError, wantCode: "delete_rule_failed"},
		{name: "target order", method: http.MethodPost, target: "/api/rules/targets/ghost/order", body: `{"ids":["r1"]}`, wantStatus: http.StatusBadRequest, wantCode: "reorder_target_rules_failed"},
		{name: "adopt", method: http.MethodPost, target: "/api/rules/targets/ghost/adopt", body: `{"decisions":[]}`, wantStatus: http.StatusBadRequest, wantCode: "adopt_rules_failed"},
		{name: "diff", method: http.MethodGet, target: "/api/rules/targets/ghost/diff", wantStatus: http.StatusBadRequest, wantCode: "preview_diff_failed"},
		{name: "sync", method: http.MethodPost, target: "/api/rules/sync", body: `{"targetIds":["codex"]}`, wantStatus: http.StatusInternalServerError, wantCode: "sync_rules_failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != tc.wantCode {
				t.Fatalf("error.code = %q, want %q", code, tc.wantCode)
			}
		})
	}
}

func TestRulesRoutesEndToEndUnknownTargetAndAdoptSkipBackup(t *testing.T) {
	homeDir := t.TempDir()
	dataDir := t.TempDir()

	// Seed an unmanaged Codex AGENTS.md so adopt has a real local block to process.
	codexDir := filepath.Join(homeDir, ".codex")
	if err := os.MkdirAll(codexDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexDir, "AGENTS.md"), []byte("## Custom Rule\nAlways run go test.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	router := newRulesRouter(apprules.NewService(homeDir, dataDir))

	// Unknown target returns 400 on diff, order, and adopt.
	for _, tc := range []struct {
		method string
		path   string
		body   string
		code   string
	}{
		{http.MethodGet, "/api/rules/targets/unknown-target/diff", "", "preview_diff_failed"},
		{http.MethodPost, "/api/rules/targets/unknown-target/order", `{"ids":["r1"]}`, "reorder_target_rules_failed"},
		{http.MethodPost, "/api/rules/targets/unknown-target/adopt", `{"decisions":[]}`, "adopt_rules_failed"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s status = %d, want 400; body = %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if code, _ := decodeErrorCode(t, rec.Body.Bytes()); code != tc.code {
			t.Fatalf("%s %s code = %q, want %q", tc.method, tc.path, code, tc.code)
		}
	}

	// Inspect snapshot to get discovered block ID.
	snapRec := httptest.NewRecorder()
	router.ServeHTTP(snapRec, httptest.NewRequest(http.MethodGet, "/api/rules", nil))
	if snapRec.Code != http.StatusOK {
		t.Fatalf("snapshot status = %d, body = %s", snapRec.Code, snapRec.Body.String())
	}
	var snap apprules.RulesSnapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	var blockID string
	for _, target := range snap.Targets {
		if target.ID == "codex" && len(target.DiscoveredBlocks) > 0 {
			blockID = target.DiscoveredBlocks[0].ID
		}
	}
	if blockID == "" {
		t.Fatalf("expected discovered block for codex in snapshot: %+v", snap.Targets)
	}

	// Adopt with skipBackup=true in JSON body must NOT create backups dir.
	adoptBody := `{"decisions":[{"blockId":"` + blockID + `","title":"Custom Rule","choice":"base","mergedText":"Always run go test."}],"skipBackup":true}`
	adoptRec := httptest.NewRecorder()
	router.ServeHTTP(adoptRec, httptest.NewRequest(http.MethodPost, "/api/rules/targets/codex/adopt", strings.NewReader(adoptBody)))
	if adoptRec.Code != http.StatusOK {
		t.Fatalf("adopt status = %d, body = %s", adoptRec.Code, adoptRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dataDir, "backups")); !os.IsNotExist(err) {
		t.Fatalf("expected no backups dir when skipBackup=true, stat err = %v", err)
	}
}
