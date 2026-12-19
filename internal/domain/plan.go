package domain

import (
	"encoding/hex"
	"path"
	"strings"
	"time"
)

type PlanKind string

const (
	PlanKindAdopt              PlanKind = "adopt"
	PlanKindBind               PlanKind = "bind"
	PlanKindUnbind             PlanKind = "unbind"
	PlanKindEdit               PlanKind = "edit"
	PlanKindDelete             PlanKind = "delete"
	PlanKindCopy               PlanKind = "copy"
	PlanKindUpdate             PlanKind = "update"
	PlanKindMarketplaceInstall PlanKind = "marketplace_install"
	PlanKindPluginEnable       PlanKind = "plugin_enable"
	PlanKindPluginDisable      PlanKind = "plugin_disable"
	PlanKindPluginUpdate       PlanKind = "plugin_update"
	PlanKindPluginUninstall    PlanKind = "plugin_uninstall"
	PlanKindRollback           PlanKind = "rollback"
	PlanKindMCPAdopt           PlanKind = "mcp_adopt"
	PlanKindMCPUpsert          PlanKind = "mcp_upsert"
	PlanKindMCPBind            PlanKind = "mcp_bind"
	PlanKindMCPUnbind          PlanKind = "mcp_unbind"
	PlanKindMCPSync            PlanKind = "mcp_sync"
	PlanKindMCPFix             PlanKind = "mcp_fix"
	PlanKindMCPDelete          PlanKind = "mcp_delete"
)

func (kind PlanKind) Plugin() bool {
	switch kind {
	case PlanKindPluginEnable, PlanKindPluginDisable, PlanKindPluginUpdate, PlanKindPluginUninstall:
		return true
	default:
		return false
	}
}

func (kind PlanKind) MCP() bool {
	switch kind {
	case PlanKindMCPAdopt, PlanKindMCPUpsert, PlanKindMCPBind, PlanKindMCPUnbind, PlanKindMCPSync, PlanKindMCPFix, PlanKindMCPDelete:
		return true
	default:
		return false
	}
}

type MCPFileDiff struct {
	Harness     string `json:"harness,omitempty"`
	Path        string `json:"path"`
	Kind        string `json:"kind"` // "created" | "modified" | "deleted" | "unchanged"
	UnifiedDiff string `json:"unifiedDiff"`
}

type MCPPlanContext struct {
	ServerID            string            `json:"serverId"`
	SourceHarness       string            `json:"sourceHarness,omitempty"`
	Direction           string            `json:"direction,omitempty"`
	Scope               string            `json:"scope,omitempty"`
	AlignOtherHarnesses bool              `json:"alignOtherHarnesses,omitempty"`
	AffectedHarnesses   []string          `json:"affectedHarnesses"`
	BindTargets         []string          `json:"bindTargets,omitempty"`
	FileDiffs           []MCPFileDiff     `json:"fileDiffs"`
	ExpectedFileHashes  map[string]string `json:"expectedFileHashes,omitempty"`
	ExpectedRegistryHash string           `json:"expectedRegistryHash,omitempty"`
}

type MarketplaceIdentity struct {
	CatalogSource string `json:"catalogSource"`
	CatalogItemID string `json:"catalogItemId"`
	Repository    string `json:"repository"`
	Revision      string `json:"revision"`
	SourcePath    string `json:"sourcePath"`
	ContentHash   string `json:"contentHash"`
}

func (identity MarketplaceIdentity) Valid() bool {
	if identity.CatalogSource != "skills.sh" || strings.TrimSpace(identity.CatalogItemID) == "" {
		return false
	}
	repositoryParts := strings.Split(identity.Repository, "/")
	if len(repositoryParts) != 2 || repositoryParts[0] == "" || repositoryParts[1] == "" {
		return false
	}
	if !validHexLength(identity.Revision, 40, 64) {
		return false
	}
	sourcePath := strings.TrimSpace(identity.SourcePath)
	if sourcePath == "" || strings.HasPrefix(sourcePath, "/") || path.Clean(sourcePath) != sourcePath || sourcePath == "." || strings.HasPrefix(sourcePath, "../") {
		return false
	}
	hash, ok := strings.CutPrefix(identity.ContentHash, "sha256:")
	return ok && validHexLength(hash, 64)
}

func validHexLength(value string, lengths ...int) bool {
	validLength := false
	for _, length := range lengths {
		if len(value) == length {
			validLength = true
			break
		}
	}
	if !validLength {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

type SkillBindingTarget struct {
	Harness HarnessKind `json:"harness"`
	Scope   Scope       `json:"scope"`
}

func (target SkillBindingTarget) Valid() bool {
	switch target.Harness {
	case HarnessCodex, HarnessClaudeCode, HarnessCursor, HarnessOpenCode, HarnessOpenClaw, HarnessAntigravity:
	default:
		return false
	}
	return target.Scope == ScopeUser
}

type SkillUpdateStrategy string

const (
	SkillUpdateMerge           SkillUpdateStrategy = "merge"
	SkillUpdateAcceptUpstream  SkillUpdateStrategy = "accept_upstream"
	SkillUpdateKeepLocalDetach SkillUpdateStrategy = "keep_local_detach"
	SkillUpdateRestoreUpstream SkillUpdateStrategy = "restore_upstream"
	SkillUpdateReconnect       SkillUpdateStrategy = "reconnect_upstream"
)

type PlanStatus string

const (
	PlanStatusDraft   PlanStatus = "draft"
	PlanStatusApplied PlanStatus = "applied"
	PlanStatusFailed  PlanStatus = "failed"
	PlanStatusExpired PlanStatus = "expired"
)

type PlanConflict struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    string `json:"path"`
}

type PlanAction struct {
	ID                  string `json:"id"`
	Order               int    `json:"order"`
	Kind                string `json:"kind"`
	Description         string `json:"description"`
	SourcePath          string `json:"sourcePath"`
	TargetPath          string `json:"targetPath"`
	ExpectedContentHash string `json:"expectedContentHash"`
}

type ProjectContext struct {
	RepoRoot string `json:"repoRoot"`
	CWD      string `json:"cwd"`
}

type Plan struct {
	ID                  string               `json:"id"`
	SkillID             string               `json:"skillId"`
	PluginID            string               `json:"pluginId,omitempty"`
	MCPServerID         string               `json:"mcpServerId,omitempty"`
	Kind                PlanKind             `json:"kind"`
	Status              PlanStatus           `json:"status"`
	SnapshotID          string               `json:"snapshotId"`
	PlanHash            string               `json:"planHash"`
	Harness             HarnessKind          `json:"harness,omitempty"`
	Scope               Scope                `json:"scope,omitempty"`
	ProjectContext      *ProjectContext      `json:"projectContext,omitempty"`
	Provenance          SkillProvenance      `json:"provenance,omitzero"`
	Marketplace         *MarketplaceIdentity `json:"marketplace,omitempty"`
	Plugin              *PluginPlanContext   `json:"plugin,omitempty"`
	MCP                 *MCPPlanContext      `json:"mcp,omitempty"`
	OriginPluginID      string               `json:"originPluginId,omitempty"`
	RollbackOperationID string               `json:"rollbackOperationId,omitempty"`
	BindingTargets      []SkillBindingTarget `json:"bindingTargets,omitempty"`
	SourcePath          string               `json:"sourcePath"`
	TargetPath          string               `json:"targetPath"`
	ExpectedContentHash string               `json:"expectedContentHash"`
	ResultContentHash   string               `json:"resultContentHash,omitempty"`
	BaseContentHash     string               `json:"baseContentHash,omitempty"`
	IncomingContentHash string               `json:"incomingContentHash,omitempty"`
	IncomingPath        string               `json:"incomingPath,omitempty"`
	TargetRevision      string               `json:"targetRevision,omitempty"`
	UpdateStrategy      SkillUpdateStrategy  `json:"updateStrategy,omitempty"`
	FileChanges         []SkillFileChange    `json:"fileChanges,omitempty"`
	Risks               []string             `json:"risks"`
	Conflicts           []PlanConflict       `json:"conflicts"`
	Actions             []PlanAction         `json:"actions"`
	CanApply            bool                 `json:"canApply"`
	CreatedAt           time.Time            `json:"createdAt"`
	ExpiresAt           time.Time            `json:"expiresAt"`
	AppliedAt           *time.Time           `json:"appliedAt,omitempty"`
}

type SkillFileChange struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}
