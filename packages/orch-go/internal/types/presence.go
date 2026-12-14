// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/presence.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// PresenceEntry is a protocol presence record.
type PresenceEntry = orchd.PresenceEntry

// NotDead reports whether an agent's presence is not known dead.
func NotDead(entry *orchd.PresenceEntry) bool { return entry != nil && entry.Liveness != "dead" }

// PresenceRecord is a presence protocol record.
type PresenceRecord = JsonRecord

// machineStatusField names status fields describing the machine an agent runs on.
type machineStatusField string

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
