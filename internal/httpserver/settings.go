package httpserver

import (
	"context"
	"errors"
	"net/http"

	appsettings "github.com/oliver556/skill-king/internal/app/settings"
)

type SettingsService interface {
	Get(context.Context) appsettings.Snapshot
	Update(context.Context, appsettings.UpdateRequest) (appsettings.Snapshot, error)
}

func registerSettingsRoutes(mux *http.ServeMux, service SettingsService) {
	mux.HandleFunc("GET /api/settings", getSettingsHandler(service))
	mux.HandleFunc("PUT /api/settings", updateSettingsHandler(service))
}

func getSettingsHandler(service SettingsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "settings service is unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, service.Get(r.Context()))
	}
}

func updateSettingsHandler(service SettingsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "settings service is unavailable", "")
			return
		}
		request, err := decodeRequiredJSON[appsettings.UpdateRequest](r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid settings request", err.Error())
			return
		}
		updated, err := service.Update(r.Context(), request)
		if errors.Is(err, appsettings.ErrInvalidSettings) {
			writeAPIError(w, http.StatusBadRequest, "invalid_settings", "invalid settings values", err.Error())
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "settings_save_failed", "settings could not be saved", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, updated)
	}
}
