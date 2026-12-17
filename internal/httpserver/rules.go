package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	apprules "github.com/oliver556/skill-king/internal/app/rules"
)

type RulesService interface {
	Snapshot(context.Context) (apprules.RulesSnapshot, error)
	SaveRule(context.Context, apprules.RuleItem) (apprules.RuleItem, error)
	DeleteRule(context.Context, string) error
	ReorderRules(context.Context, string, []string) (apprules.RulesSnapshot, error)
	ReorderTargetRules(context.Context, string, []string) (apprules.RulesSnapshot, error)
	AdoptBlocks(context.Context, string, []apprules.AdoptDecision) (apprules.RulesSnapshot, error)
	PreviewDiff(context.Context, string) (apprules.TargetDiffPreview, error)
	SyncTargets(context.Context, []string) (apprules.SyncResult, error)
}

func registerRuleRoutes(mux *http.ServeMux, service RulesService) {
	mux.HandleFunc("GET /api/rules", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		snap, err := service.Snapshot(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "rules_snapshot_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("POST /api/rules", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		var body apprules.RuleItem
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		saved, err := service.SaveRule(r.Context(), body)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "save_rule_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, saved)
	})

	mux.HandleFunc("POST /api/rules/reorder", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		var body struct {
			Scope string   `json:"scope"`
			IDs   []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		snap, err := service.ReorderRules(r.Context(), body.Scope, body.IDs)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "reorder_rules_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("DELETE /api/rules/{id}", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		if err := service.DeleteRule(r.Context(), r.PathValue("id")); err != nil {
			writeAPIError(w, http.StatusInternalServerError, "delete_rule_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/rules/targets/{targetId}/order", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		var body struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		snap, err := service.ReorderTargetRules(r.Context(), r.PathValue("targetId"), body.IDs)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "reorder_target_rules_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("POST /api/rules/targets/{targetId}/adopt", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		var body struct {
			Decisions  []apprules.AdoptDecision `json:"decisions"`
			SkipBackup bool                     `json:"skipBackup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", err.Error(), "")
			return
		}
		ctx := r.Context()
		if body.SkipBackup || r.URL.Query().Get("backup") == "false" {
			ctx = apprules.WithSkipBackup(ctx, true)
		}
		snap, err := service.AdoptBlocks(ctx, r.PathValue("targetId"), body.Decisions)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "adopt_rules_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("GET /api/rules/targets/{targetId}/diff", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		diff, err := service.PreviewDiff(r.Context(), r.PathValue("targetId"))
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "preview_diff_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, diff)
	})

	mux.HandleFunc("POST /api/rules/sync", func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Rules service unavailable", "")
			return
		}
		var body struct {
			TargetIDs []string `json:"targetIds"`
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
		res, err := service.SyncTargets(r.Context(), body.TargetIDs)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "sync_rules_failed", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
}
