// REQ-012: MCP 二期协议级真探测（stdio / http JSON-RPC 2.0 initialize + tools/list + 独立进程组防孤儿回收）
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	defaultProbeTimeout = 5 * time.Second
	minProbeTimeout     = 1 * time.Second
	maxProbeTimeout     = 15 * time.Second
	maxProbeTools       = 50
	maxProbeStderrBytes = 4096
)

const (
	ProbeStatusOK            = "ok"
	ProbeStatusTimeout       = "timeout"
	ProbeStatusAuthError     = "auth_error"
	ProbeStatusSpawnError    = "spawn_error"
	ProbeStatusProtocolError = "protocol_error"
	ProbeStatusConfigError   = "config_error"
	ProbeStatusUnsupported   = "unsupported"
)

type MCPProbeRequest struct {
	Harness   string `json:"harness,omitempty"`
	TimeoutMs int    `json:"timeoutMs,omitempty"`
}

type MCPToolSummary struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type MCPProbeResult struct {
	ServerID        string           `json:"serverId"`
	Harness         string           `json:"harness,omitempty"`
	OK              bool             `json:"ok"`
	Reachable       bool             `json:"reachable"`
	Status          string           `json:"status"`
	LatencyMs       int64            `json:"latencyMs"`
	ProtocolVersion string           `json:"protocolVersion,omitempty"`
	ServerName      string           `json:"serverName,omitempty"`
	ServerVersion   string           `json:"serverVersion,omitempty"`
	ToolCount       int              `json:"toolCount"`
	Tools           []MCPToolSummary `json:"tools"`
	ToolsTruncated  bool             `json:"toolsTruncated,omitempty"`
	ErrorMessage    string           `json:"errorMessage,omitempty"`
	StderrSnippet   string           `json:"stderrSnippet,omitempty"`
	ProbedAt        time.Time        `json:"probedAt"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type mcpInitResult struct {
	ProtocolVersion string `json:"protocolVersion"`
	ServerInfo      *struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"serverInfo,omitempty"`
}

type mcpToolsListResult struct {
	Tools []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"tools"`
}

func (s *Service) probeLockFor(key string) *sync.Mutex {
	s.probeLocksMu.Lock()
	defer s.probeLocksMu.Unlock()
	if s.probeLocks == nil {
		s.probeLocks = map[string]*sync.Mutex{}
	}
	m, ok := s.probeLocks[key]
	if !ok {
		m = &sync.Mutex{}
		s.probeLocks[key] = m
	}
	return m
}

func (s *Service) recordProbeResult(serverID string, result MCPProbeResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastProbes == nil {
		s.lastProbes = map[string]MCPProbeResult{}
	}
	s.lastProbes[serverID] = result
}

func (s *Service) ProbeServer(ctx context.Context, serverID string, req MCPProbeRequest) (MCPProbeResult, error) {
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return MCPProbeResult{}, err
	}
	targetHarness := strings.TrimSpace(req.Harness)
	if targetHarness != "" && !IsValidHarness(targetHarness) {
		return MCPProbeResult{}, fmt.Errorf("%w: unsupported harness %q", ErrInvalidRequest, targetHarness)
	}

	timeout := defaultProbeTimeout
	if req.TimeoutMs > 0 {
		timeout = time.Duration(req.TimeoutMs) * time.Millisecond
		if timeout < minProbeTimeout {
			timeout = minProbeTimeout
		}
		if timeout > maxProbeTimeout {
			timeout = maxProbeTimeout
		}
	}

	// Read server definition & secret vault under s.mu, then release before blocking network/process I/O.
	s.mu.Lock()
	state, err := s.collectStateLocked()
	if err != nil {
		s.mu.Unlock()
		return MCPProbeResult{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		s.mu.Unlock()
		return MCPProbeResult{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	var def ServerDefinition
	var resolvedHarness string
	if targetHarness != "" {
		entry, ok := agg.rawByHarness[targetHarness]
		if !ok {
			s.mu.Unlock()
			return MCPProbeResult{}, fmt.Errorf("%w: server %q not configured in harness %q", ErrInvalidRequest, serverID, targetHarness)
		}
		def = entry.Definition()
		resolvedHarness = targetHarness
	} else if agg.canonical != nil {
		def = agg.canonical.Definition()
	} else {
		for _, h := range AllHarnesses {
			if entry, ok := agg.rawByHarness[h]; ok {
				def = entry.Definition()
				resolvedHarness = h
				break
			}
		}
	}
	vault, _, vaultErr := LoadSecretVault(s.secretVaultPath())
	s.mu.Unlock()

	// Prevent duplicate concurrent probes for the same server.
	pLock := s.probeLockFor(serverID + "|" + resolvedHarness)
	pLock.Lock()
	defer pLock.Unlock()

	started := s.now().UTC()
	baseResult := MCPProbeResult{
		ServerID: serverID,
		Harness:  resolvedHarness,
		Tools:    []MCPToolSummary{},
		ProbedAt: started,
	}

	if vaultErr != nil && len(ExtractSecretRefs(def)) > 0 {
		baseResult.Status = ProbeStatusConfigError
		baseResult.ErrorMessage = vaultErr.Error()
		baseResult.LatencyMs = time.Since(started).Milliseconds()
		s.recordProbeResult(serverID, baseResult)
		return baseResult, nil
	}

	resolvedDef, missingSecrets := ResolveServerDefinitionSecrets(def, vault)
	if len(missingSecrets) > 0 {
		baseResult.Status = ProbeStatusConfigError
		baseResult.ErrorMessage = fmt.Sprintf("missing referenced secret(s): %s", strings.Join(missingSecrets, ", "))
		baseResult.LatencyMs = time.Since(started).Milliseconds()
		s.recordProbeResult(serverID, baseResult)
		return baseResult, nil
	}

	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var result MCPProbeResult
	transport := normalizeTransport(resolvedDef.Transport, resolvedDef.Command, resolvedDef.URL)
	switch transport {
	case "stdio":
		result = s.probeStdio(probeCtx, baseResult, resolvedDef, vault)
	case "http":
		result = s.probeHTTP(probeCtx, baseResult, resolvedDef, vault)
	default:
		result = baseResult
		result.Status = ProbeStatusUnsupported
		result.ErrorMessage = fmt.Sprintf("unsupported MCP transport %q", transport)
	}

	result.LatencyMs = s.now().UTC().Sub(started).Milliseconds()
	if result.LatencyMs < 0 {
		result.LatencyMs = 0
	}
	result.ProbedAt = s.now().UTC()
	if result.Tools == nil {
		result.Tools = []MCPToolSummary{}
	}
	result.ErrorMessage = sanitizeProbeText(result.ErrorMessage, vault)
	result.StderrSnippet = sanitizeProbeText(result.StderrSnippet, vault)
	s.recordProbeResult(serverID, result)
	return result, nil
}

func (s *Service) probeStdio(ctx context.Context, base MCPProbeResult, def ServerDefinition, vault SecretVaultFile) MCPProbeResult {
	res := base
	command := strings.TrimSpace(def.Command)
	if command == "" {
		res.Status = ProbeStatusConfigError
		res.ErrorMessage = "stdio MCP server has empty command"
		return res
	}

	cmd := exec.Command(command, def.Args...)
	configureProbeProcess(cmd)
	if strings.TrimSpace(def.Cwd) != "" {
		cmd.Dir = strings.TrimSpace(def.Cwd)
	}
	cmd.Env = append([]string{}, os.Environ()...)
	for k, v := range def.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		res.Status = ProbeStatusSpawnError
		res.ErrorMessage = fmt.Sprintf("open stdin pipe: %v", err)
		return res
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		res.Status = ProbeStatusSpawnError
		res.ErrorMessage = fmt.Sprintf("open stdout pipe: %v", err)
		return res
	}
	var stderrBuf cappedBuffer
	stderrBuf.limit = maxProbeStderrBytes
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		res.Status = ProbeStatusSpawnError
		res.ErrorMessage = fmt.Sprintf("start MCP process: %v", err)
		return res
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	// Guaranteed cleanup of the entire process group (-pgid) on return or cancellation.
	defer func() {
		_ = stdin.Close()
		select {
		case <-waitDone:
		case <-time.After(150 * time.Millisecond):
			terminateProbeProcessGroup(cmd)
			<-waitDone
		}
	}()

	type rpcOutcome struct {
		initRes  mcpInitResult
		toolsRes mcpToolsListResult
		status   string
		err      error
	}
	outcomeCh := make(chan rpcOutcome, 1)

	go func() {
		reader := bufio.NewReaderSize(stdout, 64*1024)
		// 1. Send initialize
		initPayload := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"skill-king-probe","version":"0.1.0"}}}` + "\n"
		if _, err := io.WriteString(stdin, initPayload); err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("write initialize: %w", err)}
			return
		}
		initRPC, err := readJSONRPCResponseByID(reader, "1")
		if err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("read initialize response: %w", err)}
			return
		}
		if initRPC.Error != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("initialize rpc error (%d): %s", initRPC.Error.Code, initRPC.Error.Message)}
			return
		}
		var initParsed mcpInitResult
		if err := json.Unmarshal(initRPC.Result, &initParsed); err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("decode initialize result: %w", err)}
			return
		}

		// 2. Send notifications/initialized + tools/list
		notifyPayload := `{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"
		if _, err := io.WriteString(stdin, notifyPayload); err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("write initialized notification: %w", err)}
			return
		}
		toolsPayload := `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}` + "\n"
		if _, err := io.WriteString(stdin, toolsPayload); err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("write tools/list: %w", err)}
			return
		}
		toolsRPC, err := readJSONRPCResponseByID(reader, "2")
		if err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("read tools/list response: %w", err)}
			return
		}
		if toolsRPC.Error != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("tools/list rpc error (%d): %s", toolsRPC.Error.Code, toolsRPC.Error.Message)}
			return
		}
		var toolsParsed mcpToolsListResult
		if err := json.Unmarshal(toolsRPC.Result, &toolsParsed); err != nil {
			outcomeCh <- rpcOutcome{status: ProbeStatusProtocolError, err: fmt.Errorf("decode tools/list result: %w", err)}
			return
		}
		outcomeCh <- rpcOutcome{initRes: initParsed, toolsRes: toolsParsed, status: ProbeStatusOK}
	}()

	select {
	case <-ctx.Done():
		terminateProbeProcessGroup(cmd)
		res.Status = ProbeStatusTimeout
		res.ErrorMessage = "MCP stdio probe timed out waiting for JSON-RPC response"
		res.StderrSnippet = stderrBuf.String()
		return res
	case out := <-outcomeCh:
		res.StderrSnippet = stderrBuf.String()
		if out.err != nil {
			res.Status = out.status
			res.ErrorMessage = out.err.Error()
			return res
		}
		populateProbeSuccess(&res, out.initRes, out.toolsRes)
		return res
	}
}

func (s *Service) probeHTTP(ctx context.Context, base MCPProbeResult, def ServerDefinition, vault SecretVaultFile) MCPProbeResult {
	res := base
	targetURL := strings.TrimSpace(def.URL)
	if targetURL == "" {
		res.Status = ProbeStatusConfigError
		res.ErrorMessage = "http MCP server has empty url"
		return res
	}

	client := s.probeHTTPClient
	if client == nil {
		client = &http.Client{}
	}

	postRPC := func(body string, sessionID string) (*http.Response, []byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, strings.NewReader(body))
		if err != nil {
			return nil, nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if sessionID != "" {
			req.Header.Set("Mcp-Session-Id", sessionID)
		}
		for k, v := range def.Headers {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
		return resp, raw, rerr
	}

	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"skill-king-probe","version":"0.1.0"}}}`
	resp, raw, err := postRPC(initBody, "")
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			res.Status = ProbeStatusTimeout
			res.ErrorMessage = "MCP HTTP probe timed out"
			return res
		}
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("HTTP initialize request failed: %v", err)
		return res
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		res.Status = ProbeStatusAuthError
		res.ErrorMessage = fmt.Sprintf("HTTP authentication failed with status %d", resp.StatusCode)
		return res
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("HTTP initialize returned status %d", resp.StatusCode)
		return res
	}

	initRPC, err := decodeHTTPJSONRPC(resp.Header.Get("Content-Type"), raw, "1")
	if err != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("parse HTTP initialize response: %v", err)
		return res
	}
	if initRPC.Error != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("initialize rpc error (%d): %s", initRPC.Error.Code, initRPC.Error.Message)
		return res
	}
	var initParsed mcpInitResult
	if err := json.Unmarshal(initRPC.Result, &initParsed); err != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("decode initialize result: %v", err)
		return res
	}

	sessionID := strings.TrimSpace(resp.Header.Get("Mcp-Session-Id"))

	// Best-effort notifications/initialized
	_, _, _ = postRPC(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, sessionID)

	// tools/list
	toolsResp, toolsRaw, err := postRPC(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, sessionID)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			res.Status = ProbeStatusTimeout
			res.ErrorMessage = "MCP HTTP tools/list timed out"
			return res
		}
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("HTTP tools/list failed: %v", err)
		return res
	}
	if toolsResp.StatusCode == http.StatusUnauthorized || toolsResp.StatusCode == http.StatusForbidden {
		res.Status = ProbeStatusAuthError
		res.ErrorMessage = fmt.Sprintf("HTTP tools/list authentication failed with status %d", toolsResp.StatusCode)
		return res
	}
	if toolsResp.StatusCode < 200 || toolsResp.StatusCode >= 300 {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("HTTP tools/list returned status %d", toolsResp.StatusCode)
		return res
	}
	toolsRPC, err := decodeHTTPJSONRPC(toolsResp.Header.Get("Content-Type"), toolsRaw, "2")
	if err != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("parse HTTP tools/list response: %v", err)
		return res
	}
	if toolsRPC.Error != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("tools/list rpc error (%d): %s", toolsRPC.Error.Code, toolsRPC.Error.Message)
		return res
	}
	var toolsParsed mcpToolsListResult
	if err := json.Unmarshal(toolsRPC.Result, &toolsParsed); err != nil {
		res.Status = ProbeStatusProtocolError
		res.ErrorMessage = fmt.Sprintf("decode tools/list result: %v", err)
		return res
	}

	populateProbeSuccess(&res, initParsed, toolsParsed)
	return res
}

func populateProbeSuccess(res *MCPProbeResult, initParsed mcpInitResult, toolsParsed mcpToolsListResult) {
	res.OK = true
	res.Reachable = true
	res.Status = ProbeStatusOK
	res.ProtocolVersion = initParsed.ProtocolVersion
	if initParsed.ServerInfo != nil {
		res.ServerName = initParsed.ServerInfo.Name
		res.ServerVersion = initParsed.ServerInfo.Version
	}
	res.ToolCount = len(toolsParsed.Tools)
	limit := len(toolsParsed.Tools)
	if limit > maxProbeTools {
		limit = maxProbeTools
		res.ToolsTruncated = true
	}
	tools := make([]MCPToolSummary, 0, limit)
	for _, t := range toolsParsed.Tools[:limit] {
		tools = append(tools, MCPToolSummary{
			Name:        t.Name,
			Description: t.Description,
		})
	}
	res.Tools = tools
}

func readJSONRPCResponseByID(reader *bufio.Reader, wantID string) (jsonRPCResponse, error) {
	for {
		line, err := reader.ReadString('\n')
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && strings.HasPrefix(trimmed, "{") {
			var resp jsonRPCResponse
			if json.Unmarshal([]byte(trimmed), &resp) == nil && normalizeRPCID(resp.ID) == wantID {
				return resp, nil
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) && trimmed != "" && strings.HasPrefix(trimmed, "{") {
				var resp jsonRPCResponse
				if json.Unmarshal([]byte(trimmed), &resp) == nil && normalizeRPCID(resp.ID) == wantID {
					return resp, nil
				}
			}
			return jsonRPCResponse{}, err
		}
	}
}

func decodeHTTPJSONRPC(contentType string, raw []byte, wantID string) (jsonRPCResponse, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return jsonRPCResponse{}, errors.New("empty response body")
	}
	if strings.Contains(strings.ToLower(contentType), "text/event-stream") || bytes.HasPrefix(trimmed, []byte("event:")) || bytes.HasPrefix(trimmed, []byte("data:")) {
		scanner := bufio.NewScanner(bytes.NewReader(trimmed))
		scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "" || payload == "[DONE]" {
				continue
			}
			var resp jsonRPCResponse
			if json.Unmarshal([]byte(payload), &resp) == nil && (normalizeRPCID(resp.ID) == wantID || wantID == "") {
				return resp, nil
			}
		}
		return jsonRPCResponse{}, errors.New("no matching JSON-RPC SSE event found")
	}
	var resp jsonRPCResponse
	if err := json.Unmarshal(trimmed, &resp); err != nil {
		return jsonRPCResponse{}, err
	}
	return resp, nil
}

func normalizeRPCID(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	return strings.Trim(s, `"`)
}

func sanitizeProbeText(s string, vault SecretVaultFile) string {
	if s == "" {
		return ""
	}
	s = scrubSecretValues(s, vault)
	s = RedactDiffText(s)
	return s
}

type cappedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.buf.Len() < c.limit {
		rem := c.limit - c.buf.Len()
		if len(p) > rem {
			c.buf.Write(p[:rem])
		} else {
			c.buf.Write(p)
		}
	}
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.TrimSpace(c.buf.String())
}
