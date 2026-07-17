package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
)

type fakeClientService struct {
	list domain.ClientList
}

func (f fakeClientService) List(context.Context) (domain.ClientList, error) { return f.list, nil }
func (f fakeClientService) Scan(context.Context) (domain.ClientList, error) { return f.list, nil }

func TestClientInventoryRoutes(t *testing.T) {
	service := fakeClientService{list: domain.ClientList{Clients: []domain.ClientSnapshot{{
		ID: domain.HarnessCodex, Name: "Codex", Installed: true,
		Installations: []domain.ClientInstallation{{Kind: domain.ClientInstallationDesktopApp, Installed: true, Path: "/Applications/Codex.app"}},
	}}}}
	router := NewRouterWithAllServices("", nil, nil, service, nil, nil)

	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/clients", nil),
		httptest.NewRequest(http.MethodPost, "/api/clients/scan", nil),
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s %s status = %d body=%s", request.Method, request.URL.Path, recorder.Code, recorder.Body.String())
		}
		var got domain.ClientList
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Clients) != 1 || !got.Clients[0].Installed || got.Clients[0].ID != domain.HarnessCodex {
			t.Fatalf("response = %#v", got)
		}
	}
}
