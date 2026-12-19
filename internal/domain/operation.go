package domain

import "time"

type OperationStatus string

const (
	OperationStatusRunning   OperationStatus = "running"
	OperationStatusSucceeded OperationStatus = "succeeded"
	OperationStatusFailed    OperationStatus = "failed"
)

type OperationError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

type OperationFailure struct {
	Error OperationError `json:"error"`
}

type OperationEvent struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operationId"`
	Kind        string    `json:"kind"`
	Message     string    `json:"message"`
	Succeeded   bool      `json:"succeeded"`
	OccurredAt  time.Time `json:"occurredAt"`
	Path        string    `json:"path,omitempty"`
}

type Operation struct {
	ID          string            `json:"id"`
	PlanID      string            `json:"planId"`
	SkillID     string            `json:"skillId"`
	PluginID    string            `json:"pluginId,omitempty"`
	MCPServerID string            `json:"mcpServerId,omitempty"`
	Kind        PlanKind          `json:"kind"`
	Status      OperationStatus   `json:"status"`
	RolledBack  bool              `json:"rolledBack"`
	BackupPath  string            `json:"backupPath,omitempty"`
	CanRollback bool              `json:"canRollback,omitempty"`
	StartedAt   time.Time         `json:"startedAt"`
	CompletedAt *time.Time        `json:"completedAt,omitempty"`
	Failure     *OperationFailure `json:"failure,omitempty"`
	Events      []OperationEvent  `json:"events"`
}
