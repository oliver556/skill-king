// REQ-003: 首次诊断与 Doctor 环境/路径/权限检查及脱敏报告
package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	appsettings "github.com/oliver556/skill-king/internal/app/settings"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/version"
)

type Status string

const (
	StatusHealthy Status = "healthy"
	StatusWarning Status = "warning"
	StatusError   Status = "error"
)

type HarnessStatus string

const (
	HarnessStatusHealthy      HarnessStatus = "healthy"
	HarnessStatusWarning      HarnessStatus = "warning"
	HarnessStatusError        HarnessStatus = "error"
	HarnessStatusDisabled     HarnessStatus = "disabled"
	HarnessStatusNotInstalled HarnessStatus = "not_installed"
)

type StorageKind string

const (
	StorageKindDirectory StorageKind = "directory"
	StorageKindFile      StorageKind = "file"
)

type PlatformInfo struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Version     string `json:"version"`
	APIRevision int    `json:"apiRevision"`
	PID         int    `json:"pid"`
}

type Summary struct {
	OverallStatus Status `json:"overallStatus"`
	Total         int    `json:"total"`
	Healthy       int    `json:"healthy"`
	Warnings      int    `json:"warnings"`
	Errors        int    `json:"errors"`
	NotInstalled  int    `json:"notInstalled"`
	Disabled      int    `json:"disabled"`
}

type HarnessDiagnostic struct {
	ID              domain.HarnessKind `json:"id"`
	Label           string             `json:"label"`
	Enabled         bool               `json:"enabled"`
	Installed       bool               `json:"installed"`
	Status          HarnessStatus      `json:"status"`
	AssetPath       string             `json:"assetPath"`
	ConfigPath      string             `json:"configPath"`
	UsingCustomPath bool               `json:"usingCustomPath"`
	Exists          bool               `json:"exists"`
	Readable        bool               `json:"readable"`
	Writable        bool               `json:"writable"`
	Message         string             `json:"message"`
	Remediation     string             `json:"remediation,omitempty"`
}

type StorageDiagnostic struct {
	ID          string      `json:"id"`
	Label       string      `json:"label"`
	Kind        StorageKind `json:"kind"`
	Path        string      `json:"path"`
	Status      Status      `json:"status"`
	Exists      bool        `json:"exists"`
	Readable    bool        `json:"readable"`
	Writable    bool        `json:"writable"`
	Message     string      `json:"message"`
	Remediation string      `json:"remediation,omitempty"`
}

type Report struct {
	CheckedAt       time.Time           `json:"checkedAt"`
	Version         string              `json:"version"`
	Platform        PlatformInfo        `json:"platform"`
	Service         ServiceInfo         `json:"service"`
	Summary         Summary             `json:"summary"`
	Harnesses       []HarnessDiagnostic `json:"harnesses"`
	Storage         []StorageDiagnostic `json:"storage"`
	SanitizedReport string              `json:"sanitizedReport"`
}

type HarnessConfigProvider interface {
	HarnessSettings() []appsettings.HarnessSetting
}

type LookPathFunc func(file string) (string, error)

type Options struct {
	Paths           platform.Paths
	Registry        *harness.Registry
	HarnessSettings HarnessConfigProvider
	LookPath        LookPathFunc
	Now             func() time.Time
	Version         string
	APIRevision     int
	ServiceStatus   string
}

type Service struct {
	mu              sync.RWMutex
	paths           platform.Paths
	registry        harness.Registry
	harnessSettings HarnessConfigProvider
	lookPath        LookPathFunc
	now             func() time.Time
	version         string
	apiRevision     int
	serviceStatus   string
	lastReport      *Report
}

func NewService(opts Options) *Service {
	registry := harness.NewRegistry()
	if opts.Registry != nil {
		registry = *opts.Registry
	}
	lookPath := opts.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	ver := opts.Version
	if ver == "" {
		ver = version.Version
	}
	apiRev := opts.APIRevision
	if apiRev == 0 {
		apiRev = 3
	}
	svcStatus := opts.ServiceStatus
	if svcStatus == "" {
		svcStatus = "running"
	}
	return &Service{
		paths:           opts.Paths,
		registry:        registry,
		harnessSettings: opts.HarnessSettings,
		lookPath:        lookPath,
		now:             now,
		version:         ver,
		apiRevision:     apiRev,
		serviceStatus:   svcStatus,
	}
}

func (s *Service) Check(ctx context.Context) Report {
	return s.Run(ctx)
}

func (s *Service) Run(_ context.Context) Report {
	checkedAt := s.now().UTC()
	harnesses := s.checkHarnesses()
	storage := s.checkStorage()

	summary := Summary{
		OverallStatus: StatusHealthy,
		Total:         len(harnesses) + len(storage),
	}
	for _, h := range harnesses {
		switch h.Status {
		case HarnessStatusHealthy:
			summary.Healthy++
		case HarnessStatusWarning:
			summary.Warnings++
		case HarnessStatusError:
			summary.Errors++
		case HarnessStatusNotInstalled:
			summary.NotInstalled++
		case HarnessStatusDisabled:
			summary.Disabled++
		}
	}
	for _, st := range storage {
		switch st.Status {
		case StatusHealthy:
			summary.Healthy++
		case StatusWarning:
			summary.Warnings++
		case StatusError:
			summary.Errors++
		}
	}
	if summary.Errors > 0 {
		summary.OverallStatus = StatusError
	} else if summary.Warnings > 0 {
		summary.OverallStatus = StatusWarning
	}

	report := Report{
		CheckedAt: checkedAt,
		Version:   s.version,
		Platform: PlatformInfo{
			OS:   runtime.GOOS,
			Arch: runtime.GOARCH,
		},
		Service: ServiceInfo{
			Name:        "skill-king",
			Status:      s.serviceStatus,
			Version:     s.version,
			APIRevision: s.apiRevision,
			PID:         os.Getpid(),
		},
		Summary:   summary,
		Harnesses: harnesses,
		Storage:   storage,
	}
	report.SanitizedReport = buildSanitizedReport(report, s.paths.HomeDir)

	s.mu.Lock()
	copied := report
	s.lastReport = &copied
	s.mu.Unlock()
	return report
}

func (s *Service) checkHarnesses() []HarnessDiagnostic {
	configured := map[domain.HarnessKind]appsettings.HarnessSetting{}
	if s.harnessSettings != nil {
		for _, item := range s.harnessSettings.HarnessSettings() {
			configured[item.ID] = item
		}
	}

	kinds := s.registry.Harnesses()
	results := make([]HarnessDiagnostic, 0, len(kinds))
	for _, kind := range kinds {
		label := appsettings.HarnessLabel(kind)
		defaultAssetPath := appsettings.DefaultHarnessAssetPath(kind, s.paths, s.registry)
		configPath := appsettings.DefaultHarnessConfigPath(kind, s.paths)

		enabled := true
		assetPath := defaultAssetPath
		usingCustom := false
		if cfg, ok := configured[kind]; ok {
			enabled = cfg.Enabled
			if strings.TrimSpace(cfg.CustomPath) != "" {
				assetPath = strings.TrimSpace(cfg.CustomPath)
				usingCustom = true
			}
		}

		diag := s.diagnoseHarness(kind, label, enabled, assetPath, configPath, usingCustom)
		results = append(results, diag)
	}
	return results
}

func (s *Service) diagnoseHarness(
	kind domain.HarnessKind,
	label string,
	enabled bool,
	assetPath string,
	configPath string,
	usingCustom bool,
) HarnessDiagnostic {
	assetProbe := probeDirectory(assetPath)
	configExists := pathExists(configPath)
	binaryInstalled := s.isHarnessBinaryInstalled(kind)
	installed := assetProbe.exists || configExists || binaryInstalled

	diag := HarnessDiagnostic{
		ID:              kind,
		Label:           label,
		Enabled:         enabled,
		Installed:       installed,
		AssetPath:       assetPath,
		ConfigPath:      configPath,
		UsingCustomPath: usingCustom,
		Exists:          assetProbe.exists,
		Readable:        assetProbe.readable,
		Writable:        assetProbe.writable,
	}

	if !enabled {
		diag.Status = HarnessStatusDisabled
		diag.Message = fmt.Sprintf("%s is disabled in Skill King settings", label)
		return diag
	}

	if assetProbe.notDir {
		diag.Status = HarnessStatusError
		diag.Message = fmt.Sprintf("Asset path exists but is not a directory: %s", assetPath)
		diag.Remediation = fmt.Sprintf("Move or remove the non-directory file at %s, or configure a custom directory in Settings.", assetPath)
		return diag
	}

	if assetProbe.exists {
		if !assetProbe.readable {
			diag.Status = HarnessStatusError
			diag.Message = fmt.Sprintf("Asset directory is not readable: %s", assetPath)
			diag.Remediation = fmt.Sprintf("Grant read and write permissions: chmod u+rwX %q", assetPath)
			return diag
		}
		if !assetProbe.writable {
			diag.Status = HarnessStatusError
			diag.Message = fmt.Sprintf("Asset directory is read-only (Apply is blocked): %s", assetPath)
			diag.Remediation = fmt.Sprintf("Grant write permission before applying changes: chmod u+rwX %q", assetPath)
			return diag
		}
		diag.Status = HarnessStatusHealthy
		diag.Message = fmt.Sprintf("%s asset directory is ready and writable", label)
		return diag
	}

	// Asset directory does not exist.
	if usingCustom {
		diag.Status = HarnessStatusError
		diag.Message = fmt.Sprintf("Configured custom path does not exist: %s", assetPath)
		diag.Remediation = fmt.Sprintf("Create the directory with mkdir -p %q or clear the custom path override in Settings.", assetPath)
		return diag
	}

	if installed {
		if !assetProbe.parentWritable {
			diag.Status = HarnessStatusError
			diag.Message = fmt.Sprintf("%s is detected, but parent directory for %s is not writable", label, assetPath)
			diag.Remediation = fmt.Sprintf("Fix parent directory permissions: chmod u+rwX %q", assetProbe.nearestParent)
			return diag
		}
		diag.Status = HarnessStatusWarning
		diag.Message = fmt.Sprintf("%s is detected, but asset directory %s has not been created yet", label, assetPath)
		diag.Remediation = fmt.Sprintf("Create it with: mkdir -p %q (or it will be initialized on first Apply).", assetPath)
		return diag
	}

	diag.Status = HarnessStatusNotInstalled
	diag.Message = fmt.Sprintf("%s is not detected on this machine (optional)", label)
	diag.Remediation = fmt.Sprintf("Skip if unused, install %s from AI Tools, or configure a custom asset directory in Settings.", label)
	return diag
}

func (s *Service) isHarnessBinaryInstalled(kind domain.HarnessKind) bool {
	var candidates []string
	switch kind {
	case domain.HarnessCodex:
		candidates = []string{"codex"}
	case domain.HarnessClaudeCode:
		candidates = []string{"claude"}
	case domain.HarnessCursor:
		candidates = []string{"cursor"}
	case domain.HarnessOpenCode:
		candidates = []string{"opencode"}
	case domain.HarnessOpenClaw:
		candidates = []string{"openclaw"}
	case domain.HarnessAntigravity:
		candidates = []string{"agy", "antigravity"}
	}
	for _, bin := range candidates {
		if _, err := s.lookPath(bin); err == nil {
			return true
		}
	}
	return false
}

func (s *Service) checkStorage() []StorageDiagnostic {
	specs := []struct {
		id    string
		label string
		kind  StorageKind
		path  string
	}{
		{"canonical_store", "Canonical Store", StorageKindDirectory, s.paths.SharedSkillsDir},
		{"database", "SQLite Database", StorageKindFile, s.paths.DatabaseFile},
		{"manifest_dir", "Manifest Directory", StorageKindDirectory, s.paths.ManifestDir},
		{"backup_dir", "Backup Directory", StorageKindDirectory, s.paths.BackupDir},
		{"plugin_packages", "Plugin Packages", StorageKindDirectory, s.paths.PluginPackagesDir},
		{"marketplace_cache", "Marketplace Cache", StorageKindDirectory, s.paths.MarketplaceCacheDir},
		{"log_file", "Server Log", StorageKindFile, s.paths.LogFile},
	}

	out := make([]StorageDiagnostic, 0, len(specs)+1)
	for _, spec := range specs {
		if spec.kind == StorageKindDirectory {
			out = append(out, diagnoseStorageDir(spec.id, spec.label, spec.path))
		} else {
			out = append(out, diagnoseStorageFile(spec.id, spec.label, spec.path))
		}
	}
	if s.paths.MCPSecretsFile != "" {
		if _, err := os.Lstat(s.paths.MCPSecretsFile); err == nil {
			out = append(out, diagnoseSecretVaultFile(s.paths.MCPSecretsFile))
		}
	}
	return out
}

func diagnoseSecretVaultFile(path string) StorageDiagnostic {
	diag := diagnoseStorageFile("mcp_secret_vault", "MCP Secret Vault", path)
	info, err := os.Lstat(path)
	if err != nil {
		return diag
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("MCP Secret Vault at %s must be a regular 0600 file, not a symlink", path)
		diag.Remediation = fmt.Sprintf("Replace symlink with a regular 0600 file at %q.", path)
		return diag
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("MCP Secret Vault has insecure permissions %04o (must be 0600)", info.Mode().Perm())
		diag.Remediation = fmt.Sprintf("Restrict permissions with: chmod 600 %q", path)
		return diag
	}
	return diag
}

func diagnoseStorageDir(id, label, path string) StorageDiagnostic {
	probe := probeDirectory(path)
	diag := StorageDiagnostic{
		ID:       id,
		Label:    label,
		Kind:     StorageKindDirectory,
		Path:     path,
		Exists:   probe.exists,
		Readable: probe.readable,
		Writable: probe.writable,
	}
	if probe.notDir {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("Expected directory but found a file at %s", path)
		diag.Remediation = fmt.Sprintf("Move or delete the file at %s so Skill King can create the directory.", path)
		return diag
	}
	if probe.exists {
		if !probe.readable || !probe.writable {
			diag.Status = StatusError
			diag.Message = fmt.Sprintf("%s is not readable and writable", label)
			diag.Remediation = fmt.Sprintf("Restore permissions with: chmod u+rwX %q", path)
			return diag
		}
		diag.Status = StatusHealthy
		diag.Message = fmt.Sprintf("%s is initialized and writable", label)
		return diag
	}
	if !probe.parentWritable {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("%s is missing and parent directory is not writable", label)
		diag.Remediation = fmt.Sprintf("Grant write permission on %s: chmod u+rwX %q", probe.nearestParent, probe.nearestParent)
		return diag
	}
	diag.Status = StatusWarning
	diag.Message = fmt.Sprintf("%s is not initialized yet (parent is writable)", label)
	diag.Remediation = fmt.Sprintf("Run mkdir -p %q or trigger a scan/apply to initialize automatically.", path)
	return diag
}

func diagnoseStorageFile(id, label, path string) StorageDiagnostic {
	probe := probeFile(path)
	diag := StorageDiagnostic{
		ID:       id,
		Label:    label,
		Kind:     StorageKindFile,
		Path:     path,
		Exists:   probe.exists,
		Readable: probe.readable,
		Writable: probe.writable,
	}
	if probe.isDir {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("Expected file but found a directory at %s", path)
		diag.Remediation = fmt.Sprintf("Remove or relocate the directory at %s.", path)
		return diag
	}
	if probe.exists {
		if !probe.readable || !probe.writable {
			diag.Status = StatusError
			diag.Message = fmt.Sprintf("%s is not readable and writable", label)
			diag.Remediation = fmt.Sprintf("Restore file permissions: chmod u+rw %q", path)
			return diag
		}
		diag.Status = StatusHealthy
		diag.Message = fmt.Sprintf("%s is present and writable", label)
		return diag
	}
	if !probe.parentWritable {
		diag.Status = StatusError
		diag.Message = fmt.Sprintf("%s does not exist and parent directory is not writable", label)
		diag.Remediation = fmt.Sprintf("Grant write permission on %s: chmod u+rwX %q", probe.nearestParent, probe.nearestParent)
		return diag
	}
	diag.Status = StatusWarning
	diag.Message = fmt.Sprintf("%s has not been created yet (parent is writable)", label)
	diag.Remediation = fmt.Sprintf("Will be created automatically when Skill King writes to %s.", path)
	return diag
}

type dirProbe struct {
	exists         bool
	notDir         bool
	readable       bool
	writable       bool
	parentWritable bool
	nearestParent  string
}

func probeDirectory(path string) dirProbe {
	info, err := os.Stat(path)
	if err == nil {
		if !info.IsDir() {
			return dirProbe{exists: true, notDir: true}
		}
		readable := false
		if _, readErr := os.ReadDir(path); readErr == nil && (info.Mode().Perm()&0o444) != 0 {
			readable = true
		}
		writable := isDirWritable(path, info.Mode().Perm())
		return dirProbe{
			exists:   true,
			readable: readable,
			writable: writable,
		}
	}
	if !errors.Is(err, os.ErrNotExist) {
		return dirProbe{exists: true}
	}
	parent, writable := probeNearestExistingParent(filepath.Dir(path))
	return dirProbe{
		exists:         false,
		parentWritable: writable,
		nearestParent:  parent,
	}
}

type fileProbe struct {
	exists         bool
	isDir          bool
	readable       bool
	writable       bool
	parentWritable bool
	nearestParent  string
}

func probeFile(path string) fileProbe {
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return fileProbe{exists: true, isDir: true}
		}
		readable := false
		if f, openErr := os.Open(path); openErr == nil {
			_ = f.Close()
			if (info.Mode().Perm() & 0o444) != 0 {
				readable = true
			}
		}
		writable := false
		if (info.Mode().Perm() & 0o222) != 0 {
			if f, openErr := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0); openErr == nil {
				_ = f.Close()
				writable = true
			}
		}
		return fileProbe{
			exists:   true,
			readable: readable,
			writable: writable,
		}
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fileProbe{exists: true}
	}
	parent, writable := probeNearestExistingParent(filepath.Dir(path))
	return fileProbe{
		exists:         false,
		parentWritable: writable,
		nearestParent:  parent,
	}
}

func probeNearestExistingParent(dir string) (string, bool) {
	current := filepath.Clean(dir)
	for {
		info, err := os.Stat(current)
		if err == nil {
			if !info.IsDir() {
				return current, false
			}
			return current, isDirWritable(current, info.Mode().Perm())
		}
		parent := filepath.Dir(current)
		if parent == current {
			return current, false
		}
		current = parent
	}
}

func isDirWritable(dir string, perm os.FileMode) bool {
	if (perm & 0o222) == 0 {
		return false
	}
	probe, err := os.CreateTemp(dir, ".skill-king-doctor-*")
	if err != nil {
		return false
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return true
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func buildSanitizedReport(report Report, homeDir string) string {
	redact := func(value string) string {
		if homeDir != "" {
			return strings.ReplaceAll(value, homeDir, "~")
		}
		return value
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Skill King Doctor Report (%s)\n", report.CheckedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "Version: %s | Platform: %s/%s | Service: %s (API rev %d)\n",
		report.Version, report.Platform.OS, report.Platform.Arch, report.Service.Status, report.Service.APIRevision)
	fmt.Fprintf(&b, "Summary: status=%s healthy=%d warnings=%d errors=%d notInstalled=%d disabled=%d\n",
		report.Summary.OverallStatus, report.Summary.Healthy, report.Summary.Warnings, report.Summary.Errors, report.Summary.NotInstalled, report.Summary.Disabled)
	b.WriteString("\nHarnesses:\n")
	for _, h := range report.Harnesses {
		fmt.Fprintf(&b, "- %s (%s): status=%s installed=%t rw=%t/%t path=%s\n",
			h.Label, h.ID, h.Status, h.Installed, h.Readable, h.Writable, redact(h.AssetPath))
		if h.Remediation != "" && (h.Status == HarnessStatusError || h.Status == HarnessStatusWarning) {
			fmt.Fprintf(&b, "  remediation: %s\n", redact(h.Remediation))
		}
	}
	b.WriteString("\nStorage:\n")
	for _, st := range report.Storage {
		fmt.Fprintf(&b, "- %s: status=%s exists=%t rw=%t/%t path=%s\n",
			st.Label, st.Status, st.Exists, st.Readable, st.Writable, redact(st.Path))
		if st.Remediation != "" && st.Status != StatusHealthy {
			fmt.Fprintf(&b, "  remediation: %s\n", redact(st.Remediation))
		}
	}
	return b.String()
}
