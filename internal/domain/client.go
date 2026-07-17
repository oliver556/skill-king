package domain

import "time"

type ClientInstallationKind string

const (
	ClientInstallationCLI        ClientInstallationKind = "cli"
	ClientInstallationDesktopApp ClientInstallationKind = "desktop_app"
)

type ClientInstallation struct {
	Kind      ClientInstallationKind `json:"kind"`
	Installed bool                   `json:"installed"`
	Path      string                 `json:"path,omitempty"`
}

type ClientSnapshot struct {
	ID            HarnessKind          `json:"id"`
	Name          string               `json:"name"`
	Installed     bool                 `json:"installed"`
	DetectedAt    time.Time            `json:"detectedAt"`
	Installations []ClientInstallation `json:"installations"`
}

type ClientList struct {
	Clients []ClientSnapshot `json:"clients"`
}
