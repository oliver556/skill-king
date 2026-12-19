// REQ-012: MCP 二期 0600 权限本地独立 Secret 保险库与 ${secret:KEY_NAME} 占位渲染引擎
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/store"
)

const SecretVaultSchemaVersion = 1

var (
	validSecretNameRe  = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,63}$`)
	secretRefExtractRe = regexp.MustCompile(`\$\{secret:([A-Z][A-Z0-9_]{1,63})\}`)

	ErrSecretNotFound      = errors.New("mcp secret not found")
	ErrSecretInUse         = errors.New("mcp secret is referenced by managed servers")
	ErrSecretVaultInsecure = errors.New("mcp secret vault has insecure file permissions")
)

type SecretInUseError struct {
	Name         string
	ReferencedBy []string
}

func (e *SecretInUseError) Error() string {
	return fmt.Sprintf("secret %q is still referenced by MCP server(s): %s", e.Name, strings.Join(e.ReferencedBy, ", "))
}

func (e *SecretInUseError) Unwrap() error {
	return ErrSecretInUse
}

type SecretVaultEntry struct {
	Value       string    `json:"value"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type SecretVaultFile struct {
	SchemaVersion int                         `json:"schemaVersion"`
	UpdatedAt     time.Time                   `json:"updatedAt"`
	Secrets       map[string]SecretVaultEntry `json:"secrets"`
}

type MCPSecretMeta struct {
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	ReferencedBy []string  `json:"referencedBy"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type MCPSecretListResponse struct {
	VaultPath     string          `json:"vaultPath"`
	PermissionsOK bool            `json:"permissionsOk"`
	Secrets       []MCPSecretMeta `json:"secrets"`
}

type PutMCPSecretRequest struct {
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

type DeleteMCPSecretResponse struct {
	Deleted bool   `json:"deleted"`
	Name    string `json:"name"`
}

func ValidateSecretName(name string) error {
	trimmed := strings.TrimSpace(name)
	if !validSecretNameRe.MatchString(trimmed) {
		return fmt.Errorf("%w: invalid secret name %q (must match %s)", ErrInvalidRequest, name, validSecretNameRe.String())
	}
	return nil
}

func (s *Service) secretVaultPath() string {
	return filepath.Join(s.dataDir, "secrets", "mcp_secrets.json")
}

func LoadSecretVault(path string) (SecretVaultFile, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return SecretVaultFile{
			SchemaVersion: SecretVaultSchemaVersion,
			Secrets:       map[string]SecretVaultEntry{},
		}, true, nil
	}
	if err != nil {
		return SecretVaultFile{}, false, fmt.Errorf("stat secret vault %q: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return SecretVaultFile{}, false, fmt.Errorf("%w: %s must be a regular file", ErrSecretVaultInsecure, path)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return SecretVaultFile{}, false, fmt.Errorf("%w: %s has mode %04o, expected 0600 (run chmod 600 %q)", ErrSecretVaultInsecure, path, info.Mode().Perm(), path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return SecretVaultFile{}, false, fmt.Errorf("read secret vault %q: %w", path, err)
	}
	var vault SecretVaultFile
	if err := json.Unmarshal(raw, &vault); err != nil {
		return SecretVaultFile{}, false, fmt.Errorf("parse secret vault %q: %w", path, err)
	}
	if vault.SchemaVersion > SecretVaultSchemaVersion {
		return SecretVaultFile{}, false, fmt.Errorf("unsupported secret vault schemaVersion %d", vault.SchemaVersion)
	}
	if vault.SchemaVersion == 0 {
		vault.SchemaVersion = SecretVaultSchemaVersion
	}
	if vault.Secrets == nil {
		vault.Secrets = map[string]SecretVaultEntry{}
	}
	return vault, true, nil
}

func SaveSecretVault(path string, vault SecretVaultFile) error {
	vault.SchemaVersion = SecretVaultSchemaVersion
	if vault.Secrets == nil {
		vault.Secrets = map[string]SecretVaultEntry{}
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create secret vault dir: %w", err)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(dir, 0o700)
	}
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("%w: %s must be a regular file", ErrSecretVaultInsecure, path)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			return fmt.Errorf("%w: %s has insecure permissions %04o; fix with chmod 600 %q", ErrSecretVaultInsecure, path, info.Mode().Perm(), path)
		}
	}
	data, err := json.MarshalIndent(vault, "", "  ")
	if err != nil {
		return fmt.Errorf("encode secret vault: %w", err)
	}
	return store.AtomicWriteFile(path, append(data, '\n'), 0o600)
}

// ExtractSecretRefs finds all unique sorted ${secret:KEY_NAME} keys referenced in Env, Args, Headers, and URL.
func ExtractSecretRefs(def ServerDefinition) []string {
	seen := map[string]bool{}
	scan := func(s string) {
		for _, m := range secretRefExtractRe.FindAllStringSubmatch(s, -1) {
			if len(m) == 2 {
				seen[m[1]] = true
			}
		}
	}
	scan(def.URL)
	for _, a := range def.Args {
		scan(a)
	}
	for _, v := range def.Env {
		scan(v)
	}
	for _, v := range def.Headers {
		scan(v)
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ResolveServerDefinitionSecrets expands ${secret:KEY_NAME} in memory using the 0600 vault.
// Callers must never log or return the resolved values outside host config projection or in-memory execution.
func ResolveServerDefinitionSecrets(def ServerDefinition, vault SecretVaultFile) (ServerDefinition, []string) {
	missingSet := map[string]bool{}
	resolveStr := func(s string) string {
		return secretRefExtractRe.ReplaceAllStringFunc(s, func(match string) string {
			sub := secretRefExtractRe.FindStringSubmatch(match)
			if len(sub) != 2 {
				return match
			}
			key := sub[1]
			entry, ok := vault.Secrets[key]
			if !ok {
				missingSet[key] = true
				return match
			}
			return entry.Value
		})
	}

	out := ServerDefinition{
		Transport: def.Transport,
		Command:   def.Command,
		URL:       resolveStr(def.URL),
		Cwd:       def.Cwd,
		TimeoutMs: def.TimeoutMs,
	}
	if len(def.Args) > 0 {
		out.Args = make([]string, len(def.Args))
		for i, a := range def.Args {
			out.Args[i] = resolveStr(a)
		}
	}
	if len(def.Env) > 0 {
		out.Env = make(map[string]string, len(def.Env))
		for k, v := range def.Env {
			out.Env[k] = resolveStr(v)
		}
	}
	if len(def.Headers) > 0 {
		out.Headers = make(map[string]string, len(def.Headers))
		for k, v := range def.Headers {
			out.Headers[k] = resolveStr(v)
		}
	}

	if len(missingSet) == 0 {
		return out, nil
	}
	missing := make([]string, 0, len(missingSet))
	for k := range missingSet {
		missing = append(missing, k)
	}
	sort.Strings(missing)
	return out, missing
}

func scrubSecretValues(text string, vault SecretVaultFile) string {
	if text == "" || len(vault.Secrets) == 0 {
		return text
	}
	// Replace longest values first to prevent partial replacements.
	values := make([]string, 0, len(vault.Secrets))
	for _, entry := range vault.Secrets {
		if len(entry.Value) >= 4 {
			values = append(values, entry.Value)
		}
	}
	sort.Slice(values, func(i, j int) bool {
		return len(values[i]) > len(values[j])
	})
	out := text
	for _, v := range values {
		out = strings.ReplaceAll(out, v, RedactedMask)
	}
	return out
}

func secretReferencesByServer(reg RegistryFile) map[string][]string {
	refs := map[string][]string{}
	for _, srv := range reg.Servers {
		for _, key := range ExtractSecretRefs(srv.Definition()) {
			refs[key] = append(refs[key], srv.ID)
		}
	}
	for k := range refs {
		sort.Strings(refs[k])
	}
	return refs
}

func (s *Service) ListSecrets(_ context.Context) (MCPSecretListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	vaultPath := s.secretVaultPath()
	vault, permsOK, err := LoadSecretVault(vaultPath)
	if err != nil {
		if errors.Is(err, ErrSecretVaultInsecure) {
			return MCPSecretListResponse{
				VaultPath:     vaultPath,
				PermissionsOK: false,
				Secrets:       []MCPSecretMeta{},
			}, err
		}
		return MCPSecretListResponse{}, err
	}
	reg, _, err := LoadRegistry(s.registryFilePath())
	if err != nil {
		return MCPSecretListResponse{}, err
	}
	refMap := secretReferencesByServer(reg)

	names := make([]string, 0, len(vault.Secrets))
	for k := range vault.Secrets {
		names = append(names, k)
	}
	sort.Strings(names)

	items := make([]MCPSecretMeta, 0, len(names))
	for _, name := range names {
		entry := vault.Secrets[name]
		refs := refMap[name]
		if refs == nil {
			refs = []string{}
		}
		items = append(items, MCPSecretMeta{
			Name:         name,
			Description:  entry.Description,
			ReferencedBy: refs,
			UpdatedAt:    entry.UpdatedAt,
		})
	}
	return MCPSecretListResponse{
		VaultPath:     vaultPath,
		PermissionsOK: permsOK,
		Secrets:       items,
	}, nil
}

func (s *Service) PutSecret(_ context.Context, name string, req PutMCPSecretRequest) (MCPSecretMeta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if err := ValidateSecretName(name); err != nil {
		return MCPSecretMeta{}, err
	}
	if strings.TrimSpace(req.Value) == "" {
		return MCPSecretMeta{}, fmt.Errorf("%w: secret value is required", ErrInvalidRequest)
	}

	vaultPath := s.secretVaultPath()
	vault, _, err := LoadSecretVault(vaultPath)
	if err != nil {
		return MCPSecretMeta{}, err
	}
	now := s.now().UTC()
	entry := vault.Secrets[name]
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = now
	}
	entry.Value = req.Value
	entry.Description = strings.TrimSpace(req.Description)
	entry.UpdatedAt = now
	vault.Secrets[name] = entry
	vault.UpdatedAt = now

	if err := SaveSecretVault(vaultPath, vault); err != nil {
		return MCPSecretMeta{}, err
	}

	reg, _, err := LoadRegistry(s.registryFilePath())
	if err != nil {
		return MCPSecretMeta{}, err
	}
	refs := secretReferencesByServer(reg)[name]
	if refs == nil {
		refs = []string{}
	}
	return MCPSecretMeta{
		Name:         name,
		Description:  entry.Description,
		ReferencedBy: refs,
		UpdatedAt:    entry.UpdatedAt,
	}, nil
}

func (s *Service) DeleteSecret(_ context.Context, name string) (DeleteMCPSecretResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if err := ValidateSecretName(name); err != nil {
		return DeleteMCPSecretResponse{}, err
	}

	vaultPath := s.secretVaultPath()
	vault, _, err := LoadSecretVault(vaultPath)
	if err != nil {
		return DeleteMCPSecretResponse{}, err
	}
	if _, exists := vault.Secrets[name]; !exists {
		return DeleteMCPSecretResponse{}, fmt.Errorf("%w: %s", ErrSecretNotFound, name)
	}

	reg, _, err := LoadRegistry(s.registryFilePath())
	if err != nil {
		return DeleteMCPSecretResponse{}, err
	}
	if refs := secretReferencesByServer(reg)[name]; len(refs) > 0 {
		return DeleteMCPSecretResponse{}, &SecretInUseError{Name: name, ReferencedBy: refs}
	}

	delete(vault.Secrets, name)
	vault.UpdatedAt = s.now().UTC()
	if err := SaveSecretVault(vaultPath, vault); err != nil {
		return DeleteMCPSecretResponse{}, err
	}
	return DeleteMCPSecretResponse{Deleted: true, Name: name}, nil
}
