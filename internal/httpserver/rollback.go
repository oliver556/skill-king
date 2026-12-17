package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/store"
)

type rollbackPlanRequestDTO struct{}

func registerRollbackRoutes(mux *http.ServeMux, service *appskills.Service) {
	mux.HandleFunc("POST /api/operations/{operationId}/plans/rollback", createRollbackPlanHandler(service))
}

func createRollbackPlanHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		if err := decodeOptionalEmptyJSON(r); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", "invalid rollback Plan request", err.Error())
			return
		}
		operationID := r.PathValue("operationId")
		plan, err := service.CreateRollbackPlan(r.Context(), operationID)
		if err != nil {
			writeRollbackPlanError(w, err)
			return
		}
		if !filepath.IsAbs(plan.TargetPath) {
			writeAPIError(
				w,
				http.StatusUnprocessableEntity,
				"invalid_plan",
				"Rollback Plan target path is not absolute",
				fmt.Sprintf("targetPath must be absolute: %q", plan.TargetPath),
			)
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	}
}

func decodeOptionalEmptyJSON(r *http.Request) error {
	if r.Body == nil {
		return nil
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request *rollbackPlanRequestDTO
	if err := decoder.Decode(&request); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	if request == nil {
		return errors.New("request must be a JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func writeRollbackPlanError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, appskills.ErrPlanServiceUnavailable),
		errors.Is(err, appskills.ErrAuditStoreUnavailable):
		writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "rollback service is unavailable", err.Error())
	case errors.Is(err, appskills.ErrInvalidRollbackRequest):
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid rollback Plan request", err.Error())
	case errors.Is(err, store.ErrOperationNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "Operation was not found", "")
	case errors.Is(err, appskills.ErrRollbackBackupUnavailable):
		writeAPIError(w, http.StatusConflict, "backup_unavailable", "Operation has no available backup for rollback", err.Error())
	case errors.Is(err, appskills.ErrOperationAlreadyRolledBack):
		writeAPIError(w, http.StatusConflict, "already_rolled_back", "Operation has already been rolled back", err.Error())
	case errors.Is(err, appskills.ErrRollbackOperationNotEligible):
		writeAPIError(w, http.StatusConflict, "operation_not_eligible", "Operation cannot be rolled back in its current state", err.Error())
	default:
		writeAPIError(w, http.StatusInternalServerError, "rollback_plan_failed", "Rollback Plan could not be created", err.Error())
	}
}
