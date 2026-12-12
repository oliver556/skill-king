package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	appplugins "github.com/oliver556/skill-king/internal/app/plugins"
	"github.com/oliver556/skill-king/internal/domain"
)

type PluginService interface {
	List(context.Context) (appplugins.Snapshot, error)
	Scan(context.Context) (appplugins.Snapshot, error)
	Get(context.Context, string) (appplugins.Plugin, error)
	CreatePlan(context.Context, appplugins.PlanRequest) (domain.Plan, error)
	GetPlan(string) (domain.Plan, error)
	ApplyPlan(context.Context, string) (appplugins.ApplyResult, error)
	ListOperations(context.Context) ([]domain.Operation, error)
}

type pluginPlanRequestDTO struct {
	ExpectedContentHash string `json:"expectedContentHash"`
}

func registerPluginRoutes(mux *http.ServeMux, service PluginService) {
	mux.HandleFunc("GET /api/plugins", listPluginsHandler(service))
	mux.HandleFunc("POST /api/plugins/scan", scanPluginsHandler(service))
	mux.HandleFunc("GET /api/plugins/{pluginId}", getPluginHandler(service))
	mux.HandleFunc("POST /api/plugins/{pluginId}/plans/enable", createPluginPlanHandler(service, domain.PlanKindPluginEnable))
	mux.HandleFunc("POST /api/plugins/{pluginId}/plans/disable", createPluginPlanHandler(service, domain.PlanKindPluginDisable))
	mux.HandleFunc("POST /api/plugins/{pluginId}/plans/update", createPluginPlanHandler(service, domain.PlanKindPluginUpdate))
	mux.HandleFunc("POST /api/plugins/{pluginId}/plans/uninstall", createPluginPlanHandler(service, domain.PlanKindPluginUninstall))
	mux.HandleFunc("GET /api/plugin-operations", listPluginOperationsHandler(service))
}

func listPluginsHandler(service PluginService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Plugin service is unavailable", "")
			return
		}
		snapshot, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "plugin_scan_failed", "Plugin inventory could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, snapshot)
	}
}

func scanPluginsHandler(service PluginService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Plugin service is unavailable", "")
			return
		}
		snapshot, err := service.Scan(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "plugin_scan_failed", "Plugin scan failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, snapshot)
	}
}

func getPluginHandler(service PluginService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Plugin service is unavailable", "")
			return
		}
		plugin, err := service.Get(r.Context(), r.PathValue("pluginId"))
		if errors.Is(err, appplugins.ErrPluginNotFound) {
			writeAPIError(w, http.StatusNotFound, "not_found", "Plugin was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "plugin_load_failed", "Plugin could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, plugin)
	}
}

func createPluginPlanHandler(service PluginService, kind domain.PlanKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Plugin service is unavailable", "")
			return
		}
		var body pluginPlanRequestDTO
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || strings.TrimSpace(body.ExpectedContentHash) == "" {
			detail := "expectedContentHash is required"
			if err != nil {
				detail = fmt.Sprintf("invalid JSON: %v", err)
			}
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid Plugin Plan request", detail)
			return
		}
		plan, err := service.CreatePlan(r.Context(), appplugins.PlanRequest{
			PluginID: r.PathValue("pluginId"), Kind: kind, ExpectedContentHash: body.ExpectedContentHash,
		})
		if err != nil {
			writePluginPlanError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	}
}

func listPluginOperationsHandler(service PluginService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Plugin service is unavailable", "")
			return
		}
		operations, err := service.ListOperations(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "operation_load_failed", "Plugin operations could not be loaded", err.Error())
			return
		}
		items := make([]any, 0, len(operations))
		for _, operation := range operations {
			items = append(items, operationDTO(operation))
		}
		writeJSON(w, http.StatusOK, map[string]any{"operations": items})
	}
}

func writePluginPlanError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, appplugins.ErrPluginNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "Plugin was not found", "")
	case errors.Is(err, appplugins.ErrPluginStateStale):
		writeAPIError(w, http.StatusConflict, "plugin_state_stale", "Plugin state changed", err.Error())
	case errors.Is(err, appplugins.ErrPluginOperationUnavailable):
		writeAPIError(w, http.StatusUnprocessableEntity, "plugin_operation_unavailable", "Plugin operation is unavailable", err.Error())
	default:
		writeAPIError(w, http.StatusInternalServerError, "plugin_plan_failed", "Plugin Plan could not be created", err.Error())
	}
}
