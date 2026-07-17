package harness

import "github.com/oliver556/skill-king/internal/domain"

type Capability string

const (
	CapabilityAvailable Capability = "available"
	CapabilityDeferred  Capability = "deferred"
)

type Root struct {
	Harness      domain.HarnessKind      `json:"harness"`
	Scope        domain.Scope            `json:"scope"`
	Relation     domain.LocationRelation `json:"relation"`
	Path         string                  `json:"path"`
	PathTemplate string                  `json:"pathTemplate"`
	Writable     bool                    `json:"writable"`
}
