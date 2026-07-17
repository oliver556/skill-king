package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

const maxCommandOutput = 64 << 10

type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
}

type Runner interface {
	Run(context.Context, domain.ToolCommandSpec) (CommandResult, error)
}

type OutputStream string

const (
	OutputStdout OutputStream = "stdout"
	OutputStderr OutputStream = "stderr"
)

type OutputChunk struct {
	Stream OutputStream `json:"stream"`
	Data   string       `json:"data"`
}

type StreamingRunner interface {
	RunStreaming(context.Context, domain.ToolCommandSpec, func(OutputChunk)) (CommandResult, error)
}

type CommandRunner struct{}

func (CommandRunner) Run(parent context.Context, spec domain.ToolCommandSpec) (CommandResult, error) {
	return runCommand(parent, spec, nil)
}

func (CommandRunner) RunStreaming(parent context.Context, spec domain.ToolCommandSpec, emit func(OutputChunk)) (CommandResult, error) {
	return runCommand(parent, spec, emit)
}

func runCommand(parent context.Context, spec domain.ToolCommandSpec, emit func(OutputChunk)) (CommandResult, error) {
	if spec.Executable == "" {
		return CommandResult{}, errors.New("command executable is required")
	}
	timeout := time.Duration(spec.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, spec.Executable, spec.Args...)
	configureProcess(cmd)
	if spec.WorkingDirectory != "" {
		cmd.Dir = spec.WorkingDirectory
	}
	cmd.Env = sanitizedEnvironment(spec)
	stdout := streamingBuffer{stream: OutputStdout, emit: emit}
	stderr := streamingBuffer{stream: OutputStderr, emit: emit}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	started := time.Now()
	err := cmd.Start()
	if err != nil {
		return CommandResult{}, fmt.Errorf("start command: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err = <-done:
	case <-ctx.Done():
		terminateProcess(cmd)
		<-done
		err = ctx.Err()
	}
	result := CommandResult{
		Stdout: RedactText(stdout.String()), Stderr: RedactText(stderr.String()),
		Duration: time.Since(started),
	}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if err != nil {
		return result, fmt.Errorf("command failed: %w", err)
	}
	return result, nil
}

func sanitizedEnvironment(spec domain.ToolCommandSpec) []string {
	removed := make(map[string]struct{}, len(spec.RemovedEnvKeys))
	for _, key := range spec.RemovedEnvKeys {
		removed[strings.ToUpper(key)] = struct{}{}
	}
	values := map[string]string{}
	for _, pair := range os.Environ() {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		if _, drop := removed[strings.ToUpper(key)]; !drop {
			values[key] = value
		}
	}
	for key, value := range spec.Environment {
		values[key] = value
	}
	result := make([]string, 0, len(values))
	for key, value := range values {
		result = append(result, key+"="+value)
	}
	return result
}

type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	original := len(p)
	remaining := maxCommandOutput - b.Len()
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = b.Buffer.Write(p)
	}
	return original, nil
}

type streamingBuffer struct {
	buffer limitedBuffer
	stream OutputStream
	emit   func(OutputChunk)
}

func (b *streamingBuffer) Write(p []byte) (int, error) {
	before := b.buffer.Len()
	written, err := b.buffer.Write(p)
	if b.emit != nil && b.buffer.Len() > before {
		data := append([]byte(nil), b.buffer.Bytes()[before:b.buffer.Len()]...)
		b.emit(OutputChunk{Stream: b.stream, Data: RedactText(string(data))})
	}
	return written, err
}

func (b *streamingBuffer) String() string {
	return b.buffer.String()
}
