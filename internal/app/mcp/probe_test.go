package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProbeServerStdioSuccessAndSecretExpansion(t *testing.T) {
	pythonBin, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not available in PATH")
	}

	home := t.TempDir()
	data := t.TempDir()
	scriptPath := filepath.Join(t.TempDir(), "fake_mcp.py")
	const fakeMCP = `import json, os, sys
sys.stderr.write("banner with secret " + os.environ.get("PROBE_SECRET", "") + "\n")
sys.stderr.flush()
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    msg = json.loads(line)
    method = msg.get("method")
    req_id = msg.get("id")
    if method == "initialize":
        resp = {
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {
                "protocolVersion": "2025-03-26",
                "serverInfo": {"name": "fake-stdio-mcp", "version": "1.2.3"},
                "capabilities": {"tools": {}}
            }
        }
        print(json.dumps(resp), flush=True)
    elif method == "tools/list":
        has_secret = os.environ.get("PROBE_SECRET") == "vault_probe_secret_42"
        resp = {
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {
                "tools": [
                    {"name": "echo_tool", "description": "Echoes input; secret_ok=" + str(has_secret)},
                    {"name": "ping_tool", "description": "Health ping"}
                ]
            }
        }
        print(json.dumps(resp), flush=True)
        break
`
	if err := os.WriteFile(scriptPath, []byte(fakeMCP), 0o755); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	if _, err := svc.PutSecret(context.Background(), "PROBE_SECRET", PutMCPSecretRequest{Value: "vault_probe_secret_42"}); err != nil {
		t.Fatal(err)
	}
	plan, err := svc.CreateUpsertPlan(context.Background(), UpsertServerRequest{
		Name:      "fake-stdio",
		Transport: "stdio",
		Command:   pythonBin,
		Args:      []string{scriptPath},
		Env:       map[string]string{"PROBE_SECRET": "${secret:PROBE_SECRET}"},
		Targets:   map[string]bool{HarnessCursor: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyPlan(context.Background(), plan.ID); err != nil {
		t.Fatal(err)
	}

	res, err := svc.ProbeServer(context.Background(), "fake-stdio", MCPProbeRequest{TimeoutMs: 5000})
	if err != nil {
		t.Fatalf("ProbeServer(stdio) error = %v", err)
	}
	if !res.OK || !res.Reachable || res.Status != ProbeStatusOK {
		t.Fatalf("probe result = %+v", res)
	}
	if res.ProtocolVersion != "2025-03-26" || res.ServerName != "fake-stdio-mcp" || res.ServerVersion != "1.2.3" {
		t.Fatalf("server info = %+v", res)
	}
	if res.ToolCount != 2 || len(res.Tools) != 2 || !strings.Contains(res.Tools[0].Description, "secret_ok=True") {
		t.Fatalf("tools = %+v", res.Tools)
	}
	// Secret printed to stderr MUST be scrubbed!
	if strings.Contains(res.StderrSnippet, "vault_probe_secret_42") {
		t.Fatalf("secret leaked in stderrSnippet: %q", res.StderrSnippet)
	}

	// Verify lastProbe is attached in List()
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 || list.Servers[0].LastProbe == nil || !list.Servers[0].LastProbe.OK {
		t.Fatalf("expected lastProbe attached on server item: %+v", list.Servers)
	}
}

func TestProbeServerStdioTimeoutKillsEntireProcessGroup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix process group test")
	}

	home := t.TempDir()
	data := t.TempDir()
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	scriptPath := filepath.Join(t.TempDir(), "hang_mcp.sh")
	script := fmt.Sprintf("#!/bin/sh\nsleep 60 &\necho $! > %q\nwait\n", pidFile)
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	plan, err := svc.CreateUpsertPlan(context.Background(), UpsertServerRequest{
		Name:      "hanging-mcp",
		Transport: "stdio",
		Command:   "/bin/sh",
		Args:      []string{scriptPath},
		Targets:   map[string]bool{HarnessCursor: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyPlan(context.Background(), plan.ID); err != nil {
		t.Fatal(err)
	}

	res, err := svc.ProbeServer(context.Background(), "hanging-mcp", MCPProbeRequest{TimeoutMs: 1000})
	if err != nil {
		t.Fatalf("ProbeServer(timeout) unexpected err = %v", err)
	}
	if res.OK || res.Reachable || res.Status != ProbeStatusTimeout {
		t.Fatalf("expected timeout status, got %+v", res)
	}

	// Wait briefly then verify the grandchild `sleep 60` process was killed with the process group!
	time.Sleep(150 * time.Millisecond)
	rawPID, err := os.ReadFile(pidFile)
	if err == nil {
		if childPID, convErr := strconv.Atoi(strings.TrimSpace(string(rawPID))); convErr == nil && childPID > 0 {
			if killErr := syscall.Kill(childPID, 0); killErr == nil {
				_ = syscall.Kill(childPID, syscall.SIGKILL)
				t.Fatalf("orphan grandchild process %d survived stdio probe timeout!", childPID)
			}
		}
	}
}

func TestProbeServerHTTPJSONSSEAndAuthError(t *testing.T) {
	const expectedToken = "http_bearer_secret_xyz"
	var sawSessionID string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+expectedToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var msg struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.Unmarshal(raw, &msg)
		switch msg.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "sess-123")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26","serverInfo":{"name":"remote-http-mcp","version":"2.0.0"}}}`))
		case "notifications/initialized":
			sawSessionID = r.Header.Get("Mcp-Session-Id")
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"tools\":[{\"name\":\"search_docs\",\"description\":\"Search docs\"}]}}\n\n"))
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	data := t.TempDir()
	svc := NewServiceWithOptions(ServiceOptions{
		HomeDir:         home,
		DataDir:         data,
		ProbeHTTPClient: srv.Client(),
	})

	if _, err := svc.PutSecret(context.Background(), "HTTP_TOK", PutMCPSecretRequest{Value: expectedToken}); err != nil {
		t.Fatal(err)
	}
	plan, err := svc.CreateUpsertPlan(context.Background(), UpsertServerRequest{
		Name:      "remote-mcp",
		Transport: "http",
		URL:       srv.URL,
		Headers:   map[string]string{"Authorization": "Bearer ${secret:HTTP_TOK}"},
		Targets:   map[string]bool{HarnessClaude: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyPlan(context.Background(), plan.ID); err != nil {
		t.Fatal(err)
	}

	res, err := svc.ProbeServer(context.Background(), "remote-mcp", MCPProbeRequest{TimeoutMs: 5000})
	if err != nil {
		t.Fatalf("ProbeServer(http) error = %v", err)
	}
	if !res.OK || res.Status != ProbeStatusOK || res.ServerName != "remote-http-mcp" || res.ToolCount != 1 || sawSessionID != "sess-123" {
		t.Fatalf("http probe = %+v, sawSessionID=%q", res, sawSessionID)
	}

	// Update secret to wrong token -> auth_error
	if _, err := svc.PutSecret(context.Background(), "HTTP_TOK", PutMCPSecretRequest{Value: "wrong_token"}); err != nil {
		t.Fatal(err)
	}
	authRes, err := svc.ProbeServer(context.Background(), "remote-mcp", MCPProbeRequest{TimeoutMs: 5000})
	if err != nil {
		t.Fatalf("ProbeServer(http auth fail) error = %v", err)
	}
	if authRes.OK || authRes.Status != ProbeStatusAuthError {
		t.Fatalf("expected auth_error, got %+v", authRes)
	}
}
