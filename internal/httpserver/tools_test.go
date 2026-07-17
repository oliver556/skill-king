package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/aitool"
	apptools "github.com/oliver556/skill-king/internal/app/tools"
	"github.com/oliver556/skill-king/internal/domain"
)

type fakeToolService struct {
	list      apptools.ToolList
	operation domain.ToolOperation
	started   bool
	stream    chan apptools.OperationStreamEvent
}

func (f *fakeToolService) List(context.Context) (apptools.ToolList, error) { return f.list, nil }
func (f *fakeToolService) Get(context.Context, domain.ToolID) (domain.ToolSnapshot, error) {
	return f.list.Tools[0], nil
}
func (f *fakeToolService) Scan(context.Context, bool) (apptools.ToolList, error) { return f.list, nil }
func (f *fakeToolService) StartAction(context.Context, domain.ToolID, domain.ToolAction, aitool.ActionRequest, string) (domain.ToolOperation, error) {
	f.started = true
	return f.operation, nil
}
func (f *fakeToolService) GetOperation(string) (domain.ToolOperation, error) { return f.operation, nil }
func (f *fakeToolService) ListOperations() []domain.ToolOperation {
	return []domain.ToolOperation{f.operation}
}
func (f *fakeToolService) SubscribeOperation(context.Context, string) (<-chan apptools.OperationStreamEvent, error) {
	return f.stream, nil
}

func TestToolRoutes(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex, Name: "Codex CLI"}
	service := &fakeToolService{
		list:      apptools.ToolList{Tools: []domain.ToolSnapshot{{Definition: definition, InstallState: domain.ToolInstallInstalled}}},
		operation: domain.ToolOperation{ID: "op-1", ToolID: domain.ToolCodex, Action: domain.ToolActionUpdate, Status: domain.ToolOperationQueued},
		stream:    make(chan apptools.OperationStreamEvent, 1),
	}
	router := NewRouterWithServices("", nil, service)

	t.Run("list", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/tools", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d", recorder.Code)
		}
		body := recorder.Body.Bytes()
		var got apptools.ToolList
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Tools) != 1 || got.Tools[0].Definition.ID != domain.ToolCodex {
			t.Fatalf("body = %#v", got)
		}
		if bytes.Contains(body, []byte(`"ID"`)) || !bytes.Contains(body, []byte(`"id":"codex"`)) {
			t.Fatalf("definition JSON casing is wrong: %s", body)
		}
	})

	t.Run("action", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/tools/codex/actions/update", bytes.NewBufferString(`{"version":"stable","channel":"auto"}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", "request-1")
		router.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusAccepted || !service.started {
			t.Fatalf("status = %d started=%v body=%s", recorder.Code, service.started, recorder.Body.String())
		}
	})
}

func TestToolOperationStreamRoute(t *testing.T) {
	service := &fakeToolService{
		operation: domain.ToolOperation{ID: "op-1", ToolID: domain.ToolCodex},
		stream:    make(chan apptools.OperationStreamEvent, 1),
	}
	service.stream <- apptools.OperationStreamEvent{Type: apptools.OperationStreamOutput, Data: "progress\n"}
	close(service.stream)
	recorder := httptest.NewRecorder()
	NewRouterWithServices("", nil, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/tool-operations/op-1/stream", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"data":"progress\n"`) {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
