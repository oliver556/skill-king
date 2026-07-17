package runtime

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestLoadStateReturnsNotFoundForMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.json")

	got, found, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if found {
		t.Fatalf("LoadState() found = true, want false; state = %#v", got)
	}
}

func TestWriteStateAndLoadStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "runtime.json")
	want := State{
		PID:       4242,
		Host:      "127.0.0.1",
		Port:      8123,
		BaseURL:   "http://127.0.0.1:8123",
		Version:   "1.2.3",
		StartedAt: time.Date(2026, time.July, 15, 8, 30, 0, 0, time.UTC),
	}

	if err := WriteState(path, want); err != nil {
		t.Fatalf("WriteState() error = %v", err)
	}
	got, found, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if !found {
		t.Fatal("LoadState() found = false, want true")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadState() = %#v, want %#v", got, want)
	}
}

func TestLoadStateRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.json")
	if err := os.WriteFile(path, []byte("not-json"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, found, err := LoadState(path); err == nil {
		t.Fatalf("LoadState() error = nil, want invalid JSON error; found = %v", found)
	}
}

func TestClearStateIsIdempotent(t *testing.T) {
	t.Run("existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "runtime.json")
		if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		for i := 0; i < 2; i++ {
			if err := ClearState(path); err != nil {
				t.Fatalf("ClearState() call %d error = %v", i+1, err)
			}
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("state file still exists or Stat failed: %v", err)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "runtime.json")
		for i := 0; i < 2; i++ {
			if err := ClearState(path); err != nil {
				t.Fatalf("ClearState() call %d error = %v", i+1, err)
			}
		}
	})
}
