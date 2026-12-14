package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"time"

	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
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
	found, err := dispatch.ResolveTargetAdapter(ctx, db, state.Presence, state.PackageRoot(), types.AgentId(request.Key))
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, nil
	}
	adapter := *found
	// A harness that names no read-only tools leaves its ReadOnly role at the zero value.
	if reflect.ValueOf(adapter.ReadOnly).IsZero() {
		return nil, nil
	}
	gate := policy.ReadOnlyGate(request.Env, request.Cwd, adapter.ReadOnly.Tools)
	if gate == nil {
		return nil, nil
	}
	input, err := json.Marshal(request.Input)
	if err != nil {
		return nil, err
	}
	return policy.ReadOnlyRefusal(*gate, request.Tool, input), nil
}

// refusalRuling refuses the call with its reason.
func refusalRuling(reason string) (wire.ToolGateResult, error) {
	return orchd.NewToolGateResultRefuse(orchd.ToolGateResultRefuse{Reason: reason, Ruling: orchd.Refuse})
}

// runRuling lets the call run as it is.
func runRuling(ruling orchd.ToolGateResultRunRuling) (wire.ToolGateResult, error) {
	return orchd.NewToolGateResultRun(orchd.ToolGateResultRun{Ruling: ruling})
}

// deniedRuling is `denied_commands`: a whole command no agent of a covered role runs, with no
// grant.
func deniedRuling(ctx context.Context, db *store.Store, settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	denied := settings.DeniedCommands
	covered, err := CoversAgent(ctx, db, denied.AppliesTo, types.AgentId(call.request.Key))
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
	ruling, err := orchd.NewToolGateResultLock(orchd.ToolGateResultLock{Command: *command, LockWaitMs: float64(settings.Timeouts.LockWaitMS), Ruling: orchd.Lock})
	if err != nil {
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
		return runRuling(orchd.ToolGateResultRunRulingRun)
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
	return runRuling(orchd.ToolGateResultRunRulingRun)
}
