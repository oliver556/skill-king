package httpserver

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/oliver556/skill-king/internal/applog"
)

func TestApplicationLogRoutesListAndStream(t *testing.T) {
	store, err := applog.NewStore(t.TempDir() + "/application.log")
	if err != nil {
		t.Fatal(err)
	}
	store.Log("info", "startup", "ready")
	router := NewRouterWithApplicationLogs("", nil, nil, store)

	t.Run("list", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/logs/application?limit=20", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
		}
		var body struct {
			Entries []applog.Entry `json:"entries"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Entries) == 0 || body.Entries[0].Module != "startup" {
			t.Fatalf("entries = %#v", body.Entries)
		}
	})

	t.Run("stream", func(t *testing.T) {
		server := httptest.NewServer(router)
		defer server.Close()
		response, err := server.Client().Get(server.URL + "/api/logs/application/stream")
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
			t.Fatalf("content type = %q", got)
		}
		go store.Log("warn", "adapter", "update available")
		scanner := bufio.NewScanner(response.Body)
		deadline := time.After(time.Second)
		for {
			select {
			case <-deadline:
				t.Fatal("timed out waiting for application log SSE")
			default:
				if scanner.Scan() && strings.Contains(scanner.Text(), `"module":"adapter"`) {
					return
				}
			}
		}
	})
}
