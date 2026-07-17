package aitool

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

var (
	ErrActionNotSupported = errors.New("tool action not supported")
	ErrChannelUnavailable = errors.New("tool install channel unavailable")
	versionPattern        = regexp.MustCompile(`\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?`)
	strictVersionPattern  = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$`)
)

type ActionRequest struct {
	Version string
	Channel domain.ToolInstallChannel
}

type Adapter interface {
	Definition() domain.ToolDefinition
	Detect(context.Context) (domain.ToolSnapshot, error)
	ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error)
	BuildPlan(context.Context, domain.ToolAction, ActionRequest, domain.ToolSnapshot) (domain.ToolPlan, error)
	Verify(context.Context, domain.ToolPlan) (domain.ToolSnapshot, error)
}

type Dependencies struct {
	Runner         appruntime.Runner
	FindExecutable func(string) (string, error)
	ResolvePath    func(string) (string, error)
	HomeDir        string
	Now            func() time.Time
}

func normalizeDependencies(deps Dependencies) Dependencies {
	if deps.Runner == nil {
		deps.Runner = appruntime.CommandRunner{}
	}
	if deps.FindExecutable == nil {
		deps.FindExecutable = exec.LookPath
	}
	if deps.ResolvePath == nil {
		deps.ResolvePath = filepath.EvalSymlinks
	}
	if deps.HomeDir == "" {
		deps.HomeDir, _ = os.UserHomeDir()
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return deps
}

type commandAdapter struct {
	definition  domain.ToolDefinition
	binary      string
	npmPackage  string
	brewPackage string
	deps        Dependencies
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
	path, err := a.deps.FindExecutable(a.binary)
	if err != nil {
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
	if snapshot.InstallChannel == domain.ToolChannelUnknown && a.definition.ManagementMode == domain.ToolManagementFull {
		snapshot.HealthState = domain.ToolHealthChannelUnknown
	}
	result, err := a.deps.Runner.Run(ctx, domain.ToolCommandSpec{Executable: path, Args: []string{"--version"}, TimeoutSeconds: 8})
	if err != nil {
		snapshot.HealthState = domain.ToolHealthVersionUnreadable
		snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{Code: "version_unreadable", Message: "Tool version could not be read", Detail: result.Stderr})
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

func (a *commandAdapter) ResolveLatest(ctx context.Context, snapshot domain.ToolSnapshot) (domain.ToolVersionResult, error) {
	channel := snapshot.InstallChannel
	if channel == domain.ToolChannelUnknown || channel == domain.ToolChannelAuto {
		channel = domain.ToolChannelNPM
	}
	var name string
	var args []string
	if channel == domain.ToolChannelHomebrew {
		name = "brew"
		args = []string{"info", "--cask", "--json=v2", a.brewPackage}
	} else {
		name = "npm"
		args = []string{"view", a.npmPackage, "version", "--json"}
	}
	executable, err := a.deps.FindExecutable(name)
	if err != nil {
		return domain.ToolVersionResult{}, fmt.Errorf("%w: %s", ErrChannelUnavailable, name)
	}
	result, err := a.deps.Runner.Run(ctx, domain.ToolCommandSpec{Executable: executable, Args: args, TimeoutSeconds: 15})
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
		if _, err := a.deps.FindExecutable("npm"); err == nil {
			channel = domain.ToolChannelNPM
		} else if _, err := a.deps.FindExecutable("brew"); err == nil {
			channel = domain.ToolChannelHomebrew
		} else {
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
	command, err := a.commandFor(action, channel, version)
	if err != nil {
		return domain.ToolPlan{}, err
	}
	now := a.deps.Now().UTC()
	return domain.ToolPlan{
		ID: fmt.Sprintf("tool-plan-%d", now.UnixNano()), ToolID: a.definition.ID, Action: action,
		Status: domain.ToolPlanDraft, RequestedVersion: request.Version, ResolvedVersion: version,
		Channel: channel, Scope: domain.ToolScopeUser, BeforeSnapshot: snapshot,
		Commands: []domain.ToolCommandSpec{command}, CreatedAt: now, ExpiresAt: now.Add(10 * time.Minute),
	}, nil
}

func (a *commandAdapter) commandFor(action domain.ToolAction, channel domain.ToolInstallChannel, version string) (domain.ToolCommandSpec, error) {
	name := "npm"
	args := []string{}
	if channel == domain.ToolChannelHomebrew {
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
			return domain.ToolCommandSpec{}, ErrActionNotSupported
		}
	} else if channel == domain.ToolChannelNPM {
		switch action {
		case domain.ToolActionInstall, domain.ToolActionUpdate, domain.ToolActionRepair:
			args = []string{"install", "-g", a.npmPackage + "@" + version}
		case domain.ToolActionUninstall:
			args = []string{"uninstall", "-g", a.npmPackage}
		default:
			return domain.ToolCommandSpec{}, ErrActionNotSupported
		}
	} else {
		return domain.ToolCommandSpec{}, ErrChannelUnavailable
	}
	executable, err := a.deps.FindExecutable(name)
	if err != nil {
		return domain.ToolCommandSpec{}, fmt.Errorf("%w: %s", ErrChannelUnavailable, name)
	}
	return domain.ToolCommandSpec{
		Executable: executable, Args: args, TimeoutSeconds: 5 * 60,
		RemovedEnvKeys: []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GITHUB_TOKEN"},
	}, nil
}

func (a *commandAdapter) Verify(ctx context.Context, _ domain.ToolPlan) (domain.ToolSnapshot, error) {
	return a.Detect(ctx)
}
