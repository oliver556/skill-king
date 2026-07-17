package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOperationStatusWireValues(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "running", got: string(OperationStatusRunning), want: "running"},
		{name: "succeeded", got: string(OperationStatusSucceeded), want: "succeeded"},
		{name: "failed", got: string(OperationStatusFailed), want: "failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("wire value = %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestOperationMatchesOpenAPIContract(t *testing.T) {
	startedAt := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	completedAt := startedAt.Add(time.Second)
	event := OperationEvent{
		ID:          "event-1",
		OperationID: "operation-1",
		Kind:        "backup",
		Message:     "backup created",
		Succeeded:   true,
		OccurredAt:  startedAt,
		Path:        "/data/backups/operation-1",
	}
	failure := OperationFailure{
		Error: OperationError{
			Code:    "apply_failed",
			Message: "apply failed",
			Detail:  "target changed after planning",
		},
	}
	operation := Operation{
		ID:          "operation-1",
		PlanID:      "plan-1",
		SkillID:     "skill-1",
		Kind:        PlanKindBind,
		Status:      OperationStatusFailed,
		RolledBack:  true,
		StartedAt:   startedAt,
		CompletedAt: &completedAt,
		Failure:     &failure,
		Events:      []OperationEvent{event},
	}

	if operation.Events[0] != event || operation.Failure.Error.Code != "apply_failed" {
		t.Fatal("Operation did not retain events and structured failure")
	}

	data, err := json.Marshal(operation)
	if err != nil {
		t.Fatalf("json.Marshal(Operation): %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("json.Unmarshal(Operation): %v", err)
	}
	for _, key := range []string{
		"id", "planId", "skillId", "kind", "status", "rolledBack",
		"startedAt", "completedAt", "failure", "events",
	} {
		if _, ok := object[key]; !ok {
			t.Errorf("Operation JSON missing %q", key)
		}
	}
	for _, obsolete := range []string{"result", "error", "finishedAt"} {
		if _, ok := object[obsolete]; ok {
			t.Errorf("Operation JSON contains obsolete field %q", obsolete)
		}
	}
}
