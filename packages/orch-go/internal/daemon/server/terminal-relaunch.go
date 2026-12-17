// Running another command in an agent's terminal, in place of the program there: a restart does
// it to relaunch the harness, and a terminal program attached to a session orchd holds is
// relaunched on a fresh session this way when the agent is reset.
package server

import (
	"context"
	"fmt"
	"math"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// inputPane is the pane an agent sits in, when its environment takes typed input.
type inputPane struct {
	backend types.Backend[types.PlacedHandle]
	Input   types.AgentInputRole[types.PlacedHandle]
	Handle  types.PlacedHandle
}

// InputPaneOf is the pane an agent sits in, or nil when its environment takes no typed input.
func InputPaneOf(ctx context.Context, state *DaemonState, agent types.HereAgent) (*inputPane, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, state.Backends, state.Store.Get(), agent)
	if err != nil || route == nil {
		return nil, err
	}
	input := route.Backend.Roles().AgentInput
	if input == nil || *input == nil {
		return nil, nil
	}
	return &inputPane{backend: route.Backend, Input: *input, Handle: route.Handle}, nil
}

// pollReady polls until probe holds, for as long as a reset waits on an agent. It reports whether
// the probe held in the end.
func pollReady(ctx context.Context, state *DaemonState, label string, probe func() (bool, error)) (bool, error) {
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return false, err
	}
	readyMs := settings.Timeouts.ResetReadyMS
	pollMs := settings.Timeouts.ResetPollMS
	policy := types.RetryPolicy{Attempts: int64(math.Ceil(float64(readyMs) / float64(pollMs))), DelayMs: pollMs, Backoff: 1, Retryable: retry.EachError}
	return retry.RetryingSync(ctx, label, probe, retry.NewPolicy(policy), retry.Options[bool]{RetryOnResult: func(held bool) bool { return !held }})
}

// ClearPrompt clears whatever is typed at the agent's prompt before typing a command of orch's.
func ClearPrompt(ctx context.Context, state *DaemonState, pane inputPane) error {
	if err := pane.Input.SendKeys(ctx, pane.Handle, []string{"Escape"}); err != nil {
		return err
	}
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return err
	}
	if err := shared.SleepWithin(ctx, int64(settings.Timeouts.AbortGapMS)); err != nil {
		return err
	}
	return nil
}

// RelaunchTarget is the place a program is relaunched in: its environment's relaunch role and its handle.
type RelaunchTarget struct {
	Role   types.RelaunchRole[types.PlacedHandle]
	Handle types.PlacedHandle
}

// RelaunchPlace has the place's environment end its program and run `argv` in a fresh place for the same
// agent, and records the new process and handle. The fresh place starts with the env `opts` builds.
func RelaunchPlace(ctx context.Context, state *DaemonState, agent types.HereAgent, place RelaunchTarget, argv []string, opts types.BackendSpawnOpts) error {
	db := state.Store.Get()
	return state.Presence.WhileSwappingProcess(ctx, agent.ID, func() error {
		launched, err := place.Role.Relaunch(ctx, place.Handle, argv, opts)
		if err != nil {
			return err
		}
		now := state.Clock().UnixMilli()
		if err := db.RecordProcess(ctx, agent, now, launched.Process.ProcessInstance); err != nil {
			return err
		}
		return db.SetHandle(ctx, agent, now, string(launched.Handle))
	})
}

// foregroundSource is a typed backend as `backends.ForegroundOf` reads it: its foreground role by value.
type foregroundSource struct {
	backend types.Backend[types.PlacedHandle]
}

// placedForeground reads a placed backend's foreground role for a handle given as the general handle.
type placedForeground struct {
	role types.ForegroundRole[types.PlacedHandle]
}

// Read reads what runs in the place the handle names.
func (foreground placedForeground) Read(ctx context.Context, handle types.BackendHandle) (types.ForegroundProcesses, error) {
	switch held := handle.(type) {
	case types.PlacedHandle:
		return foreground.role.Read(ctx, held)
	case types.HeadlessHandle:
	}
	return types.ForegroundProcesses{}, fmt.Errorf("handle %v is not a placed handle", handle)
}

// Foreground is the backend's foreground role, or nil when it has none.
func (source foregroundSource) Foreground() types.ForegroundRole[types.BackendHandle] {
	role := source.backend.Roles().Foreground
	if role == nil || *role == nil {
		return nil
	}
	return placedForeground{role: *role}
}

// shellForeground is what runs in a pane now, as the shell-prompt ruling reads it.
func shellForeground(foreground types.ForegroundProcesses) shared.ForegroundProcesses {
	toInt := func(pid orchd.Optional[int64]) orchd.Optional[int] {
		return orchd.Maybe(int(pid.Value), pid.Set)
	}
	return shared.ForegroundProcesses{ShellPID: toInt(foreground.ShellPID), ForegroundPID: toInt(foreground.ForegroundPID), Processes: foreground.Processes}
}

// QuitToShell types `quitText` at the pane's prompt and waits until its shell prompt shows. False when
// the program does not quit within the reset wait.
func QuitToShell(ctx context.Context, state *DaemonState, pane inputPane, quitText string) (bool, error) {
	if err := ClearPrompt(ctx, state, pane); err != nil {
		return false, err
	}
	if err := pane.Input.Submit(ctx, pane.Handle, quitText); err != nil {
		return false, err
	}
	return pollReady(ctx, state, "await shell prompt", func() (bool, error) {
		foreground, err := backends.ForegroundOf(ctx, foregroundSource{backend: pane.backend}, pane.Handle)
		if err != nil {
			return false, err
		}
		return shared.AtShellPrompt(shellForeground(foreground)), nil
	})
}

// RelaunchTerminal runs `argv` in the agent's terminal in place of the program there, and records the process.
// A place whose program is the harness itself is relaunched by its environment. A pane that
// takes typed input is sent `quitText`, waited on until its shell prompt shows, and sent the
// command. Fails when the terminal does neither, or the program does not quit.
// A pane's shell keeps its own env here; a restart's pane fallback sets it on the line.
func RelaunchTerminal(ctx context.Context, state *DaemonState, agent types.HereAgent, quitText string, argv []string, opts types.BackendSpawnOpts) error {
	route, err := dispatch.ResolveTargetRoute(ctx, state.Backends, state.Store.Get(), agent)
	if err != nil {
		return err
	}
	if route != nil {
		if relaunching := route.Backend.Roles().Relaunching; relaunching != nil && *relaunching != nil {
			return RelaunchPlace(ctx, state, agent, RelaunchTarget{Role: *relaunching, Handle: route.Handle}, argv, opts)
		}
	}
	pane, err := InputPaneOf(ctx, state, agent)
	if err != nil {
		return err
	}
	if pane == nil {
		return fmt.Errorf("cannot relaunch %s: its environment takes no input", agent.ID)
	}
	quit, err := QuitToShell(ctx, state, *pane, quitText)
	if err != nil {
		return err
	}
	if !quit {
		return fmt.Errorf("%s did not exit after %s", agent.ID, quitText)
	}
	return pane.Input.Submit(ctx, pane.Handle, session.ShellCommand(pane.Input.Shell(), argv))
}
