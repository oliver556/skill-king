// REQ-012: 5 个 JSON 端（Antigravity / Claude Code / Cursor / OpenCode / Gemini CLI）无损子树读写器
package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type jsonHarnessSpec struct {
	Harness string
	RootKey string
}

func jsonHarnessSpecFor(harness string) (jsonHarnessSpec, bool) {
	switch harness {
	case HarnessAntigravity:
		return jsonHarnessSpec{Harness: HarnessAntigravity, RootKey: "mcpServers"}, true
	case HarnessClaude:
		return jsonHarnessSpec{Harness: HarnessClaude, RootKey: "mcpServers"}, true
	case HarnessCursor:
		return jsonHarnessSpec{Harness: HarnessCursor, RootKey: "mcpServers"}, true
	case HarnessOpenCode:
		return jsonHarnessSpec{Harness: HarnessOpenCode, RootKey: "mcp"}, true
	case HarnessGemini:
		return jsonHarnessSpec{Harness: HarnessGemini, RootKey: "mcpServers"}, true
	default:
		return jsonHarnessSpec{}, false
	}
}

func openCodeJSONCPath(homeDir string) string {
	return filepath.Join(homeDir, ".config", "opencode", "opencode.jsonc")
}

func openCodeUsesJSONC(homeDir string) (string, bool) {
	jsonPath := HarnessConfigPath(homeDir, HarnessOpenCode)
	if _, err := os.Stat(jsonPath); err == nil {
		return "", false
	}
	jsoncPath := openCodeJSONCPath(homeDir)
	if _, err := os.Stat(jsoncPath); err == nil {
		return jsoncPath, true
	}
	return "", false
}

func readJSONHarness(homeDir, harness string) ([]rawEntry, error) {
	spec, ok := jsonHarnessSpecFor(harness)
	if !ok {
		return nil, nil
	}
	path := HarnessConfigPath(homeDir, harness)
	fromJSONC := false
	if harness == HarnessOpenCode {
		if jsoncPath, useJSONC := openCodeUsesJSONC(homeDir); useJSONC {
			path = jsoncPath
			fromJSONC = true
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	parseBytes := raw
	if fromJSONC {
		parseBytes = stripJSONC(raw)
	}
	var doc map[string]any
	if err := json.Unmarshal(parseBytes, &doc); err != nil {
		return nil, fmt.Errorf("%w: parse %s: %v", ErrInvalidHostConfig, path, err)
	}
	section, _ := doc[spec.RootKey].(map[string]any)
	if section == nil {
		return nil, nil
	}

	names := make([]string, 0, len(section))
	for name := range section {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]rawEntry, 0, len(names))
	for _, name := range names {
		m, ok := section[name].(map[string]any)
		if !ok {
			continue
		}
		entry := decodeJSONMCPEntry(harness, path, name, m, fromJSONC)
		out = append(out, entry)
	}
	return out, nil
}

func decodeJSONMCPEntry(harness, path, name string, m map[string]any, fromJSONC bool) rawEntry {
	entry := rawEntry{
		Harness:    harness,
		ConfigPath: path,
		Name:       name,
		Transport:  "stdio",
		FromJSONC:  fromJSONC,
	}

	// Transport detection across all 5 JSON clients
	if t, ok := m["type"].(string); ok {
		entry.Transport = normalizeTransport(t, "", "")
	}
	for _, urlKey := range []string{"httpUrl", "serverUrl", "url"} {
		if u, ok := m[urlKey].(string); ok && strings.TrimSpace(u) != "" {
			entry.Transport = "http"
			entry.URL = u
			break
		}
	}

	// Command & args (handles both string command + args[] and OpenCode command: [cmd, ...args])
	if cmd, ok := m["command"].(string); ok {
		entry.Command = cmd
	} else if arr, ok := m["command"].([]any); ok && len(arr) > 0 {
		if first, ok := arr[0].(string); ok {
			entry.Command = first
		}
		for _, a := range arr[1:] {
			if s, ok := a.(string); ok {
				entry.Args = append(entry.Args, s)
			}
		}
	}
	if arr, ok := m["args"].([]any); ok {
		for _, a := range arr {
			if s, ok := a.(string); ok {
				entry.Args = append(entry.Args, s)
			}
		}
	}
	if cwd, ok := m["cwd"].(string); ok {
		entry.Cwd = cwd
	}
	if timeout, ok := m["timeout"].(float64); ok && timeout > 0 {
		entry.TimeoutMs = int(timeout)
	}

	// Disabled / enabled flags
	if disabled, ok := m["disabled"].(bool); ok && disabled {
		entry.Disabled = true
	}
	if enabled, ok := m["enabled"].(bool); ok && !enabled {
		entry.Disabled = true
	}

	// Env / OpenCode environment
	envKey := "env"
	if harness == HarnessOpenCode {
		if _, hasEnvironment := m["environment"]; hasEnvironment {
			envKey = "environment"
		}
	}
	if envMap, ok := m[envKey].(map[string]any); ok && len(envMap) > 0 {
		entry.Env = make(map[string]string, len(envMap))
		for k, v := range envMap {
			entry.Env[k] = fmt.Sprint(v)
		}
	}

	// Headers
	if hdrMap, ok := m["headers"].(map[string]any); ok && len(hdrMap) > 0 {
		entry.Headers = make(map[string]string, len(hdrMap))
		for k, v := range hdrMap {
			entry.Headers[k] = fmt.Sprint(v)
		}
	}

	return entry
}

func encodeJSONMCPEntry(harness string, def ServerDefinition) map[string]any {
	transport := normalizeTransport(def.Transport, def.Command, def.URL)
	entry := map[string]any{}

	switch harness {
	case HarnessOpenCode:
		// OpenCode official schema: mcp.<name> uses type="local"/"remote", command=[cmd,...args], environment={...}, enabled=true
		entry["enabled"] = true
		if transport == "http" && strings.TrimSpace(def.URL) != "" {
			entry["type"] = "remote"
			entry["url"] = strings.TrimSpace(def.URL)
			if len(def.Headers) > 0 {
				entry["headers"] = cloneStringMap(def.Headers)
			}
		} else {
			entry["type"] = "local"
			cmdSlice := make([]string, 0, 1+len(def.Args))
			cmdSlice = append(cmdSlice, strings.TrimSpace(def.Command))
			cmdSlice = append(cmdSlice, def.Args...)
			entry["command"] = cmdSlice
			if len(def.Env) > 0 {
				entry["environment"] = cloneStringMap(def.Env)
			}
		}
		if def.TimeoutMs > 0 {
			entry["timeout"] = def.TimeoutMs
		}
		return entry

	case HarnessClaude:
		if transport == "http" && strings.TrimSpace(def.URL) != "" {
			entry["type"] = "http"
			entry["url"] = strings.TrimSpace(def.URL)
			if len(def.Headers) > 0 {
				entry["headers"] = cloneStringMap(def.Headers)
			}
		} else {
			entry["type"] = "stdio"
			entry["command"] = strings.TrimSpace(def.Command)
			if len(def.Args) > 0 {
				entry["args"] = cloneStrings(def.Args)
			}
			if len(def.Env) > 0 {
				entry["env"] = cloneStringMap(def.Env)
			}
		}
		return entry

	case HarnessAntigravity:
		if transport == "http" && strings.TrimSpace(def.URL) != "" {
			entry["serverUrl"] = strings.TrimSpace(def.URL)
			if len(def.Headers) > 0 {
				entry["headers"] = cloneStringMap(def.Headers)
			}
		} else {
			entry["command"] = strings.TrimSpace(def.Command)
			if len(def.Args) > 0 {
				entry["args"] = cloneStrings(def.Args)
			}
			if len(def.Env) > 0 {
				entry["env"] = cloneStringMap(def.Env)
			}
		}
		return entry

	case HarnessGemini:
		if transport == "http" && strings.TrimSpace(def.URL) != "" {
			entry["httpUrl"] = strings.TrimSpace(def.URL)
			if len(def.Headers) > 0 {
				entry["headers"] = cloneStringMap(def.Headers)
			}
		} else {
			entry["command"] = strings.TrimSpace(def.Command)
			if len(def.Args) > 0 {
				entry["args"] = cloneStrings(def.Args)
			}
			if strings.TrimSpace(def.Cwd) != "" {
				entry["cwd"] = strings.TrimSpace(def.Cwd)
			}
			if len(def.Env) > 0 {
				entry["env"] = cloneStringMap(def.Env)
			}
		}
		if def.TimeoutMs > 0 {
			entry["timeout"] = def.TimeoutMs
		}
		return entry

	default: // HarnessCursor and standard mcpServers JSON
		if transport == "http" && strings.TrimSpace(def.URL) != "" {
			entry["url"] = strings.TrimSpace(def.URL)
			if len(def.Headers) > 0 {
				entry["headers"] = cloneStringMap(def.Headers)
			}
		} else {
			entry["command"] = strings.TrimSpace(def.Command)
			if len(def.Args) > 0 {
				entry["args"] = cloneStrings(def.Args)
			}
			if len(def.Env) > 0 {
				entry["env"] = cloneStringMap(def.Env)
			}
		}
		return entry
	}
}

// RenderJSONHarnessPatch mutates ONLY the target server inside the harness rootKey subtree,
// preserving all other top-level keys (such as Claude's projects or Gemini's hooks/theme) via json.RawMessage.
func RenderJSONHarnessPatch(harness string, raw []byte, serverName string, def *ServerDefinition) ([]byte, error) {
	spec, ok := jsonHarnessSpecFor(harness)
	if !ok {
		return nil, fmt.Errorf("unsupported JSON harness %q", harness)
	}

	top := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &top); err != nil {
			return nil, fmt.Errorf("%w: invalid JSON for %s: %v", ErrInvalidHostConfig, harness, err)
		}
	}

	section := map[string]json.RawMessage{}
	if existingSection, exists := top[spec.RootKey]; exists && len(bytes.TrimSpace(existingSection)) > 0 && string(bytes.TrimSpace(existingSection)) != "null" {
		if err := json.Unmarshal(existingSection, &section); err != nil {
			return nil, fmt.Errorf("%w: invalid %s.%s object: %v", ErrInvalidHostConfig, harness, spec.RootKey, err)
		}
	}

	if def == nil {
		if _, exists := section[serverName]; !exists {
			return raw, nil
		}
		delete(section, serverName)
	} else {
		encodedEntry, err := json.Marshal(encodeJSONMCPEntry(harness, *def))
		if err != nil {
			return nil, fmt.Errorf("encode %s entry %q: %w", harness, serverName, err)
		}
		section[serverName] = encodedEntry
	}

	encodedSection, err := json.Marshal(section)
	if err != nil {
		return nil, fmt.Errorf("encode %s section %q: %w", harness, spec.RootKey, err)
	}
	top[spec.RootKey] = encodedSection

	formatted, err := marshalRawMapDeterministic(top)
	if err != nil {
		return nil, err
	}
	return append(formatted, '\n'), nil
}

func marshalRawMapDeterministic(m map[string]json.RawMessage) ([]byte, error) {
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// stripJSONC strips // line comments, /* */ block comments, and trailing commas outside string literals.
// Used strictly for READ-ONLY scanning of OpenCode .jsonc files; Skill King never overwrites .jsonc files.
func stripJSONC(src []byte) []byte {
	var out bytes.Buffer
	out.Grow(len(src))
	inString := false
	escaped := false
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inLineComment {
			if ch == '\n' {
				inLineComment = false
				out.WriteByte(ch)
			}
			continue
		}
		if inBlockComment {
			if ch == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if inString {
			out.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			out.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLineComment = true
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		out.WriteByte(ch)
	}
	return stripTrailingCommas(out.Bytes())
}

func stripTrailingCommas(src []byte) []byte {
	var out bytes.Buffer
	out.Grow(len(src))
	inString := false
	escaped := false
	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inString {
			out.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			out.WriteByte(ch)
			continue
		}
		if ch == ',' {
			j := i + 1
			for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n' || src[j] == '\r') {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				continue
			}
		}
		out.WriteByte(ch)
	}
	return out.Bytes()
}
