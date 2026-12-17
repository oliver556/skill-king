package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
)

type MCPService interface {
	List(context.Context) (appmcp.MCPListResponse, error)
	FixIssue(context.Context, string, string) (appmcp.MCPListResponse, error)
	UpsertServer(context.Context, appmcp.UpsertServerRequest) (appmcp.MCPListResponse, error)
	DeleteServer(context.Context, string, bool) (appmcp.MCPListResponse, error)
}

func registerMCPRoutes(mux *http.ServeMux, service MCPService) {
	mux.HandleFunc("GET /api/mcp/servers", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		res, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "mcp_list_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("POST /api/mcp/servers", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.UpsertServerRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		res, err := service.UpsertServer(r.Context(), body)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "mcp_upsert_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/fix", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body struct {
			Harness string `json:"harness"`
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
		res, err := service.FixIssue(r.Context(), r.PathValue("id"), body.Harness)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "mcp_fix_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("DELETE /api/mcp/servers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		skipBackup := r.URL.Query().Get("backup") == "false" || r.URL.Query().Get("skipBackup") == "true"
		res, err := service.DeleteServer(r.Context(), r.PathValue("id"), skipBackup)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "mcp_delete_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
}
