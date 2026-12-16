// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/process.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ProcessInstance is a pid and the start token that proves the pid still names one instance.
type ProcessInstance = orchd.ProcessInstance

// LocalProcess is a process the OS on this box answers for.
type LocalProcess struct {
	ProcessInstance
}

// LinkedHost is a host orch reaches over a link.
type LinkedHost struct {
	ID   orchd.HostId `json:"id"`
	Name string       `json:"name"`
}

// processPlaceKind identifies where a recorded process can be reached.
type processPlaceKind string

const (
	ProcessPlaceLocal       processPlaceKind = "local"
	ProcessPlaceLinked      processPlaceKind = "linked"
	ProcessPlaceUnreachable processPlaceKind = "unreachable"
)

func (v processPlaceKind) Valid() bool {
	return v == ProcessPlaceLocal || v == ProcessPlaceLinked || v == ProcessPlaceUnreachable
}

// ProcessPlace is a local process, a linked-host process, or an unreachable process.
type ProcessPlace interface{ Kind() processPlaceKind }

// LocalProcessPlace carries a local process.
type LocalProcessPlace struct {
	Process LocalProcess `json:"process"`
}

func (LocalProcessPlace) Kind() processPlaceKind { return ProcessPlaceLocal }

// LinkedProcessPlace carries the linked host and process.
type LinkedProcessPlace struct {
	Host    LinkedHost          `json:"host"`
	Process orchd.HostedProcess `json:"process"`
}

func (LinkedProcessPlace) Kind() processPlaceKind { return ProcessPlaceLinked }

// UnreachableProcessPlace carries a process that cannot be reached from this orch.
type UnreachableProcessPlace struct {
	Process orchd.HostedProcess `json:"process"`
}

func (UnreachableProcessPlace) Kind() processPlaceKind { return ProcessPlaceUnreachable }
