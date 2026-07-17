package runtime

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

func TestCommandRunnerPreservesLiteralArguments(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is Unix-only")
	}
	dir := t.TempDir()
	helper := filepath.Join(dir, "args")
	if err := os.WriteFile(helper, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	forbidden := filepath.Join(dir, "forbidden")
	result, err := (CommandRunner{}).Run(context.Background(), domain.ToolCommandSpec{
		Executable:     helper,
		Args:           []string{"literal", "$(touch " + forbidden + ")"},
		TimeoutSeconds: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Stdout, "$(touch "+forbidden+")") {
		t.Fatalf("stdout = %q", result.Stdout)
	}
	if _, err := os.Stat(forbidden); !os.IsNotExist(err) {
		t.Fatalf("argument executed unexpectedly: %v", err)
	}
}

func TestCommandRunnerTimesOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := (CommandRunner{}).Run(ctx, domain.ToolCommandSpec{
		Executable: "/bin/sleep", Args: []string{"2"}, TimeoutSeconds: 1,
	})
	if err == nil {
		t.Fatal("Run() error = nil")
	}
}

func TestCommandRunnerStreamsOutputBeforeCompletion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is Unix-only")
	}
	dir := t.TempDir()
	helper := filepath.Join(dir, "stream")
	if err := os.WriteFile(helper, []byte("#!/bin/sh\nprintf 'first\\n'\nsleep 0.2\nprintf 'second\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	chunks := make(chan OutputChunk, 4)
	done := make(chan error, 1)
	go func() {
		_, err := (CommandRunner{}).RunStreaming(context.Background(), domain.ToolCommandSpec{
			Executable: helper, TimeoutSeconds: 2,
		}, func(chunk OutputChunk) {
			chunks <- chunk
		})
		done <- err
	}()

	select {
	case chunk := <-chunks:
		if chunk.Stream != OutputStdout || !strings.Contains(chunk.Data, "first") {
			t.Fatalf("first chunk = %#v", chunk)
		}
	case err := <-done:
		t.Fatalf("command completed before first streamed chunk: %v", err)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for streamed output")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRedactText(t *testing.T) {
	got := RedactText("TOKEN=abc PASSWORD=secret path=/tmp")
	if strings.Contains(got, "abc") || strings.Contains(got, "secret") || !strings.Contains(got, "/tmp") {
		t.Fatalf("RedactText() = %q", got)
	}
}
