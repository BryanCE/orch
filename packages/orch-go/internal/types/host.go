// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/host.ts.
package types

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HostGreeting identifies a host to a linked host.
type HostGreeting = orchd.HostGreeting

// HostOs is an operating system orch can be installed on.
type HostOs string

var HostOsValues = [...]HostOs{HostOsLinux, HostOsWindows, HostOsDarwin}

const (
	HostOsLinux   HostOs = "linux"
	HostOsWindows HostOs = "windows"
	HostOsDarwin  HostOs = "darwin"
)

// Valid reports whether the operating system is declared.
func (v HostOs) Valid() bool { return v == HostOsLinux || v == HostOsWindows || v == HostOsDarwin }

// Host is what this process runs on, resolved once at a composition root.
type Host struct {
	Os  HostOs `json:"os"`
	Wsl bool   `json:"wsl"`
}

// HostShell is where orch is installed on a host.
type HostShell string

var HostShells = [...]HostShell{HostShellPosix, HostShellWsl, HostShellWindows}

const (
	HostShellPosix   HostShell = "posix"
	HostShellWsl     HostShell = "wsl"
	HostShellWindows HostShell = "windows"
)

// Valid reports whether the host shell is declared.
func (v HostShell) Valid() bool {
	return v == HostShellPosix || v == HostShellWsl || v == HostShellWindows
}

// HostId is a host's opaque identity.
type HostId string

// IsHostId reports whether value is non-blank text with no surrounding space.
func IsHostId(value any) bool {
	text, ok := value.(string)
	return ok && len(text) > 0 && text == trimSpace(text)
}

// AgentOrigin is immutable provenance for an agent asked to run by another host.
type AgentOrigin struct {
	AskedBy HostId  `json:"askedBy"`
	Spawner *string `json:"spawner"`
}

// SignalOutcome is what a signal sent over a link found.
type SignalOutcome string

var SignalOutcomes = [...]SignalOutcome{SignalOutcomeSignalled, SignalOutcomeGone}

const (
	SignalOutcomeSignalled SignalOutcome = "signalled"
	SignalOutcomeGone      SignalOutcome = "gone"
)

// Valid reports whether the signal outcome is declared.
func (v SignalOutcome) Valid() bool { return v == SignalOutcomeSignalled || v == SignalOutcomeGone }

// HostLinkStateKind is the kind of state a host link is in.
type HostLinkStateKind string

var HostLinkStates = [...]HostLinkStateKind{HostLinkStateKindIdle, HostLinkStateKindConnecting, HostLinkStateKindSynchronizing, HostLinkStateKindUp, HostLinkStateKindBackoff, HostLinkStateKindDown, HostLinkStateKindBlocked}

const (
	HostLinkStateKindIdle          HostLinkStateKind = "idle"
	HostLinkStateKindConnecting    HostLinkStateKind = "connecting"
	HostLinkStateKindSynchronizing HostLinkStateKind = "synchronizing"
	HostLinkStateKindUp            HostLinkStateKind = "up"
	HostLinkStateKindBackoff       HostLinkStateKind = "backoff"
	HostLinkStateKindDown          HostLinkStateKind = "down"
	HostLinkStateKindBlocked       HostLinkStateKind = "blocked"
)

// Valid reports whether the host-link state is declared.
func (v HostLinkStateKind) Valid() bool {
	return v == HostLinkStateKindIdle || v == HostLinkStateKindConnecting || v == HostLinkStateKindSynchronizing || v == HostLinkStateKindUp || v == HostLinkStateKindBackoff || v == HostLinkStateKindDown || v == HostLinkStateKindBlocked
}

// HostOffline is a host whose link is down, as a status row reports it.
type HostOffline struct {
	LastSeen *int64 `json:"lastSeen"`
}

// trimSpace trims the Unicode whitespace recognized by TypeScript String.trim.
func trimSpace(value string) string { return strings.TrimSpace(value) }
