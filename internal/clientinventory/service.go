// REQ-020: AI 客户端产品清单聚合（App/CLI 共存存在性事实）
package clientinventory

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

type Dependencies struct {
	FindExecutable func(string) (string, error)
	Stat           func(string) (os.FileInfo, error)
	HomeDir        string
	GOOS           string
	Now            func() time.Time
}

type installationDefinition struct {
	kind   domain.ClientInstallationKind
	binary string
	apps   []appDefinition
}

type appDefinition struct {
	name   string
	marker string
}

type clientDefinition struct {
	id            domain.HarnessKind
	name          string
	installations []installationDefinition
}

type Service struct {
	deps        Dependencies
	definitions []clientDefinition
}

func NewService(raw Dependencies) *Service {
	deps := normalizeDependencies(raw)
	return &Service{
		deps: deps,
		definitions: []clientDefinition{
			{id: domain.HarnessCodex, name: "Codex", installations: []installationDefinition{
				{kind: domain.ClientInstallationDesktopApp, apps: []appDefinition{
					{name: "Codex.app"},
					{name: "ChatGPT.app", marker: filepath.Join("Contents", "Resources", "codex")},
				}},
				{kind: domain.ClientInstallationCLI, binary: "codex"},
			}},
			{id: domain.HarnessClaudeCode, name: "Claude Code", installations: []installationDefinition{
				{kind: domain.ClientInstallationCLI, binary: "claude"},
			}},
			{id: domain.HarnessCursor, name: "Cursor", installations: []installationDefinition{
				{kind: domain.ClientInstallationDesktopApp, apps: []appDefinition{{name: "Cursor.app"}}},
				{kind: domain.ClientInstallationCLI, binary: "cursor"},
			}},
			{id: domain.HarnessOpenCode, name: "OpenCode", installations: []installationDefinition{
				{kind: domain.ClientInstallationCLI, binary: "opencode"},
			}},
			{id: domain.HarnessOpenClaw, name: "OpenClaw", installations: []installationDefinition{
				{kind: domain.ClientInstallationCLI, binary: "openclaw"},
			}},
			{id: domain.HarnessAntigravity, name: "Antigravity", installations: []installationDefinition{
				{kind: domain.ClientInstallationDesktopApp, apps: []appDefinition{
					{name: "Antigravity.app"},
					{name: "Antigravity Prism.app"},
				}},
				{kind: domain.ClientInstallationCLI, binary: "agy"},
			}},
		},
	}
}

func normalizeDependencies(deps Dependencies) Dependencies {
	if deps.FindExecutable == nil {
		deps.FindExecutable = exec.LookPath
	}
	if deps.Stat == nil {
		deps.Stat = os.Stat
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
	return deps
}

func (s *Service) List(ctx context.Context) (domain.ClientList, error) {
	return s.Scan(ctx)
}

func (s *Service) Scan(ctx context.Context) (domain.ClientList, error) {
	clients := make([]domain.ClientSnapshot, 0, len(s.definitions))
	for _, definition := range s.definitions {
		if err := ctx.Err(); err != nil {
			return domain.ClientList{}, err
		}
		clients = append(clients, s.detect(definition))
	}
	return domain.ClientList{Clients: clients}, nil
}

func (s *Service) detect(definition clientDefinition) domain.ClientSnapshot {
	snapshot := domain.ClientSnapshot{
		ID: definition.id, Name: definition.name, DetectedAt: s.deps.Now().UTC(),
		Installations: make([]domain.ClientInstallation, 0, len(definition.installations)),
	}
	for _, candidate := range definition.installations {
		installation := s.detectInstallation(candidate)
		snapshot.Installations = append(snapshot.Installations, installation)
		snapshot.Installed = snapshot.Installed || installation.Installed
	}
	return snapshot
}

func (s *Service) detectInstallation(definition installationDefinition) domain.ClientInstallation {
	installation := domain.ClientInstallation{Kind: definition.kind}
	if definition.binary != "" {
		if path, err := s.deps.FindExecutable(definition.binary); err == nil && path != "" {
			installation.Installed = true
			installation.Path = path
		}
		return installation
	}
	if s.deps.GOOS != "darwin" {
		return installation
	}
	for _, app := range definition.apps {
		for _, path := range []string{
			filepath.Join(string(filepath.Separator), "Applications", app.name),
			filepath.Join(s.deps.HomeDir, "Applications", app.name),
		} {
			info, err := s.deps.Stat(path)
			if err == nil && info.IsDir() && s.hasAppMarker(path, app.marker) {
				installation.Installed = true
				installation.Path = path
				return installation
			}
		}
	}
	return installation
}

func (s *Service) hasAppMarker(appPath, marker string) bool {
	if marker == "" {
		return true
	}
	_, err := s.deps.Stat(filepath.Join(appPath, marker))
	return err == nil
}
