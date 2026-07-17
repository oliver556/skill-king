package httpserver

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	appmarketplace "github.com/oliver556/skill-king/internal/app/marketplace"
	"github.com/oliver556/skill-king/internal/domain"
)

type MarketplaceService interface {
	Popular(context.Context, appmarketplace.PageRequest) (appmarketplace.CatalogPage, error)
	Search(context.Context, string, appmarketplace.PageRequest) (appmarketplace.CatalogPage, error)
	Detail(context.Context, string) (appmarketplace.MarketplaceDetail, error)
	CreateInstallIntent(context.Context, string) (appmarketplace.InstallIntentResponse, error)
	CreateInstallPlan(context.Context, string, appmarketplace.InstallPlanRequest) (domain.Plan, error)
}

func registerMarketplaceRoutes(mux *http.ServeMux, service MarketplaceService) {
	mux.HandleFunc("GET /api/marketplace/skills/popular", marketplacePopularHandler(service))
	mux.HandleFunc("GET /api/marketplace/skills/search", marketplaceSearchHandler(service))
	mux.HandleFunc("GET /api/marketplace/skills/items/{itemId...}", marketplaceDetailHandler(service))
	mux.HandleFunc("POST /api/marketplace/skills/items/{itemId}/install-intents", marketplaceInstallIntentHandler(service))
	mux.HandleFunc("POST /api/marketplace/skill-install-intents/{intentId}/plans", marketplaceInstallPlanHandler(service))
}

func marketplacePopularHandler(service MarketplaceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Skill marketplace is unavailable", "")
			return
		}
		pageRequest, err := marketplacePageRequest(r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "Invalid marketplace query", err.Error())
			return
		}
		page, err := service.Popular(r.Context(), pageRequest)
		if err != nil {
			writeMarketplaceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
	}
}

func marketplaceSearchHandler(service MarketplaceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Skill marketplace is unavailable", "")
			return
		}
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if len([]rune(query)) < 2 {
			writeAPIError(w, http.StatusBadRequest, "invalid_query", "Search query must contain at least 2 characters", "")
			return
		}
		pageRequest, err := marketplacePageRequest(r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", "Invalid marketplace query", err.Error())
			return
		}
		page, err := service.Search(r.Context(), query, pageRequest)
		if err != nil {
			writeMarketplaceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
	}
}

func marketplaceDetailHandler(service MarketplaceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Skill marketplace is unavailable", "")
			return
		}
		itemID := strings.TrimSpace(r.PathValue("itemId"))
		if itemID == "" {
			writeAPIError(w, http.StatusBadRequest, "invalid_item", "Marketplace item ID is required", "")
			return
		}
		detail, err := service.Detail(r.Context(), itemID)
		if err != nil {
			writeMarketplaceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, detail)
	}
}

func marketplaceInstallIntentHandler(service MarketplaceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Skill marketplace is unavailable", "")
			return
		}
		itemID := strings.TrimSpace(r.PathValue("itemId"))
		if itemID == "" {
			writeAPIError(w, http.StatusBadRequest, "invalid_item", "Marketplace item ID is required", "")
			return
		}
		response, err := service.CreateInstallIntent(r.Context(), itemID)
		if err != nil {
			writeMarketplaceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, response)
	}
}

func marketplaceInstallPlanHandler(service MarketplaceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "Skill marketplace is unavailable", "")
			return
		}
		intentID := strings.TrimSpace(r.PathValue("intentId"))
		if intentID == "" {
			writeAPIError(w, http.StatusBadRequest, "invalid_intent", "Install intent ID is required", "")
			return
		}
		request, err := decodeRequiredJSON[appmarketplace.InstallPlanRequest](r)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_json", "Invalid install Plan request", err.Error())
			return
		}
		if len(request.Targets) == 0 {
			writeAPIError(w, http.StatusBadRequest, "invalid_targets", "At least one Harness target is required", "")
			return
		}
		for _, target := range request.Targets {
			if !target.Valid() {
				writeAPIError(w, http.StatusBadRequest, "invalid_targets", "Harness targets are invalid", "")
				return
			}
		}
		plan, err := service.CreateInstallPlan(r.Context(), intentID, request)
		if err != nil {
			writeMarketplaceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, skillPlan(plan))
	}
}

func marketplacePageRequest(r *http.Request) (appmarketplace.PageRequest, error) {
	request := appmarketplace.PageRequest{}
	for key, target := range map[string]*int{"limit": &request.Limit, "offset": &request.Offset} {
		value := strings.TrimSpace(r.URL.Query().Get(key))
		if value == "" {
			continue
		}
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return appmarketplace.PageRequest{}, errors.New(key + " must be a non-negative integer")
		}
		*target = parsed
	}
	return request, nil
}

func writeMarketplaceError(w http.ResponseWriter, err error) {
	if errors.Is(err, appmarketplace.ErrInstallIntentNotFound) {
		writeAPIError(w, http.StatusNotFound, "install_intent_not_found", "Install intent was not found", "")
		return
	}
	if errors.Is(err, appmarketplace.ErrInstallIntentExpired) {
		writeAPIError(w, http.StatusGone, "install_intent_expired", "Install intent expired", "")
		return
	}
	if errors.Is(err, appmarketplace.ErrInstallSourceChanged) {
		writeAPIError(w, http.StatusConflict, "install_source_changed", "Marketplace Skill source changed", "")
		return
	}
	if errors.Is(err, appmarketplace.ErrInstallUnavailable) {
		writeAPIError(w, http.StatusServiceUnavailable, "install_unavailable", "Marketplace installation is unavailable", "")
		return
	}
	if errors.Is(err, appmarketplace.ErrMarketplaceItemNotFound) {
		writeAPIError(w, http.StatusNotFound, "marketplace_item_not_found", "Marketplace Skill was not found", "")
		return
	}
	var upstream *appmarketplace.UpstreamError
	if errors.As(err, &upstream) {
		writeAPIError(w, http.StatusServiceUnavailable, "marketplace_upstream_unavailable", "Skill marketplace upstream is unavailable", upstream.Error())
		return
	}
	writeAPIError(w, http.StatusUnprocessableEntity, "marketplace_source_invalid", "Marketplace Skill source could not be resolved", err.Error())
}
