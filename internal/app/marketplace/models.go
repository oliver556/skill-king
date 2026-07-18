package marketplace

import (
	"errors"
	"fmt"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
)

var ErrMarketplaceItemNotFound = errors.New("marketplace item not found")

type CacheStatus string

const (
	CacheFresh CacheStatus = "fresh"
	CacheStale CacheStatus = "stale"
)

type TrustLevel string

const (
	TrustIndexed        TrustLevel = "indexed"
	TrustSourceVerified TrustLevel = "source_verified"
	TrustOfficial       TrustLevel = "official_publisher"
)

type ResolutionStatus string

const (
	ResolutionUnresolved  ResolutionStatus = "unresolved"
	ResolutionResolved    ResolutionStatus = "resolved"
	ResolutionUnavailable ResolutionStatus = "unavailable"
	ResolutionInvalid     ResolutionStatus = "invalid"
)

type ScanStatus string

const (
	ScanNotScanned ScanStatus = "not_scanned"
)

type InstallationStatus string

const (
	InstallationInstallable InstallationStatus = "installable"
	InstallationInstalled   InstallationStatus = "installed"
)

type PageRequest struct {
	Limit  int
	Offset int
}

type CatalogItem struct {
	ID                 string               `json:"id"`
	Name               string               `json:"name"`
	Description        string               `json:"description"`
	Repository         string               `json:"repository"`
	RepositoryURL      string               `json:"repositoryUrl"`
	SkillID            string               `json:"skillId"`
	CatalogURL         string               `json:"catalogUrl"`
	CatalogSource      string               `json:"catalogSource"`
	Installs           int64                `json:"installs"`
	TrustLevel         TrustLevel           `json:"trustLevel"`
	ResolutionStatus   ResolutionStatus     `json:"resolutionStatus"`
	ScanStatus         ScanStatus           `json:"scanStatus"`
	InstallationStatus InstallationStatus   `json:"installationStatus"`
	LocalSkillID       string               `json:"localSkillId,omitempty"`
	LocalSkillState    domain.WorkflowState `json:"localSkillState,omitempty"`
	SourcePathHint     string               `json:"-"`
}

type CatalogPage struct {
	Items       []CatalogItem `json:"items"`
	NextOffset  *int          `json:"nextOffset,omitempty"`
	HasMore     bool          `json:"hasMore"`
	FetchedAt   time.Time     `json:"fetchedAt"`
	CacheStatus CacheStatus   `json:"cacheStatus"`
}

type SkillFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type ResolvedSkill struct {
	Repository       string           `json:"repository"`
	RepositoryURL    string           `json:"repositoryUrl"`
	Revision         string           `json:"revision"`
	SourcePath       string           `json:"sourcePath"`
	SourceURL        string           `json:"sourceUrl"`
	ContentHash      string           `json:"contentHash"`
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	Document         string           `json:"document"`
	Files            []SkillFile      `json:"files"`
	TotalBytes       int64            `json:"totalBytes"`
	TrustLevel       TrustLevel       `json:"trustLevel"`
	ResolutionStatus ResolutionStatus `json:"resolutionStatus"`
}

type UpstreamError struct {
	Operation  string
	URL        string
	StatusCode int
	Err        error
}

func (e *UpstreamError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("%s upstream returned HTTP %d", e.Operation, e.StatusCode)
	}
	return fmt.Sprintf("%s upstream failed: %v", e.Operation, e.Err)
}

func (e *UpstreamError) Unwrap() error { return e.Err }

func AsUpstreamError(err error, target **UpstreamError) bool {
	return errors.As(err, target)
}

func normalizePageRequest(request PageRequest) PageRequest {
	if request.Limit <= 0 {
		request.Limit = 20
	}
	if request.Limit > 60 {
		request.Limit = 60
	}
	if request.Offset < 0 {
		request.Offset = 0
	}
	return request
}
