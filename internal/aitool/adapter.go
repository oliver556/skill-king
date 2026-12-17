package aitool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

var (
	ErrActionNotSupported = errors.New("tool action not supported")
	ErrChannelUnavailable = errors.New("tool install channel unavailable")
	versionPattern              = regexp.MustCompile(`\d+\.\d+\.\d+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?`)
	strictVersionPattern        = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
	plistShortVersionPattern    = regexp.MustCompile(`<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)
	plistBundleVersionPattern   = regexp.MustCompile(`<key>CFBundleVersion</key>\s*<string>([^<]+)</string>`)
)

type ActionRequest struct {
	Version               string
	Channel               domain.ToolInstallChannel
	Registry              string
	ForceOfficialRegistry bool
}

type Adapter interface {
	Definition() domain.ToolDefinition
	Detect(context.Context) (domain.ToolSnapshot, error)
	ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error)
	BuildPlan(context.Context, domain.ToolAction, ActionRequest, domain.ToolSnapshot) (domain.ToolPlan, error)
	Verify(context.Context, domain.ToolPlan) (domain.ToolSnapshot, error)
}

type Dependencies struct {
	Runner             appruntime.Runner
	FindExecutable     func(string) (string, error)
	FindAllExecutables func(string) []string
	ResolvePath        func(string) (string, error)
	Stat               func(string) (os.FileInfo, error)
	HTTPGet            func(context.Context, string) ([]byte, error)
	SettingsProvider   func() domain.ToolSettings
	HomeDir            string
	GOOS               string
	Now                func() time.Time
}

func normalizeDependencies(deps Dependencies) Dependencies {
	hasCustomFinder := deps.FindExecutable != nil
	if deps.Runner == nil {
		deps.Runner = appruntime.CommandRunner{}
	}
	if deps.FindExecutable == nil {
		deps.FindExecutable = exec.LookPath
	}
	if deps.ResolvePath == nil {
		deps.ResolvePath = filepath.EvalSymlinks
	}
	if deps.Stat == nil {
		deps.Stat = os.Stat
	}
	if deps.HTTPGet == nil {
		deps.HTTPGet = defaultHTTPGet
	}
	if deps.HomeDir == "" {
		deps.HomeDir, _ = os.UserHomeDir()
	}
	if deps.GOOS == "" {
		deps.GOOS = runtime.GOOS
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if !hasCustomFinder && deps.FindAllExecutables == nil {
		homeDir := deps.HomeDir
		deps.FindAllExecutables = func(binary string) []string {
			return defaultFindAllExecutables(binary, homeDir)
		}
	}
	return deps
}

type commandAdapter struct {
	definition       domain.ToolDefinition
	binary           string
	desktopApps      []string
	npmPackage       string
	brewPackage      string
	latestVersionURL string
	deps             Dependencies
	settingsMu       sync.RWMutex
	settingsProvider func() domain.ToolSettings
}

func (a *commandAdapter) setSettingsProvider(fn func() domain.ToolSettings) {
	a.settingsMu.Lock()
	a.settingsProvider = fn
	a.settingsMu.Unlock()
}

func (a *commandAdapter) currentSettings() domain.ToolSettings {
	a.settingsMu.RLock()
	fn := a.settingsProvider
	a.settingsMu.RUnlock()
	if fn != nil {
		return fn()
	}
	if a.deps.SettingsProvider != nil {
		return a.deps.SettingsProvider()
	}
	return domain.DefaultToolSettings()
}

func (a *commandAdapter) effectiveNPMRegistry(request ActionRequest) string {
	if request.ForceOfficialRegistry {
		return domain.OfficialNPMRegistry
	}
	if trimmed := strings.TrimSpace(request.Registry); trimmed != "" {
		return trimmed
	}
	settings := a.currentSettings()
	switch settings.NPMRegistryMode {
	case domain.ToolRegistryOfficial, "":
		return domain.OfficialNPMRegistry
	case domain.ToolRegistryCustom:
		return strings.TrimSpace(settings.CustomNPMRegistry)
	case domain.ToolRegistrySystem:
		return ""
	default:
		return domain.OfficialNPMRegistry
	}
}

func (a *commandAdapter) Definition() domain.ToolDefinition { return a.definition }

func (a *commandAdapter) Detect(ctx context.Context) (domain.ToolSnapshot, error) {
	now := a.deps.Now().UTC()
	snapshot := domain.ToolSnapshot{
		Definition: a.definition, DetectedAt: now, InstallState: domain.ToolInstallNotInstalled,
		HealthState: domain.ToolHealthHealthy, UpdateState: domain.ToolUpdateUnknown,
		InstallChannel: domain.ToolChannelUnknown, InstallScope: domain.ToolScopeUnknown,
		Diagnostics: []domain.ToolDiagnostic{},
	}
	// For desktop apps (e.g. Cursor, Antigravity), prefer the .app bundle version so a
	// companion CLI with a separate version scheme (e.g. agy 1.5.32 vs Antigravity.app 2.41.1)
	// never masks the real desktop application version.
	if a.definition.Kind == domain.ToolKindDesktopApp {
		if appPath, ok := a.detectDesktopApp(); ok {
			snapshot.ExecutablePath = appPath
			snapshot.ResolvedPath = appPath
			snapshot.InstallState = domain.ToolInstallInstalled
			snapshot.InstallChannel = inferChannel(appPath)
			snapshot.InstallScope = inferScope(appPath, a.deps.HomeDir)
			if ver := readDesktopAppVersion(appPath); ver != "" {
				snapshot.CurrentVersion = ver
			}
			return snapshot, nil
		}
	}
	path, err := a.deps.FindExecutable(a.binary)
	if err != nil {
		if appPath, ok := a.detectDesktopApp(); ok {
			snapshot.ExecutablePath = appPath
			snapshot.ResolvedPath = appPath
			snapshot.InstallState = domain.ToolInstallInstalled
			snapshot.InstallChannel = inferChannel(appPath)
			snapshot.InstallScope = inferScope(appPath, a.deps.HomeDir)
			if ver := readDesktopAppVersion(appPath); ver != "" {
				snapshot.CurrentVersion = ver
			}
		}
		return snapshot, nil
	}
	snapshot.ExecutablePath = path
	resolved, err := a.deps.ResolvePath(path)
	if err != nil {
		snapshot.InstallState = domain.ToolInstallInstalled
		snapshot.HealthState = domain.ToolHealthPathInvalid
		snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{Code: "path_invalid", Message: "Executable path could not be resolved", Detail: err.Error()})
		return snapshot, nil
	}
	snapshot.ResolvedPath = resolved
	snapshot.InstallState = domain.ToolInstallInstalled
	snapshot.InstallChannel = inferChannel(resolved)
	snapshot.InstallScope = inferScope(resolved, a.deps.HomeDir)
	if alternates := a.detectAlternatePaths(path, resolved); len(alternates) > 0 {
		snapshot.AlternatePaths = alternates
		detail := fmt.Sprintf("当前检测路径: %s\n其他安装路径: %s", path, strings.Join(alternates, ", "))
		if defaultAlias := readNVMDefaultAlias(a.deps.HomeDir); defaultAlias != "" && strings.Contains(path, "/.nvm/versions/node/") && !strings.Contains(path, defaultAlias) {
			detail += fmt.Sprintf("\n当前 nvm default 别名: %s（与检测路径不一致，终端或其他工具可能运行了不同版本）", defaultAlias)
		}
		snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{
			Code:    "multiple_installations",
			Message: fmt.Sprintf("检测到 %d 处其他同名安装路径，不同终端或应用可能启动了不同版本", len(alternates)),
			Detail:  detail,
		})
	}
	if snapshot.InstallChannel == domain.ToolChannelUnknown && a.definition.ManagementMode == domain.ToolManagementFull {
		snapshot.HealthState = domain.ToolHealthChannelUnknown
	}
	result, err := a.deps.Runner.Run(ctx, domain.ToolCommandSpec{Executable: path, Args: []string{"--version"}, TimeoutSeconds: 8})
	if err != nil {
		snapshot.HealthState = domain.ToolHealthVersionUnreadable
		detail := strings.TrimSpace(result.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(result.Stdout)
		}
		if detail == "" {
			detail = err.Error()
		}
		snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{Code: "version_unreadable", Message: "工具可执行文件启动失败或版本不可读，建议重新安装", Detail: detail})
		return snapshot, nil
	}
	match := versionPattern.FindString(result.Stdout + " " + result.Stderr)
	if match == "" {
		snapshot.HealthState = domain.ToolHealthVersionUnreadable
		return snapshot, nil
	}
	snapshot.CurrentVersion = match
	return snapshot, nil
}

func (a *commandAdapter) detectDesktopApp() (string, bool) {
	if a.deps.GOOS != "darwin" || len(a.desktopApps) == 0 {
		return "", false
	}
	for _, appName := range a.desktopApps {
		for _, candidate := range []string{
			filepath.Join(string(filepath.Separator), "Applications", appName),
			filepath.Join(a.deps.HomeDir, "Applications", appName),
		} {
			info, err := a.deps.Stat(candidate)
			if err == nil && info.IsDir() {
				return candidate, true
			}
		}
	}
	return "", false
}

func readDesktopAppVersion(appPath string) string {
	data, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info.plist"))
	if err != nil {
		return ""
	}
	content := string(data)
	for _, pat := range []*regexp.Regexp{plistShortVersionPattern, plistBundleVersionPattern} {
		if m := pat.FindStringSubmatch(content); len(m) == 2 {
			raw := strings.TrimSpace(m[1])
			if ver := versionPattern.FindString(raw); ver != "" {
				return ver
			}
			if raw != "" {
				return raw
			}
		}
	}
	return ""
}

func inferScope(path, homeDir string) domain.ToolInstallScope {
	cleanPath := filepath.Clean(path)
	cleanHome := filepath.Clean(homeDir)
	if homeDir != "" {
		relative, err := filepath.Rel(cleanHome, cleanPath)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return domain.ToolScopeUser
		}
	}
	if filepath.IsAbs(cleanPath) {
		return domain.ToolScopeSystem
	}
	return domain.ToolScopeUnknown
}

func inferChannel(path string) domain.ToolInstallChannel {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "caskroom") || strings.Contains(lower, "homebrew") || strings.Contains(lower, "cellar") {
		return domain.ToolChannelHomebrew
	}
	if strings.Contains(lower, "node_modules") || strings.Contains(lower, "/npm/") {
		return domain.ToolChannelNPM
	}
	return domain.ToolChannelUnknown
}

func defaultHTTPGet(ctx context.Context, rawURL string) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 512*1024))
}

func (a *commandAdapter) ResolveLatest(ctx context.Context, snapshot domain.ToolSnapshot) (domain.ToolVersionResult, error) {
	if a.latestVersionURL != "" {
		body, err := a.deps.HTTPGet(ctx, a.latestVersionURL)
		if err != nil {
			return domain.ToolVersionResult{}, err
		}
		var payload struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(body, &payload); err == nil && payload.Version != "" {
			if version := versionPattern.FindString(payload.Version); version != "" {
				return domain.ToolVersionResult{Version: version, CheckedAt: a.deps.Now().UTC()}, nil
			}
		}
		if version := versionPattern.FindString(string(body)); version != "" {
			return domain.ToolVersionResult{Version: version, CheckedAt: a.deps.Now().UTC()}, nil
		}
		return domain.ToolVersionResult{}, errors.New("latest tool version was not found")
	}
	if a.npmPackage == "" && a.brewPackage == "" {
		return domain.ToolVersionResult{}, ErrActionNotSupported
	}
	channel := snapshot.InstallChannel
	if channel == domain.ToolChannelUnknown || channel == domain.ToolChannelAuto {
		if a.npmPackage != "" {
			channel = domain.ToolChannelNPM
		} else if a.brewPackage != "" {
			channel = domain.ToolChannelHomebrew
		}
	}
	var name string
	var args []string
	if channel == domain.ToolChannelHomebrew {
		if a.brewPackage == "" {
			return domain.ToolVersionResult{}, fmt.Errorf("%w: homebrew", ErrChannelUnavailable)
		}
		name = "brew"
		args = []string{"info", "--cask", "--json=v2", a.brewPackage}
	} else if channel == domain.ToolChannelNPM {
		if a.npmPackage == "" {
			return domain.ToolVersionResult{}, fmt.Errorf("%w: npm", ErrChannelUnavailable)
		}
		name = "npm"
		args = []string{"view", a.npmPackage, "version", "--json"}
		if reg := a.effectiveNPMRegistry(ActionRequest{}); reg != "" {
			args = append(args, "--registry="+reg)
		}
	} else {
		return domain.ToolVersionResult{}, ErrChannelUnavailable
	}
	executable, env, err := a.resolveChannelExecutable(name, channel, snapshot)
	if err != nil {
		return domain.ToolVersionResult{}, fmt.Errorf("%w: %s", ErrChannelUnavailable, name)
	}
	result, err := a.deps.Runner.Run(ctx, domain.ToolCommandSpec{Executable: executable, Args: args, Environment: env, TimeoutSeconds: 15})
	if err != nil {
		return domain.ToolVersionResult{}, err
	}
	version := versionPattern.FindString(result.Stdout)
	if version == "" {
		return domain.ToolVersionResult{}, errors.New("latest tool version was not found")
	}
	return domain.ToolVersionResult{Version: version, CheckedAt: a.deps.Now().UTC()}, nil
}

func (a *commandAdapter) BuildPlan(_ context.Context, action domain.ToolAction, request ActionRequest, snapshot domain.ToolSnapshot) (domain.ToolPlan, error) {
	if a.definition.ManagementMode != domain.ToolManagementFull {
		return domain.ToolPlan{}, ErrActionNotSupported
	}
	channel := request.Channel
	if snapshot.InstallState == domain.ToolInstallInstalled && snapshot.InstallChannel == domain.ToolChannelUnknown &&
		(action == domain.ToolActionUpdate || action == domain.ToolActionUninstall) &&
		(channel == "" || channel == domain.ToolChannelAuto) {
		return domain.ToolPlan{}, fmt.Errorf("%w: installed channel is unknown", ErrChannelUnavailable)
	}
	if channel == "" || channel == domain.ToolChannelAuto {
		channel = snapshot.InstallChannel
	}
	if channel == domain.ToolChannelUnknown || channel == "" {
		if a.npmPackage != "" {
			if _, err := a.deps.FindExecutable("npm"); err == nil {
				channel = domain.ToolChannelNPM
			}
		}
		if (channel == domain.ToolChannelUnknown || channel == "") && a.brewPackage != "" {
			if _, err := a.deps.FindExecutable("brew"); err == nil {
				channel = domain.ToolChannelHomebrew
			}
		}
		if channel == domain.ToolChannelUnknown || channel == "" {
			return domain.ToolPlan{}, ErrChannelUnavailable
		}
	}
	version := request.Version
	if version != "" && version != "stable" && !strictVersionPattern.MatchString(version) {
		return domain.ToolPlan{}, fmt.Errorf("invalid tool version %q", version)
	}
	if version == "" || version == "stable" {
		version = "latest"
	}
	command, registry, err := a.commandFor(action, channel, version, request, snapshot)
	if err != nil {
		return domain.ToolPlan{}, err
	}
	now := a.deps.Now().UTC()
	return domain.ToolPlan{
		ID: fmt.Sprintf("tool-plan-%d", now.UnixNano()), ToolID: a.definition.ID, Action: action,
		Status: domain.ToolPlanDraft, RequestedVersion: request.Version, ResolvedVersion: version,
		Channel: channel, Registry: registry, Scope: domain.ToolScopeUser, BeforeSnapshot: snapshot,
		Commands: []domain.ToolCommandSpec{command}, CreatedAt: now, ExpiresAt: now.Add(10 * time.Minute),
	}, nil
}

func (a *commandAdapter) commandFor(action domain.ToolAction, channel domain.ToolInstallChannel, version string, request ActionRequest, snapshot domain.ToolSnapshot) (domain.ToolCommandSpec, string, error) {
	name := "npm"
	args := []string{}
	registry := ""
	if channel == domain.ToolChannelHomebrew {
		if a.brewPackage == "" {
			return domain.ToolCommandSpec{}, "", fmt.Errorf("%w: homebrew", ErrChannelUnavailable)
		}
		name = "brew"
		switch action {
		case domain.ToolActionInstall:
			args = []string{"install", "--cask", a.brewPackage}
		case domain.ToolActionUpdate:
			args = []string{"upgrade", "--cask", a.brewPackage}
		case domain.ToolActionRepair:
			args = []string{"reinstall", "--cask", a.brewPackage}
		case domain.ToolActionUninstall:
			args = []string{"uninstall", "--cask", a.brewPackage}
		default:
			return domain.ToolCommandSpec{}, "", ErrActionNotSupported
		}
	} else if channel == domain.ToolChannelNPM {
		if a.npmPackage == "" {
			return domain.ToolCommandSpec{}, "", fmt.Errorf("%w: npm", ErrChannelUnavailable)
		}
		switch action {
		case domain.ToolActionInstall, domain.ToolActionUpdate:
			args = []string{"install", "-g", "--loglevel=http"}
			if reg := a.effectiveNPMRegistry(request); reg != "" {
				registry = reg
				args = append(args, "--registry="+reg)
			}
			args = append(args, a.npmPackage+"@"+version)
		case domain.ToolActionRepair:
			args = []string{"install", "-g", "--force", "--loglevel=http"}
			if reg := a.effectiveNPMRegistry(request); reg != "" {
				registry = reg
				args = append(args, "--registry="+reg)
			}
			args = append(args, a.npmPackage+"@"+version)
		case domain.ToolActionUninstall:
			args = []string{"uninstall", "-g", "--loglevel=http", a.npmPackage}
		default:
			return domain.ToolCommandSpec{}, "", ErrActionNotSupported
		}
	} else {
		return domain.ToolCommandSpec{}, "", ErrChannelUnavailable
	}
	executable, env, err := a.resolveChannelExecutable(name, channel, snapshot)
	if err != nil {
		return domain.ToolCommandSpec{}, "", fmt.Errorf("%w: %s", ErrChannelUnavailable, name)
	}
	return domain.ToolCommandSpec{
		Executable: executable, Args: args, Environment: env, TimeoutSeconds: 5 * 60,
		RemovedEnvKeys: []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GITHUB_TOKEN"},
	}, registry, nil
}

func (a *commandAdapter) resolveChannelExecutable(name string, channel domain.ToolInstallChannel, snapshot domain.ToolSnapshot) (string, map[string]string, error) {
	if channel == domain.ToolChannelNPM && snapshot.ExecutablePath != "" {
		binDir := filepath.Dir(snapshot.ExecutablePath)
		candidate := filepath.Join(binDir, name)
		if info, err := a.deps.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, map[string]string{"PATH": prependPath(binDir, os.Getenv("PATH"))}, nil
		}
	}
	executable, err := a.deps.FindExecutable(name)
	if err != nil {
		return "", nil, err
	}
	if channel == domain.ToolChannelNPM {
		binDir := filepath.Dir(executable)
		if binDir != "" && binDir != "." {
			return executable, map[string]string{"PATH": prependPath(binDir, os.Getenv("PATH"))}, nil
		}
	}
	return executable, nil, nil
}

func prependPath(dir, current string) string {
	if dir == "" {
		return current
	}
	if current == "" {
		return dir
	}
	parts := strings.Split(current, string(os.PathListSeparator))
	if len(parts) > 0 && parts[0] == dir {
		return current
	}
	return dir + string(os.PathListSeparator) + current
}

func (a *commandAdapter) Verify(ctx context.Context, _ domain.ToolPlan) (domain.ToolSnapshot, error) {
	return a.Detect(ctx)
}

func (a *commandAdapter) detectAlternatePaths(primaryPath, primaryResolved string) []string {
	if a.deps.FindAllExecutables == nil || a.binary == "" || primaryPath == "" {
		return nil
	}
	primaryClean := filepath.Clean(primaryPath)
	primaryReal := filepath.Clean(primaryResolved)
	seen := map[string]struct{}{primaryClean: {}}
	if primaryReal != "" {
		seen[primaryReal] = struct{}{}
	}
	alternates := []string{}
	for _, candidate := range a.deps.FindAllExecutables(a.binary) {
		clean := filepath.Clean(candidate)
		if clean == "" {
			continue
		}
		if _, exists := seen[clean]; exists {
			continue
		}
		resolved := clean
		if a.deps.ResolvePath != nil {
			if r, err := a.deps.ResolvePath(clean); err == nil && r != "" {
				resolved = filepath.Clean(r)
			}
		}
		if _, exists := seen[resolved]; exists {
			continue
		}
		seen[clean] = struct{}{}
		seen[resolved] = struct{}{}
		alternates = append(alternates, clean)
	}
	sort.Strings(alternates)
	return alternates
}

func defaultFindAllExecutables(binary, homeDir string) []string {
	if binary == "" {
		return nil
	}
	dirs := []string{}
	if pathEnv := os.Getenv("PATH"); pathEnv != "" {
		dirs = append(dirs, filepath.SplitList(pathEnv)...)
	}
	if homeDir != "" {
		nvmRoot := filepath.Join(homeDir, ".nvm", "versions", "node")
		if entries, err := os.ReadDir(nvmRoot); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					dirs = append(dirs, filepath.Join(nvmRoot, entry.Name(), "bin"))
				}
			}
		}
		dirs = append(dirs,
			filepath.Join(homeDir, ".local", "bin"),
			filepath.Join(homeDir, ".volta", "bin"),
			filepath.Join(homeDir, ".npm-global", "bin"),
		)
	}
	dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	seenDirs := map[string]struct{}{}
	results := []string{}
	for _, dir := range dirs {
		cleanDir := filepath.Clean(dir)
		if cleanDir == "" || cleanDir == "." {
			continue
		}
		if _, exists := seenDirs[cleanDir]; exists {
			continue
		}
		seenDirs[cleanDir] = struct{}{}
		candidate := filepath.Join(cleanDir, binary)
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		if info.Mode()&0o111 == 0 {
			continue
		}
		results = append(results, candidate)
	}
	return results
}

func readNVMDefaultAlias(homeDir string) string {
	if homeDir == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(homeDir, ".nvm", "alias", "default"))
	if err != nil {
		return ""
	}
	alias := strings.TrimSpace(string(data))
	if alias == "" {
		return ""
	}
	if !strings.HasPrefix(alias, "v") && alias[0] >= '0' && alias[0] <= '9' {
		return "v" + alias
	}
	return alias
}

func DetectSystemNPMRegistry(ctx context.Context, runner appruntime.Runner, homeDir string) string {
	if normalized := normalizeRegistryURL(os.Getenv("npm_config_registry")); normalized != "" {
		return normalized
	}
	if normalized := normalizeRegistryURL(os.Getenv("NPM_CONFIG_REGISTRY")); normalized != "" {
		return normalized
	}
	if runner != nil {
		if npmPath, err := exec.LookPath("npm"); err == nil && npmPath != "" {
			res, runErr := runner.Run(ctx, domain.ToolCommandSpec{
				Executable:     npmPath,
				Args:           []string{"config", "get", "registry"},
				TimeoutSeconds: 3,
			})
			if runErr == nil {
				if normalized := normalizeRegistryURL(res.Stdout); normalized != "" {
					return normalized
				}
			}
		}
	}
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	if homeDir != "" {
		if data, err := os.ReadFile(filepath.Join(homeDir, ".npmrc")); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				trimmed := strings.TrimSpace(line)
				if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
					continue
				}
				if strings.HasPrefix(trimmed, "registry=") {
					if normalized := normalizeRegistryURL(strings.TrimPrefix(trimmed, "registry=")); normalized != "" {
						return normalized
					}
				}
			}
		}
	}
	return domain.OfficialNPMRegistry
}

func normalizeRegistryURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.EqualFold(trimmed, "undefined") || strings.EqualFold(trimmed, "null") {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	if !strings.HasSuffix(trimmed, "/") {
		trimmed += "/"
	}
	return trimmed
}
