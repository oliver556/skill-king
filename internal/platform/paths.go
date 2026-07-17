package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Paths struct {
	HomeDir                string
	DataDir                string
	SharedSkillsDir        string
	SkillSnapshotsDir      string
	PluginPackagesDir      string
	PluginInstallationsDir string
	ManifestDir            string
	PlanDir                string
	BackupDir              string
	MarketplaceCacheDir    string
	DatabaseFile           string
	RuntimeFile            string
	LogFile                string
	FrontendDist           string
}

type ProjectContext struct {
	RepoRoot string
	CWD      string
}

func ResolvePaths(frontendDist string) (Paths, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	dataDir, err := appDataDir(homeDir)
	if err != nil {
		return Paths{}, err
	}
	manifestDir := filepath.Join(dataDir, "manifests")
	runtimeDir := filepath.Join(dataDir, "runtime")
	if frontendDist == "" {
		frontendDist = filepath.Join("frontend", "dist")
	}
	return Paths{
		HomeDir:                homeDir,
		DataDir:                dataDir,
		SharedSkillsDir:        filepath.Join(dataDir, "shared", "skills"),
		SkillSnapshotsDir:      filepath.Join(dataDir, "snapshots", "skills"),
		PluginPackagesDir:      filepath.Join(dataDir, "plugins", "packages"),
		PluginInstallationsDir: filepath.Join(dataDir, "plugins", "installations"),
		ManifestDir:            manifestDir,
		PlanDir:                filepath.Join(manifestDir, "plans"),
		BackupDir:              filepath.Join(dataDir, "backups"),
		MarketplaceCacheDir:    filepath.Join(dataDir, "cache", "marketplace"),
		DatabaseFile:           filepath.Join(dataDir, "skill-king.db"),
		RuntimeFile:            filepath.Join(runtimeDir, "runtime.json"),
		LogFile:                filepath.Join(runtimeDir, "server.log"),
		FrontendDist:           frontendDist,
	}, nil
}

func NewProjectContext(repoRoot, cwd string) (ProjectContext, error) {
	resolvedRepoRoot, err := resolveDirectory("repo root", repoRoot)
	if err != nil {
		return ProjectContext{}, err
	}
	resolvedCWD, err := resolveDirectory("cwd", cwd)
	if err != nil {
		return ProjectContext{}, err
	}

	relative, err := filepath.Rel(resolvedRepoRoot, resolvedCWD)
	if err != nil {
		return ProjectContext{}, fmt.Errorf("compare repo root and cwd: %w", err)
	}
	isOutside := relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator))
	if isOutside || filepath.IsAbs(relative) {
		return ProjectContext{}, fmt.Errorf("cwd %q is outside repo root %q", resolvedCWD, resolvedRepoRoot)
	}

	return ProjectContext{RepoRoot: resolvedRepoRoot, CWD: resolvedCWD}, nil
}

func resolveDirectory(name, path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s must be absolute: %q", name, path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("stat %s %q: %w", name, path, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s must be a directory: %q", name, path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve %s %q: %w", name, path, err)
	}
	return filepath.Clean(resolved), nil
}

func appDataDir(home string) (string, error) {
	return appDataDirForOS(home, runtime.GOOS)
}

func appDataDirForOS(home, goos string) (string, error) {
	if override := os.Getenv("SKILL_KING_DATA_DIR"); override != "" {
		return resolveConfiguredDataDir(override)
	}
	switch goos {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "skill-king"), nil
	case "linux":
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			if !filepath.IsAbs(xdg) {
				return "", fmt.Errorf("XDG_DATA_HOME must be absolute: %q", xdg)
			}
			return filepath.Join(filepath.Clean(xdg), "skill-king"), nil
		}
		return filepath.Join(home, ".local", "share", "skill-king"), nil
	default:
		return filepath.Join(home, ".skill-king"), nil
	}
}

func resolveConfiguredDataDir(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("SKILL_KING_DATA_DIR must be absolute: %q", path)
	}
	cleaned := filepath.Clean(path)
	if _, err := os.Lstat(cleaned); errors.Is(err, os.ErrNotExist) {
		return cleaned, nil
	} else if err != nil {
		return "", fmt.Errorf("inspect SKILL_KING_DATA_DIR %q: %w", cleaned, err)
	}

	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return "", fmt.Errorf("resolve SKILL_KING_DATA_DIR %q: %w", cleaned, err)
	}
	return filepath.Clean(resolved), nil
}
