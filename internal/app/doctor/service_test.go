// TC-004: Doctor 环境/路径/权限诊断与脱敏报告
package doctor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appsettings "github.com/oliver556/skill-king/internal/app/settings"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/platform"
)

func makeDoctorPaths(t *testing.T) platform.Paths {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	return platform.Paths{
		HomeDir:                home,
		DataDir:                data,
		SharedSkillsDir:        filepath.Join(data, "shared", "skills"),
		PluginPackagesDir:      filepath.Join(data, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(data, "plugins", "installations"),
		ManifestDir:            filepath.Join(data, "manifests"),
		PlanDir:                filepath.Join(data, "manifests", "plans"),
		BackupDir:              filepath.Join(data, "backups"),
		MarketplaceCacheDir:    filepath.Join(data, "cache", "marketplace"),
		DatabaseFile:           filepath.Join(data, "skill-king.db"),
		RuntimeFile:            filepath.Join(data, "runtime", "runtime.json"),
		LogFile:                filepath.Join(data, "runtime", "server.log"),
	}
}

func TestDoctorHealthyAndUnwritableDiagnostics(t *testing.T) {
	paths := makeDoctorPaths(t)

	// Create all storage directories and files cleanly.
	for _, dir := range []string{
		paths.SharedSkillsDir,
		paths.PluginPackagesDir,
		paths.ManifestDir,
		paths.BackupDir,
		paths.MarketplaceCacheDir,
		filepath.Dir(paths.LogFile),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{paths.DatabaseFile, paths.LogFile} {
		if err := os.WriteFile(file, []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Codex skills dir: healthy & writable.
	codexDir := filepath.Join(paths.HomeDir, ".agents", "skills")
	if err := os.MkdirAll(codexDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Claude skills dir: exists but read-only -> must report error + remediation!
	claudeDir := filepath.Join(paths.HomeDir, ".claude", "skills")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(claudeDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(claudeDir, 0o755) })

	// Cursor config dir exists, but skills dir missing -> warning with mkdir remediation.
	if err := os.MkdirAll(filepath.Join(paths.HomeDir, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Disable OpenClaw via settings service.
	settingsSvc, err := appsettings.NewService(appsettings.Options{Paths: paths})
	if err != nil {
		t.Fatal(err)
	}
	disabled := false
	if _, err := settingsSvc.Update(context.Background(), appsettings.UpdateRequest{
		Harnesses: []appsettings.HarnessSettingPatch{
			{ID: domain.HarnessOpenClaw, Enabled: &disabled},
		},
	}); err != nil {
		t.Fatal(err)
	}

	svc := NewService(Options{
		Paths:           paths,
		HarnessSettings: settingsSvc,
		LookPath:        func(string) (string, error) { return "", errors.New("not found") },
		Now:             func() time.Time { return time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC) },
		Version:         "1.2.3",
	})

	report := svc.Run(context.Background())
	if report.Version != "1.2.3" {
		t.Fatalf("version = %q, want 1.2.3", report.Version)
	}
	if len(report.Harnesses) != 6 {
		t.Fatalf("harnesses = %d, want 6", len(report.Harnesses))
	}
	if len(report.Storage) != 7 {
		t.Fatalf("storage = %d, want 7", len(report.Storage))
	}
	if report.Summary.OverallStatus != StatusError {
		t.Fatalf("overallStatus = %q, want error (summary=%+v)", report.Summary.OverallStatus, report.Summary)
	}
	if report.Summary.Errors != 1 || report.Summary.Warnings != 1 || report.Summary.Disabled != 1 {
		t.Fatalf("unexpected summary: %+v", report.Summary)
	}

	byID := map[domain.HarnessKind]HarnessDiagnostic{}
	for _, h := range report.Harnesses {
		byID[h.ID] = h
	}
	if byID[domain.HarnessCodex].Status != HarnessStatusHealthy || !byID[domain.HarnessCodex].Writable {
		t.Fatalf("codex = %+v, want healthy & writable", byID[domain.HarnessCodex])
	}
	if byID[domain.HarnessClaudeCode].Status != HarnessStatusError || byID[domain.HarnessClaudeCode].Writable {
		t.Fatalf("claude = %+v, want error & unwritable", byID[domain.HarnessClaudeCode])
	}
	if !strings.Contains(byID[domain.HarnessClaudeCode].Remediation, "chmod") {
		t.Fatalf("claude remediation missing chmod: %q", byID[domain.HarnessClaudeCode].Remediation)
	}
	if byID[domain.HarnessCursor].Status != HarnessStatusWarning || !strings.Contains(byID[domain.HarnessCursor].Remediation, "mkdir -p") {
		t.Fatalf("cursor = %+v, want warning with mkdir remediation", byID[domain.HarnessCursor])
	}
	if byID[domain.HarnessOpenClaw].Status != HarnessStatusDisabled {
		t.Fatalf("openclaw = %+v, want disabled", byID[domain.HarnessOpenClaw])
	}
	if byID[domain.HarnessAntigravity].Status != HarnessStatusNotInstalled {
		t.Fatalf("antigravity = %+v, want not_installed", byID[domain.HarnessAntigravity])
	}

	// Sanitized report must redact home directory path.
	if strings.Contains(report.SanitizedReport, paths.HomeDir) {
		t.Fatalf("sanitized report leaked homeDir %q:\n%s", paths.HomeDir, report.SanitizedReport)
	}
}

func TestDoctorUnwritableStorageDirTriggersError(t *testing.T) {
	paths := makeDoctorPaths(t)
	if err := os.MkdirAll(paths.BackupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(paths.BackupDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(paths.BackupDir, 0o755) })

	svc := NewService(Options{
		Paths:    paths,
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	})
	report := svc.Check(context.Background())

	var backup StorageDiagnostic
	for _, st := range report.Storage {
		if st.ID == "backup_dir" {
			backup = st
		}
	}
	if backup.Status != StatusError || backup.Writable {
		t.Fatalf("backup_dir = %+v, want error & not writable", backup)
	}
	if !strings.Contains(backup.Remediation, "chmod") {
		t.Fatalf("backup_dir remediation = %q, want chmod hint", backup.Remediation)
	}
}

func TestDoctorChecksMCPSecretVault0600Permissions(t *testing.T) {
	paths := makeDoctorPaths(t)
	paths.MCPSecretsFile = filepath.Join(paths.DataDir, "secrets", "mcp_secrets.json")
	if err := os.MkdirAll(filepath.Dir(paths.MCPSecretsFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.MCPSecretsFile, []byte(`{"schemaVersion":1,"secrets":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(paths.MCPSecretsFile, 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewService(Options{
		Paths:    paths,
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	})
	report := svc.Check(context.Background())

	var vaultDiag *StorageDiagnostic
	for i := range report.Storage {
		if report.Storage[i].ID == "mcp_secret_vault" {
			vaultDiag = &report.Storage[i]
			break
		}
	}
	if vaultDiag == nil {
		t.Fatal("expected mcp_secret_vault diagnostic in Doctor report")
	}
	if vaultDiag.Status != StatusError || !strings.Contains(vaultDiag.Remediation, "chmod 600") {
		t.Fatalf("vaultDiag = %+v, want error with chmod 600 remediation", vaultDiag)
	}
}
