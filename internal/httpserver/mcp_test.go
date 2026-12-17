package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
)

type fakeMCPService struct {
	listResp   appmcp.MCPListResponse
	listErr    error
	upsertResp appmcp.MCPListResponse
	upsertErr  error
	fixResp    appmcp.MCPListResponse
	fixErr     error
	deleteResp appmcp.MCPListResponse
	deleteErr  error

	listCalls      int
	upsertCalls    int
	lastUpsert     appmcp.UpsertServerRequest
	fixCalls       int
	lastFixID      string
	lastFixHarness string
	deleteCalls    int
	lastDeleteID   string
	lastSkipBackup bool
}

func (f *fakeMCPService) List(context.Context) (appmcp.MCPListResponse, error) {
	f.listCalls++
	return f.listResp, f.listErr
}

func (f *fakeMCPService) UpsertServer(_ context.Context, req appmcp.UpsertServerRequest) (appmcp.MCPListResponse, error) {
	f.upsertCalls++
	f.lastUpsert = req
	return f.upsertResp, f.upsertErr
}

func (f *fakeMCPService) FixIssue(_ context.Context, id, harness string) (appmcp.MCPListResponse, error) {
	f.fixCalls++
	f.lastFixID = id
	f.lastFixHarness = harness
	return f.fixResp, f.fixErr
}

func (f *fakeMCPService) DeleteServer(_ context.Context, id string, skipBackup bool) (appmcp.MCPListResponse, error) {
	f.deleteCalls++
	f.lastDeleteID = id
	f.lastSkipBackup = skipBackup
	return f.deleteResp, f.deleteErr
}

func newMCPRouter(svc MCPService) http.Handler {
	return newRouterWithAllServicesAndGovernance("", nil, nil, nil, nil, nil, nil, nil, svc, nil, nil)
}

func decodeErrorCode(t *testing.T, body []byte) (string, string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to decode error JSON %q: %v", string(body), err)
	}
	return payload.Error.Code, payload.Error.Message
}

func TestMCPRoutesServiceUnavailable(t *testing.T) {
	router := newMCPRouter(nil)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "list", method: http.MethodGet, target: "/api/mcp/servers"},
		{name: "upsert", method: http.MethodPost, target: "/api/mcp/servers", body: `{"name":"demo"}`},
		{name: "fix", method: http.MethodPost, target: "/api/mcp/servers/demo/fix", body: `{"harness":"codex"}`},
		{name: "delete", method: http.MethodDelete, target: "/api/mcp/servers/demo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "service_unavailable" {
				t.Fatalf("error.code = %q, want service_unavailable", code)
			}
		})
	}
}

func TestMCPListRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeMCPService{
			listResp: appmcp.MCPListResponse{
				Servers: []appmcp.MCPServerItem{{
					ID:        "filesystem",
					Name:      "filesystem",
					Transport: "stdio",
					Command:   "npx",
					Args:      []string{"-y", "@modelcontextprotocol/server-filesystem"},
					Health:    "healthy",
					Bindings:  map[string]bool{"codex": true},
					Issues:    []appmcp.MCPIssue{},
				}},
				Summary: appmcp.MCPSummary{Total: 1, Healthy: 1, Issues: 0},
			},
		}
		rec := httptest.NewRecorder()
		newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/servers", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got appmcp.MCPListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if svc.listCalls != 1 || got.Summary.Total != 1 || len(got.Servers) != 1 || got.Servers[0].ID != "filesystem" {
			t.Fatalf("got = %+v, calls = %d", got, svc.listCalls)
		}
	})

	t.Run("downstream error returns 500", func(t *testing.T) {
		svc := &fakeMCPService{listErr: errors.New("scan failed")}
		rec := httptest.NewRecorder()
		newMCPRouter(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/mcp/servers", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "mcp_list_failed" || msg != "scan failed" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestMCPUpsertRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeMCPService{
			upsertResp: appmcp.MCPListResponse{
				Servers: []appmcp.MCPServerItem{{ID: "github", Name: "github", Transport: "http", URL: "https://mcp.example.com"}},
				Summary: appmcp.MCPSummary{Total: 1, Healthy: 1},
			},
		}
		payload := `{"name":"github","transport":"http","url":"https://mcp.example.com","env":{"TOKEN":"abc"},"targets":{"codex":true,"claude":false}}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.upsertCalls != 1 || svc.lastUpsert.Name != "github" || svc.lastUpsert.Transport != "http" || svc.lastUpsert.URL != "https://mcp.example.com" {
			t.Fatalf("lastUpsert = %+v", svc.lastUpsert)
		}
		if !reflect.DeepEqual(svc.lastUpsert.Targets, map[string]bool{"codex": true, "claude": false}) {
			t.Fatalf("targets = %+v", svc.lastUpsert.Targets)
		}
		var got appmcp.MCPListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Servers) != 1 || got.Servers[0].Name != "github" {
			t.Fatalf("got = %+v", got)
		}
	})

	t.Run("invalid json returns 400", func(t *testing.T) {
		svc := &fakeMCPService{}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers", strings.NewReader(`{"name":`))
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		if svc.upsertCalls != 0 {
			t.Fatalf("expected service not called on invalid JSON, got %d calls", svc.upsertCalls)
		}
		code, _ := decodeErrorCode(t, rec.Body.Bytes())
		if code != "invalid_json" {
			t.Fatalf("error.code = %q, want invalid_json", code)
		}
	})

	t.Run("downstream error returns 400", func(t *testing.T) {
		svc := &fakeMCPService{upsertErr: errors.New("server name is required")}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers", strings.NewReader(`{"name":""}`))
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "mcp_upsert_failed" || msg != "server name is required" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestMCPFixRoute(t *testing.T) {
	t.Run("success with harness", func(t *testing.T) {
		svc := &fakeMCPService{
			fixResp: appmcp.MCPListResponse{Summary: appmcp.MCPSummary{Total: 1, Healthy: 1}},
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/context7/fix", strings.NewReader(`{"harness":"claude"}`))
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.fixCalls != 1 || svc.lastFixID != "context7" || svc.lastFixHarness != "claude" {
			t.Fatalf("calls=%d id=%q harness=%q", svc.fixCalls, svc.lastFixID, svc.lastFixHarness)
		}
	})

	t.Run("empty body fixes all harnesses", func(t *testing.T) {
		svc := &fakeMCPService{}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/context7/fix", nil)
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if svc.fixCalls != 1 || svc.lastFixID != "context7" || svc.lastFixHarness != "" {
			t.Fatalf("calls=%d id=%q harness=%q", svc.fixCalls, svc.lastFixID, svc.lastFixHarness)
		}
	})

	t.Run("malformed or invalid json returns 400 without calling service", func(t *testing.T) {
		for _, payload := range []string{`{invalid`, `{"harness":123}`, `{"harness":"codex"} trailing`} {
			svc := &fakeMCPService{}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/context7/fix", strings.NewReader(payload))
			newMCPRouter(svc).ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("payload=%q status = %d, want 400; body = %s", payload, rec.Code, rec.Body.String())
			}
			code, _ := decodeErrorCode(t, rec.Body.Bytes())
			if code != "invalid_json" {
				t.Fatalf("payload=%q error.code = %q, want invalid_json", payload, code)
			}
			if svc.fixCalls != 0 {
				t.Fatalf("payload=%q expected 0 fixCalls, got %d", payload, svc.fixCalls)
			}
		}
	})

	t.Run("downstream error returns 400", func(t *testing.T) {
		svc := &fakeMCPService{fixErr: errors.New("no fixable issue found")}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/servers/missing/fix", strings.NewReader(`{"harness":"codex"}`))
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "mcp_fix_failed" || msg != "no fixable issue found" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}

func TestMCPDeleteRoute(t *testing.T) {
	queryCases := []struct {
		name           string
		query          string
		wantSkipBackup bool
	}{
		{name: "default creates backup", query: "", wantSkipBackup: false},
		{name: "skipBackup=true", query: "?skipBackup=true", wantSkipBackup: true},
		{name: "backup=false", query: "?backup=false", wantSkipBackup: true},
		{name: "backup=true and skipBackup=false", query: "?backup=true&skipBackup=false", wantSkipBackup: false},
	}
	for _, tc := range queryCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeMCPService{
				deleteResp: appmcp.MCPListResponse{Servers: []appmcp.MCPServerItem{}, Summary: appmcp.MCPSummary{}},
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/api/mcp/servers/demo-mcp"+tc.query, nil)
			newMCPRouter(svc).ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if svc.deleteCalls != 1 || svc.lastDeleteID != "demo-mcp" || svc.lastSkipBackup != tc.wantSkipBackup {
				t.Fatalf("calls=%d id=%q skipBackup=%v wantSkipBackup=%v", svc.deleteCalls, svc.lastDeleteID, svc.lastSkipBackup, tc.wantSkipBackup)
			}
		})
	}

	t.Run("downstream error returns 400", func(t *testing.T) {
		svc := &fakeMCPService{deleteErr: errors.New("server not found")}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/mcp/servers/unknown", nil)
		newMCPRouter(svc).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		code, msg := decodeErrorCode(t, rec.Body.Bytes())
		if code != "mcp_delete_failed" || msg != "server not found" {
			t.Fatalf("code=%q msg=%q", code, msg)
		}
	})
}
