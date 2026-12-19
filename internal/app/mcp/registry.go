// REQ-012: MCP Canonical 主库存（mcp_registry.json）原子持久化与指纹计算
package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/store"
)

const RegistrySchemaVersion = 1

var validServerIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type ServerDefinition struct {
	Transport string            `json:"transport"` // "stdio" | "http"
	Command   string            `json:"command,omitempty"`
	Args      []string          `json:"args,omitempty"`
	URL       string            `json:"url,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	Cwd       string            `json:"cwd,omitempty"`
	TimeoutMs int               `json:"timeoutMs,omitempty"`
}

type CanonicalServer struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Transport     string          `json:"transport"`
	Command       string          `json:"command,omitempty"`
	Args          []string        `json:"args,omitempty"`
	URL           string          `json:"url,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	Env           map[string]string `json:"env,omitempty"`
	Cwd           string          `json:"cwd,omitempty"`
	TimeoutMs     int             `json:"timeoutMs,omitempty"`
	OriginHarness string          `json:"originHarness,omitempty"`
	Bindings      map[string]bool `json:"bindings"`
	ContentHash   string          `json:"contentHash"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

func (c CanonicalServer) Definition() ServerDefinition {
	return ServerDefinition{
		Transport: normalizeTransport(c.Transport, c.Command, c.URL),
		Command:   c.Command,
		Args:      cloneStrings(c.Args),
		URL:       c.URL,
		Headers:   cloneStringMap(c.Headers),
		Env:       cloneStringMap(c.Env),
		Cwd:       c.Cwd,
		TimeoutMs: c.TimeoutMs,
	}
}

type RegistryFile struct {
	SchemaVersion int               `json:"schemaVersion"`
	UpdatedAt     time.Time         `json:"updatedAt"`
	Servers       []CanonicalServer `json:"servers"`
}

func ValidateServerID(id string) error {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" || trimmed == "." || trimmed == ".." || !validServerIDRe.MatchString(trimmed) {
		return fmt.Errorf("%w: invalid server name %q (must match %s)", ErrInvalidRequest, id, validServerIDRe.String())
	}
	return nil
}

func normalizeTransport(transport, command, rawURL string) string {
	t := strings.ToLower(strings.TrimSpace(transport))
	switch t {
	case "http", "sse", "streamable_http", "remote":
		return "http"
	case "stdio", "local":
		return "stdio"
	default:
		if strings.TrimSpace(command) == "" && strings.TrimSpace(rawURL) != "" {
			return "http"
		}
		return "stdio"
	}
}

func ComputeCanonicalFingerprint(def ServerDefinition) string {
	type kv struct {
		K string `json:"k"`
		V string `json:"v"`
	}
	toSortedKV := func(m map[string]string) []kv {
		if len(m) == 0 {
			return nil
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]kv, 0, len(keys))
		for _, k := range keys {
			out = append(out, kv{K: k, V: m[k]})
		}
		return out
	}
	normalized := struct {
		Transport string   `json:"transport"`
		Command   string   `json:"command"`
		Args      []string `json:"args"`
		URL       string   `json:"url"`
		Headers   []kv     `json:"headers"`
		Env       []kv     `json:"env"`
		Cwd       string   `json:"cwd"`
		TimeoutMs int      `json:"timeoutMs"`
	}{
		Transport: normalizeTransport(def.Transport, def.Command, def.URL),
		Command:   strings.TrimSpace(def.Command),
		Args:      def.Args,
		URL:       strings.TrimSpace(def.URL),
		Headers:   toSortedKV(def.Headers),
		Env:       toSortedKV(def.Env),
		Cwd:       strings.TrimSpace(def.Cwd),
		TimeoutMs: def.TimeoutMs,
	}
	raw, _ := json.Marshal(normalized)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func LoadRegistry(path string) (RegistryFile, string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return RegistryFile{
			SchemaVersion: RegistrySchemaVersion,
			Servers:       []CanonicalServer{},
		}, "missing", nil
	}
	if err != nil {
		return RegistryFile{}, "", fmt.Errorf("read mcp registry %q: %w", path, err)
	}
	var reg RegistryFile
	if err := json.Unmarshal(raw, &reg); err != nil {
		return RegistryFile{}, "", fmt.Errorf("parse mcp registry %q: %w", path, err)
	}
	if reg.SchemaVersion > RegistrySchemaVersion {
		return RegistryFile{}, "", fmt.Errorf("unsupported mcp registry schemaVersion %d (max supported %d)", reg.SchemaVersion, RegistrySchemaVersion)
	}
	if reg.SchemaVersion == 0 {
		reg.SchemaVersion = RegistrySchemaVersion
	}
	if reg.Servers == nil {
		reg.Servers = []CanonicalServer{}
	}
	for i := range reg.Servers {
		if reg.Servers[i].Bindings == nil {
			reg.Servers[i].Bindings = map[string]bool{}
		}
		if reg.Servers[i].ContentHash == "" {
			reg.Servers[i].ContentHash = ComputeCanonicalFingerprint(reg.Servers[i].Definition())
		}
	}
	sum := sha256.Sum256(raw)
	return reg, "sha256:" + hex.EncodeToString(sum[:]), nil
}

func MarshalRegistry(reg RegistryFile) ([]byte, error) {
	reg.SchemaVersion = RegistrySchemaVersion
	sort.Slice(reg.Servers, func(i, j int) bool {
		return reg.Servers[i].ID < reg.Servers[j].ID
	})
	for i := range reg.Servers {
		if reg.Servers[i].Bindings == nil {
			reg.Servers[i].Bindings = map[string]bool{}
		}
		reg.Servers[i].ContentHash = ComputeCanonicalFingerprint(reg.Servers[i].Definition())
	}
	out, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal mcp registry: %w", err)
	}
	return append(out, '\n'), nil
}

func SaveRegistry(path string, reg RegistryFile) error {
	data, err := MarshalRegistry(reg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create mcp registry dir: %w", err)
	}
	return store.AtomicWriteFile(path, data, 0o600)
}

func cloneStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneBoolMap(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
