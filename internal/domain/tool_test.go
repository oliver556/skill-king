package domain

import (
	"reflect"
	"testing"
)

func TestToolDefinitionSupportedActions(t *testing.T) {
	managed := ToolDefinition{ID: ToolCodex, ManagementMode: ToolManagementFull}
	readonly := ToolDefinition{ID: ToolCursor, ManagementMode: ToolManagementDetectOnly}
	want := []ToolAction{ToolActionInstall, ToolActionUpdate, ToolActionRepair, ToolActionUninstall}
	if got := managed.SupportedActions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("managed actions = %v, want %v", got, want)
	}
	if got := readonly.SupportedActions(); len(got) != 0 {
		t.Fatalf("readonly actions = %v, want none", got)
	}
}

func TestToolEnumValidation(t *testing.T) {
	if !ToolCodex.Valid() || ToolID("other").Valid() {
		t.Fatal("ToolID validation mismatch")
	}
	if !ToolActionUpdate.Valid() || ToolAction("other").Valid() {
		t.Fatal("ToolAction validation mismatch")
	}
	if !ToolOperationRunning.Valid() || ToolOperationStatus("other").Valid() {
		t.Fatal("ToolOperationStatus validation mismatch")
	}
}
