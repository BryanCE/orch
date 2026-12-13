// Running another command in an agent's terminal, in place of the program there: a restart does
// it to relaunch the harness, and a terminal program attached to a session orchd holds is
// relaunched on a fresh session this way when the agent is reset.
package server

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// InputPane is the pane an agent sits in, when its environment takes typed input.
type InputPane struct {
	Backend types.Backend[types.PlacedHandle]
	Input   types.AgentInputRole[types.PlacedHandle]
	Handle  types.PlacedHandle
}

// InputPaneOf is the pane an agent sits in, or nil when its environment takes no typed input.
func InputPaneOf(ctx context.Context, state *DaemonState, agent types.HereAgent) (*InputPane, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, state.Store.Get(), agent)
	if err != nil || route == nil {
		return nil, err
	}
	input := route.Backend.AgentInput()
	if input == nil || *input == nil {
		return nil, nil
	}
	return &InputPane{Backend: route.Backend, Input: *input, Handle: route.Handle}, nil
}

// PollReady polls until probe holds, for as long as a reset waits on an agent. It reports whether
// the probe held in the end.
func PollReady(state *DaemonState, label string, probe func() (bool, error)) (bool, error) {
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return false, err
	}
	readyMs := settings.Timeouts.ResetReadyMS
	pollMs := settings.Timeouts.ResetPollMS
	policy := types.RetryPolicy{Attempts: int64(math.Ceil(float64(readyMs) / float64(pollMs))), DelayMs: pollMs, Backoff: 1}
	return retry.RetryingAsync(label, probe, policy, retry.Options[bool]{RetryOnResult: func(held bool) bool { return !held }})
}

// ClearPrompt clears whatever is typed at the agent's prompt before typing a command of orch's.
func ClearPrompt(ctx context.Context, state *DaemonState, pane InputPane) error {
	if err := pane.Input.SendKeys(ctx, pane.Handle, []string{"Escape"}); err != nil {
		return err
	}
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return err
	}
	util.Sleep(float64(settings.Timeouts.AbortGapMS))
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
	_, err := presence.WhileSwappingProcess(ctx, db, string(agent.ID), func() (struct{}, error) {
		launched, err := place.Role.Relaunch(ctx, place.Handle, argv, opts)
		if err != nil {
			return struct{}{}, err
		}
		now := time.Now().UnixMilli()
		if err := db.RecordProcess(ctx, agent, now, launched.Process.ProcessInstance); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, db.SetHandle(ctx, agent, now, string(launched.Handle))
	})
	return err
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
	placed, ok := handle.(types.PlacedHandle)
	if !ok {
		return types.ForegroundProcesses{}, fmt.Errorf("handle %v is not a placed handle", handle)
	}
	return foreground.role.Read(ctx, placed)
}

// Foreground is the backend's foreground role, or nil when it has none.
func (source foregroundSource) Foreground() types.ForegroundRole[types.BackendHandle] {
	role := source.backend.Foreground()
	if role == nil || *role == nil {
		return nil
	}
	return placedForeground{role: *role}
}

// shellForeground is what runs in a pane now, as the shell-prompt ruling reads it.
func shellForeground(foreground types.ForegroundProcesses) shared.ForegroundProcesses {
	toInt := func(pid *int64) *int {
		if pid == nil {
			return nil
		}
		value := int(*pid)
		return &value
	}
	return shared.ForegroundProcesses{ShellPID: toInt(foreground.ShellPID), ForegroundPID: toInt(foreground.ForegroundPID), Processes: foreground.Processes}
}

// QuitToShell types `quitText` at the pane's prompt and waits until its shell prompt shows. False when
// the program does not quit within the reset wait.
func QuitToShell(ctx context.Context, state *DaemonState, pane InputPane, quitText string) (bool, error) {
	if err := ClearPrompt(ctx, state, pane); err != nil {
		return false, err
	}
	if err := pane.Input.Submit(ctx, pane.Handle, quitText); err != nil {
		return false, err
	}
	return PollReady(state, "await shell prompt", func() (bool, error) {
		foreground, err := backends.ForegroundOf(ctx, foregroundSource{backend: pane.Backend}, pane.Handle)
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
	route, err := dispatch.ResolveTargetRoute(ctx, state.Store.Get(), agent)
	if err != nil {
		return err
	}
	if route != nil {
		if relaunching := route.Backend.Relaunching(); relaunching != nil && *relaunching != nil {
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
