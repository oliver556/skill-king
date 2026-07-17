//go:build linux

package runtime

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func runElevated(ctx context.Context, spec domain.ToolCommandSpec) (CommandResult, error) {
	return runElevatedStreaming(ctx, spec, nil)
}

func runElevatedStreaming(ctx context.Context, spec domain.ToolCommandSpec, emit func(OutputChunk)) (CommandResult, error) {
	const pkexec = "/usr/bin/pkexec"
	if _, err := os.Stat(pkexec); err != nil {
		return CommandResult{}, ErrAuthorizationUnavailable
	}
	started := time.Now()
	cmd := exec.CommandContext(ctx, pkexec, append([]string{spec.Executable}, spec.Args...)...)
	stdout := streamingBuffer{stream: OutputStdout, emit: emit}
	stderr := streamingBuffer{stream: OutputStderr, emit: emit}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := CommandResult{Stdout: RedactText(stdout.String()), Stderr: RedactText(stderr.String()), Duration: time.Since(started)}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return result, ErrAuthorizationCancelled
		}
		return result, err
	}
	return result, nil
}
