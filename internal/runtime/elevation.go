package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

var (
	ErrAuthorizationCancelled   = errors.New("system authorization cancelled")
	ErrAuthorizationUnavailable = errors.New("system authorization unavailable")
)

type ElevationBroker interface {
	Run(context.Context, domain.ToolCommandSpec) (CommandResult, error)
}

type StreamingElevationBroker interface {
	RunStreaming(context.Context, domain.ToolCommandSpec, func(OutputChunk)) (CommandResult, error)
}

type SystemElevationBroker struct{}

func (SystemElevationBroker) Run(ctx context.Context, spec domain.ToolCommandSpec) (CommandResult, error) {
	return runElevated(ctx, spec)
}

func (SystemElevationBroker) RunStreaming(ctx context.Context, spec domain.ToolCommandSpec, emit func(OutputChunk)) (CommandResult, error) {
	return runElevatedStreaming(ctx, spec, emit)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
