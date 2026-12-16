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
	shellPIDOf func(context.Context, types.PlacedHandle) (orchd.Optional[int64], error)
	ttyOf      func(int) orchd.Optional[string]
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

func frameFor(snapshot types.PaneStatusSnapshot) orchd.Optional[string] {
	if !orchd.AgentState(snapshot.State).Valid() {
		return orchd.Optional[string]{}
	}
	state, ok := orcaStateOf(orchd.AgentState(snapshot.State))
	if !ok {
		return orchd.Optional[string]{}
	}
	body, err := json.Marshal(struct {
		State  string `json:"state"`
		Prompt string `json:"prompt"`
	}{State: state, Prompt: snapshot.Task})
	if err != nil {
		return orchd.Optional[string]{}
	}
	frame := oscAgentStatusPrefix + string(body) + oscTerminator
	return orchd.Some(frame)
}

func createPaneStatusReporterInternal(ctx context.Context, records *types.AgentRecords, shellPIDOf func(context.Context, types.PlacedHandle) (orchd.Optional[int64], error), ttyOf func(int) orchd.Optional[string], writeTTY func(string, string) error, id *string, paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
	var mu sync.Mutex
	var lastFrame orchd.Optional[string]
	var tty orchd.Optional[string]
	return func(snapshot types.PaneStatusSnapshot) {
		mu.Lock()
		defer mu.Unlock()
		pane := paneID
		if !pane.Set || backends.ResolvePaneHandle(ctx, records, id, types.BackendIdOrca) != pane {
			return
		}
		frame := frameFor(snapshot)
		if !frame.Set || frame == lastFrame {
			return
		}
		if !tty.Set {
			shellPID, err := shellPIDOf(ctx, types.PlacedHandle(pane.Value))
			if err != nil || !shellPID.Set {
				return
			}
			found := ttyOf(int(shellPID.Value))
			if !found.Set {
				return
			}
			tty = found
		}
		if err := writeTTY(tty.Value, frame.Value); err != nil {
			tty = orchd.Optional[string]{}
			return
		}
		lastFrame = frame
	}
}

// createOrcaHud builds the Orca HUD provider with its machine operations.
func createOrcaHud(shellPIDOf func(context.Context, types.PlacedHandle) (orchd.Optional[int64], error), ttyOf func(int) orchd.Optional[string], writeTTY func(string, string) error) *OrcaHud {
	return &OrcaHud{HudPaneRoleSet: backends.HudPaneRoles(types.BackendIdOrca), shellPIDOf: shellPIDOf, ttyOf: ttyOf, writeTTY: writeTTY}
}

func (h *OrcaHud) CreatePaneStatusReporter(ctx context.Context, records *types.AgentRecords, id *string, paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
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
	return createOrcaHud(func(ctx context.Context, paneID types.PlacedHandle) (orchd.Optional[int64], error) {
		foreground := backend.Roles().Foreground
		if foreground == nil || *foreground == nil {
			return orchd.Optional[int64]{}, nil
		}
		processes, err := (*foreground).Read(ctx, paneID)
		if err != nil {
			return orchd.Optional[int64]{}, err
		}
		return processes.ShellPID, nil
	}, processidentity.LinuxTtyOf, func(tty string, frame string) error {
		return os.WriteFile(tty, []byte(frame), 0o600)
	})
}
