// REQ-012: MCP Server HTTP 路由（6 端扫描 / 详情 / 7 类 Plan / 旧端点强制备份兼容）
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
	"github.com/oliver556/skill-king/internal/domain"
)

type MCPService interface {
	List(context.Context) (appmcp.MCPListResponse, error)
	Scan(context.Context) (appmcp.MCPListResponse, error)
	Get(context.Context, string) (appmcp.MCPServerItem, error)
	CreateAdoptPlan(context.Context, string, appmcp.AdoptPlanRequest) (domain.Plan, error)
	CreateUpsertPlan(context.Context, appmcp.UpsertServerRequest) (domain.Plan, error)
	CreateBindPlan(context.Context, string, appmcp.BindPlanRequest) (domain.Plan, error)
	CreateUnbindPlan(context.Context, string, appmcp.UnbindPlanRequest) (domain.Plan, error)
	CreateSyncPlan(context.Context, string, appmcp.SyncPlanRequest) (domain.Plan, error)
	CreateFixPlan(context.Context, string, appmcp.FixPlanRequest) (domain.Plan, error)
	CreateDeletePlan(context.Context, string, appmcp.DeletePlanRequest) (domain.Plan, error)
	GetPlan(string) (domain.Plan, error)
	ApplyPlan(context.Context, string) (appmcp.ApplyResult, error)
	ProbeServer(context.Context, string, appmcp.MCPProbeRequest) (appmcp.MCPProbeResult, error)
	ListSecrets(context.Context) (appmcp.MCPSecretListResponse, error)
	PutSecret(context.Context, string, appmcp.PutMCPSecretRequest) (appmcp.MCPSecretMeta, error)
	DeleteSecret(context.Context, string) (appmcp.DeleteMCPSecretResponse, error)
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

	mux.HandleFunc("POST /api/mcp/servers/scan", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		res, err := service.Scan(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "mcp_scan_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("GET /api/mcp/servers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		srv, err := service.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			writeMCPPlanError(w, err, "mcp_get_failed")
			return
		}
		writeJSON(w, http.StatusOK, srv)
	})

	mux.HandleFunc("POST /api/mcp/plans/upsert", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.UpsertServerRequest
		if err := decodeStrictJSON(r, &body, true); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateUpsertPlan(r.Context(), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_upsert_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/adopt", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.AdoptPlanRequest
		if err := decodeStrictJSON(r, &body, false); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateAdoptPlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_adopt_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/bind", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.BindPlanRequest
		if err := decodeStrictJSON(r, &body, true); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateBindPlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_bind_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/unbind", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.UnbindPlanRequest
		if err := decodeStrictJSON(r, &body, true); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateUnbindPlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_unbind_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/sync", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.SyncPlanRequest
		if err := decodeStrictJSON(r, &body, true); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateSyncPlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_sync_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/fix", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.FixPlanRequest
		if err := decodeStrictJSON(r, &body, false); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateFixPlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_fix_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	mux.HandleFunc("POST /api/mcp/servers/{id}/plans/delete", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.DeletePlanRequest
		if err := decodeStrictJSON(r, &body, false); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		plan, err := service.CreateDeletePlan(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_delete_plan_failed")
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	})

	// Phase 2: Protocol-level probe and 0600 local Secret Vault
	mux.HandleFunc("POST /api/mcp/servers/{id}/probe", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.MCPProbeRequest
		if err := decodeStrictJSON(r, &body, false); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		res, err := service.ProbeServer(r.Context(), r.PathValue("id"), body)
		if err != nil {
			writeMCPPlanError(w, err, "mcp_probe_failed")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("GET /api/mcp/secrets", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		res, err := service.ListSecrets(r.Context())
		if err != nil {
			writeMCPSecretError(w, err, "mcp_secrets_list_failed")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("PUT /api/mcp/secrets/{name}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		var body appmcp.PutMCPSecretRequest
		if err := decodeStrictJSON(r, &body, true); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		res, err := service.PutSecret(r.Context(), r.PathValue("name"), body)
		if err != nil {
			writeMCPSecretError(w, err, "mcp_secret_put_failed")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("DELETE /api/mcp/secrets/{name}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", "")
			return
		}
		res, err := service.DeleteSecret(r.Context(), r.PathValue("name"))
		if err != nil {
			writeMCPSecretError(w, err, "mcp_secret_delete_failed")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	// Legacy direct routes (backed by mandatory BackupStore + Plan/Apply + readonly guard)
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
			writeMCPLegacyError(w, err, "mcp_upsert_failed")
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
		if err := decodeStrictJSON(r, &body, false); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		res, err := service.FixIssue(r.Context(), r.PathValue("id"), body.Harness)
		if err != nil {
			writeMCPLegacyError(w, err, "mcp_fix_failed")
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
		if skipBackup {
			writeAPIError(w, http.StatusBadRequest, "backup_required", "Backup is mandatory before deleting an MCP server and cannot be skipped", "")
			return
		}
		res, err := service.DeleteServer(r.Context(), r.PathValue("id"), false)
		if err != nil {
			writeMCPLegacyError(w, err, "mcp_delete_failed")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
}

func decodeStrictJSON(r *http.Request, dst any, required bool) error {
	if r.Body == nil {
		if required {
			return errors.New("request body is required")
		}
		return nil
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if !required && errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	if extraErr := dec.Decode(&struct{}{}); !errors.Is(extraErr, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

func writeMCPPlanError(w http.ResponseWriter, err error, fallbackCode string) {
	switch {
	case errors.Is(err, appmcp.ErrPlanUnavailable):
		writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP plan service unavailable", err.Error())
	case errors.Is(err, appmcp.ErrServerNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "MCP server was not found", err.Error())
	case errors.Is(err, appmcp.ErrExternalReadonly):
		writeAPIError(w, http.StatusConflict, "mcp_external_readonly", "MCP server is managed by an external readonly host and cannot be modified or synced", err.Error())
	case errors.Is(err, appmcp.ErrAdoptConflict):
		writeAPIError(w, http.StatusConflict, "mcp_adopt_conflict", "MCP server has conflicting definitions across harnesses; select sourceHarness explicitly", err.Error())
	case errors.Is(err, appmcp.ErrNotManaged):
		writeAPIError(w, http.StatusConflict, "mcp_not_adopted", "MCP server must be adopted into canonical registry before binding or syncing", err.Error())
	case errors.Is(err, appmcp.ErrMissingSecret):
		writeAPIError(w, http.StatusConflict, "missing_secret", "Referenced secret is missing from local vault", err.Error())
	case errors.Is(err, appmcp.ErrOpenCodeJSONC):
		writeAPIError(w, http.StatusConflict, "opencode_jsonc_migration_required", "OpenCode uses commented opencode.jsonc; migrate to opencode.json before syncing", err.Error())
	case errors.Is(err, appmcp.ErrBackupRequired):
		writeAPIError(w, http.StatusBadRequest, "backup_required", "Backup is mandatory and cannot be skipped", err.Error())
	case errors.Is(err, appmcp.ErrInvalidRequest):
		writeAPIError(w, http.StatusBadRequest, "invalid_request", err.Error(), "")
	default:
		writeAPIError(w, http.StatusInternalServerError, fallbackCode, err.Error(), "")
	}
}

func writeMCPSecretError(w http.ResponseWriter, err error, fallbackCode string) {
	switch {
	case errors.Is(err, appmcp.ErrSecretNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "MCP secret was not found", err.Error())
	case errors.Is(err, appmcp.ErrSecretInUse):
		writeAPIError(w, http.StatusConflict, "secret_in_use", "Secret is still referenced by managed MCP servers and cannot be deleted", err.Error())
	case errors.Is(err, appmcp.ErrSecretVaultInsecure):
		writeAPIError(w, http.StatusInternalServerError, "secret_vault_insecure_permissions", "MCP secret vault file permissions are insecure (must be 0600)", err.Error())
	case errors.Is(err, appmcp.ErrInvalidRequest):
		writeAPIError(w, http.StatusBadRequest, "invalid_request", err.Error(), "")
	default:
		writeAPIError(w, http.StatusInternalServerError, fallbackCode, err.Error(), "")
	}
}

func writeMCPLegacyError(w http.ResponseWriter, err error, fallbackCode string) {
	switch {
	case errors.Is(err, appmcp.ErrPlanUnavailable):
		writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "MCP service unavailable", err.Error())
	case errors.Is(err, appmcp.ErrExternalReadonly):
		writeAPIError(w, http.StatusConflict, "mcp_external_readonly", err.Error(), "")
	case errors.Is(err, appmcp.ErrBackupRequired):
		writeAPIError(w, http.StatusBadRequest, "backup_required", err.Error(), "")
	case errors.Is(err, appmcp.ErrServerNotFound):
		writeAPIError(w, http.StatusBadRequest, fallbackCode, err.Error(), "")
	default:
		writeAPIError(w, http.StatusBadRequest, fallbackCode, err.Error(), "")
	}
}
