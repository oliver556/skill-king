package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/oliver556/skill-king/internal/applog"
)

func registerApplicationLogRoutes(mux *http.ServeMux, logs *applog.Store) {
	mux.HandleFunc("GET /api/logs/application", listApplicationLogsHandler(logs))
	mux.HandleFunc("GET /api/logs/application/stream", streamApplicationLogsHandler(logs))
}

func listApplicationLogsHandler(logs *applog.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if logs == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "application logs are unavailable", "")
			return
		}
		limit := 200
		if requested, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && requested > 0 {
			limit = min(requested, 1000)
		}
		entries, err := logs.Tail(limit)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "application_logs_failed", "application logs could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
	}
}

func streamApplicationLogsHandler(logs *applog.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if logs == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "application logs are unavailable", "")
			return
		}
		stream, ok := startSSE(w)
		if !ok {
			writeAPIError(w, http.StatusInternalServerError, "stream_unsupported", "streaming is unavailable", "")
			return
		}
		entries := logs.Subscribe(r.Context())
		for {
			select {
			case <-r.Context().Done():
				return
			case entry, open := <-entries:
				if !open || !writeSSE(stream, "application-log", entry) {
					return
				}
			}
		}
	}
}

type sseStream struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

func startSSE(w http.ResponseWriter) (sseStream, bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return sseStream{}, false
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(": connected\n\n"))
	flusher.Flush()
	return sseStream{w: w, flusher: flusher}, true
}

func writeSSE(stream sseStream, event string, payload any) bool {
	data, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	if _, err := stream.w.Write([]byte("event: " + event + "\ndata: " + string(data) + "\n\n")); err != nil {
		return false
	}
	stream.flusher.Flush()
	return true
}
