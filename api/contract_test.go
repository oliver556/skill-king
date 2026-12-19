// TC-015: OpenAPI 领域枚举与 Apply 错误契约一致性测试
package api_test

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/oliver556/skill-king/internal/domain"
	"gopkg.in/yaml.v3"
)

func TestEnumDiff(t *testing.T) {
	missing, extra := enumDiff([]string{"a", "c"}, []string{"a", "b"})
	if !reflect.DeepEqual(missing, []string{"b"}) {
		t.Fatalf("missing = %v, want [b]", missing)
	}
	if !reflect.DeepEqual(extra, []string{"c"}) {
		t.Fatalf("extra = %v, want [c]", extra)
	}
}

func TestOpenAPIEnumsMatchDomain(t *testing.T) {
	document := loadOpenAPI(t)
	schemas := mappingValue(mappingValue(document, "components"), "schemas")

	tests := []struct {
		schema string
		want   []string
	}{
		{"HarnessKind", []string{
			string(domain.HarnessCodex),
			string(domain.HarnessClaudeCode),
			string(domain.HarnessCursor),
			string(domain.HarnessOpenCode),
			string(domain.HarnessOpenClaw),
			string(domain.HarnessAntigravity),
		}},
		{"SkillScope", []string{
			string(domain.ScopeUser),
			string(domain.ScopeRepo),
			string(domain.ScopeAdmin),
			string(domain.ScopeSystem),
		}},
		{"SkillWorkflowState", []string{
			string(domain.WorkflowStateInUse),
			string(domain.WorkflowStateNeedsReview),
			string(domain.WorkflowStateIgnored),
		}},
		{"SkillManagementState", []string{
			string(domain.ManagementStateManaged),
			string(domain.ManagementStateCandidate),
			string(domain.ManagementStatePluginComponent),
		}},
		{"SkillUpstreamState", []string{
			string(domain.SkillUpstreamTracked),
			string(domain.SkillUpstreamDetached),
			string(domain.SkillUpstreamNative),
		}},
		{"SkillCustomizationState", []string{
			string(domain.SkillCustomizationClean),
			string(domain.SkillCustomizationModified),
			string(domain.SkillCustomizationConflicted),
		}},
		{"SkillAvailabilityState", []string{
			string(domain.AvailabilityStateDirect),
			string(domain.AvailabilityStateIndirect),
			string(domain.AvailabilityStateNone),
		}},
		{"SkillBindingState", []string{
			string(domain.BindingStateDirectEnabled),
			string(domain.BindingStateDisabled),
			string(domain.BindingStateDrifted),
			string(domain.BindingStateConflict),
			string(domain.BindingStatePluginProvided),
			string(domain.BindingStateDeferred),
		}},
		{"SkillProvenanceKind", []string{
			string(domain.ProvenanceKindGitHub),
			string(domain.ProvenanceKindGit),
			string(domain.ProvenanceKindPlugin),
			string(domain.ProvenanceKindLocalCustom),
			string(domain.ProvenanceKindLocalUnknown),
		}},
		{"SkillEvidenceKind", []string{
			string(domain.SourceEvidenceSkillMetadata),
			string(domain.SourceEvidenceGitRemote),
			string(domain.SourceEvidencePluginManifest),
			string(domain.SourceEvidenceManagerMetadata),
			string(domain.SourceEvidenceSkillKingManifest),
			string(domain.SourceEvidenceCatalogMatch),
			string(domain.SourceEvidenceUserBound),
		}},
		{"SkillPlanKind", []string{
			string(domain.PlanKindAdopt),
			string(domain.PlanKindBind),
			string(domain.PlanKindCopy),
			string(domain.PlanKindDelete),
			string(domain.PlanKindEdit),
			string(domain.PlanKindMarketplaceInstall),
			string(domain.PlanKindUnbind),
			string(domain.PlanKindUpdate),
			string(domain.PlanKindPluginEnable),
			string(domain.PlanKindPluginDisable),
			string(domain.PlanKindPluginUpdate),
			string(domain.PlanKindPluginUninstall),
			string(domain.PlanKindRollback),
			string(domain.PlanKindMCPAdopt),
			string(domain.PlanKindMCPUpsert),
			string(domain.PlanKindMCPBind),
			string(domain.PlanKindMCPUnbind),
			string(domain.PlanKindMCPSync),
			string(domain.PlanKindMCPFix),
			string(domain.PlanKindMCPDelete),
		}},
		{"SkillPlanStatus", []string{
			string(domain.PlanStatusDraft),
			string(domain.PlanStatusApplied),
			string(domain.PlanStatusFailed),
			string(domain.PlanStatusExpired),
		}},
		{"OperationStatus", []string{
			string(domain.OperationStatusRunning),
			string(domain.OperationStatusSucceeded),
			string(domain.OperationStatusFailed),
		}},
		{"ToolRegistryMode", []string{
			string(domain.ToolRegistryOfficial),
			string(domain.ToolRegistrySystem),
			string(domain.ToolRegistryCustom),
		}},
	}

	for _, test := range tests {
		t.Run(test.schema, func(t *testing.T) {
			schema := mappingValue(schemas, test.schema)
			if schema == nil {
				t.Fatalf(
					"schema %s enum drift: missing=%v extra=[] (schema missing)",
					test.schema,
					test.want,
				)
			}
			enum := mappingValue(schema, "enum")
			if enum == nil || enum.Kind != yaml.SequenceNode {
				t.Fatalf(
					"schema %s enum drift: missing=%v extra=[] (enum missing)",
					test.schema,
					test.want,
				)
			}

			got := make([]string, 0, len(enum.Content))
			for _, value := range enum.Content {
				got = append(got, value.Value)
			}
			missing, extra := enumDiff(got, test.want)
			if len(missing) != 0 || len(extra) != 0 {
				t.Fatalf("schema %s enum drift: missing=%v extra=%v", test.schema, missing, extra)
			}
		})
	}
}

func TestOpenAPIOperationIDsAreUnique(t *testing.T) {
	document := loadOpenAPI(t)
	paths := mappingValue(document, "paths")
	if paths == nil || paths.Kind != yaml.MappingNode {
		t.Fatal("OpenAPI paths: missing mapping")
	}

	methods := map[string]bool{
		"get": true, "put": true, "post": true, "delete": true,
		"options": true, "head": true, "patch": true, "trace": true,
	}
	seen := make(map[string]string)
	for i := 0; i < len(paths.Content); i += 2 {
		path, pathItem := paths.Content[i].Value, paths.Content[i+1]
		if pathItem.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j < len(pathItem.Content); j += 2 {
			method, operation := pathItem.Content[j].Value, pathItem.Content[j+1]
			if !methods[method] {
				continue
			}
			location := strings.ToUpper(method) + " " + path
			operationID := mappingValue(operation, "operationId")
			if operationID == nil || operationID.Value == "" {
				t.Errorf("operation %s: missing operationId", location)
				continue
			}
			if previous, ok := seen[operationID.Value]; ok {
				t.Errorf("operationId %q is not unique: %s and %s", operationID.Value, previous, location)
				continue
			}
			seen[operationID.Value] = location
		}
	}
}

func TestPluginCapableSchemasDoNotRequireSkillID(t *testing.T) {
	document := loadOpenAPI(t)
	schemas := mappingValue(mappingValue(document, "components"), "schemas")
	for _, name := range []string{"SkillPlan", "Operation"} {
		schema := mappingValue(schemas, name)
		required := mappingValue(schema, "required")
		if sequenceContains(required, "skillId") {
			t.Errorf("%s must not require skillId for Plugin records", name)
		}
		properties := mappingValue(schema, "properties")
		if mappingValue(properties, "skillId") == nil || mappingValue(properties, "pluginId") == nil {
			t.Errorf("%s must expose optional skillId and pluginId", name)
		}
	}
}

func TestOpenAPIDeclaresLogAndOperationStreams(t *testing.T) {
	document := loadOpenAPI(t)
	paths := mappingValue(document, "paths")
	for _, path := range []string{
		"/logs/application",
		"/logs/application/stream",
		"/tool-operations/{operationId}/stream",
	} {
		if mappingValue(mappingValue(paths, path), "get") == nil {
			t.Errorf("GET %s: missing operation", path)
		}
	}
}

// TC-016, TC-018, TC-032, TC-034: CR-001 守护 Rules/Hooks/MCP/Commands 全部 14 条路径与 17 个操作
func TestOpenAPIDeclaresGovernanceModules(t *testing.T) {
	document := loadOpenAPI(t)
	paths := mappingValue(document, "paths")

	expected := map[string][]string{
		"/rules":                          {"get", "post"},
		"/rules/reorder":                  {"post"},
		"/rules/{id}":                     {"delete"},
		"/rules/targets/{targetId}/order": {"post"},
		"/rules/targets/{targetId}/adopt": {"post"},
		"/rules/targets/{targetId}/diff":  {"get"},
		"/rules/sync":                     {"post"},
		"/hooks":                          {"get"},
		"/hooks/clean":                    {"post"},
		"/mcp/servers":                    {"get", "post"},
		"/mcp/servers/scan":               {"post"},
		"/mcp/plans/upsert":               {"post"},
		"/mcp/servers/{id}":               {"get", "delete"},
		"/mcp/servers/{id}/fix":           {"post"},
		"/mcp/servers/{id}/plans/adopt":   {"post"},
		"/mcp/servers/{id}/plans/bind":    {"post"},
		"/mcp/servers/{id}/plans/unbind":  {"post"},
		"/mcp/servers/{id}/plans/sync":    {"post"},
		"/mcp/servers/{id}/plans/fix":     {"post"},
		"/mcp/servers/{id}/plans/delete":  {"post"},
		"/mcp/servers/{id}/probe":         {"post"},
		"/mcp/secrets":                    {"get"},
		"/mcp/secrets/{name}":             {"put", "delete"},
		"/commands":                       {"get", "post"},
		"/commands/{name}":                {"delete"},
	}

	for path, methods := range expected {
		pathNode := mappingValue(paths, path)
		if pathNode == nil {
			t.Errorf("governance path %s is missing from OpenAPI", path)
			continue
		}
		for _, method := range methods {
			if mappingValue(pathNode, method) == nil {
				t.Errorf("%s %s: missing governance operation in OpenAPI", strings.ToUpper(method), path)
			}
		}
	}
}

func TestOpenAPILocalRefsExist(t *testing.T) {
	document := loadOpenAPI(t)
	walkYAML(document, func(node *yaml.Node) {
		if node.Kind != yaml.MappingNode {
			return
		}
		for i := 0; i < len(node.Content); i += 2 {
			if node.Content[i].Value != "$ref" {
				continue
			}
			ref := node.Content[i+1]
			if !strings.HasPrefix(ref.Value, "#") {
				continue
			}
			if _, err := resolveLocalRef(document, ref.Value); err != nil {
				t.Errorf("local $ref %q at line %d: %v", ref.Value, ref.Line, err)
			}
		}
	})
}

func TestOpenAPIPlanCreateResponsesDeclareConflict(t *testing.T) {
	document := loadOpenAPI(t)
	paths := mappingValue(document, "paths")
	for _, path := range []string{
		"/skills/{skillId}/plans/adopt",
		"/skills/{skillId}/plans/bind",
		"/skills/{skillId}/plans/unbind",
	} {
		t.Run(path, func(t *testing.T) {
			operation := mappingValue(mappingValue(paths, path), "post")
			response := mappingValue(mappingValue(operation, "responses"), "409")
			if response == nil {
				t.Fatalf("POST %s: missing 409 response", path)
			}
			content := mappingValue(response, "content")
			schema := mappingValue(mappingValue(content, "application/json"), "schema")
			ref := mappingValue(schema, "$ref")
			if ref == nil || ref.Value != "#/components/schemas/ErrorResponse" {
				t.Fatalf("POST %s 409 schema ref = %v, want ErrorResponse", path, scalarValue(ref))
			}
		})
	}
}

func TestOpenAPIApplyErrorsDeclareOperationAwareResponse(t *testing.T) {
	document := loadOpenAPI(t)
	paths := mappingValue(document, "paths")
	getPlan := mappingValue(mappingValue(paths, "/plans/{planId}"), "get")
	for _, status := range []string{"404", "500"} {
		response := mappingValue(mappingValue(getPlan, "responses"), status)
		content := mappingValue(response, "content")
		schema := mappingValue(mappingValue(content, "application/json"), "schema")
		ref := mappingValue(schema, "$ref")
		if ref == nil || ref.Value != "#/components/schemas/ErrorResponse" {
			t.Errorf("GET /plans/{planId} %s schema ref = %v, want ErrorResponse", status, scalarValue(ref))
		}
	}

	operation := mappingValue(mappingValue(paths, "/plans/{planId}/apply"), "post")
	responses := mappingValue(operation, "responses")
	for _, status := range []string{"404", "409", "422", "423", "500"} {
		response := mappingValue(responses, status)
		content := mappingValue(response, "content")
		schema := mappingValue(mappingValue(content, "application/json"), "schema")
		ref := mappingValue(schema, "$ref")
		if ref == nil || ref.Value != "#/components/schemas/SkillPlanApplyErrorResponse" {
			t.Errorf(
				"POST /plans/{planId}/apply %s schema ref = %v, want SkillPlanApplyErrorResponse",
				status,
				scalarValue(ref),
			)
		}
	}

	schemas := mappingValue(mappingValue(document, "components"), "schemas")
	failure := mappingValue(schemas, "SkillPlanApplyErrorResponse")
	allOf := mappingValue(failure, "allOf")
	if allOf == nil || allOf.Kind != yaml.SequenceNode || len(allOf.Content) != 2 {
		t.Fatalf("SkillPlanApplyErrorResponse allOf = %#v, want ErrorResponse plus operationId", allOf)
	}
	baseRef := mappingValue(allOf.Content[0], "$ref")
	if baseRef == nil || baseRef.Value != "#/components/schemas/ErrorResponse" {
		t.Fatalf("SkillPlanApplyErrorResponse base ref = %v, want ErrorResponse", scalarValue(baseRef))
	}
	operationID := mappingValue(mappingValue(allOf.Content[1], "properties"), "operationId")
	if operationID == nil || scalarValue(mappingValue(operationID, "type")) != "string" {
		t.Fatalf("SkillPlanApplyErrorResponse operationId = %#v, want optional string", operationID)
	}
}

func TestOpenAPIPlanSchemasRemainConcreteForGenerators(t *testing.T) {
	document := loadOpenAPI(t)
	schemas := mappingValue(mappingValue(document, "components"), "schemas")
	for _, schemaName := range []string{"SkillBindPlanRequest", "SkillUnbindPlanRequest", "SkillPlan"} {
		schema := mappingValue(schemas, schemaName)
		if schema == nil {
			t.Fatalf("schema %s is missing", schemaName)
		}
		if value := mappingValue(schema, "type"); value == nil || value.Value != "object" {
			t.Fatalf("schema %s type = %v, want object", schemaName, value)
		}
		if mappingValue(schema, "properties") == nil {
			t.Fatalf("schema %s properties are missing", schemaName)
		}
		for _, forbidden := range []string{"allOf", "if", "then"} {
			found := false
			walkYAML(schema, func(node *yaml.Node) {
				if mappingValue(node, forbidden) != nil {
					found = true
				}
			})
			if found {
				t.Errorf("schema %s contains generator-hostile %s", schemaName, forbidden)
			}
		}
	}

	bindProperties := mappingValue(mappingValue(schemas, "SkillBindPlanRequest"), "properties")
	bindScopeRef := mappingValue(mappingValue(bindProperties, "scope"), "$ref")
	if bindScopeRef == nil || bindScopeRef.Value != "#/components/schemas/UserSkillScope" {
		t.Fatalf("SkillBindPlanRequest.scope ref = %v, want UserSkillScope", scalarValue(bindScopeRef))
	}
	if mappingValue(bindProperties, "projectContext") != nil {
		t.Fatal("SkillBindPlanRequest.projectContext must be absent")
	}
	unbindProperties := mappingValue(mappingValue(schemas, "SkillUnbindPlanRequest"), "properties")
	unbindScopeRef := mappingValue(mappingValue(unbindProperties, "scope"), "$ref")
	if unbindScopeRef == nil || unbindScopeRef.Value != "#/components/schemas/WritableSkillScope" {
		t.Fatalf("SkillUnbindPlanRequest.scope ref = %v, want WritableSkillScope", scalarValue(unbindScopeRef))
	}
	planProperties := mappingValue(mappingValue(schemas, "SkillPlan"), "properties")
	if mappingValue(planProperties, "projectContext") == nil {
		t.Fatal("SkillPlan.projectContext is missing")
	}
}

func loadOpenAPI(t *testing.T) *yaml.Node {
	t.Helper()
	data, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatalf("read openapi.yaml from package test cwd: %v", err)
	}

	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatalf("parse openapi.yaml: %v", err)
	}
	if len(document.Content) != 1 {
		t.Fatalf("parse openapi.yaml: expected one document root, got %d", len(document.Content))
	}
	return document.Content[0]
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func sequenceContains(node *yaml.Node, value string) bool {
	if node == nil || node.Kind != yaml.SequenceNode {
		return false
	}
	for _, item := range node.Content {
		if item.Value == value {
			return true
		}
	}
	return false
}

func scalarValue(node *yaml.Node) string {
	if node == nil {
		return ""
	}
	return node.Value
}

func enumDiff(got, want []string) (missing, extra []string) {
	gotSet := make(map[string]struct{}, len(got))
	wantSet := make(map[string]struct{}, len(want))
	for _, value := range got {
		gotSet[value] = struct{}{}
	}
	for _, value := range want {
		wantSet[value] = struct{}{}
	}
	for value := range wantSet {
		if _, ok := gotSet[value]; !ok {
			missing = append(missing, value)
		}
	}
	for value := range gotSet {
		if _, ok := wantSet[value]; !ok {
			extra = append(extra, value)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	return missing, extra
}

func walkYAML(node *yaml.Node, visit func(*yaml.Node)) {
	visit(node)
	for _, child := range node.Content {
		walkYAML(child, visit)
	}
}

func resolveLocalRef(root *yaml.Node, ref string) (*yaml.Node, error) {
	if ref == "#" {
		return root, nil
	}
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf("invalid local reference")
	}

	node := root
	for _, rawPart := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		part := strings.ReplaceAll(strings.ReplaceAll(rawPart, "~1", "/"), "~0", "~")
		switch node.Kind {
		case yaml.MappingNode:
			node = mappingValue(node, part)
		case yaml.SequenceNode:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node.Content) {
				return nil, fmt.Errorf("target does not exist")
			}
			node = node.Content[index]
		default:
			node = nil
		}
		if node == nil {
			return nil, fmt.Errorf("target does not exist")
		}
	}
	return node, nil
}
