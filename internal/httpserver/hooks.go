package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	apphooks "github.com/oliver556/skill-king/internal/app/hooks"
)

type HooksService interface {
	List(context.Context) (apphooks.HooksListResponse, error)
	Clean(context.Context, []string, bool) (apphooks.CleanResult, error)
}

func registerHookRoutes(mux *http.ServeMux, service HooksService) {
	mux.HandleFunc("GET /api/hooks", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Hooks service unavailable", "")
			return
		}
		res, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "hooks_list_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("POST /api/hooks/clean", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Hooks service unavailable", "")
			return
		}
		var body struct {
			IDs    []string `json:"ids"`
			Backup bool     `json:"backup"`
		}
		if r.Body != nil {
			dec := json.NewDecoder(r.Body)
			if err := dec.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
				writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
				return
			} else if err == nil {
				if extraErr := dec.Decode(&struct{}{}); !errors.Is(extraErr, io.EOF) {
					writeAPIError(w, http.StatusBadRequest, "invalid_json", "unexpected trailing JSON data", "")
					return
				}
			}
		}
		res, err := service.Clean(r.Context(), body.IDs, body.Backup)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "hooks_clean_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
}
