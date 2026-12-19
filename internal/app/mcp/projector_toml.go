// REQ-012: Codex CLI (~/.codex/config.toml) 精确 TOML 解析与段级无损补丁写入器
package mcp

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

var tomlBareKeyRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func readCodexTOML(path string) ([]rawEntry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseCodexTOMLBytes(path, raw)
}

func parseCodexTOMLBytes(path string, raw []byte) ([]rawEntry, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, nil
	}
	var doc map[string]any
	if err := toml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%w: parse %s: %v", ErrInvalidHostConfig, path, err)
	}
	serversRaw, ok := doc["mcp_servers"].(map[string]any)
	if !ok || len(serversRaw) == 0 {
		return nil, nil
	}

	names := make([]string, 0, len(serversRaw))
	for name := range serversRaw {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]rawEntry, 0, len(names))
	for _, name := range names {
		m, ok := serversRaw[name].(map[string]any)
		if !ok {
			continue
		}
		entry := rawEntry{
			Harness:    HarnessCodex,
			ConfigPath: path,
			Name:       name,
			Transport:  "stdio",
		}
		if cmd, ok := m["command"].(string); ok {
			entry.Command = cmd
		}
		if args, ok := m["args"].([]any); ok {
			for _, a := range args {
				if s, ok := a.(string); ok {
					entry.Args = append(entry.Args, s)
				}
			}
		}
		if u, ok := m["url"].(string); ok && strings.TrimSpace(u) != "" {
			entry.Transport = "http"
			entry.URL = u
		}
		if cwd, ok := m["cwd"].(string); ok {
			entry.Cwd = cwd
		}
		if sec, ok := tomlNumberToFloat(m["startup_timeout_sec"]); ok && sec > 0 {
			entry.TimeoutMs = int(math.Round(sec * 1000))
		} else if sec, ok := tomlNumberToFloat(m["tool_timeout_sec"]); ok && sec > 0 {
			entry.TimeoutMs = int(math.Round(sec * 1000))
		}
		if enabled, ok := m["enabled"].(bool); ok && !enabled {
			entry.Disabled = true
		}
		if envMap, ok := m["env"].(map[string]any); ok && len(envMap) > 0 {
			entry.Env = make(map[string]string, len(envMap))
			for k, v := range envMap {
				entry.Env[k] = fmt.Sprint(v)
			}
		}
		if hdrMap, ok := m["http_headers"].(map[string]any); ok && len(hdrMap) > 0 {
			entry.Headers = make(map[string]string, len(hdrMap))
			for k, v := range hdrMap {
				entry.Headers[k] = fmt.Sprint(v)
			}
		}
		if bearerEnv, ok := m["bearer_token_env_var"].(string); ok && strings.TrimSpace(bearerEnv) != "" {
			if entry.Env == nil {
				entry.Env = map[string]string{}
			}
			if _, exists := entry.Env[bearerEnv]; !exists {
				entry.Env[bearerEnv] = RedactedMask
			}
		}
		out = append(out, entry)
	}
	return out, nil
}

func tomlNumberToFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int64:
		return float64(n), true
	case int:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

// RenderCodexTOMLPatch performs a section-preserving patch on Codex config.toml.
// All unrelated sections, comments, blank lines, and key ordering are preserved byte-for-byte.
// Before returning, the rendered candidate is validated with toml.Unmarshal.
func RenderCodexTOMLPatch(raw []byte, serverName string, def *ServerDefinition) ([]byte, error) {
	// Validate existing TOML before mutating so we never corrupt broken user files.
	if len(strings.TrimSpace(string(raw))) > 0 {
		var preCheck map[string]any
		if err := toml.Unmarshal(raw, &preCheck); err != nil {
			return nil, fmt.Errorf("%w: invalid existing Codex TOML: %v", ErrInvalidHostConfig, err)
		}
	}

	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	var lines []string
	if content != "" {
		trimmedRight := strings.TrimRight(content, "\n")
		if trimmedRight != "" {
			lines = strings.Split(trimmedRight, "\n")
		}
	}

	type sectionSpan struct {
		start int // inclusive line index
		end   int // exclusive line index
		isMain bool
	}

	var spans []sectionSpan
	inTripleDouble := false
	inTripleSingle := false
	activeSpan := -1

	for i, line := range lines {
		if !inTripleDouble && !inTripleSingle {
			if header, ok := parseTOMLTableHeader(line); ok {
				if activeSpan >= 0 {
					spans[activeSpan].end = i
					activeSpan = -1
				}
				if matched, isMain := matchCodexMCPHeader(header, serverName); matched {
					spans = append(spans, sectionSpan{start: i, end: len(lines), isMain: isMain})
					activeSpan = len(spans) - 1
				}
			}
		}
		inTripleDouble, inTripleSingle = updateMultilineStringState(line, inTripleDouble, inTripleSingle)
	}
	if activeSpan >= 0 {
		spans[activeSpan].end = len(lines)
	}

	var renderedBlock []string
	if def != nil {
		renderedBlock = renderCodexMCPSection(serverName, *def)
	}

	// Build output lines: replace first matching span (preferring main section) with renderedBlock,
	// drop all other matching spans (e.g. old .env / .http_headers sub-tables).
	primarySpanIdx := -1
	for idx, sp := range spans {
		if sp.isMain {
			primarySpanIdx = idx
			break
		}
	}
	if primarySpanIdx == -1 && len(spans) > 0 {
		primarySpanIdx = 0
	}

	out := make([]string, 0, len(lines)+len(renderedBlock)+2)
	cursor := 0
	inserted := false
	for idx, sp := range spans {
		if sp.start > cursor {
			out = append(out, lines[cursor:sp.start]...)
		}
		if idx == primarySpanIdx && def != nil {
			// Ensure clean blank line separation when replacing mid-file.
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
			out = append(out, renderedBlock...)
			if sp.end < len(lines) && strings.TrimSpace(lines[sp.end]) != "" {
				out = append(out, "")
			}
			inserted = true
		}
		cursor = sp.end
	}
	if cursor < len(lines) {
		out = append(out, lines[cursor:]...)
	}

	if def != nil && !inserted {
		// Trim trailing blank lines then append cleanly.
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, renderedBlock...)
	}

	out = collapseExcessBlankLines(out)

	var candidate string
	if len(out) > 0 {
		candidate = strings.Join(out, "\n") + "\n"
	}

	// Mandatory pre-write TOML parse & semantic verification.
	if err := verifyCodexTOMLCandidate([]byte(candidate), serverName, def); err != nil {
		return nil, err
	}
	return []byte(candidate), nil
}

func verifyCodexTOMLCandidate(candidate []byte, serverName string, def *ServerDefinition) error {
	var doc map[string]any
	if len(strings.TrimSpace(string(candidate))) > 0 {
		if err := toml.Unmarshal(candidate, &doc); err != nil {
			return fmt.Errorf("rendered Codex TOML failed verification: %w", err)
		}
	}
	servers, _ := doc["mcp_servers"].(map[string]any)
	if def == nil {
		if servers != nil {
			if _, stillExists := servers[serverName]; stillExists {
				return fmt.Errorf("rendered Codex TOML still contains removed server %q", serverName)
			}
		}
		return nil
	}
	if servers == nil {
		return fmt.Errorf("rendered Codex TOML missing mcp_servers section for %q", serverName)
	}
	entry, ok := servers[serverName].(map[string]any)
	if !ok {
		return fmt.Errorf("rendered Codex TOML missing server table %q", serverName)
	}
	transport := normalizeTransport(def.Transport, def.Command, def.URL)
	if transport == "http" {
		if gotURL, _ := entry["url"].(string); gotURL != strings.TrimSpace(def.URL) {
			return fmt.Errorf("rendered Codex TOML url mismatch for %q: got %q", serverName, gotURL)
		}
	} else {
		if gotCmd, _ := entry["command"].(string); gotCmd != strings.TrimSpace(def.Command) {
			return fmt.Errorf("rendered Codex TOML command mismatch for %q: got %q", serverName, gotCmd)
		}
	}
	return nil
}

func renderCodexMCPSection(serverName string, def ServerDefinition) []string {
	keyToken := formatTOMLKeySegment(serverName)
	lines := []string{
		fmt.Sprintf("[mcp_servers.%s]", keyToken),
	}
	transport := normalizeTransport(def.Transport, def.Command, def.URL)
	if transport == "http" && strings.TrimSpace(def.URL) != "" {
		lines = append(lines, fmt.Sprintf("url = %s", quoteTOMLString(strings.TrimSpace(def.URL))))
	} else {
		lines = append(lines, fmt.Sprintf("command = %s", quoteTOMLString(strings.TrimSpace(def.Command))))
		if len(def.Args) > 0 {
			quoted := make([]string, 0, len(def.Args))
			for _, a := range def.Args {
				quoted = append(quoted, quoteTOMLString(a))
			}
			lines = append(lines, fmt.Sprintf("args = [%s]", strings.Join(quoted, ", ")))
		}
		if strings.TrimSpace(def.Cwd) != "" {
			lines = append(lines, fmt.Sprintf("cwd = %s", quoteTOMLString(strings.TrimSpace(def.Cwd))))
		}
	}
	if def.TimeoutMs > 0 {
		sec := int(math.Round(float64(def.TimeoutMs) / 1000.0))
		if sec < 1 {
			sec = 1
		}
		lines = append(lines, fmt.Sprintf("startup_timeout_sec = %d", sec))
	}
	if len(def.Env) > 0 {
		lines = append(lines, "", fmt.Sprintf("[mcp_servers.%s.env]", keyToken))
		keys := make([]string, 0, len(def.Env))
		for k := range def.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%s = %s", formatTOMLKeySegment(k), quoteTOMLString(def.Env[k])))
		}
	}
	if len(def.Headers) > 0 {
		lines = append(lines, "", fmt.Sprintf("[mcp_servers.%s.http_headers]", keyToken))
		keys := make([]string, 0, len(def.Headers))
		for k := range def.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%s = %s", formatTOMLKeySegment(k), quoteTOMLString(def.Headers[k])))
		}
	}
	return lines
}

func formatTOMLKeySegment(key string) string {
	if tomlBareKeyRe.MatchString(key) {
		return key
	}
	return quoteTOMLString(key)
}

func quoteTOMLString(s string) string {
	return strconv.Quote(s)
}

func parseTOMLTableHeader(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "[[") {
		return "", false
	}
	// Strip trailing inline comment outside quotes.
	inDouble := false
	inSingle := false
	escaped := false
	closeIdx := -1
	for i := 1; i < len(trimmed); i++ {
		ch := trimmed[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		switch ch {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case ']':
			closeIdx = i
		}
		if closeIdx >= 0 {
			rest := strings.TrimSpace(trimmed[closeIdx+1:])
			if rest != "" && !strings.HasPrefix(rest, "#") {
				return "", false
			}
			return strings.TrimSpace(trimmed[1:closeIdx]), true
		}
	}
	return "", false
}

func matchCodexMCPHeader(header, serverName string) (matched bool, isMain bool) {
	parts, ok := splitTOMLDottedKey(header)
	if !ok || len(parts) < 2 {
		return false, false
	}
	if parts[0] != "mcp_servers" || parts[1] != serverName {
		return false, false
	}
	return true, len(parts) == 2
}

func splitTOMLDottedKey(header string) ([]string, bool) {
	var parts []string
	i := 0
	n := len(header)
	for i < n {
		for i < n && (header[i] == ' ' || header[i] == '\t') {
			i++
		}
		if i >= n {
			break
		}
		var seg string
		switch header[i] {
		case '"':
			i++
			start := i
			var sb strings.Builder
			closed := false
			for i < n {
				if header[i] == '\\' && i+1 < n {
					sb.WriteString(header[start:i])
					sb.WriteByte(header[i+1])
					i += 2
					start = i
					continue
				}
				if header[i] == '"' {
					sb.WriteString(header[start:i])
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, false
			}
			seg = sb.String()
		case '\'':
			i++
			start := i
			closed := false
			for i < n {
				if header[i] == '\'' {
					seg = header[start:i]
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, false
			}
		default:
			start := i
			for i < n && header[i] != '.' && header[i] != ' ' && header[i] != '\t' {
				i++
			}
			seg = header[start:i]
		}
		parts = append(parts, seg)
		for i < n && (header[i] == ' ' || header[i] == '\t') {
			i++
		}
		if i < n {
			if header[i] != '.' {
				return nil, false
			}
			i++
		}
	}
	return parts, len(parts) > 0
}

func updateMultilineStringState(line string, inDouble, inSingle bool) (bool, bool) {
	i := 0
	for i < len(line) {
		if !inDouble && !inSingle && line[i] == '#' {
			break
		}
		if !inSingle && i+2 < len(line) && line[i:i+3] == `"""` {
			inDouble = !inDouble
			i += 3
			continue
		}
		if !inDouble && i+2 < len(line) && line[i:i+3] == `'''` {
			inSingle = !inSingle
			i += 3
			continue
		}
		i++
	}
	return inDouble, inSingle
}

func collapseExcessBlankLines(lines []string) []string {
	// Trim leading and trailing blank lines and collapse 3+ consecutive blanks into 1.
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	out := make([]string, 0, end-start)
	blanks := 0
	for _, l := range lines[start:end] {
		if strings.TrimSpace(l) == "" {
			blanks++
			if blanks <= 1 {
				out = append(out, "")
			}
			continue
		}
		blanks = 0
		out = append(out, l)
	}
	return out
}
