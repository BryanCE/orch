// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/host.ts.
package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HostGreeting identifies a host to a linked host.
type HostGreeting = orchd.HostGreeting

// HostOs is an operating system orch can be installed on.
type HostOs = orchd.HostOs

const (
	HostOsLinux   = orchd.HostOsLinux
	HostOsWindows = orchd.HostOsWindows
	HostOsDarwin  = orchd.HostOsDarwin
)

// Host is what this process runs on, resolved once at a composition root.
type Host struct {
	Os  HostOs `json:"os"`
	Wsl bool   `json:"wsl"`
}

// HostShell is where orch is installed on a host.
type HostShell = orchd.HostShell

const (
	HostShellPosix   = orchd.HostShellPosix
	HostShellWsl     = orchd.HostShellWsl
	HostShellWindows = orchd.HostShellWindows
)

// HostId is a host's opaque identity.
type HostId string

// IsHostId reports whether value is non-blank text with no surrounding space.
func IsHostId(value orchd.JsonValue) bool {
	text, ok := orchjson.JsonValueText(value)
	return ok && IsHostIdText(text)
}

// IsHostIdText reports whether text is non-blank with no surrounding space.
func IsHostIdText(text string) bool {
	return len(text) > 0 && text == js.Trim(text)
}

// AgentOrigin is immutable provenance for an agent asked to run by another host.
type AgentOrigin struct {
	AskedBy HostId  `json:"askedBy"`
	Spawner *string `json:"spawner"`
}

// SignalOutcome is what a signal sent over a link found.
type SignalOutcome = orchd.SignalOutcome

const (
	SignalOutcomeSignalled = orchd.Signalled
	SignalOutcomeGone      = orchd.Gone
)

// HostOffline is a host whose link is down, as a status row reports it.
type HostOffline struct {
	LastSeen *int64 `json:"lastSeen"`
}
