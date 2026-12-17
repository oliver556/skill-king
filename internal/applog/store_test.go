// TC-022: 统一应用日志滚动记录与流式追踪
package applog

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStorePersistsTailAndStreamsNewEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "application.log")
	store, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream := store.Subscribe(ctx)
	store.Log("info", "http", "TOKEN=secret GET /api/tools 200")

	select {
	case entry := <-stream:
		if entry.Module != "http" || strings.Contains(entry.Message, "secret") {
			t.Fatalf("stream entry = %#v", entry)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for streamed application log")
	}

	reopened, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := reopened.Tail(20)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Module != "http" || strings.Contains(entries[0].Message, "secret") {
		t.Fatalf("tail = %#v", entries)
	}
}
