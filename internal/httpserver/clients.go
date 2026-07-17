package httpserver

import (
	"context"
	"net/http"

	"github.com/oliver556/skill-king/internal/domain"
)

type ClientService interface {
	List(context.Context) (domain.ClientList, error)
	Scan(context.Context) (domain.ClientList, error)
}

func registerClientRoutes(mux *http.ServeMux, service ClientService) {
	mux.HandleFunc("GET /api/clients", listClientsHandler(service))
	mux.HandleFunc("POST /api/clients/scan", scanClientsHandler(service))
}

func listClientsHandler(service ClientService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "client inventory is unavailable", "")
			return
		}
		list, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "client_scan_failed", "clients could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func scanClientsHandler(service ClientService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "client inventory is unavailable", "")
			return
		}
		list, err := service.Scan(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "client_scan_failed", "clients could not be scanned", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}
