package orca

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	oscAgentStatusPrefix = "\x1b]9999;"
	oscTerminator        = "\x07"
)

// OrcaHud is Orca's HUD provider.
type OrcaHud interface {
	backends.PaneHudProvider
	Notify(ctx context.Context, event types.BridgeNotifyEvent, display types.NotificationSettings)
	ReadLabels(ctx context.Context, apply func(orchd.PaneLabels)) <-chan bool
}

// OrcaHudDeps supplies machine operations used by the Orca pane HUD.
type OrcaHudDeps struct {
	ShellPIDOf func(context.Context, string) (*int64, error)
	TTYOf      func(int) *string
	WriteTTY   func(string, string) error
}

type orcaHud struct{ deps OrcaHudDeps }

var orcaState = map[orchd.AgentState]string{
	orchd.AgentStateWorking: "working",
	orchd.AgentStateWaiting: "waiting",
	orchd.AgentStateBlocked: "blocked",
	orchd.AgentStateAsking:  "waiting",
	orchd.AgentStateIdle:    "done",
	orchd.AgentStateDone:    "done",
	orchd.AgentStateError:   "done",
	orchd.AgentStateAborted: "done",
	orchd.AgentStateExited:  "done",
}

func paneHandle(ctx context.Context, db *store.Store, id *string) *string {
	return backends.ResolveHudPane(ctx, db, id, types.BackendIdOrca, nil)
}

func hudActive(ctx context.Context, db *store.Store, id *string) bool {
	return backends.IsHudPaneActive(ctx, db, id, types.BackendIdOrca, nil)
}

func frameFor(snapshot types.PaneStatusSnapshot) *string {
	if !agentstate.IsAgentState(snapshot.State) {
		return nil
	}
	state, ok := orcaState[orchd.AgentState(snapshot.State)]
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

func createPaneStatusReporterInternal(ctx context.Context, db *store.Store, deps OrcaHudDeps, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	var mu sync.Mutex
	var lastFrame *string
	var tty *string
	return func(snapshot types.PaneStatusSnapshot) {
		mu.Lock()
		defer mu.Unlock()
		pane := paneID
		current := paneHandle(ctx, db, id)
		if pane == nil || current == nil || *pane != *current {
			return
		}
		frame := frameFor(snapshot)
		if frame == nil || (lastFrame != nil && *frame == *lastFrame) {
			return
		}
		if tty == nil {
			shellPID, err := deps.ShellPIDOf(ctx, *pane)
			if err != nil || shellPID == nil {
				return
			}
			found := deps.TTYOf(int(*shellPID))
			if found == nil {
				return
			}
			tty = found
		}
		if err := deps.WriteTTY(*tty, *frame); err != nil {
			tty = nil
			return
		}
		lastFrame = frame
	}
}

// CreateOrcaHud builds the Orca HUD provider with its machine operations.
func CreateOrcaHud(deps OrcaHudDeps) OrcaHud {
	return &orcaHud{deps: deps}
}

func (h *orcaHud) PaneHandle(ctx context.Context, db *store.Store, id *string) *string {
	return paneHandle(ctx, db, id)
}

func (h *orcaHud) HudActive(ctx context.Context, db *store.Store, id *string) bool {
	return hudActive(ctx, db, id)
}

func (h *orcaHud) CreatePaneStatusReporter(ctx context.Context, db *store.Store, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	return createPaneStatusReporterInternal(ctx, db, h.deps, id, paneID)
}

// Notify is a no-op because Orca has no notification verb.
func (h *orcaHud) Notify(ctx context.Context, event types.BridgeNotifyEvent, display types.NotificationSettings) {
}

// ReadLabels reports false because Orca has no label-reading HUD operation.
func (h *orcaHud) ReadLabels(ctx context.Context, apply func(orchd.PaneLabels)) <-chan bool {
	result := make(chan bool, 1)
	result <- false
	close(result)
	return result
}

// defaultOrcaBackend is the process-wide Orca backend the HUD reads a pane's shell through.
var defaultOrcaBackend = DefaultOrcaBackend(os.Getenv)

// OrcaHudValue is Orca's configured HUD provider.
var OrcaHudValue OrcaHud = CreateOrcaHud(OrcaHudDeps{
	ShellPIDOf: func(ctx context.Context, paneID string) (*int64, error) {
		foreground := defaultOrcaBackend.Foreground()
		if foreground == nil || *foreground == nil {
			return nil, nil
		}
		processes, err := (*foreground).Read(ctx, types.PlacedHandle(paneID))
		if err != nil {
			return nil, err
		}
		return processes.ShellPID, nil
	},
	TTYOf: processidentity.LinuxTtyOf,
	WriteTTY: func(tty string, frame string) error {
		return os.WriteFile(tty, []byte(frame), 0o600)
	},
})
