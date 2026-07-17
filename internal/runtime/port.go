package runtime

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

func ChoosePort(host string, preferred int) (int, error) {
	addr := fmt.Sprintf("%s:%d", host, preferred)
	listener, err := net.Listen("tcp", addr)
	if err == nil {
		_ = listener.Close()
		return preferred, nil
	}
	listener, err = net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func WaitForHealth(baseURL string, timeout time.Duration) bool {
	client := http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/api/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			_ = resp.Body.Close()
			return true
		}
		if resp != nil {
			_ = resp.Body.Close()
		}
		time.Sleep(150 * time.Millisecond)
	}
	return false
}
