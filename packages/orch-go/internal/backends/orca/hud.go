package orca

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	oscAgentStatusPrefix = "\x1b]9999;"
	oscTerminator        = "\x07"
)

// OrcaHud is Orca's HUD provider.
type OrcaHud struct {
	backends.HudPaneRoleSet
	shellPIDOf func(context.Context, string) (*int64, error)
	ttyOf      func(int) *string
	writeTTY   func(string, string) error
}

// orcaStateOf is the word Orca's HUD shows for state. The bool is false for a state Orca has no word for.
func orcaStateOf(state orchd.AgentState) (string, bool) {
	switch state {
	case orchd.AgentStateWorking:
		return "working", true
	case orchd.AgentStateWaiting, orchd.AgentStateAsking:
		return "waiting", true
	case orchd.AgentStateBlocked:
		return "blocked", true
	case orchd.AgentStateIdle, orchd.AgentStateDone, orchd.AgentStateError, orchd.AgentStateAborted, orchd.AgentStateExited:
		return "done", true
	case orchd.AgentStateUnknown:
		return "", false
	}
	return "", false
}

func frameFor(snapshot types.PaneStatusSnapshot) *string {
	if !orchd.AgentState(snapshot.State).Valid() {
		return nil
	}
	state, ok := orcaStateOf(orchd.AgentState(snapshot.State))
	if !ok {
		return nil
	}
	prompt := ""
	if snapshot.Task != nil {
		prompt = *snapshot.Task
	}
	body, err := json.Marshal(struct {
		State  string `json:"state"`
		Prompt string `json:"prompt"`
	}{State: state, Prompt: prompt})
	if err != nil {
		return nil
	}
	frame := oscAgentStatusPrefix + string(body) + oscTerminator
	return &frame
}

func createPaneStatusReporterInternal(ctx context.Context, records types.AgentRecords, shellPIDOf func(context.Context, string) (*int64, error), ttyOf func(int) *string, writeTTY func(string, string) error, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	var mu sync.Mutex
	var lastFrame *string
	var tty *string
	return func(snapshot types.PaneStatusSnapshot) {
		mu.Lock()
		defer mu.Unlock()
		pane := paneID
		current := backends.ResolvePaneHandle(ctx, records, id, types.BackendIdOrca)
		if pane == nil || current == nil || *pane != *current {
			return
		}
		frame := frameFor(snapshot)
		if frame == nil || (lastFrame != nil && *frame == *lastFrame) {
			return
		}
		if tty == nil {
			shellPID, err := shellPIDOf(ctx, *pane)
			if err != nil || shellPID == nil {
				return
			}
			found := ttyOf(int(*shellPID))
			if found == nil {
				return
			}
			tty = found
		}
		if err := writeTTY(*tty, *frame); err != nil {
			tty = nil
			return
		}
		lastFrame = frame
	}
}

// createOrcaHud builds the Orca HUD provider with its machine operations.
func createOrcaHud(shellPIDOf func(context.Context, string) (*int64, error), ttyOf func(int) *string, writeTTY func(string, string) error) *OrcaHud {
	return &OrcaHud{HudPaneRoleSet: backends.HudPaneRoles(types.BackendIdOrca), shellPIDOf: shellPIDOf, ttyOf: ttyOf, writeTTY: writeTTY}
}

func (h *OrcaHud) CreatePaneStatusReporter(ctx context.Context, records types.AgentRecords, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	return createPaneStatusReporterInternal(ctx, records, h.shellPIDOf, h.ttyOf, h.writeTTY, id, paneID)
}

// Notify is a no-op because Orca has no notification verb.
func (h *OrcaHud) Notify(ctx context.Context, event types.BridgeNotifyEvent, display types.NotificationSettings) {
}

// ReadLabels reports false because Orca has no label-reading HUD operation.
func (h *OrcaHud) ReadLabels(ctx context.Context, apply func(orchd.PaneLabels)) <-chan bool {
	result := make(chan bool, 1)
	result <- false
	close(result)
	return result
}

// NewOrcaHud is Orca's HUD provider over the Orca backend it reads a pane's shell through.
func NewOrcaHud(backend *orcaBackend) *OrcaHud {
	return createOrcaHud(func(ctx context.Context, paneID string) (*int64, error) {
		foreground := backend.Foreground()
		if foreground == nil || *foreground == nil {
			return nil, nil
		}
		processes, err := (*foreground).Read(ctx, types.PlacedHandle(paneID))
		if err != nil {
			return nil, err
		}
		return processes.ShellPID, nil
	}, processidentity.LinuxTtyOf, func(tty string, frame string) error {
		return os.WriteFile(tty, []byte(frame), 0o600)
	})
}
