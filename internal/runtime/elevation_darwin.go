//go:build darwin

package runtime

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func runElevated(ctx context.Context, spec domain.ToolCommandSpec) (CommandResult, error) {
	return runElevatedStreaming(ctx, spec, nil)
}

func runElevatedStreaming(ctx context.Context, spec domain.ToolCommandSpec, emit func(OutputChunk)) (CommandResult, error) {
	parts := []string{shellQuote(spec.Executable)}
	for _, arg := range spec.Args {
		parts = append(parts, shellQuote(arg))
	}
	outputFile, err := os.CreateTemp("", "skill-king-elevated-*.log")
	if err != nil {
		return CommandResult{}, fmt.Errorf("create elevated output file: %w", err)
	}
	outputPath := outputFile.Name()
	if err := outputFile.Close(); err != nil {
		_ = os.Remove(outputPath)
		return CommandResult{}, fmt.Errorf("close elevated output file: %w", err)
	}
	defer os.Remove(outputPath)
	command := strings.Join(parts, " ") + " > " + shellQuote(outputPath) + " 2>&1"
	script := "do shell script " + strconv.Quote(command) + " with administrator privileges"
	started := time.Now()
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script)
	var scriptOutput bytes.Buffer
	cmd.Stdout = &scriptOutput
	cmd.Stderr = &scriptOutput
	if err := cmd.Start(); err != nil {
		return CommandResult{}, fmt.Errorf("start authorization request: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	var offset int64
	for {
		select {
		case err = <-done:
			offset = emitElevatedOutput(outputPath, offset, emit)
			_ = offset
			goto complete
		case <-ticker.C:
			offset = emitElevatedOutput(outputPath, offset, emit)
		case <-ctx.Done():
			err = <-done
			goto complete
		}
	}

complete:
	output, readErr := os.ReadFile(outputPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		return CommandResult{}, fmt.Errorf("read elevated output: %w", readErr)
	}
	redactedScriptOutput := RedactText(scriptOutput.String())
	if emit != nil && redactedScriptOutput != "" {
		emit(OutputChunk{Stream: OutputStderr, Data: redactedScriptOutput})
	}
	result := CommandResult{Stdout: RedactText(string(output)), Stderr: redactedScriptOutput, Duration: time.Since(started)}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if err != nil {
		if strings.Contains(scriptOutput.String(), "User canceled") || strings.Contains(err.Error(), "-128") {
			return result, ErrAuthorizationCancelled
		}
		return result, fmt.Errorf("elevated command failed: %w", err)
	}
	return result, nil
}

func emitElevatedOutput(path string, offset int64, emit func(OutputChunk)) int64 {
	file, err := os.Open(path)
	if err != nil {
		return offset
	}
	defer file.Close()
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return offset
	}
	data, err := io.ReadAll(file)
	if err != nil || len(data) == 0 {
		return offset
	}
	if emit != nil {
		emit(OutputChunk{Stream: OutputStdout, Data: RedactText(string(data))})
	}
	return offset + int64(len(data))
}
