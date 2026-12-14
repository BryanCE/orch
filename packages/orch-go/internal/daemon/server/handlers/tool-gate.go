package handlers

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// shellCall is a shell call: its command line, and the agent that makes it.
type shellCall struct {
	command string
	request wire.ToolGateParams
}

// readOnlyReason is why a read-only agent may not make this call, or nil when it may. A harness
// that names no read-only tools launches no read-only agent.
func readOnlyReason(ctx context.Context, state *server.DaemonState, request wire.ToolGateParams) (*string, error) {
	db := state.Store.Get()
	view, err := db.AgentView(ctx, request.Key)
	if err != nil {
		return nil, err
	}
	if view == nil || view.HarnessId == "" {
		return nil, nil
	}
	adapter, err := adapters.ResolveAdapter(view.HarnessId, state.PackageRoot(), db)
	if err != nil {
		return nil, err
	}
	// A harness that names no read-only tools leaves its ReadOnly role at the zero value.
	if reflect.ValueOf(adapter.ReadOnly).IsZero() {
		return nil, nil
	}
	gate := policy.ReadOnlyGate(request.Env, request.Cwd, adapter.ReadOnly.Tools)
	if gate == nil {
		return nil, nil
	}
	return policy.ReadOnlyRefusal(*gate, request.Tool, request.Input), nil
}

// refusalRuling refuses the call with its reason.
func refusalRuling(reason string) (wire.ToolGateResult, error) {
	var ruling wire.ToolGateResult
	err := ruling.FromToolGateResult1(orchd.ToolGateResultRefuse{Reason: reason, Ruling: orchd.Refuse})
	return ruling, err
}

// runRuling lets the call run as it is.
func runRuling() (wire.ToolGateResult, error) {
	var ruling wire.ToolGateResult
	err := ruling.FromToolGateResult0(orchd.ToolGateResultRun{Ruling: orchd.ToolGateResult0RulingRun})
	return ruling, err
}

// deniedRuling is `denied_commands`: a whole command no agent of a covered role runs, with no
// grant.
func deniedRuling(ctx context.Context, db *store.Store, settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	denied := settings.DeniedCommands
	covered, err := CoversAgent(ctx, db, denied.AppliesTo, call.request.Key)
	if err != nil {
		return nil, err
	}
	if !covered {
		return nil, nil
	}
	pattern := policy.WholeCommandMatch(call.command, denied.Commands)
	if pattern == nil {
		return nil, nil
	}
	ruling, err := refusalRuling(fmt.Sprintf(`"%s" is in denied_commands and no agent of your kind may run it. The command did not run. Run it over only the files you changed, or leave it to the human.`, *pattern))
	if err != nil {
		return nil, err
	}
	return &ruling, nil
}

// gatedRuling is `gated_commands`: a command that runs once per grant the human approved for
// exactly it, here.
func gatedRuling(ctx context.Context, state *server.DaemonState, settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	if len(policy.MatchedPatterns(call.command, settings.GatedCommands)) == 0 {
		return nil, nil
	}
	key := call.request.Key
	now := func() float64 { return float64(time.Now().UnixMilli()) }
	guard, err := registry.GuardFor(ctx, state.Directory, state.Store.Get(), settings.Grants, key, now, os.Getenv, os.Environ(), state.PackageRoot(), runtime.GOOS, runtime.GOARCH, run.Exec)
	if err != nil {
		return nil, err
	}
	action := types.GrantAction{Kind: "command.run", Params: map[string]string{"command": call.command, "cwd": call.request.Cwd}}
	spent, err := guard.Spend(ctx, action, &key)
	if err != nil {
		return nil, err
	}
	if spent {
		return nil, nil
	}
	asked, err := guard.Request(ctx, action, &key, true)
	if err != nil {
		return nil, err
	}
	ruling, err := refusalRuling(fmt.Sprintf("this command is in gated_commands and needs the human's approval. Ask the human to run: orch grant %s\nThen run the exact same command again.", asked.Id))
	if err != nil {
		return nil, err
	}
	return &ruling, nil
}

// lockedRuling is `locked_commands`: a command that runs under `orch lock`, so no two holders run
// it at once.
func lockedRuling(settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	if len(settings.LockedCommands.Commands) == 0 {
		return nil, nil
	}
	command, err := policy.LockedCommandLine(call.command, settings.LockedCommands.Commands)
	if err != nil {
		return nil, err
	}
	if command == nil {
		return nil, nil
	}
	var ruling wire.ToolGateResult
	if err := ruling.FromToolGateResult2(orchd.ToolGateResultLock{Command: *command, LockWaitMs: float64(settings.Timeouts.LockWaitMS), Ruling: orchd.Lock}); err != nil {
		return nil, err
	}
	return &ruling, nil
}

// GateToolCall refuses the call, runs it under `orch lock`, or lets it run as it is. `settings` are
// the agent's project's.
func GateToolCall(ctx context.Context, state *server.DaemonState, settings types.OrchSettings, request wire.ToolGateParams) (wire.ToolGateResult, error) {
	db := state.Store.Get()
	view, err := db.AgentView(ctx, request.Key)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if view == nil {
		return refusalRuling(fmt.Sprintf("agent %s does not exist", request.Key))
	}
	reason, err := readOnlyReason(ctx, state, request)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if reason != nil {
		return refusalRuling(*reason)
	}
	if request.Command == nil || len(policy.MatchedPatterns(*request.Command, policy.GatedPatterns(settings))) == 0 {
		return runRuling()
	}
	call := shellCall{command: *request.Command, request: request}
	denied, err := deniedRuling(ctx, db, settings, call)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if denied != nil {
		return *denied, nil
	}
	gated, err := gatedRuling(ctx, state, settings, call)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if gated != nil {
		return *gated, nil
	}
	locked, err := lockedRuling(settings, call)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if locked != nil {
		return *locked, nil
	}
	return runRuling()
}
