// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/host.ts.
package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HostGreeting identifies a host to a linked host.
type HostGreeting = orchd.HostGreeting

// HostOs is an operating system orch can be installed on.
type HostOs = orchd.HostOs

var hostOsValues = orchd.HostOsValues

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

var HostShells = orchd.HostShellValues

const (
	HostShellPosix   = orchd.HostShellPosix
	HostShellWsl     = orchd.HostShellWsl
	HostShellWindows = orchd.HostShellWindows
)

// HostId is a host's opaque identity.
type HostId string

// IsHostId reports whether value is non-blank text with no surrounding space.
func IsHostId(value any) bool {
	text, ok := value.(string)
	return ok && len(text) > 0 && text == js.Trim(text)
}

// AgentOrigin is immutable provenance for an agent asked to run by another host.
type AgentOrigin struct {
	AskedBy HostId  `json:"askedBy"`
	Spawner *string `json:"spawner"`
}

// SignalOutcome is what a signal sent over a link found.
type SignalOutcome = orchd.SignalOutcome

var signalOutcomes = orchd.SignalOutcomeValues

const (
	SignalOutcomeSignalled = orchd.Signalled
	SignalOutcomeGone      = orchd.Gone
)

// hostLinkStateKind is the kind of state a host link is in.
type hostLinkStateKind string

var hostLinkStates = [...]hostLinkStateKind{HostLinkStateKindIdle, HostLinkStateKindConnecting, HostLinkStateKindSynchronizing, HostLinkStateKindUp, HostLinkStateKindBackoff, HostLinkStateKindDown, HostLinkStateKindBlocked}

const (
	HostLinkStateKindIdle          hostLinkStateKind = "idle"
	HostLinkStateKindConnecting    hostLinkStateKind = "connecting"
	HostLinkStateKindSynchronizing hostLinkStateKind = "synchronizing"
	HostLinkStateKindUp            hostLinkStateKind = "up"
	HostLinkStateKindBackoff       hostLinkStateKind = "backoff"
	HostLinkStateKindDown          hostLinkStateKind = "down"
	HostLinkStateKindBlocked       hostLinkStateKind = "blocked"
)

// Valid reports whether the host-link state is declared.
func (v hostLinkStateKind) Valid() bool {
	return v == HostLinkStateKindIdle || v == HostLinkStateKindConnecting || v == HostLinkStateKindSynchronizing || v == HostLinkStateKindUp || v == HostLinkStateKindBackoff || v == HostLinkStateKindDown || v == HostLinkStateKindBlocked
}

// HostOffline is a host whose link is down, as a status row reports it.
type HostOffline struct {
	LastSeen *int64 `json:"lastSeen"`
}
