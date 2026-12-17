package httpserver

import (
	"context"
	"encoding/json"
	"net/http"

	appcommands "github.com/oliver556/skill-king/internal/app/commands"
)

type CommandsService interface {
	List(context.Context) (appcommands.CommandsListResponse, error)
	Save(context.Context, appcommands.SaveCommandRequest) (appcommands.CommandsListResponse, error)
	Delete(context.Context, string) (appcommands.CommandsListResponse, error)
}

func registerCommandRoutes(mux *http.ServeMux, service CommandsService) {
	mux.HandleFunc("GET /api/commands", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Commands service unavailable", "")
			return
		}
		res, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "commands_list_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("POST /api/commands", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Commands service unavailable", "")
			return
		}
		var body appcommands.SaveCommandRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		res, err := service.Save(r.Context(), body)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "command_save_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("DELETE /api/commands/{name}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Commands service unavailable", "")
			return
		}
		ctx := r.Context()
		if r.URL.Query().Get("backup") == "false" || r.URL.Query().Get("skipBackup") == "true" {
			ctx = appcommands.WithSkipBackup(ctx, true)
		}
		res, err := service.Delete(ctx, r.PathValue("name"))
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "command_delete_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
}
