package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestSecretVault0600PermissionsPlaceholdersAndInUseProtection(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }

	// 1. Invalid name / empty value rejected
	if _, err := svc.PutSecret(context.Background(), "bad-lower", PutMCPSecretRequest{Value: "abc"}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("PutSecret(invalid name) err = %v, want ErrInvalidRequest", err)
	}
	if _, err := svc.PutSecret(context.Background(), "VALID_KEY", PutMCPSecretRequest{Value: "  "}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("PutSecret(empty value) err = %v, want ErrInvalidRequest", err)
	}

	// 2. Plan referencing missing ${secret:GITHUB_TOKEN} must have canApply=false + missing_secret_ref
	missingPlan, err := svc.CreateUpsertPlan(context.Background(), UpsertServerRequest{
		Name:      "github",
		Transport: "stdio",
		Command:   "npx",
		Args:      []string{"-y", "mcp-github", "--token=${secret:GITHUB_TOKEN}"},
		Env:       map[string]string{"GITHUB_TOKEN": "${secret:GITHUB_TOKEN}"},
		Targets:   map[string]bool{HarnessGemini: true},
	})
	if err != nil {
		t.Fatalf("CreateUpsertPlan(missing secret) error = %v", err)
	}
	if missingPlan.CanApply || len(missingPlan.Conflicts) == 0 || missingPlan.Conflicts[0].Code != "missing_secret_ref" {
		t.Fatalf("expected missing_secret_ref blocking conflict, got canApply=%v conflicts=%+v", missingPlan.CanApply, missingPlan.Conflicts)
	}

	// 3. Put secret into 0600 local vault
	const secretPlain = "ghp_super_secret_vault_value_987654321"
	meta, err := svc.PutSecret(context.Background(), "GITHUB_TOKEN", PutMCPSecretRequest{
		Value:       secretPlain,
		Description: "GitHub MCP token",
	})
	if err != nil {
		t.Fatalf("PutSecret() error = %v", err)
	}
	if meta.Name != "GITHUB_TOKEN" || meta.Description != "GitHub MCP token" {
		t.Fatalf("meta = %+v", meta)
	}

	// Verify directory 0700 and file 0600 permissions
	vaultPath := svc.secretVaultPath()
	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(filepath.Dir(vaultPath))
		if err != nil {
			t.Fatal(err)
		}
		if dirInfo.Mode().Perm() != 0o700 {
			t.Fatalf("vault dir perm = %04o, want 0700", dirInfo.Mode().Perm())
		}
		fileInfo, err := os.Stat(vaultPath)
		if err != nil {
			t.Fatal(err)
		}
		if fileInfo.Mode().Perm() != 0o600 {
			t.Fatalf("vault file perm = %04o, want 0600", fileInfo.Mode().Perm())
		}
	}

	// Verify ListSecrets NEVER returns plaintext value
	listed, err := svc.ListSecrets(context.Background())
	if err != nil {
		t.Fatalf("ListSecrets() error = %v", err)
	}
	listJSON, _ := json.Marshal(listed)
	if strings.Contains(string(listJSON), secretPlain) {
		t.Fatalf("plaintext secret leaked in ListSecrets JSON: %s", string(listJSON))
	}
	if !listed.PermissionsOK || len(listed.Secrets) != 1 || listed.Secrets[0].Name != "GITHUB_TOKEN" {
		t.Fatalf("listed = %+v", listed)
	}

	// 4. Upsert Plan referencing ${secret:GITHUB_TOKEN} -> Plan & Diff contain ZERO plaintext!
	plan, err := svc.CreateUpsertPlan(context.Background(), UpsertServerRequest{
		Name:      "github",
		Transport: "stdio",
		Command:   "npx",
		Args:      []string{"-y", "mcp-github", "--token=${secret:GITHUB_TOKEN}"},
		Env:       map[string]string{"GITHUB_TOKEN": "${secret:GITHUB_TOKEN}"},
		Targets:   map[string]bool{HarnessGemini: true, HarnessCodex: true},
	})
	if err != nil {
		t.Fatalf("CreateUpsertPlan() error = %v", err)
	}
	if !plan.CanApply {
		t.Fatalf("expected plan.CanApply=true, conflicts=%+v", plan.Conflicts)
	}
	planJSON, _ := json.Marshal(plan)
	if strings.Contains(string(planJSON), secretPlain) {
		t.Fatalf("plaintext secret leaked in Plan JSON: %s", string(planJSON))
	}

	// 5. Apply projects resolved value to Gemini & Codex while keeping placeholder in mcp_registry.json
	res, err := svc.ApplyPlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if res.Operation.Status != domain.OperationStatusSucceeded {
		t.Fatalf("operation = %+v", res.Operation)
	}

	regBytes, _ := os.ReadFile(svc.registryFilePath())
	if strings.Contains(string(regBytes), secretPlain) {
		t.Fatalf("plaintext secret must NOT be stored in mcp_registry.json:\n%s", string(regBytes))
	}
	if !strings.Contains(string(regBytes), "${secret:GITHUB_TOKEN}") {
		t.Fatalf("expected placeholder preserved in mcp_registry.json:\n%s", string(regBytes))
	}

	geminiBytes, _ := os.ReadFile(HarnessConfigPath(home, HarnessGemini))
	codexBytes, _ := os.ReadFile(HarnessConfigPath(home, HarnessCodex))
	if !strings.Contains(string(geminiBytes), secretPlain) || !strings.Contains(string(codexBytes), secretPlain) {
		t.Fatalf("expected resolved secret injected into host configs; gemini=%s codex=%s", string(geminiBytes), string(codexBytes))
	}

	// 6. Rescan recognizes resolved host configs as SYNCED (no false drift!) and returns ZERO plaintext
	snapJSON, _ := json.Marshal(res.Snapshot)
	if strings.Contains(string(snapJSON), secretPlain) {
		t.Fatalf("plaintext secret leaked in MCPListResponse: %s", string(snapJSON))
	}
	if len(res.Snapshot.Servers) != 1 || res.Snapshot.Servers[0].ManagementState != ManagementManaged {
		t.Fatalf("expected synced managed server, got %+v", res.Snapshot.Servers)
	}
	if res.Snapshot.Servers[0].HarnessStates[HarnessGemini] != BindingSynced ||
		res.Snapshot.Servers[0].HarnessStates[HarnessCodex] != BindingSynced {
		t.Fatalf("expected synced harness states, got %+v", res.Snapshot.Servers[0].HarnessStates)
	}

	// 7. DeleteSecret while referenced returns 409 ErrSecretInUse listing "github"
	_, err = svc.DeleteSecret(context.Background(), "GITHUB_TOKEN")
	var inUseErr *SecretInUseError
	if !errors.As(err, &inUseErr) || len(inUseErr.ReferencedBy) != 1 || inUseErr.ReferencedBy[0] != "github" {
		t.Fatalf("DeleteSecret(in-use) err = %v, want SecretInUseError referencing github", err)
	}

	// 8. Delete the MCP server, then DeleteSecret succeeds
	delPlan, err := svc.CreateDeletePlan(context.Background(), "github", DeletePlanRequest{Scope: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyPlan(context.Background(), delPlan.ID); err != nil {
		t.Fatal(err)
	}
	delRes, err := svc.DeleteSecret(context.Background(), "GITHUB_TOKEN")
	if err != nil || !delRes.Deleted {
		t.Fatalf("DeleteSecret after unreference: res=%+v err=%v", delRes, err)
	}

	// 9. Insecure permissions (0644) must be rejected
	if runtime.GOOS != "windows" {
		if err := os.Chmod(vaultPath, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.ListSecrets(context.Background()); !errors.Is(err, ErrSecretVaultInsecure) {
			t.Fatalf("ListSecrets(0644) err = %v, want ErrSecretVaultInsecure", err)
		}
	}
}
