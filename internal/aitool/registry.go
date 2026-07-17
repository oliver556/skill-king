package aitool

import (
	"fmt"

	"github.com/oliver556/skill-king/internal/domain"
)

type Registry struct {
	adapters []Adapter
	byID     map[domain.ToolID]Adapter
}

func NewRegistry(raw Dependencies) Registry {
	deps := normalizeDependencies(raw)
	adapters := []Adapter{
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolCodex, Name: "Codex CLI", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "OpenAI local coding agent.", OfficialDocs: "https://github.com/openai/codex"}, binary: "codex", npmPackage: "@openai/codex", brewPackage: "codex", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolClaudeCode, Name: "Claude Code CLI", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Anthropic local coding agent.", OfficialDocs: "https://code.claude.com/docs/en/setup"}, binary: "claude", npmPackage: "@anthropic-ai/claude-code", brewPackage: "claude-code", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolCursor, Name: "Cursor", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Cursor desktop application.", OfficialDocs: "https://cursor.com"}, binary: "cursor", deps: deps},
	}
	return NewRegistryWithAdapters(adapters...)
}

func NewRegistryWithAdapters(adapters ...Adapter) Registry {
	byID := make(map[domain.ToolID]Adapter, len(adapters))
	for _, adapter := range adapters {
		byID[adapter.Definition().ID] = adapter
	}
	return Registry{adapters: append([]Adapter{}, adapters...), byID: byID}
}

func (r Registry) Adapters() []Adapter { return append([]Adapter{}, r.adapters...) }

func (r Registry) Get(id domain.ToolID) (Adapter, bool) {
	adapter, ok := r.byID[id]
	return adapter, ok
}

func (r Registry) MustGet(id domain.ToolID) Adapter {
	adapter, ok := r.Get(id)
	if !ok {
		panic(fmt.Sprintf("unknown Tool %q", id))
	}
	return adapter
}
