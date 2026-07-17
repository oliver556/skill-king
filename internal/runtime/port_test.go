package runtime

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestChoosePortUsesPreferredPortWhenAvailable(t *testing.T) {
	listener := listenOnEphemeralPort(t)
	preferred := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}

	got, err := ChoosePort("127.0.0.1", preferred)
	if err != nil {
		t.Fatalf("ChoosePort() error = %v", err)
	}
	if got != preferred {
		t.Fatalf("ChoosePort() = %d, want preferred port %d", got, preferred)
	}
}

func TestChoosePortFallsBackWhenPreferredPortIsOccupied(t *testing.T) {
	occupied := listenOnEphemeralPort(t)
	defer occupied.Close()
	preferred := occupied.Addr().(*net.TCPAddr).Port

	got, err := ChoosePort("127.0.0.1", preferred)
	if err != nil {
		t.Fatalf("ChoosePort() error = %v", err)
	}
	if got == preferred {
		t.Fatalf("ChoosePort() = occupied preferred port %d", got)
	}

	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(got)))
	if err != nil {
		t.Fatalf("fallback port %d is not available: %v", got, err)
	}
	_ = listener.Close()
}

func TestWaitForHealthReturnsTrueForHealthyServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	if !WaitForHealth(server.URL, time.Second) {
		t.Fatal("WaitForHealth() = false, want true")
	}
}

func TestWaitForHealthReturnsFalseAfterTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if WaitForHealth(server.URL, 25*time.Millisecond) {
		t.Fatal("WaitForHealth() = true, want false")
	}
}

func listenOnEphemeralPort(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on ephemeral port: %v", err)
	}
	return listener
}
