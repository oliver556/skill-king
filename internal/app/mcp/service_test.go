// TC-018, TC-019: MCP Server 6 端统一纳管、全链路脱敏、外部只读锁、Canonical 主库存与 Plan/Apply/回滚单测
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/store"
)

func TestMCPDetectsBrokenPathAndFixesIt(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	agyPath := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if err := os.MkdirAll(filepath.Dir(agyPath), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `{"mcpServers":{"codegraph":{"command":"/nonexistent/_npx/codegraph","args":["serve","--mcp"],"env":{"API_TOKEN":"secret"}}}}`
	if err := os.WriteFile(agyPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) {
		if name == "codegraph" {
			return "/usr/local/bin/codegraph", nil
		}
		return "", os.ErrNotExist
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 || list.Servers[0].Health != "broken_path" {
		t.Fatalf("servers = %#v", list.Servers)
	}
	if list.Servers[0].MaskedEnv["API_TOKEN"] != RedactedMask {
		t.Fatalf("env not masked: %#v", list.Servers[0].MaskedEnv)
	}

	fixed, err := svc.FixIssue(context.Background(), "codegraph", "antigravity")
	if err != nil {
		t.Fatal(err)
	}
	if len(fixed.Servers) != 1 || fixed.Servers[0].Health != "healthy" || fixed.Servers[0].Command != "codegraph" {
		t.Fatalf("fixed = %#v", fixed.Servers)
	}
}

func TestMCPAdoptFromCodexAndProjectAcrossFiveOtherHarnesses(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	// Seed Codex config.toml with user comments + rea server
	codexPath := HarnessConfigPath(home, HarnessCodex)
	if err := os.MkdirAll(filepath.Dir(codexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	codexSeed := `# Keep my Codex comment!
model = "gpt-5.4"

[mcp_servers.rea]
command = "npx"
args = ["-y", "reverse-engineer-anything-mcp", "--api-key", "secret_rea_key_123"]
`
	if err := os.WriteFile(codexPath, []byte(codexSeed), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed Claude ~/.claude.json with projects that MUST be preserved
	claudePath := HarnessConfigPath(home, HarnessClaude)
	if err := os.WriteFile(claudePath, []byte(`{"projects":{"/work/app":{"trust":true}},"mcpServers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed Gemini ~/.gemini/settings.json with theme & hooks that MUST be preserved
	geminiPath := HarnessConfigPath(home, HarnessGemini)
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(geminiPath, []byte(`{"theme":"Dark","hooks":{"BeforeTool":[]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }

	// 1. Scan shows rea as observed on codex only, with redacted args (zero plaintext token!)
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 || list.Servers[0].ManagementState != ManagementObserved {
		t.Fatalf("list = %+v", list)
	}
	if strings.Contains(strings.Join(list.Servers[0].Args, " "), "secret_rea_key_123") {
		t.Fatalf("secret leaked in List args: %v", list.Servers[0].Args)
	}
	if list.Servers[0].RedactionSummary == nil || list.Servers[0].RedactionSummary.ArgCount != 1 {
		t.Fatalf("redactionSummary = %+v", list.Servers[0].RedactionSummary)
	}

	// 2. Adopt rea from Codex and project to Antigravity, Claude, Cursor, Gemini in one Plan/Apply!
	plan, err := svc.CreateAdoptPlan(context.Background(), "rea", AdoptPlanRequest{
		SourceHarness: HarnessCodex,
		BindTargets:   []string{HarnessAntigravity, HarnessClaude, HarnessCursor, HarnessGemini},
	})
	if err != nil {
		t.Fatalf("CreateAdoptPlan() error = %v", err)
	}
	if !plan.CanApply || plan.Kind != domain.PlanKindMCPAdopt {
		t.Fatalf("plan = %+v", plan)
	}
	// Plan diffs MUST NOT leak secret_rea_key_123!
	for _, fd := range plan.MCP.FileDiffs {
		if strings.Contains(fd.UnifiedDiff, "secret_rea_key_123") {
			t.Fatalf("secret leaked in plan diff for %s:\n%s", fd.Path, fd.UnifiedDiff)
		}
	}

	res, err := svc.ApplyPlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if res.Operation.Status != domain.OperationStatusSucceeded || res.Operation.MCPServerID != "rea" {
		t.Fatalf("operation = %+v", res.Operation)
	}

	// 3. Verify all 5 harnesses are synced & managed, unrelated fields preserved, and registry is 0600
	if len(res.Snapshot.Servers) != 1 || res.Snapshot.Servers[0].ManagementState != ManagementManaged {
		t.Fatalf("snapshot = %+v", res.Snapshot)
	}
	for _, h := range []string{HarnessCodex, HarnessAntigravity, HarnessClaude, HarnessCursor, HarnessGemini} {
		if !res.Snapshot.Servers[0].Bindings[h] || res.Snapshot.Servers[0].HarnessStates[h] != BindingSynced {
			t.Fatalf("harness %s binding=%v state=%s", h, res.Snapshot.Servers[0].Bindings[h], res.Snapshot.Servers[0].HarnessStates[h])
		}
	}

	// Verify Claude preserved projects
	claudeRaw, _ := os.ReadFile(claudePath)
	var claudeDoc map[string]any
	_ = json.Unmarshal(claudeRaw, &claudeDoc)
	if claudeDoc["projects"] == nil {
		t.Fatalf("claude projects lost: %s", string(claudeRaw))
	}

	// Verify Gemini preserved theme & hooks
	geminiRaw, _ := os.ReadFile(geminiPath)
	var geminiDoc map[string]any
	_ = json.Unmarshal(geminiRaw, &geminiDoc)
	if geminiDoc["theme"] != "Dark" || geminiDoc["hooks"] == nil {
		t.Fatalf("gemini unrelated fields lost: %s", string(geminiRaw))
	}

	// Verify Codex comment preserved
	codexRaw, _ := os.ReadFile(codexPath)
	if !strings.Contains(string(codexRaw), "# Keep my Codex comment!") {
		t.Fatalf("codex comment lost: %s", string(codexRaw))
	}

	// Verify mcp_registry.json mode is 0600
	info, err := os.Stat(svc.registryFilePath())
	if err != nil {
		t.Fatalf("stat registry: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("registry perm = %o, want 0600", info.Mode().Perm())
	}

	// 4. Unbind all harnesses -> state becomes disabled while keeping canonical registry
	unbindPlan, err := svc.CreateUnbindPlan(context.Background(), "rea", UnbindPlanRequest{
		Harnesses: []string{HarnessCodex, HarnessAntigravity, HarnessClaude, HarnessCursor, HarnessGemini},
	})
	if err != nil {
		t.Fatalf("CreateUnbindPlan error = %v", err)
	}
	unbindRes, err := svc.ApplyPlan(context.Background(), unbindPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(unbind) error = %v", err)
	}
	if len(unbindRes.Snapshot.Servers) != 1 || unbindRes.Snapshot.Servers[0].ManagementState != ManagementDisabled {
		t.Fatalf("expected disabled state after unbinding all harnesses, got %+v", unbindRes.Snapshot.Servers)
	}

	// 5. Re-bind to Gemini -> back to managed
	bindPlan, err := svc.CreateBindPlan(context.Background(), "rea", BindPlanRequest{Harnesses: []string{HarnessGemini}})
	if err != nil {
		t.Fatalf("CreateBindPlan error = %v", err)
	}
	bindRes, err := svc.ApplyPlan(context.Background(), bindPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(bind) error = %v", err)
	}
	if bindRes.Snapshot.Servers[0].ManagementState != ManagementManaged || !bindRes.Snapshot.Servers[0].Bindings[HarnessGemini] {
		t.Fatalf("expected managed on gemini, got %+v", bindRes.Snapshot.Servers[0])
	}
}

func TestMCPMultiHarnessConflictRequiresExplicitSourceAndSyncResolvesDrift(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	// Same server "shared-mcp" with different args in Cursor vs Gemini
	cursorPath := HarnessConfigPath(home, HarnessCursor)
	geminiPath := HarnessConfigPath(home, HarnessGemini)
	_ = os.MkdirAll(filepath.Dir(cursorPath), 0o755)
	_ = os.MkdirAll(filepath.Dir(geminiPath), 0o755)
	_ = os.WriteFile(cursorPath, []byte(`{"mcpServers":{"shared-mcp":{"command":"node","args":["v1.js"]}}}`), 0o600)
	_ = os.WriteFile(geminiPath, []byte(`{"mcpServers":{"shared-mcp":{"command":"node","args":["v2.js"]}}}`), 0o600)

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }

	// 1. Scan reports drifted status with variants on both harnesses
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 || list.Servers[0].ManagementState != ManagementDrifted || list.Servers[0].Health != HealthDrift {
		t.Fatalf("expected drifted server, got %+v", list.Servers)
	}

	// 2. Adopt without sourceHarness MUST return ErrAdoptConflict (never silent overwrite!)
	if _, err := svc.CreateAdoptPlan(context.Background(), "shared-mcp", AdoptPlanRequest{}); !errors.Is(err, ErrAdoptConflict) {
		t.Fatalf("CreateAdoptPlan(no source) error = %v, want ErrAdoptConflict", err)
	}

	// 3. Adopt selecting cursor as source without aligning gemini -> gemini remains drifted
	adoptPlan, err := svc.CreateAdoptPlan(context.Background(), "shared-mcp", AdoptPlanRequest{
		SourceHarness:       HarnessCursor,
		AlignOtherHarnesses: false,
	})
	if err != nil {
		t.Fatalf("CreateAdoptPlan(cursor) error = %v", err)
	}
	adoptRes, err := svc.ApplyPlan(context.Background(), adoptPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(adopt) error = %v", err)
	}
	if adoptRes.Snapshot.Servers[0].HarnessStates[HarnessCursor] != BindingSynced ||
		adoptRes.Snapshot.Servers[0].HarnessStates[HarnessGemini] != BindingDrifted {
		t.Fatalf("harnessStates = %+v", adoptRes.Snapshot.Servers[0].HarnessStates)
	}

	// 4. Sync push_canonical aligns gemini to cursor's canonical v1.js
	syncPlan, err := svc.CreateSyncPlan(context.Background(), "shared-mcp", SyncPlanRequest{
		Direction:       "push_canonical",
		TargetHarnesses: []string{HarnessGemini},
	})
	if err != nil {
		t.Fatalf("CreateSyncPlan(push) error = %v", err)
	}
	syncRes, err := svc.ApplyPlan(context.Background(), syncPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(sync) error = %v", err)
	}
	if syncRes.Snapshot.Servers[0].ManagementState != ManagementManaged || syncRes.Snapshot.Servers[0].Health != HealthHealthy {
		t.Fatalf("expected healthy managed after sync, got %+v", syncRes.Snapshot.Servers[0])
	}
}

func TestMCPExternalReadonlyBlocksAllMutationsAndRedactsServerToken(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	agyPath := HarnessConfigPath(home, HarnessAntigravity)
	_ = os.MkdirAll(filepath.Dir(agyPath), 0o755)
	cfg := `{
  "mcpServers": {
    "Dimo-superagent-mcp": {
      "command": "/Applications/Dimo.app/Contents/Resources/mcp-bridge",
      "args": ["--parent-pid", "98765", "--port", "53122", "--server-token", "dimo_top_secret_abc999"]
    }
  }
}`
	_ = os.WriteFile(agyPath, []byte(cfg), 0o600)

	svc := NewService(home, data)
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Servers) != 1 {
		t.Fatalf("len(servers) = %d", len(list.Servers))
	}
	dimo := list.Servers[0]
	if dimo.ManagementState != ManagementExternalReadonly || dimo.OwnershipClass != OwnershipExternalEphemeral {
		t.Fatalf("dimo = %+v", dimo)
	}
	if strings.Contains(strings.Join(dimo.Args, " "), "dimo_top_secret_abc999") {
		t.Fatalf("Dimo --server-token leaked: %v", dimo.Args)
	}

	// All write operations MUST be rejected with ErrExternalReadonly
	if _, err := svc.CreateAdoptPlan(context.Background(), "Dimo-superagent-mcp", AdoptPlanRequest{}); !errors.Is(err, ErrExternalReadonly) {
		t.Fatalf("Adopt error = %v, want ErrExternalReadonly", err)
	}
	if _, err := svc.CreateBindPlan(context.Background(), "Dimo-superagent-mcp", BindPlanRequest{Harnesses: []string{HarnessCodex}}); !errors.Is(err, ErrExternalReadonly) {
		t.Fatalf("Bind error = %v, want ErrExternalReadonly", err)
	}
	if _, err := svc.CreateDeletePlan(context.Background(), "Dimo-superagent-mcp", DeletePlanRequest{}); !errors.Is(err, ErrExternalReadonly) {
		t.Fatalf("DeletePlan error = %v, want ErrExternalReadonly", err)
	}
	if _, err := svc.DeleteServer(context.Background(), "Dimo-superagent-mcp", false); !errors.Is(err, ErrExternalReadonly) {
		t.Fatalf("DeleteServer error = %v, want ErrExternalReadonly", err)
	}
}

func TestMCPForbidsSkipBackupAndBlocksStaleExternalEditAndExpiry(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	cursorPath := HarnessConfigPath(home, HarnessCursor)
	_ = os.MkdirAll(filepath.Dir(cursorPath), 0o755)
	_ = os.WriteFile(cursorPath, []byte(`{"mcpServers":{"demo":{"command":"npx","args":["demo"]}}}`), 0o600)

	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	svc := NewServiceWithOptions(ServiceOptions{
		HomeDir:  home,
		DataDir:  data,
		LookPath: func(name string) (string, error) { return "/usr/local/bin/" + name, nil },
		Now:      func() time.Time { return now },
	})

	// 1. skipBackup=true MUST be rejected with ErrBackupRequired
	if _, err := svc.DeleteServer(context.Background(), "demo", true); !errors.Is(err, ErrBackupRequired) {
		t.Fatalf("DeleteServer(skipBackup=true) error = %v, want ErrBackupRequired", err)
	}

	// 2. External modification between Plan and Apply MUST fail with ErrStaleConfig
	plan, err := svc.CreateDeletePlan(context.Background(), "demo", DeletePlanRequest{Scope: "all"})
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(cursorPath, []byte(`{"mcpServers":{"demo":{"command":"npx","args":["changed-externally"]}}}`), 0o600)
	if _, err := svc.ApplyPlan(context.Background(), plan.ID); !errors.Is(err, ErrStaleConfig) {
		t.Fatalf("ApplyPlan after external edit error = %v, want ErrStaleConfig", err)
	}

	// 3. Expired Plan MUST fail with ErrPlanExpired
	plan2, err := svc.CreateAdoptPlan(context.Background(), "demo", AdoptPlanRequest{})
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(20 * time.Minute)
	if _, err := svc.ApplyPlan(context.Background(), plan2.ID); !errors.Is(err, ErrPlanExpired) {
		t.Fatalf("ApplyPlan after expiry error = %v, want ErrPlanExpired", err)
	}

	// 4. Concurrent apply lock MUST return store.ErrApplyLocked
	now = now.Add(-19 * time.Minute)
	plan3, err := svc.CreateAdoptPlan(context.Background(), "demo", AdoptPlanRequest{})
	if err != nil {
		t.Fatal(err)
	}
	release, err := svc.applyLock.Acquire("other-op")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := svc.ApplyPlan(context.Background(), plan3.ID); !errors.Is(err, store.ErrApplyLocked) {
		t.Fatalf("ApplyPlan while locked error = %v, want ErrApplyLocked", err)
	}
}

func TestMCPUnadoptedDriftedCodexAntigravityAdoptAlignAndBind(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()

	codexPath := HarnessConfigPath(home, HarnessCodex)
	agyPath := HarnessConfigPath(home, HarnessAntigravity)
	_ = os.MkdirAll(filepath.Dir(codexPath), 0o755)
	_ = os.MkdirAll(filepath.Dir(agyPath), 0o755)

	_ = os.WriteFile(codexPath, []byte(`
[mcp_servers.rea]
command = "npx"
args = ["-y", "rea-mcp@1.0"]
`), 0o600)
	_ = os.WriteFile(agyPath, []byte(`{
  "mcpServers": {
    "rea": {
      "command": "npx",
      "args": ["-y", "rea-mcp@2.0"]
    }
  }
}`), 0o600)

	svc := NewService(home, data)
	svc.look = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }

	// 1. Before adoption: managementState=drifted, adopted=false, harnessStates=unmanaged
	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list.Servers) != 1 {
		t.Fatalf("len(servers) = %d, want 1", len(list.Servers))
	}
	rea := list.Servers[0]
	if rea.ManagementState != ManagementDrifted {
		t.Fatalf("managementState = %q, want %q", rea.ManagementState, ManagementDrifted)
	}
	if rea.Adopted {
		t.Fatalf("expected Adopted=false for unadopted drifted MCP, got true")
	}
	if rea.HarnessStates[HarnessCodex] != BindingUnmanaged || rea.HarnessStates[HarnessAntigravity] != BindingUnmanaged {
		t.Fatalf("harnessStates = %+v, want unmanaged on both", rea.HarnessStates)
	}

	// 2. Bind and Sync MUST fail with ErrNotManaged before adoption
	if _, err := svc.CreateBindPlan(context.Background(), "rea", BindPlanRequest{Harnesses: []string{HarnessGemini}}); !errors.Is(err, ErrNotManaged) {
		t.Fatalf("CreateBindPlan() error = %v, want ErrNotManaged", err)
	}
	if _, err := svc.CreateSyncPlan(context.Background(), "rea", SyncPlanRequest{Direction: "push_canonical", TargetHarnesses: []string{HarnessCodex}}); !errors.Is(err, ErrNotManaged) {
		t.Fatalf("CreateSyncPlan() error = %v, want ErrNotManaged", err)
	}

	// 3. Adopt without sourceHarness returns ErrAdoptConflict
	if _, err := svc.CreateAdoptPlan(context.Background(), "rea", AdoptPlanRequest{}); !errors.Is(err, ErrAdoptConflict) {
		t.Fatalf("CreateAdoptPlan(empty source) error = %v, want ErrAdoptConflict", err)
	}

	// 4. Adopt with explicit sourceHarness=antigravity and alignOtherHarnesses=true succeeds
	adoptPlan, err := svc.CreateAdoptPlan(context.Background(), "rea", AdoptPlanRequest{
		SourceHarness:       HarnessAntigravity,
		AlignOtherHarnesses: true,
	})
	if err != nil {
		t.Fatalf("CreateAdoptPlan(source=antigravity) error = %v", err)
	}
	if !adoptPlan.CanApply {
		t.Fatalf("expected adoptPlan.CanApply=true, conflicts=%+v", adoptPlan.Conflicts)
	}
	adoptRes, err := svc.ApplyPlan(context.Background(), adoptPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(adopt) error = %v", err)
	}
	if len(adoptRes.Snapshot.Servers) != 1 {
		t.Fatalf("len(servers) after adopt = %d", len(adoptRes.Snapshot.Servers))
	}
	adoptedRea := adoptRes.Snapshot.Servers[0]
	if !adoptedRea.Adopted {
		t.Fatalf("expected Adopted=true after adopt")
	}
	if adoptedRea.ManagementState != ManagementManaged || adoptedRea.Health != HealthHealthy {
		t.Fatalf("expected healthy managed after adopt+align, got state=%q health=%q", adoptedRea.ManagementState, adoptedRea.Health)
	}
	if adoptedRea.HarnessStates[HarnessCodex] != BindingSynced || adoptedRea.HarnessStates[HarnessAntigravity] != BindingSynced {
		t.Fatalf("harnessStates after adopt+align = %+v", adoptedRea.HarnessStates)
	}

	// Verify Codex config.toml was aligned to rea-mcp@2.0
	codexRaw, err := os.ReadFile(codexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(codexRaw), "rea-mcp@2.0") {
		t.Fatalf("codex config.toml not aligned to antigravity source: %s", string(codexRaw))
	}

	// 5. Subsequent bind to Gemini succeeds cleanly
	bindPlan, err := svc.CreateBindPlan(context.Background(), "rea", BindPlanRequest{Harnesses: []string{HarnessGemini}})
	if err != nil {
		t.Fatalf("CreateBindPlan(gemini) after adopt error = %v", err)
	}
	bindRes, err := svc.ApplyPlan(context.Background(), bindPlan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan(bind gemini) error = %v", err)
	}
	if bindRes.Snapshot.Servers[0].HarnessStates[HarnessGemini] != BindingSynced {
		t.Fatalf("expected gemini synced after bind, got %+v", bindRes.Snapshot.Servers[0].HarnessStates)
	}
}
