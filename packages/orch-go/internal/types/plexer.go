// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/plexer.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// BridgeNotifyEvent is the canonical notification payload shared with the protocol.
type BridgeNotifyEvent = NotifyEvent

// PaneStatusSnapshot is the agent snapshot used to derive the custom-status line.
type PaneStatusSnapshot struct {
	State string  `json:"state"`
	Task  string  `json:"task,omitempty"`
	Cost  float64 `json:"cost"`
}

// PaneHud is everything the daemon may ask of an agent pane.
type PaneHud interface {
	StatusReporter(paneID orchd.Optional[string]) func(snapshot PaneStatusSnapshot)
	Notify(event BridgeNotifyEvent, display NotificationSettings)
	ReadLabels(apply func(labels orchd.PaneLabels)) <-chan bool
}

// HeadlessHandle is the handle owned by one detached headless process.
type HeadlessHandle struct {
	KindValue orchd.Optional[string] `json:"kind,omitzero"`
	PID       int64                  `json:"pid"`
	Key       string                 `json:"key"`
	Alive     orchd.Optional[bool]   `json:"alive,omitzero"`
}

// Kind distinguishes a detached process handle from a native placed handle.
func (h HeadlessHandle) Kind() BackendHandleKind { return BackendHandleHeadless }
func (HeadlessHandle) isBackendHandle()          {}
