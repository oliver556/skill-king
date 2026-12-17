// TC-001: CLI 本地服务启停、单实例复用与回环隔离
package cli

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/httpserver"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
	"github.com/oliver556/skill-king/internal/version"
)

func TestDefaultOptionsUseDedicatedSkillKingPort(t *testing.T) {
	opts := defaultOptions()

	if opts.host != "127.0.0.1" || opts.port != 8001 || !opts.openBrowser {
		t.Fatalf("defaultOptions() = %#v", opts)
	}
}

func TestDoctorCommandReportsResolvedPaths(t *testing.T) {
	t.Setenv("HOME", filepath.Join(t.TempDir(), "home"))
	dataDir := filepath.Join(t.TempDir(), "data")
	frontendDist := filepath.Join(t.TempDir(), "dist")
	t.Setenv("SKILL_KING_DATA_DIR", dataDir)

	output, err := captureStdout(t, func() error {
		return doctorCommand(&options{frontendDist: frontendDist}).Execute()
	})
	if err != nil {
		t.Fatalf("doctor command error = %v", err)
	}

	wantLines := []string{
		"skill-king doctor",
		"version: " + version.Version,
		"data dir: " + dataDir,
		"runtime state: " + filepath.Join(dataDir, "runtime", "runtime.json"),
		"server log: " + filepath.Join(dataDir, "runtime", "server.log"),
		"frontend dist: " + frontendDist,
	}
	for _, line := range wantLines {
		if !strings.Contains(output, line+"\n") {
			t.Errorf("output missing line %q:\n%s", line, output)
		}
	}
}

func TestServeCommandInjectsServiceUsingResolvedPaths(t *testing.T) {
	catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"skills":[]}`))
	}))
	defer catalog.Close()
	t.Setenv("SKILL_KING_SKILLS_SH_BASE_URL", catalog.URL)
	home := filepath.Join(t.TempDir(), "home")
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("HOME", home)
	t.Setenv("SKILL_KING_DATA_DIR", dataDir)
	writeCLITestFile(
		t,
		filepath.Join(home, ".agents", "skills", "fixture", "SKILL.md"),
		"---\nname: fixture\n---\n",
	)
	for _, root := range []string{
		filepath.Join(dataDir, "shared", "skills"),
		filepath.Join(home, ".claude", "skills"),
		filepath.Join(home, ".cursor", "skills"),
	} {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", root, err)
		}
	}

	var captured httpserver.Config
	opts := &options{
		host: "127.0.0.1",
		port: 4321,
		listenAndServe: func(_ context.Context, cfg httpserver.Config) error {
			captured = cfg
			return nil
		},
	}
	if err := serveCommand(opts).Execute(); err != nil {
		t.Fatalf("serve command error = %v", err)
	}
	if captured.SkillService == nil {
		t.Fatal("serve config SkillService = nil")
	}
	if captured.ToolService == nil {
		t.Fatal("serve config ToolService = nil")
	}
	if captured.ApplicationLogs == nil {
		t.Fatal("serve config ApplicationLogs = nil")
	}
	if captured.MarketplaceService == nil {
		t.Fatal("serve config MarketplaceService = nil")
	}
	if captured.PluginService == nil {
		t.Fatal("serve config PluginService = nil")
	}
	snapshot, err := captured.SkillService.List(appskills.ListViewReview)
	if err != nil {
		t.Fatalf("injected service List(review) error = %v", err)
	}
	if len(snapshot.SourceGroups) != 1 ||
		len(snapshot.SourceGroups[0].Skills) != 1 ||
		snapshot.SourceGroups[0].Skills[0].Name != "fixture" {
		t.Fatalf("injected service snapshot = %#v", snapshot.SourceGroups)
	}
}

func TestNewSkillServiceWiresPlanExecutorAndAuditStore(t *testing.T) {
	root := t.TempDir()
	paths := platform.Paths{
		HomeDir:         filepath.Join(root, "home"),
		DataDir:         filepath.Join(root, "data"),
		SharedSkillsDir: filepath.Join(root, "data", "shared", "skills"),
		ManifestDir:     filepath.Join(root, "data", "manifests"),
		PlanDir:         filepath.Join(root, "data", "manifests", "plans"),
		BackupDir:       filepath.Join(root, "data", "backups"),
		DatabaseFile:    filepath.Join(root, "data", "skill-king.db"),
	}

	service, closeService, err := newSkillService(paths)
	if err != nil {
		t.Fatalf("newSkillService() error = %v", err)
	}
	t.Cleanup(func() { _ = closeService() })

	page, err := service.ListOperations(context.Background(), appskills.OperationQuery{})
	if err != nil {
		t.Fatalf("ListOperations() error = %v", err)
	}
	if len(page.Operations) != 0 {
		t.Fatalf("operations = %#v, want empty", page.Operations)
	}
	if _, err := service.ApplyPlan(context.Background(), "missing"); !errors.Is(err, store.ErrPlanNotFound) {
		t.Fatalf("ApplyPlan(missing) error = %v, want ErrPlanNotFound", err)
	}
}

func TestApplyAllowedRootsIncludesSkillSnapshots(t *testing.T) {
	root := t.TempDir()
	paths := platform.Paths{
		HomeDir:           filepath.Join(root, "home"),
		SharedSkillsDir:   filepath.Join(root, "data", "shared", "skills"),
		ManifestDir:       filepath.Join(root, "data", "manifests"),
		SkillSnapshotsDir: filepath.Join(root, "data", "snapshots", "skills"),
	}

	roots := applyAllowedRoots(paths, nil, harness.NewRegistry())
	for _, allowed := range roots {
		if filepath.Clean(allowed) == filepath.Clean(paths.SkillSnapshotsDir) {
			return
		}
	}
	t.Fatalf("applyAllowedRoots() = %q, missing SkillSnapshotsDir", roots)
}

func TestNewSkillServiceRejectsNewRepoBinding(t *testing.T) {
	root := t.TempDir()
	paths := platform.Paths{
		HomeDir:                filepath.Join(root, "home"),
		DataDir:                filepath.Join(root, "data"),
		SharedSkillsDir:        filepath.Join(root, "data", "shared", "skills"),
		PluginPackagesDir:      filepath.Join(root, "data", "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(root, "data", "plugins", "installations"),
		ManifestDir:            filepath.Join(root, "data", "manifests"),
		PlanDir:                filepath.Join(root, "data", "manifests", "plans"),
		BackupDir:              filepath.Join(root, "data", "backups"),
		DatabaseFile:           filepath.Join(root, "data", "skill-king.db"),
	}
	canonicalPath := filepath.Join(paths.SharedSkillsDir, "reviewer")
	writeCLITestFile(t, filepath.Join(canonicalPath, "SKILL.md"), "---\nname: reviewer\n---\n")
	contentHash := appskills.ParseSkillDirectory(canonicalPath).ContentHash
	if err := store.SaveAssetManifest(filepath.Join(paths.ManifestDir, "assets.json"), store.AssetManifest{
		SchemaVersion: store.AssetManifestSchemaVersion,
		Skills: []store.ManagedSkill{{
			ID:            "reviewer-id",
			Name:          "reviewer",
			CanonicalPath: canonicalPath,
			ContentHash:   contentHash,
		}},
		Bindings: []store.ManagedBinding{},
	}); err != nil {
		t.Fatalf("SaveAssetManifest() error = %v", err)
	}

	project := platform.ProjectContext{RepoRoot: filepath.Join(root, "repo"), CWD: filepath.Join(root, "repo")}
	service, closeService, err := newSkillService(paths)
	if err != nil {
		t.Fatalf("newSkillService() error = %v", err)
	}
	t.Cleanup(func() { _ = closeService() })

	snapshot, err := service.Scan(nil)
	if err != nil {
		t.Fatalf("Scan(nil) error = %v", err)
	}
	var asset domain.SkillAsset
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			if skill.ID == "reviewer-id" {
				asset = skill
			}
		}
	}
	if asset.ID == "" {
		t.Fatalf("snapshot missing managed skill: %#v", snapshot.SourceGroups)
	}
	_, err = service.CreatePlan(appskills.PlanRequest{
		Kind:                domain.PlanKindBind,
		SkillID:             asset.ID,
		Harness:             domain.HarnessCodex,
		Scope:               domain.ScopeRepo,
		Project:             &project,
		ExpectedContentHash: asset.ContentHash,
	})
	if !errors.Is(err, appskills.ErrInvalidBindingRequest) {
		t.Fatalf("CreatePlan(repo bind) error = %v, want ErrInvalidBindingRequest", err)
	}
}

func captureStdout(t *testing.T, run func() error) (string, error) {
	t.Helper()
	output, err := os.CreateTemp(t.TempDir(), "stdout-*")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	oldStdout := os.Stdout
	os.Stdout = output
	defer func() {
		os.Stdout = oldStdout
		_ = output.Close()
	}()

	runErr := run()
	os.Stdout = oldStdout
	if err := output.Close(); err != nil {
		t.Fatalf("close captured stdout: %v", err)
	}
	data, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return string(data), runErr
}

func writeCLITestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}
