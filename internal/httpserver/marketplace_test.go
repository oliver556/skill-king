package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	appmarketplace "github.com/oliver556/skill-king/internal/app/marketplace"
	"github.com/oliver556/skill-king/internal/domain"
)

type fakeMarketplaceService struct {
	page           appmarketplace.CatalogPage
	detail         appmarketplace.MarketplaceDetail
	err            error
	query          string
	request        appmarketplace.PageRequest
	itemID         string
	intentID       string
	installIntent  appmarketplace.InstallIntentResponse
	installPlan    domain.Plan
	installRequest appmarketplace.InstallPlanRequest
}

func (f *fakeMarketplaceService) Popular(_ context.Context, request appmarketplace.PageRequest) (appmarketplace.CatalogPage, error) {
	f.request = request
	return f.page, f.err
}

func (f *fakeMarketplaceService) Search(_ context.Context, query string, request appmarketplace.PageRequest) (appmarketplace.CatalogPage, error) {
	f.query, f.request = query, request
	return f.page, f.err
}

func (f *fakeMarketplaceService) Detail(_ context.Context, itemID string) (appmarketplace.MarketplaceDetail, error) {
	f.itemID = itemID
	return f.detail, f.err
}

func (f *fakeMarketplaceService) CreateInstallIntent(_ context.Context, itemID string) (appmarketplace.InstallIntentResponse, error) {
	f.itemID = itemID
	return f.installIntent, f.err
}

func (f *fakeMarketplaceService) CreateInstallPlan(_ context.Context, intentID string, request appmarketplace.InstallPlanRequest) (domain.Plan, error) {
	f.intentID, f.installRequest = intentID, request
	return f.installPlan, f.err
}

func TestMarketplacePopularRouteReturnsCatalogPage(t *testing.T) {
	fetchedAt := time.Date(2026, 7, 17, 5, 0, 0, 0, time.UTC)
	service := &fakeMarketplaceService{page: appmarketplace.CatalogPage{
		Items:     []appmarketplace.CatalogItem{{ID: "skillssh:mode-io/skills:mode-switch", Name: "Mode Switch"}},
		FetchedAt: fetchedAt, CacheStatus: appmarketplace.CacheFresh,
	}}
	recorder := httptest.NewRecorder()
	NewRouterWithMarketplace("", nil, nil, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/marketplace/skills/popular?limit=12&offset=4", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.request.Limit != 12 || service.request.Offset != 4 {
		t.Fatalf("request = %#v", service.request)
	}
	var page appmarketplace.CatalogPage
	if err := json.Unmarshal(recorder.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.CacheStatus != appmarketplace.CacheFresh || !page.FetchedAt.Equal(fetchedAt) {
		t.Fatalf("page = %#v", page)
	}
}

func TestMarketplaceSearchRouteValidatesAndForwardsQuery(t *testing.T) {
	service := &fakeMarketplaceService{page: appmarketplace.CatalogPage{Items: []appmarketplace.CatalogItem{}}}
	router := NewRouterWithMarketplace("", nil, nil, service)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/marketplace/skills/search?q=vue+router&limit=20", nil))
	if recorder.Code != http.StatusOK || service.query != "vue router" {
		t.Fatalf("status=%d query=%q body=%s", recorder.Code, service.query, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/marketplace/skills/search?q=a", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestMarketplaceDetailRouteReturnsResolvedSource(t *testing.T) {
	itemID := "skillssh:mode-io/skills:mode-switch"
	service := &fakeMarketplaceService{detail: appmarketplace.MarketplaceDetail{
		Item:      appmarketplace.CatalogItem{ID: itemID, Name: "Mode Switch"},
		Resolved:  appmarketplace.ResolvedSkill{Revision: "deadbeef", SourcePath: "skills/mode-switch", Document: "---\nname: mode-switch\n---\n"},
		FetchedAt: time.Now().UTC(), CacheStatus: appmarketplace.CacheFresh,
	}}
	recorder := httptest.NewRecorder()
	path := "/api/marketplace/skills/items/" + url.PathEscape(itemID)
	NewRouterWithMarketplace("", nil, nil, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.itemID != itemID {
		t.Fatalf("itemID = %q", service.itemID)
	}
}

func TestMarketplaceInstallRoutesCreateIntentAndPlan(t *testing.T) {
	itemID := "skillssh:mode-io/skills:mode-switch"
	service := &fakeMarketplaceService{
		installIntent: appmarketplace.InstallIntentResponse{Intent: appmarketplace.InstallIntent{ID: "intent/id"}},
		installPlan:   domain.Plan{ID: "plan-1", Kind: domain.PlanKindMarketplaceInstall},
	}
	router := NewRouterWithMarketplace("", nil, nil, service)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPost,
		"/api/marketplace/skills/items/"+url.PathEscape(itemID)+"/install-intents",
		nil,
	))
	if recorder.Code != http.StatusCreated || service.itemID != itemID {
		t.Fatalf("intent status=%d itemID=%q body=%s", recorder.Code, service.itemID, recorder.Body.String())
	}

	body := []byte(`{}`)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPost,
		"/api/marketplace/skill-install-intents/"+url.PathEscape("intent/id")+"/plans",
		bytes.NewReader(body),
	))
	if recorder.Code != http.StatusCreated || service.intentID != "intent/id" {
		t.Fatalf("plan status=%d intentID=%q body=%s", recorder.Code, service.intentID, recorder.Body.String())
	}

	service.intentID = ""
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPost,
		"/api/marketplace/skill-install-intents/"+url.PathEscape("intent/id")+"/plans",
		bytes.NewReader([]byte(`{"targets":[{"harness":"codex","scope":"user"}]}`)),
	))
	if recorder.Code != http.StatusBadRequest || service.intentID != "" {
		t.Fatalf("legacy targets status=%d intentID=%q body=%s", recorder.Code, service.intentID, recorder.Body.String())
	}
}

func TestMarketplaceRoutesMapNotFoundAndUpstreamErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "not found", err: appmarketplace.ErrMarketplaceItemNotFound, want: http.StatusNotFound},
		{name: "upstream", err: &appmarketplace.UpstreamError{Operation: "search", Err: errors.New("offline")}, want: http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeMarketplaceService{err: test.err}
			recorder := httptest.NewRecorder()
			NewRouterWithMarketplace("", nil, nil, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/marketplace/skills/items/unknown", nil))
			if recorder.Code != test.want {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, test.want, recorder.Body.String())
			}
		})
	}
}

func TestMarketplaceRoutesReturnUnavailableWithoutService(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewRouter(" ").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/marketplace/skills/popular", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
