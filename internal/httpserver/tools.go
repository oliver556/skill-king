package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/oliver556/skill-king/internal/aitool"
	apptools "github.com/oliver556/skill-king/internal/app/tools"
	"github.com/oliver556/skill-king/internal/domain"
)

type ToolService interface {
	List(context.Context) (apptools.ToolList, error)
	Get(context.Context, domain.ToolID) (domain.ToolSnapshot, error)
	Scan(context.Context, bool) (apptools.ToolList, error)
	GetSettings(context.Context) domain.ToolSettingsView
	UpdateSettings(context.Context, domain.ToolSettings) (domain.ToolSettingsView, error)
	StartAction(context.Context, domain.ToolID, domain.ToolAction, aitool.ActionRequest, string) (domain.ToolOperation, error)
	GetOperation(string) (domain.ToolOperation, error)
	ListOperations() []domain.ToolOperation
	SubscribeOperation(context.Context, string) (<-chan apptools.OperationStreamEvent, error)
}

func registerToolRoutes(mux *http.ServeMux, service ToolService) {
	mux.HandleFunc("GET /api/tools", listToolsHandler(service))
	mux.HandleFunc("GET /api/tools/settings", getToolSettingsHandler(service))
	mux.HandleFunc("PUT /api/tools/settings", updateToolSettingsHandler(service))
	mux.HandleFunc("GET /api/tools/{toolId}", getToolHandler(service))
	mux.HandleFunc("POST /api/tools/scan", scanToolsHandler(service))
	for _, action := range []domain.ToolAction{domain.ToolActionInstall, domain.ToolActionUpdate, domain.ToolActionRepair, domain.ToolActionUninstall} {
		mux.HandleFunc("POST /api/tools/{toolId}/actions/"+string(action), toolActionHandler(service, action))
	}
	mux.HandleFunc("GET /api/tool-operations", listToolOperationsHandler(service))
	mux.HandleFunc("GET /api/tool-operations/{operationId}", getToolOperationHandler(service))
	mux.HandleFunc("GET /api/tool-operations/{operationId}/stream", streamToolOperationHandler(service))
}

func getToolSettingsHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, service.GetSettings(r.Context()))
	}
}

func updateToolSettingsHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		request, err := decodeRequiredJSON[domain.ToolSettings](r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid tool settings request", err.Error())
			return
		}
		updated, err := service.UpdateSettings(r.Context(), request)
		if errors.Is(err, apptools.ErrInvalidSettings) {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid tool settings", err.Error())
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_settings_save_failed", "tool settings could not be saved", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, updated)
	}
}

func streamToolOperationHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		events, err := service.SubscribeOperation(r.Context(), r.PathValue("operationId"))
		if errors.Is(err, apptools.ErrOperationNotFound) {
			writeAPIError(w, http.StatusNotFound, "tool_operation_not_found", "tool operation was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_operation_stream_failed", "tool operation output could not be streamed", err.Error())
			return
		}
		stream, ok := startSSE(w)
		if !ok {
			writeAPIError(w, http.StatusInternalServerError, "stream_unsupported", "streaming is unavailable", "")
			return
		}
		for {
			select {
			case <-r.Context().Done():
				return
			case event, open := <-events:
				if !open || !writeSSE(stream, "operation", event) {
					return
				}
			}
		}
	}
}

func listToolsHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		list, err := service.List(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_scan_failed", "tools could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func getToolHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		id := domain.ToolID(r.PathValue("toolId"))
		if !id.Valid() {
			writeAPIError(w, http.StatusNotFound, "tool_not_found", "tool was not found", "")
			return
		}
		tool, err := service.Get(r.Context(), id)
		if errors.Is(err, apptools.ErrToolNotFound) {
			writeAPIError(w, http.StatusNotFound, "tool_not_found", "tool was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_scan_failed", "tool could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, tool)
	}
}

func scanToolsHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		var request struct {
			RefreshVersions bool `json:"refreshVersions"`
		}
		decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil && !errors.Is(err, io.EOF) {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid scan request", err.Error())
			return
		}
		list, err := service.Scan(r.Context(), request.RefreshVersions)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_scan_failed", "tools could not be scanned", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func toolActionHandler(service ToolService, action domain.ToolAction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		id := domain.ToolID(r.PathValue("toolId"))
		if !id.Valid() {
			writeAPIError(w, http.StatusNotFound, "tool_not_found", "tool was not found", "")
			return
		}
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "Idempotency-Key is required", "")
			return
		}
		request, err := decodeRequiredJSON[struct {
			Version               string                    `json:"version"`
			Channel               domain.ToolInstallChannel `json:"channel"`
			ForceOfficialRegistry bool                      `json:"forceOfficialRegistry"`
		}](r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid action request", err.Error())
			return
		}
		op, err := service.StartAction(r.Context(), id, action, aitool.ActionRequest{
			Version:               request.Version,
			Channel:               request.Channel,
			ForceOfficialRegistry: request.ForceOfficialRegistry,
		}, key)
		switch {
		case errors.Is(err, aitool.ErrActionNotSupported):
			writeAPIError(w, http.StatusBadRequest, "action_not_supported", "tool action is not supported", "")
			return
		case errors.Is(err, aitool.ErrChannelUnavailable):
			writeAPIError(w, http.StatusUnprocessableEntity, "install_channel_unavailable", "install channel is unavailable", err.Error())
			return
		case errors.Is(err, apptools.ErrOperationConflict), errors.Is(err, apptools.ErrIdempotencyConflict):
			writeAPIError(w, http.StatusConflict, "tool_operation_conflict", "tool operation conflicts with active work", err.Error())
			return
		case err != nil:
			writeAPIError(w, http.StatusInternalServerError, "tool_operation_failed", "tool operation could not start", err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"operationId": op.ID, "toolId": op.ToolID, "action": op.Action, "status": op.Status})
	}
}

func listToolOperationsHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"operations": service.ListOperations()})
	}
}

func getToolOperationHandler(service ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "tool service is unavailable", "")
			return
		}
		op, err := service.GetOperation(r.PathValue("operationId"))
		if errors.Is(err, apptools.ErrOperationNotFound) {
			writeAPIError(w, http.StatusNotFound, "tool_operation_not_found", "tool operation was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "tool_operation_load_failed", "tool operation could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, op)
	}
}
