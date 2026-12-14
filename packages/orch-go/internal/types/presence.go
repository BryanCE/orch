// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/presence.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// PresenceEntry is a protocol presence record.
type PresenceEntry = orchd.PresenceEntry

// liveness says whether an agent's process is alive.
type liveness = orchd.Liveness

// NotDead reports whether an agent's presence is not known dead.
func NotDead(entry *orchd.PresenceEntry) bool { return entry != nil && entry.Liveness != "dead" }

// agentFacts is what a caller may state about an agent orch is registering or adopting.
type agentFacts struct {
	Adapter        *AdapterId `json:"adapter,omitempty"`
	Model          *string    `json:"model,omitempty"`
	Backend        *BackendId `json:"backend,omitempty"`
	Space          *string    `json:"space,omitempty"`
	Handle         *string    `json:"handle,omitempty"`
	Name           *string    `json:"name,omitempty"`
	Cwd            *string    `json:"cwd,omitempty"`
	Worktree       *string    `json:"worktree,omitempty"`
	Branch         *string    `json:"branch,omitempty"`
	Owner          *string    `json:"owner,omitempty"`
	SpawnedBy      *string    `json:"spawnedBy,omitempty"`
	SpawnedByLabel *string    `json:"spawnedByLabel,omitempty"`
}

// PresenceRecord is a presence protocol record.
type PresenceRecord = JsonRecord

// machineStatusField names status fields describing the machine an agent runs on.
type machineStatusField string

var machineStatusFields = [...]machineStatusField{MachineStatusFieldSessionPath, MachineStatusFieldCurrentFile, MachineStatusFieldFilesTouched, MachineStatusFieldProject, MachineStatusFieldExtensionHash}

const (
	MachineStatusFieldSessionPath   machineStatusField = "sessionPath"
	MachineStatusFieldCurrentFile   machineStatusField = "currentFile"
	MachineStatusFieldFilesTouched  machineStatusField = "filesTouched"
	MachineStatusFieldProject       machineStatusField = "project"
	MachineStatusFieldExtensionHash machineStatusField = "extensionHash"
)

// ResultReport is a result report carried by the protocol.
type ResultReport = orchd.ResultReport

// StatusPatch is what a harness reports about its own current state.
type StatusPatch = orchd.StatusPatch

// PlaceFreeStatusPatch is a status write that names no machine.
type PlaceFreeStatusPatch = orchd.StatusPatch
