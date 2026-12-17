// REQ-015: 统一滚动应用日志与流式推送存储
package applog

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

const maxLogSize = 5 << 20

type Entry struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Module    string    `json:"module"`
	Message   string    `json:"message"`
}

type Store struct {
	path string
	now  func() time.Time

	mu          sync.Mutex
	subscribers map[chan Entry]struct{}
}

func NewStore(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("application log path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create application log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open application log: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	return &Store{path: path, now: time.Now, subscribers: map[chan Entry]struct{}{}}, nil
}

func (s *Store) Log(level, module, message string) {
	entry := Entry{
		Timestamp: s.now().UTC(),
		Level:     level,
		Module:    module,
		Message:   appruntime.RedactText(message),
	}
	payload, err := json.Marshal(entry)
	if err != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.rotateLocked()
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err == nil {
		_, _ = file.Write(append(payload, '\n'))
		_ = file.Close()
	}
	for subscriber := range s.subscribers {
		select {
		case subscriber <- entry:
		default:
		}
	}
}

func (s *Store) Tail(limit int) ([]Entry, error) {
	if limit <= 0 {
		limit = 200
	}
	file, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	entries := make([]Entry, 0, limit)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			entry = Entry{Level: "info", Module: "app", Message: appruntime.RedactText(scanner.Text())}
		}
		entries = append(entries, entry)
		if len(entries) > limit {
			copy(entries, entries[len(entries)-limit:])
			entries = entries[:limit]
		}
	}
	return entries, scanner.Err()
}

func (s *Store) Subscribe(ctx context.Context) <-chan Entry {
	stream := make(chan Entry, 128)
	s.mu.Lock()
	s.subscribers[stream] = struct{}{}
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		if _, ok := s.subscribers[stream]; ok {
			delete(s.subscribers, stream)
			close(stream)
		}
		s.mu.Unlock()
	}()
	return stream
}

func (s *Store) rotateLocked() {
	info, err := os.Stat(s.path)
	if err != nil || info.Size() < maxLogSize {
		return
	}
	_ = os.Remove(s.path + ".1")
	_ = os.Rename(s.path, s.path+".1")
}
