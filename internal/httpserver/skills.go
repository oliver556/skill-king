package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/httpserver/openapi"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	"github.com/oliver556/skill-king/internal/store"
)

func registerSkillRoutes(mux *http.ServeMux, service *appskills.Service, plugins PluginService, mcp MCPService) {
	mux.HandleFunc("GET /api/skills", listSkillsHandler(service))
	mux.HandleFunc("GET /api/skills/{skillId}", getSkillHandler(service))
	mux.HandleFunc("PATCH /api/skills/{skillId}/source", updateSkillSourceHandler(service))
	mux.HandleFunc("POST /api/skills/scan", scanSkillsHandler(service))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/adopt", createPlanHandler(service, domain.PlanKindAdopt))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/edit", createPlanHandler(service, domain.PlanKindEdit))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/delete", createPlanHandler(service, domain.PlanKindDelete))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/copy", createPlanHandler(service, domain.PlanKindCopy))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/update", createPlanHandler(service, domain.PlanKindUpdate))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/bind", createPlanHandler(service, domain.PlanKindBind))
	mux.HandleFunc("POST /api/skills/{skillId}/plans/unbind", createPlanHandler(service, domain.PlanKindUnbind))
	mux.HandleFunc("GET /api/plans/{planId}", getPlanHandler(service, mcp))
	mux.HandleFunc("POST /api/plans/{planId}/apply", applyPlanHandler(service, plugins, mcp))
	mux.HandleFunc("GET /api/operations", listOperationsHandler(service))
	mux.HandleFunc("GET /api/operations/{operationId}", getOperationHandler(service))
}

type skillBindPlanRequestDTO struct {
	Harness             openapi.HarnessKind    `json:"harness"`
	Scope               openapi.UserSkillScope `json:"scope"`
	ExpectedContentHash string                 `json:"expectedContentHash"`
}

type skillUnbindPlanRequestDTO struct {
	Harness             openapi.HarnessKind        `json:"harness"`
	Scope               openapi.WritableSkillScope `json:"scope"`
	ExpectedContentHash string                     `json:"expectedContentHash"`
}

type skillScanRequestDTO struct{}

type skillPlanDTO struct {
	Id                  string                       `json:"id"`
	SkillId             string                       `json:"skillId,omitempty"`
	PluginId            string                       `json:"pluginId,omitempty"`
	McpServerId         string                       `json:"mcpServerId,omitempty"`
	RollbackOperationId *string                      `json:"rollbackOperationId,omitempty"`
	Kind                openapi.SkillPlanKind        `json:"kind"`
	Status              openapi.SkillPlanStatus      `json:"status"`
	SnapshotId          string                       `json:"snapshotId"`
	PlanHash            string                       `json:"planHash"`
	Harness             *openapi.HarnessKind         `json:"harness,omitempty"`
	Scope               *openapi.WritableSkillScope  `json:"scope,omitempty"`
	Marketplace         *openapi.MarketplaceIdentity `json:"marketplace,omitempty"`
	Mcp                 *openapi.MCPPlanContext      `json:"mcp,omitempty"`
	BindingTargets      []openapi.SkillBindingTarget `json:"bindingTargets,omitempty"`
	SourcePath          openapi.AbsolutePath         `json:"sourcePath"`
	TargetPath          openapi.AbsolutePath         `json:"targetPath"`
	ExpectedContentHash string                       `json:"expectedContentHash"`
	ResultContentHash   *string                      `json:"resultContentHash,omitempty"`
	BaseContentHash     *string                      `json:"baseContentHash,omitempty"`
	IncomingContentHash *string                      `json:"incomingContentHash,omitempty"`
	TargetRevision      *string                      `json:"targetRevision,omitempty"`
	UpdateStrategy      *openapi.SkillUpdateStrategy `json:"updateStrategy,omitempty"`
	FileChanges         *[]openapi.SkillFileChange   `json:"fileChanges,omitempty"`
	Risks               []string                     `json:"risks"`
	Conflicts           []openapi.SkillPlanConflict  `json:"conflicts"`
	Actions             []openapi.SkillPlanAction    `json:"actions"`
	CanApply            bool                         `json:"canApply"`
	CreatedAt           time.Time                    `json:"createdAt"`
	ExpiresAt           time.Time                    `json:"expiresAt"`
	AppliedAt           *time.Time                   `json:"appliedAt,omitempty"`
}

type skillPlanApplyErrorResponseDTO struct {
	openapi.ErrorResponse
	OperationId *string `json:"operationId,omitempty"`
}

func createPlanHandler(service *appskills.Service, kind domain.PlanKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		request, status, err := decodePlanRequest(r, kind)
		if err != nil {
			code := "invalid_request"
			if status == http.StatusBadRequest && strings.HasPrefix(err.Error(), "invalid JSON:") {
				code = "invalid_json"
			}
			if strings.HasPrefix(err.Error(), "invalid project context:") {
				code = "invalid_project_context"
			}
			writeAPIError(w, status, code, "invalid Plan request", err.Error())
			return
		}
		request.SkillID = r.PathValue("skillId")
		plan, err := service.CreatePlan(request)
		if err != nil {
			writePlanError(w, err)
			return
		}
		if !filepath.IsAbs(plan.TargetPath) {
			writeAPIError(
				w,
				http.StatusUnprocessableEntity,
				"invalid_plan",
				"Plan target path is not absolute",
				fmt.Sprintf("targetPath must be absolute: %q", plan.TargetPath),
			)
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	}
}

func decodePlanRequest(
	r *http.Request,
	kind domain.PlanKind,
) (appskills.PlanRequest, int, error) {
	request := appskills.PlanRequest{Kind: kind}
	if kind == domain.PlanKindAdopt || kind == domain.PlanKindCopy {
		body, err := decodeRequiredJSON[openapi.SkillAdoptPlanRequest](r)
		if err != nil {
			return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
		}
		if strings.TrimSpace(body.ExpectedContentHash) == "" {
			return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("expectedContentHash is required")
		}
		request.ExpectedContentHash = body.ExpectedContentHash
		return request, 0, nil
	}
	if kind == domain.PlanKindDelete {
		body, err := decodeRequiredJSON[openapi.SkillDeletePlanRequest](r)
		if err != nil {
			return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
		}
		if strings.TrimSpace(body.ExpectedContentHash) == "" {
			return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("expectedContentHash is required")
		}
		request.ExpectedContentHash = body.ExpectedContentHash
		return request, 0, nil
	}
	if kind == domain.PlanKindEdit {
		body, err := decodeRequiredJSON[openapi.SkillEditPlanRequest](r)
		if err != nil {
			return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
		}
		if strings.TrimSpace(body.ExpectedContentHash) == "" || strings.TrimSpace(body.DocumentRaw) == "" {
			return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("expectedContentHash and documentRaw are required")
		}
		request.ExpectedContentHash = body.ExpectedContentHash
		request.DocumentRaw = body.DocumentRaw
		return request, 0, nil
	}
	if kind == domain.PlanKindUpdate {
		body, err := decodeRequiredJSON[openapi.SkillUpdatePlanRequest](r)
		if err != nil {
			return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
		}
		if strings.TrimSpace(body.ExpectedContentHash) == "" || !body.Strategy.Valid() {
			return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("expectedContentHash and valid strategy are required")
		}
		request.ExpectedContentHash = body.ExpectedContentHash
		request.UpdateStrategy = domain.SkillUpdateStrategy(body.Strategy)
		return request, 0, nil
	}

	if kind == domain.PlanKindBind {
		body, err := decodeRequiredJSON[skillBindPlanRequestDTO](r)
		if err != nil {
			return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
		}
		if !body.Harness.Valid() || !body.Scope.Valid() || strings.TrimSpace(body.ExpectedContentHash) == "" {
			return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("harness, scope, and expectedContentHash are required")
		}
		request.Harness = domain.HarnessKind(body.Harness)
		request.Scope = domain.Scope(body.Scope)
		request.ExpectedContentHash = body.ExpectedContentHash
		return request, 0, nil
	}

	body, err := decodeRequiredJSON[skillUnbindPlanRequestDTO](r)
	if err != nil {
		return appskills.PlanRequest{}, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err)
	}
	if !body.Harness.Valid() || !body.Scope.Valid() || strings.TrimSpace(body.ExpectedContentHash) == "" {
		return appskills.PlanRequest{}, http.StatusBadRequest, errors.New("harness, scope, and expectedContentHash are required")
	}
	request.Harness = domain.HarnessKind(body.Harness)
	request.Scope = domain.Scope(body.Scope)
	request.ExpectedContentHash = body.ExpectedContentHash
	return request, 0, nil
}

func decodeRequiredJSON[T any](r *http.Request) (T, error) {
	var zero T
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request *T
	if err := decoder.Decode(&request); err != nil {
		return zero, err
	}
	if request == nil {
		return zero, errors.New("request must be a JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return zero, errors.New("multiple JSON values")
		}
		return zero, err
	}
	return *request, nil
}

func updateSkillSourceHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		body, err := decodeRequiredJSON[openapi.SkillSourceUpdateRequest](r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", "invalid source update request", err.Error())
			return
		}
		if !body.Mode.Valid() {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid source update mode", string(body.Mode))
			return
		}
		req := appskills.SkillSourceUpdateRequest{
			Mode:        appskills.SkillSourceUpdateMode(body.Mode),
			CustomGroup: body.CustomGroup,
		}
		if body.RepositoryUrl != nil {
			req.RepositoryURL = *body.RepositoryUrl
		}
		if body.SourcePath != nil {
			req.SourcePath = *body.SourcePath
		}
		updated, err := service.UpdateSkillSource(r.PathValue("skillId"), req)
		if errors.Is(err, appskills.ErrInvalidSkillSource) {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid source update request", err.Error())
			return
		}
		if errors.Is(err, appskills.ErrSkillNotFound) {
			writeAPIError(w, http.StatusNotFound, "not_found", "Skill was not found", "")
			return
		}
		if errors.Is(err, appskills.ErrSkillSourceNotManaged) {
			writeAPIError(w, http.StatusConflict, "skill_not_managed", "Skill must be managed before updating source", err.Error())
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "source_update_failed", "Skill source could not be updated", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, skillDetail(updated))
	}
}

func getPlanHandler(service *appskills.Service, mcp MCPService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		planID := r.PathValue("planId")
		if mcp != nil {
			plan, err := mcp.GetPlan(planID)
			if err == nil && plan.Kind.MCP() {
				writeJSON(w, http.StatusOK, skillPlan(plan))
				return
			}
		}
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		plan, err := service.GetPlan(planID)
		if errors.Is(err, store.ErrPlanNotFound) {
			writeAPIError(w, http.StatusNotFound, "not_found", "Plan was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "plan_load_failed", "Plan could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, skillPlan(plan))
	}
}

func applyPlanHandler(service *appskills.Service, plugins PluginService, mcp MCPService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		planID := r.PathValue("planId")
		if plugins != nil {
			plan, planErr := plugins.GetPlan(planID)
			if planErr == nil && plan.Kind.Plugin() {
				result, err := plugins.ApplyPlan(r.Context(), plan.ID)
				if err != nil {
					writeApplyError(w, result.Operation.ID, err)
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"operationId":    result.Operation.ID,
					"planId":         result.Operation.PlanID,
					"applied":        result.Operation.Status == domain.OperationStatusSucceeded,
					"rolledBack":     result.Operation.RolledBack,
					"pluginSnapshot": result.Snapshot,
				})
				return
			}
		}
		if mcp != nil {
			plan, planErr := mcp.GetPlan(planID)
			if planErr == nil && plan.Kind.MCP() {
				result, err := mcp.ApplyPlan(r.Context(), plan.ID)
				if err != nil {
					writeApplyError(w, result.Operation.ID, err)
					return
				}
				payload := map[string]any{
					"operationId": result.Operation.ID,
					"planId":      result.Operation.PlanID,
					"applied":     result.Operation.Status == domain.OperationStatusSucceeded,
					"rolledBack":  result.Operation.RolledBack,
					"mcpSnapshot": result.Snapshot,
				}
				if result.Operation.CompletedAt != nil {
					payload["completedAt"] = *result.Operation.CompletedAt
				}
				writeJSON(w, http.StatusOK, payload)
				return
			}
		}
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		applyCtx := r.Context()
		if r.Body != nil {
			var applyReq struct {
				SkipBackup bool `json:"skipBackup"`
			}
			if err := json.NewDecoder(r.Body).Decode(&applyReq); err == nil && applyReq.SkipBackup {
				applyCtx = appskills.WithSkipBackup(applyCtx, true)
			}
		}
		result, err := service.ApplyPlan(applyCtx, planID)
		if err != nil {
			writeApplyError(w, result.Operation.ID, err)
			return
		}
		if result.Operation.CompletedAt == nil {
			writeAPIError(w, http.StatusInternalServerError, "apply_failed", "Plan application returned no completion time", "")
			return
		}
		snapshot := scanResponse(result.Snapshot)
		response := openapi.SkillPlanApplyResponse{
			OperationId: result.Operation.ID,
			PlanId:      result.Operation.PlanID,
			Applied:     result.Operation.Status == domain.OperationStatusSucceeded,
			RolledBack:  result.Operation.RolledBack,
			CompletedAt: *result.Operation.CompletedAt,
			Snapshot:    &snapshot,
		}
		if skill, ok := skillByID(result.Snapshot, result.Operation.SkillID); ok {
			detail := skillDetail(skill)
			response.Skill = &detail
		}
		writeJSON(w, http.StatusOK, response)
	}
}

func writePlanError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, appskills.ErrSkillNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "Skill was not found", "")
	case errors.Is(err, appskills.ErrStaleExpectedContentHash):
		writeAPIError(w, http.StatusUnprocessableEntity, "stale_content", "Skill content no longer matches the reviewed snapshot", err.Error())
	case errors.Is(err, appskills.ErrInvalidBindingRequest),
		errors.Is(err, appskills.ErrUnsafeSkillName):
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "Plan request is invalid", err.Error())
	case errors.Is(err, appskills.ErrSkillNotCandidate),
		errors.Is(err, appskills.ErrSkillNotManaged),
		errors.Is(err, appskills.ErrPluginAdoptionForbidden),
		errors.Is(err, appskills.ErrInvalidUpstreamTransition):
		writeAPIError(w, http.StatusConflict, "plan_conflict", "Skill state does not allow this Plan", err.Error())
	case errors.Is(err, appskills.ErrUpstreamUnavailable):
		writeAPIError(w, http.StatusUnprocessableEntity, "upstream_unavailable", "Skill upstream is unavailable", err.Error())
	case errors.Is(err, appskills.ErrInvalidSkillDocument):
		writeAPIError(w, http.StatusUnprocessableEntity, "invalid_skill_document", "SKILL.md is invalid", err.Error())
	default:
		writeAPIError(w, http.StatusInternalServerError, "plan_failed", "Plan could not be created", err.Error())
	}
}

func writeApplyError(w http.ResponseWriter, operationID string, err error) {
	status := http.StatusInternalServerError
	code := "apply_failed"
	message := "Plan application failed"
	detail := err.Error()
	switch {
	case errors.Is(err, pluginadapter.ErrCodexDesktopRunning):
		status = http.StatusConflict
		code = "plugin_host_running"
		message = "Quit Codex Desktop before changing Plugins"
	case errors.Is(err, store.ErrPlanNotFound):
		status = http.StatusNotFound
		code = "not_found"
		message = "Plan was not found"
		detail = ""
	case errors.Is(err, store.ErrApplyLocked):
		status = http.StatusLocked
		code = "operation_locked"
		message = "Another operation holds the apply lock"
	case errors.Is(err, appmcp.ErrPlanExpired):
		status = http.StatusConflict
		code = "plan_expired"
		message = "MCP Plan expired"
	case errors.Is(err, appmcp.ErrExternalReadonly):
		status = http.StatusConflict
		code = "mcp_external_readonly"
		message = "MCP server is managed by an external readonly host"
	case errors.Is(err, appmcp.ErrNotManaged):
		status = http.StatusConflict
		code = "mcp_not_adopted"
		message = "MCP server must be adopted into canonical registry before binding or syncing"
	case errors.Is(err, appmcp.ErrMissingSecret):
		status = http.StatusConflict
		code = "missing_secret"
		message = "Referenced secret is missing from local vault"
	case errors.Is(err, appmcp.ErrOpenCodeJSONC):
		status = http.StatusConflict
		code = "opencode_jsonc_migration_required"
		message = "OpenCode uses commented opencode.jsonc; migrate to opencode.json before syncing"
	case errors.Is(err, appmcp.ErrBackupRequired):
		status = http.StatusBadRequest
		code = "backup_required"
		message = "Backup is mandatory and cannot be skipped"
	case errors.Is(err, appskills.ErrPlanNotPending),
		errors.Is(err, appskills.ErrPlanExpired),
		errors.Is(err, appskills.ErrPlanCannotApply),
		errors.Is(err, appskills.ErrPlanHashMismatch),
		errors.Is(err, appmcp.ErrPlanNotPending),
		errors.Is(err, appmcp.ErrPlanCannotApply),
		errors.Is(err, appmcp.ErrPlanHashMismatch),
		errors.Is(err, store.ErrPlanStatusMismatch):
		status = http.StatusConflict
		code = "plan_conflict"
		message = "Plan cannot be applied"
	case errors.Is(err, appmcp.ErrStaleConfig):
		status = http.StatusConflict
		code = "stale_content"
		message = "MCP configuration changed externally since Plan was created"
	case errors.Is(err, appskills.ErrApplySourceStale),
		errors.Is(err, appskills.ErrApplyTargetConflict),
		errors.Is(err, appskills.ErrApplyBindingNotOwned),
		errors.Is(err, appskills.ErrUnsafeApplyPlan):
		status = http.StatusUnprocessableEntity
		code = "plan_precondition_failed"
		message = "Filesystem state does not match Plan preconditions"
	}
	if operationID != "" {
		if detail != "" {
			detail = fmt.Sprintf("operationId=%s; %s", operationID, detail)
		} else {
			detail = "operationId=" + operationID
		}
	}
	response := skillPlanApplyErrorResponseDTO{OperationId: optionalString(operationID)}
	response.Error.Code = code
	response.Error.Message = message
	response.Error.Detail = optionalString(detail)
	writeJSON(w, status, response)
}

func listOperationsHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		query, err := operationQuery(r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_parameter", "invalid operation query", err.Error())
			return
		}
		page, err := service.ListOperations(r.Context(), query)
		if errors.Is(err, appskills.ErrInvalidOperationCursor) || errors.Is(err, appskills.ErrInvalidOperationQuery) {
			writeAPIError(w, http.StatusBadRequest, "invalid_parameter", "invalid operation query", err.Error())
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "audit_load_failed", "Operation audit records could not be loaded", err.Error())
			return
		}
		operations := make([]openapi.Operation, 0, len(page.Operations))
		for _, operation := range page.Operations {
			operations = append(operations, operationDTO(operation))
		}
		writeJSON(w, http.StatusOK, openapi.OperationListResponse{
			Operations: operations,
			NextCursor: optionalString(page.NextCursor),
		})
	}
}

func operationQuery(r *http.Request) (appskills.OperationQuery, error) {
	values := r.URL.Query()
	for key, entries := range values {
		switch key {
		case "planId", "skillId", "status", "limit", "cursor":
		default:
			return appskills.OperationQuery{}, fmt.Errorf("unknown query parameter %q", key)
		}
		if len(entries) != 1 || entries[0] == "" {
			return appskills.OperationQuery{}, fmt.Errorf("query parameter %q must have one non-empty value", key)
		}
	}
	query := appskills.OperationQuery{
		PlanID:  values.Get("planId"),
		SkillID: values.Get("skillId"),
		Cursor:  values.Get("cursor"),
	}
	if value := values.Get("status"); value != "" {
		status := openapi.OperationStatus(value)
		if !status.Valid() {
			return appskills.OperationQuery{}, fmt.Errorf("invalid status %q", value)
		}
		query.Status = domain.OperationStatus(status)
	}
	if value := values.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 200 {
			return appskills.OperationQuery{}, fmt.Errorf("invalid limit %q", value)
		}
		query.Limit = limit
	}
	return query, nil
}

func getOperationHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "skill service is unavailable", "")
			return
		}
		operation, err := service.GetOperation(r.Context(), r.PathValue("operationId"))
		if errors.Is(err, store.ErrOperationNotFound) {
			writeAPIError(w, http.StatusNotFound, "not_found", "Operation was not found", "")
			return
		}
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "audit_load_failed", "Operation audit record could not be loaded", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, operationDTO(operation))
	}
}

func skillPlan(plan domain.Plan) skillPlanDTO {
	conflicts := make([]openapi.SkillPlanConflict, 0, len(plan.Conflicts))
	for _, conflict := range plan.Conflicts {
		conflicts = append(conflicts, openapi.SkillPlanConflict{
			Code: conflict.Code, Message: conflict.Message, Path: conflict.Path,
		})
	}
	actions := make([]openapi.SkillPlanAction, 0, len(plan.Actions))
	for _, action := range plan.Actions {
		actions = append(actions, openapi.SkillPlanAction{
			Id: action.ID, Order: action.Order, Kind: action.Kind,
			Description: action.Description, SourcePath: action.SourcePath,
			TargetPath: action.TargetPath, ExpectedContentHash: action.ExpectedContentHash,
		})
	}
	response := skillPlanDTO{
		Id: plan.ID, SkillId: plan.SkillID, PluginId: plan.PluginID, McpServerId: plan.MCPServerID,
		RollbackOperationId: optionalString(plan.RollbackOperationID), Kind: openapi.SkillPlanKind(plan.Kind),
		Status: openapi.SkillPlanStatus(plan.Status), SnapshotId: plan.SnapshotID,
		PlanHash: plan.PlanHash, SourcePath: plan.SourcePath, TargetPath: plan.TargetPath,
		ExpectedContentHash: plan.ExpectedContentHash, Risks: append([]string{}, plan.Risks...),
		Conflicts: conflicts, Actions: actions, CanApply: plan.CanApply,
		CreatedAt: plan.CreatedAt, ExpiresAt: plan.ExpiresAt, AppliedAt: plan.AppliedAt,
	}
	response.ResultContentHash = optionalString(plan.ResultContentHash)
	response.BaseContentHash = optionalString(plan.BaseContentHash)
	response.IncomingContentHash = optionalString(plan.IncomingContentHash)
	response.TargetRevision = optionalString(plan.TargetRevision)
	if plan.UpdateStrategy != "" {
		strategy := openapi.SkillUpdateStrategy(plan.UpdateStrategy)
		response.UpdateStrategy = &strategy
	}
	if plan.FileChanges != nil {
		changes := make([]openapi.SkillFileChange, 0, len(plan.FileChanges))
		for _, change := range plan.FileChanges {
			changes = append(changes, openapi.SkillFileChange{Path: change.Path, Kind: openapi.SkillFileChangeKind(change.Kind)})
		}
		response.FileChanges = &changes
	}
	if plan.Harness != "" {
		harness := openapi.HarnessKind(plan.Harness)
		response.Harness = &harness
	}
	if plan.Scope != "" {
		scope := openapi.WritableSkillScope(plan.Scope)
		response.Scope = &scope
	}
	if plan.Marketplace != nil {
		response.Marketplace = &openapi.MarketplaceIdentity{
			CatalogSource: openapi.MarketplaceIdentityCatalogSource(plan.Marketplace.CatalogSource),
			CatalogItemId: plan.Marketplace.CatalogItemID,
			Repository:    plan.Marketplace.Repository,
			Revision:      plan.Marketplace.Revision,
			SourcePath:    plan.Marketplace.SourcePath,
			ContentHash:   plan.Marketplace.ContentHash,
		}
	}
	if plan.MCP != nil {
		diffs := make([]openapi.MCPFileDiff, 0, len(plan.MCP.FileDiffs))
		for _, d := range plan.MCP.FileDiffs {
			diffs = append(diffs, openapi.MCPFileDiff{
				Harness:     optionalString(d.Harness),
				Path:        d.Path,
				Kind:        openapi.MCPFileDiffKind(d.Kind),
				UnifiedDiff: d.UnifiedDiff,
			})
		}
		var alignPtr *bool
		if plan.MCP.AlignOtherHarnesses {
			v := true
			alignPtr = &v
		}
		var bindTargetsPtr *[]string
		if len(plan.MCP.BindTargets) > 0 {
			cp := append([]string{}, plan.MCP.BindTargets...)
			bindTargetsPtr = &cp
		}
		affected := append([]string{}, plan.MCP.AffectedHarnesses...)
		response.Mcp = &openapi.MCPPlanContext{
			ServerId:            plan.MCP.ServerID,
			SourceHarness:       optionalString(plan.MCP.SourceHarness),
			Direction:           optionalString(plan.MCP.Direction),
			Scope:               optionalString(plan.MCP.Scope),
			AlignOtherHarnesses: alignPtr,
			AffectedHarnesses:   affected,
			BindTargets:         bindTargetsPtr,
			FileDiffs:           diffs,
		}
	}
	if plan.BindingTargets != nil {
		response.BindingTargets = make([]openapi.SkillBindingTarget, 0, len(plan.BindingTargets))
		for _, target := range plan.BindingTargets {
			response.BindingTargets = append(response.BindingTargets, openapi.SkillBindingTarget{
				Harness: openapi.HarnessKind(target.Harness), Scope: openapi.UserSkillScope(target.Scope),
			})
		}
	}
	return response
}

func operationDTO(operation domain.Operation) openapi.Operation {
	events := make([]openapi.OperationEvent, 0, len(operation.Events))
	for _, event := range operation.Events {
		events = append(events, openapi.OperationEvent{
			Id: event.ID, OperationId: event.OperationID, Kind: event.Kind,
			Message: event.Message, Succeeded: event.Succeeded,
			OccurredAt: event.OccurredAt, Path: optionalString(event.Path),
		})
	}
	response := openapi.Operation{
		Id: operation.ID, PlanId: operation.PlanID, SkillId: optionalString(operation.SkillID),
		Kind: openapi.SkillPlanKind(operation.Kind), Status: openapi.OperationStatus(operation.Status),
		RolledBack: operation.RolledBack, BackupPath: optionalString(operation.BackupPath),
		StartedAt: operation.StartedAt, CompletedAt: operation.CompletedAt, Events: events,
	}
	if operation.CanRollback {
		canRollback := true
		response.CanRollback = &canRollback
	}
	response.PluginId = optionalString(operation.PluginID)
	response.McpServerId = optionalString(operation.MCPServerID)
	if operation.Failure != nil {
		failure := openapi.ErrorResponse{}
		failure.Error.Code = operation.Failure.Error.Code
		failure.Error.Message = operation.Failure.Error.Message
		failure.Error.Detail = optionalString(operation.Failure.Error.Detail)
		response.Failure = &failure
	}
	return response
}

func skillByID(snapshot appskills.ScanSnapshot, skillID string) (domain.SkillAsset, bool) {
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			if skill.ID == skillID {
				return skill, true
			}
		}
	}
	return domain.SkillAsset{}, false
}

func listSkillsHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(
				w,
				http.StatusServiceUnavailable,
				"service_unavailable",
				"skill service is unavailable",
				"",
			)
			return
		}

		view := appskills.ListViewManaged
		if value := r.URL.Query().Get("view"); value != "" {
			view = appskills.ListView(value)
		}
		if view != appskills.ListViewManaged && view != appskills.ListViewReview {
			writeAPIError(
				w,
				http.StatusBadRequest,
				"invalid_parameter",
				"invalid skill list view",
				string(view),
			)
			return
		}

		snapshot, err := service.List(view)
		if err != nil {
			writeAPIError(
				w,
				http.StatusInternalServerError,
				"scan_failed",
				"skill inventory could not be loaded",
				err.Error(),
			)
			return
		}
		writeJSON(w, http.StatusOK, scanResponse(snapshot))
	}
}

func getSkillHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(
				w,
				http.StatusServiceUnavailable,
				"service_unavailable",
				"skill service is unavailable",
				"",
			)
			return
		}

		skill, err := service.Detail(r.PathValue("skillId"))
		if errors.Is(err, appskills.ErrSkillNotFound) {
			writeAPIError(
				w,
				http.StatusNotFound,
				"not_found",
				"skill was not found",
				"",
			)
			return
		}
		if err != nil {
			writeAPIError(
				w,
				http.StatusInternalServerError,
				"scan_failed",
				"skill details could not be loaded",
				err.Error(),
			)
			return
		}
		writeJSON(w, http.StatusOK, skillDetail(skill))
	}
}

func scanSkillsHandler(service *appskills.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(
				w,
				http.StatusServiceUnavailable,
				"service_unavailable",
				"skill service is unavailable",
				"",
			)
			return
		}

		_, err := decodeScanRequest(r)
		if err != nil {
			writeAPIError(
				w,
				http.StatusBadRequest,
				"invalid_json",
				"invalid scan request JSON",
				err.Error(),
			)
			return
		}
		snapshot, err := service.Scan(nil)
		if err != nil {
			writeAPIError(
				w,
				http.StatusInternalServerError,
				"scan_failed",
				"skill scan failed",
				err.Error(),
			)
			return
		}
		writeJSON(w, http.StatusOK, scanResponse(snapshot))
	}
}

func decodeScanRequest(r *http.Request) (skillScanRequestDTO, error) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request *skillScanRequestDTO
	if err := decoder.Decode(&request); err != nil {
		if errors.Is(err, io.EOF) {
			return skillScanRequestDTO{}, nil
		}
		return skillScanRequestDTO{}, err
	}
	if request == nil {
		return skillScanRequestDTO{}, errors.New("scan request must be a JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return skillScanRequestDTO{}, errors.New("multiple JSON values")
		}
		return skillScanRequestDTO{}, err
	}
	return *request, nil
}

func scanResponse(snapshot appskills.ScanSnapshot) openapi.SkillScanResponse {
	catalogMatchPending := snapshot.CatalogMatchPending
	groups := make([]openapi.SkillSourceGroup, 0, len(snapshot.SourceGroups))
	for _, group := range snapshot.SourceGroups {
		skills := make([]openapi.SkillSummary, 0, len(group.Skills))
		for _, skill := range group.Skills {
			skills = append(skills, skillSummary(skill))
		}
		groups = append(groups, openapi.SkillSourceGroup{
			Source: skillSource(group.Source),
			Skills: skills,
		})
	}
	return openapi.SkillScanResponse{
		SnapshotId:          snapshot.ID,
		ScannedAt:           snapshot.ScannedAt,
		CatalogMatchPending: &catalogMatchPending,
		SourceGroups:        groups,
		Diagnostics:         skillDiagnostics(snapshot.Diagnostics),
	}
}

func skillSummary(skill domain.SkillAsset) openapi.SkillSummary {
	response := openapi.SkillSummary{
		Id:                skill.ID,
		Name:              skill.Name,
		Description:       skill.Description,
		Version:           optionalString(skill.Version),
		WorkflowState:     openapi.SkillWorkflowState(skill.WorkflowState),
		ManagementState:   openapi.SkillManagementState(skill.ManagementState),
		AvailabilityState: openapi.SkillAvailabilityState(skill.AvailabilityState),
		SourceId:          skill.Source.ID,
		OriginPluginId:    optionalString(skill.OriginPluginID),
		ContentHash:       skill.ContentHash,
		Provenance:        mapSkillProvenance(skill.Provenance),
		CustomGroup:       optionalString(skill.CustomGroup),
		Bindings:          skillBindings(skill.Bindings),
	}
	if skill.UpstreamState != "" {
		value := openapi.SkillUpstreamState(skill.UpstreamState)
		response.UpstreamState = &value
	}
	if skill.CustomizationState != "" {
		value := openapi.SkillCustomizationState(skill.CustomizationState)
		response.CustomizationState = &value
	}
	response.BaseContentHash = optionalString(skill.BaseContentHash)
	response.UpstreamRevision = optionalString(skill.UpstreamRevision)
	return response
}

func skillDetail(skill domain.SkillAsset) openapi.SkillDetail {
	detail := openapi.SkillDetail{
		Id:                    skill.ID,
		Name:                  skill.Name,
		Description:           skill.Description,
		Version:               optionalString(skill.Version),
		WorkflowState:         openapi.SkillWorkflowState(skill.WorkflowState),
		ManagementState:       openapi.SkillManagementState(skill.ManagementState),
		AvailabilityState:     openapi.SkillAvailabilityState(skill.AvailabilityState),
		SourceId:              skill.Source.ID,
		OriginPluginId:        optionalString(skill.OriginPluginID),
		ContentHash:           skill.ContentHash,
		Provenance:            mapSkillProvenance(skill.Provenance),
		CustomGroup:           optionalString(skill.CustomGroup),
		Source:                skillSource(skill.Source),
		Document:              skillDocument(skill.Document),
		PhysicalLocations:     make([]openapi.PhysicalLocation, 0, len(skill.PhysicalLocations)),
		DiscoveryObservations: make([]openapi.SkillDiscoveryObservation, 0, len(skill.DiscoveryObservations)),
		Diagnostics:           skillDiagnostics(skill.Diagnostics),
		Bindings:              skillBindings(skill.Bindings),
	}
	if skill.UpstreamState != "" {
		value := openapi.SkillUpstreamState(skill.UpstreamState)
		detail.UpstreamState = &value
	}
	if skill.CustomizationState != "" {
		value := openapi.SkillCustomizationState(skill.CustomizationState)
		detail.CustomizationState = &value
	}
	detail.BaseContentHash = optionalString(skill.BaseContentHash)
	detail.UpstreamRevision = optionalString(skill.UpstreamRevision)
	for _, location := range skill.PhysicalLocations {
		detail.PhysicalLocations = append(detail.PhysicalLocations, openapi.PhysicalLocation{
			Id:          location.ID,
			Path:        location.Path,
			RealPath:    optionalString(location.RealPath),
			EntryType:   openapi.SkillEntryType(location.EntryType),
			ContentHash: location.ContentHash,
		})
	}
	for _, observation := range skill.DiscoveryObservations {
		var harness *openapi.HarnessKind
		if observation.Harness != "" {
			value := openapi.HarnessKind(observation.Harness)
			harness = &value
		}
		detail.DiscoveryObservations = append(
			detail.DiscoveryObservations,
			openapi.SkillDiscoveryObservation{
				Id:                 observation.ID,
				PhysicalLocationId: observation.PhysicalLocationID,
				Harness:            harness,
				Scope:              openapi.SkillScope(observation.Scope),
				Relation:           openapi.SkillLocationRelation(observation.Relation),
			},
		)
	}
	return detail
}

func skillSource(source domain.SkillSource) openapi.SkillSource {
	return openapi.SkillSource{
		Id:              source.ID,
		Kind:            openapi.SkillSourceKind(source.Kind),
		Name:            source.Name,
		PluginId:        optionalString(source.PluginID),
		RepositoryId:    optionalString(source.RepositoryID),
		RepositoryLabel: optionalString(source.RepositoryLabel),
		RepositoryUrl:   optionalString(source.RepositoryURL),
	}
}

func mapSkillProvenance(provenance domain.SkillProvenance) *openapi.SkillProvenance {
	if provenance == (domain.SkillProvenance{}) {
		return nil
	}
	result := &openapi.SkillProvenance{
		Kind:            openapi.SkillProvenanceKind(provenance.Kind),
		RepositoryId:    optionalString(provenance.RepositoryID),
		RepositoryLabel: optionalString(provenance.RepositoryLabel),
		RepositoryUrl:   optionalString(provenance.RepositoryURL),
		Revision:        optionalString(provenance.Revision),
		SourcePath:      optionalString(provenance.SourcePath),
		SourceUrl:       optionalString(provenance.SourceURL),
	}
	if provenance.EvidenceKind != "" {
		evidenceKind := openapi.SkillEvidenceKind(provenance.EvidenceKind)
		result.EvidenceKind = &evidenceKind
	}
	return result
}

func skillDocument(document domain.SkillDocument) openapi.SkillDocument {
	return openapi.SkillDocument{
		Path:   document.Path,
		Raw:    document.Raw,
		Parsed: document.Parsed,
	}
}

func skillBindings(bindings []domain.SkillBinding) []openapi.SkillBinding {
	result := make([]openapi.SkillBinding, 0, len(bindings))
	for _, binding := range bindings {
		result = append(result, openapi.SkillBinding{
			Harness:           openapi.HarnessKind(binding.Harness),
			Scope:             openapi.SkillScope(binding.Scope),
			BindingState:      openapi.SkillBindingState(binding.BindingState),
			AvailabilityState: openapi.SkillAvailabilityState(binding.AvailabilityState),
			TargetPath:        binding.TargetPath,
			ObservationIds:    append([]string{}, binding.ObservationIDs...),
		})
	}
	return result
}

func skillDiagnostics(diagnostics []domain.SkillDiagnostic) []openapi.SkillDiagnostic {
	result := make([]openapi.SkillDiagnostic, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		var harness *openapi.HarnessKind
		if diagnostic.Harness != "" {
			value := openapi.HarnessKind(diagnostic.Harness)
			harness = &value
		}
		result = append(result, openapi.SkillDiagnostic{
			Code:               diagnostic.Code,
			Severity:           openapi.SkillDiagnosticSeverity(diagnostic.Severity),
			Message:            diagnostic.Message,
			Recoverable:        diagnostic.Recoverable,
			Path:               optionalString(diagnostic.Path),
			PhysicalLocationId: optionalString(diagnostic.PhysicalLocationID),
			ObservationId:      optionalString(diagnostic.ObservationID),
			SkillId:            optionalString(diagnostic.SkillID),
			Harness:            harness,
		})
	}
	return result
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func writeAPIError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
	detail string,
) {
	response := openapi.ErrorResponse{}
	response.Error.Code = code
	response.Error.Message = message
	response.Error.Detail = optionalString(detail)
	writeJSON(w, status, response)
}
