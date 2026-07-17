//go:build !darwin && !linux

package runtime

import (
	"context"
	"github.com/oliver556/skill-king/internal/domain"
)

func runElevated(context.Context, domain.ToolCommandSpec) (CommandResult, error) {
	return CommandResult{}, ErrAuthorizationUnavailable
}

func runElevatedStreaming(ctx context.Context, spec domain.ToolCommandSpec, _ func(OutputChunk)) (CommandResult, error) {
	return runElevated(ctx, spec)
}
