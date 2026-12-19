package platform

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestResolvePathsUsesConfiguredDataDirectory(t *testing.T) {
	home := t.TempDir()
	dataDir := filepath.Join(t.TempDir(), "skill-king-data")
	frontendDist := filepath.Join(t.TempDir(), "frontend-dist")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SKILL_KING_DATA_DIR", dataDir)

	got, err := ResolvePaths(frontendDist)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	want := Paths{
		HomeDir:                home,
		DataDir:                dataDir,
		SharedSkillsDir:        filepath.Join(dataDir, "shared", "skills"),
		SharedMCPDir:           filepath.Join(dataDir, "shared", "mcp"),
		MCPRegistryFile:        filepath.Join(dataDir, "shared", "mcp", "mcp_registry.json"),
		MCPSecretsFile:         filepath.Join(dataDir, "secrets", "mcp_secrets.json"),
		SkillSnapshotsDir:      filepath.Join(dataDir, "snapshots", "skills"),
		PluginPackagesDir:      filepath.Join(dataDir, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(dataDir, "plugins", "installations"),
		ManifestDir:            filepath.Join(dataDir, "manifests"),
		PlanDir:                filepath.Join(dataDir, "manifests", "plans"),
		BackupDir:              filepath.Join(dataDir, "backups"),
		MarketplaceCacheDir:    filepath.Join(dataDir, "cache", "marketplace"),
		DatabaseFile:           filepath.Join(dataDir, "skill-king.db"),
		RuntimeFile:            filepath.Join(dataDir, "runtime", "runtime.json"),
		LogFile:                filepath.Join(dataDir, "runtime", "server.log"),
		FrontendDist:           frontendDist,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ResolvePaths() = %#v, want %#v", got, want)
	}
}

func TestResolvePathsCleansConfiguredDataDirectory(t *testing.T) {
	root := t.TempDir()
	configured := filepath.Join(root, "nested", "..", "skill-king-data")
	t.Setenv("SKILL_KING_DATA_DIR", configured)

	got, err := ResolvePaths("")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	if want := filepath.Clean(configured); got.DataDir != want {
		t.Fatalf("DataDir = %q, want %q", got.DataDir, want)
	}
}

func TestResolvePathsResolvesExistingConfiguredDataDirectorySymlink(t *testing.T) {
	realDataDir := t.TempDir()
	link := filepath.Join(t.TempDir(), "data-link")
	if err := os.Symlink(realDataDir, link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}
	t.Setenv("SKILL_KING_DATA_DIR", link)

	got, err := ResolvePaths("")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	want, err := filepath.EvalSymlinks(realDataDir)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	if got.DataDir != want {
		t.Fatalf("DataDir = %q, want %q", got.DataDir, want)
	}
}

func TestResolvePathsRejectsRelativeConfiguredDataDirectory(t *testing.T) {
	t.Setenv("SKILL_KING_DATA_DIR", filepath.Join("relative", "data"))

	_, err := ResolvePaths("")
	if err == nil || !strings.Contains(err.Error(), "SKILL_KING_DATA_DIR must be absolute") {
		t.Fatalf("ResolvePaths() error = %v, want absolute path error", err)
	}
}

func TestAppDataDirForLinuxRejectsRelativeXDGDataHome(t *testing.T) {
	t.Setenv("SKILL_KING_DATA_DIR", "")
	t.Setenv("XDG_DATA_HOME", filepath.Join("relative", "xdg"))

	_, err := appDataDirForOS(t.TempDir(), "linux")
	if err == nil || !strings.Contains(err.Error(), "XDG_DATA_HOME must be absolute") {
		t.Fatalf("appDataDirForOS() error = %v, want absolute path error", err)
	}
}

func TestResolvePathsUsesHomeAndDefaultFrontendDist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SKILL_KING_DATA_DIR", "")
	t.Setenv("XDG_DATA_HOME", "")

	got, err := ResolvePaths("")
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	var dataDir string
	switch runtime.GOOS {
	case "darwin":
		dataDir = filepath.Join(home, "Library", "Application Support", "skill-king")
	case "linux":
		dataDir = filepath.Join(home, ".local", "share", "skill-king")
	default:
		dataDir = filepath.Join(home, ".skill-king")
	}

	if got.DataDir != dataDir {
		t.Errorf("DataDir = %q, want %q", got.DataDir, dataDir)
	}
	if got.HomeDir != home {
		t.Errorf("HomeDir = %q, want %q", got.HomeDir, home)
	}
	if got.SharedSkillsDir != filepath.Join(dataDir, "shared", "skills") {
		t.Errorf("SharedSkillsDir = %q", got.SharedSkillsDir)
	}
	if got.SkillSnapshotsDir != filepath.Join(dataDir, "snapshots", "skills") {
		t.Errorf("SkillSnapshotsDir = %q", got.SkillSnapshotsDir)
	}
	if got.PluginPackagesDir != filepath.Join(dataDir, "plugins", "packages") {
		t.Errorf("PluginPackagesDir = %q", got.PluginPackagesDir)
	}
	if got.PluginInstallationsDir != filepath.Join(dataDir, "plugins", "installations") {
		t.Errorf("PluginInstallationsDir = %q", got.PluginInstallationsDir)
	}
	if got.ManifestDir != filepath.Join(dataDir, "manifests") {
		t.Errorf("ManifestDir = %q", got.ManifestDir)
	}
	if got.PlanDir != filepath.Join(dataDir, "manifests", "plans") {
		t.Errorf("PlanDir = %q", got.PlanDir)
	}
	if got.BackupDir != filepath.Join(dataDir, "backups") {
		t.Errorf("BackupDir = %q", got.BackupDir)
	}
	if got.MarketplaceCacheDir != filepath.Join(dataDir, "cache", "marketplace") {
		t.Errorf("MarketplaceCacheDir = %q", got.MarketplaceCacheDir)
	}
	if got.DatabaseFile != filepath.Join(dataDir, "skill-king.db") {
		t.Errorf("DatabaseFile = %q", got.DatabaseFile)
	}
	if got.RuntimeFile != filepath.Join(dataDir, "runtime", "runtime.json") {
		t.Errorf("RuntimeFile = %q", got.RuntimeFile)
	}
	if got.LogFile != filepath.Join(dataDir, "runtime", "server.log") {
		t.Errorf("LogFile = %q", got.LogFile)
	}
	if got.FrontendDist != filepath.Join("frontend", "dist") {
		t.Errorf("FrontendDist = %q, want default frontend dist", got.FrontendDist)
	}
}

func TestNewProjectContextValidatesAndResolvesDirectories(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "services", "api")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	linkParent := t.TempDir()
	rootLink := filepath.Join(linkParent, "repo-link")
	if err := os.Symlink(root, rootLink); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	got, err := NewProjectContext(rootLink, filepath.Join(rootLink, "services", "api"))
	if err != nil {
		t.Fatalf("NewProjectContext() error = %v", err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	resolvedCWD, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		t.Fatalf("EvalSymlinks() error = %v", err)
	}
	if got.RepoRoot != resolvedRoot {
		t.Errorf("RepoRoot = %q, want %q", got.RepoRoot, resolvedRoot)
	}
	if got.CWD != resolvedCWD {
		t.Errorf("CWD = %q, want %q", got.CWD, resolvedCWD)
	}
}

func TestNewProjectContextRejectsInvalidInputs(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "nested")
	if err := os.Mkdir(cwd, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	outside := t.TempDir()

	tests := []struct {
		name     string
		repoRoot string
		cwd      string
	}{
		{name: "relative repo root", repoRoot: ".", cwd: cwd},
		{name: "relative cwd", repoRoot: root, cwd: "nested"},
		{name: "missing repo root", repoRoot: filepath.Join(root, "missing"), cwd: cwd},
		{name: "repo root is a file", repoRoot: file, cwd: cwd},
		{name: "missing cwd", repoRoot: root, cwd: filepath.Join(root, "missing")},
		{name: "cwd is a file", repoRoot: root, cwd: file},
		{name: "cwd outside repo", repoRoot: root, cwd: outside},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewProjectContext(tt.repoRoot, tt.cwd); err == nil {
				t.Fatal("NewProjectContext() error = nil")
			}
		})
	}
}

func TestNewProjectContextRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(root, "outside-link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	_, err := NewProjectContext(root, link)
	if err == nil {
		t.Fatal("NewProjectContext() error = nil")
	}
	if !strings.Contains(err.Error(), "outside repo root") {
		t.Fatalf("NewProjectContext() error = %q", err)
	}
}

func TestMCPAllowedConfigFilesCoversSixHarnesses(t *testing.T) {
	home := t.TempDir()
	files := MCPAllowedConfigFiles(home)
	if len(files) != 6 {
		t.Fatalf("len(MCPAllowedConfigFiles) = %d, want 6: %v", len(files), files)
	}
	want := []string{
		filepath.Join(home, ".codex", "config.toml"),
		filepath.Join(home, ".gemini", "config", "mcp_config.json"),
		filepath.Join(home, ".claude.json"),
		filepath.Join(home, ".cursor", "mcp.json"),
		filepath.Join(home, ".config", "opencode", "opencode.json"),
		filepath.Join(home, ".gemini", "settings.json"),
	}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("MCPAllowedConfigFiles = %v, want %v", files, want)
	}
}
