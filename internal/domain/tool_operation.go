package domain

import "time"

type ToolPlanStatus string

const (
	ToolPlanDraft    ToolPlanStatus = "draft"
	ToolPlanApplying ToolPlanStatus = "applying"
	ToolPlanApplied  ToolPlanStatus = "applied"
	ToolPlanFailed   ToolPlanStatus = "failed"
	ToolPlanExpired  ToolPlanStatus = "expired"
)

type ToolOperationStatus string

const (
	ToolOperationQueued                ToolOperationStatus = "queued"
	ToolOperationRunning               ToolOperationStatus = "running"
	ToolOperationAwaitingAuthorization ToolOperationStatus = "awaiting_authorization"
	ToolOperationVerifying             ToolOperationStatus = "verifying"
	ToolOperationSucceeded             ToolOperationStatus = "succeeded"
	ToolOperationFailed                ToolOperationStatus = "failed"
	ToolOperationCancelled             ToolOperationStatus = "cancelled"
)

func (v ToolOperationStatus) Valid() bool {
	switch v {
	case ToolOperationQueued, ToolOperationRunning, ToolOperationAwaitingAuthorization,
		ToolOperationVerifying, ToolOperationSucceeded, ToolOperationFailed, ToolOperationCancelled:
		return true
	default:
		return false
	}
}

func (v ToolOperationStatus) Active() bool {
	return v == ToolOperationQueued || v == ToolOperationRunning || v == ToolOperationAwaitingAuthorization || v == ToolOperationVerifying
}

type ToolCommandSpec struct {
	Executable        string            `json:"executable"`
	Args              []string          `json:"args"`
	WorkingDirectory  string            `json:"workingDirectory"`
	Environment       map[string]string `json:"environment"`
	RemovedEnvKeys    []string          `json:"removedEnvKeys"`
	TimeoutSeconds    int               `json:"timeoutSeconds"`
	RequiresElevation bool              `json:"requiresElevation"`
}

type ToolPlan struct {
	ID                string             `json:"id"`
	ToolID            ToolID             `json:"toolId"`
	Action            ToolAction         `json:"action"`
	Status            ToolPlanStatus     `json:"status"`
	RequestedVersion  string             `json:"requestedVersion"`
	ResolvedVersion   string             `json:"resolvedVersion"`
	Channel           ToolInstallChannel `json:"channel"`
	Registry          string             `json:"registry,omitempty"`
	Scope             ToolInstallScope   `json:"scope"`
	BeforeSnapshot    ToolSnapshot       `json:"beforeSnapshot"`
	Commands          []ToolCommandSpec  `json:"commands"`
	RequiresElevation bool               `json:"requiresElevation"`
	CreatedAt         time.Time          `json:"createdAt"`
	ExpiresAt         time.Time          `json:"expiresAt"`
}

type ToolOperationSummary struct {
	ID     string              `json:"id"`
	Action ToolAction          `json:"action"`
	Status ToolOperationStatus `json:"status"`
}

type ToolOperationEvent struct {
	Kind       string    `json:"kind"`
	Message    string    `json:"message"`
	OccurredAt time.Time `json:"occurredAt"`
}

type ToolOperationFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

type ToolOperation struct {
	ID                    string                `json:"id"`
	PlanID                string                `json:"planId"`
	ToolID                ToolID                `json:"toolId"`
	Action                ToolAction            `json:"action"`
	Status                ToolOperationStatus   `json:"status"`
	StartedAt             time.Time             `json:"startedAt"`
	CompletedAt           *time.Time            `json:"completedAt,omitempty"`
	BeforeSnapshot        ToolSnapshot          `json:"beforeSnapshot"`
	AfterSnapshot         *ToolSnapshot         `json:"afterSnapshot,omitempty"`
	Events                []ToolOperationEvent  `json:"events"`
	Failure               *ToolOperationFailure `json:"failure,omitempty"`
	CompensationAttempted bool                  `json:"compensationAttempted"`
	CompensationSucceeded bool                  `json:"compensationSucceeded"`
}
