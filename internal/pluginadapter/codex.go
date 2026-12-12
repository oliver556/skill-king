package pluginadapter

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

var ErrCodexDesktopRunning = errors.New("Codex Desktop is running")

type CodexOptions struct {
	Runner     appruntime.Runner
	Executable string
	CodexHome  string
}

type Codex struct {
	runner     appruntime.Runner
	executable string
	codexHome  string
}

func NewCodex(options CodexOptions) *Codex {
	runner := options.Runner
	if runner == nil {
		runner = appruntime.CommandRunner{}
	}
	executable := options.Executable
	if executable == "" {
		executable = "codex"
	}
	return &Codex{runner: runner, executable: executable, codexHome: options.CodexHome}
}

func (adapter *Codex) Capabilities() domain.PluginCapabilities {
	return domain.PluginCapabilities{
		Discover: true, Remove: true, UpdateMode: "reinstall",
		EnableDisable: true, HotReload: false, Scope: domain.ScopeUser,
	}
}

func (adapter *Codex) Discover(ctx context.Context) (Snapshot, error) {
	marketplaceResult, err := adapter.run(ctx, []string{"plugin", "marketplace", "list", "--json"}, 20)
	if err != nil {
		return Snapshot{}, commandDiagnostic("list Codex Plugin Marketplaces", marketplaceResult, err)
	}
	marketplaces, err := parseCodexMarketplaces(marketplaceResult.Stdout)
	if err != nil {
		return Snapshot{}, err
	}
	pluginResult, err := adapter.run(ctx, []string{"plugin", "list", "--json"}, 30)
	if err != nil {
		return Snapshot{}, commandDiagnostic("list Codex Plugins", pluginResult, err)
	}
	plugins, err := parseCodexPlugins(pluginResult.Stdout, adapter.codexHome)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Marketplaces: marketplaces, Plugins: plugins}, nil
}

func commandDiagnostic(action string, result appruntime.CommandResult, err error) error {
	detail := strings.TrimSpace(result.Stderr)
	if detail == "" {
		return fmt.Errorf("%s: %w", action, err)
	}
	return fmt.Errorf("%s: %w: %s", action, err, detail)
}

func (adapter *Codex) Add(ctx context.Context, selector string) error {
	if !validSelector(selector) {
		return fmt.Errorf("invalid Plugin selector %q", selector)
	}
	if err := adapter.ensureDesktopStopped(ctx); err != nil {
		return err
	}
	_, err := adapter.run(ctx, []string{"plugin", "add", selector, "--json"}, 60)
	return err
}

func (adapter *Codex) Remove(ctx context.Context, selector string) error {
	if !validSelector(selector) {
		return fmt.Errorf("invalid Plugin selector %q", selector)
	}
	if err := adapter.ensureDesktopStopped(ctx); err != nil {
		return err
	}
	_, err := adapter.run(ctx, []string{"plugin", "remove", selector, "--json"}, 60)
	return err
}

func (adapter *Codex) ensureDesktopStopped(ctx context.Context) error {
	if adapter.codexHome == "" {
		return nil
	}
	dialer := net.Dialer{Timeout: 100 * time.Millisecond}
	connection, err := dialer.DialContext(ctx, "unix", filepath.Join(adapter.codexHome, "ipc", "ipc.sock"))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return nil
	}
	_ = connection.Close()
	return fmt.Errorf("%w; quit Codex and retry the Plugin operation", ErrCodexDesktopRunning)
}

func (adapter *Codex) run(ctx context.Context, args []string, timeout int) (appruntime.CommandResult, error) {
	environment := map[string]string{}
	if adapter.codexHome != "" {
		environment["CODEX_HOME"] = adapter.codexHome
	}
	return adapter.runner.Run(ctx, domain.ToolCommandSpec{
		Executable: adapter.executable, Args: args, Environment: environment, TimeoutSeconds: timeout,
	})
}

func validSelector(selector string) bool {
	name, marketplace, ok := strings.Cut(selector, "@")
	if !ok || strings.Contains(marketplace, "@") {
		return false
	}
	return validSelectorPart(name) && validSelectorPart(marketplace)
}

func validSelectorPart(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if unicode.IsLetter(character) || unicode.IsDigit(character) || strings.ContainsRune("-_./", character) {
			continue
		}
		return false
	}
	return !strings.Contains(value, "..") && !strings.HasPrefix(value, "/") && !strings.HasSuffix(value, "/")
}
