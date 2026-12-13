package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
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
func readOnlyReason(ctx context.Context, db *store.Store, request wire.ToolGateParams) (*string, error) {
	view, err := db.AgentView(ctx, request.Key)
	if err != nil {
		return nil, err
	}
	if view == nil || view.HarnessID == "" {
		return nil, nil
	}
	adapter, err := adapters.ResolveAdapter(view.HarnessID)
	if err != nil {
		return nil, err
	}
	if adapter.ReadOnly == nil {
		return nil, nil
	}
	gate := policy.ReadOnlyGate(request.Env, request.Cwd, adapter.ReadOnly.Tools)
	if gate == nil {
		return nil, nil
	}
	return policy.ReadOnlyRefusal(*gate, request.Tool, request.Input), nil
}

func refusal(reason string) wire.ToolGateResult {
	return wire.ToolGateResult{Ruling: "refuse", Reason: &reason}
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
	ruling := refusal(fmt.Sprintf(`"%s" is in denied_commands and no agent of your kind may run it. The command did not run. Run it over only the files you changed, or leave it to the human.`, *pattern))
	return &ruling, nil
}

// gatedRuling is `gated_commands`: a command that runs once per grant the human approved for
// exactly it, here.
func gatedRuling(ctx context.Context, directory types.OrchDir, settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	if len(policy.MatchedPatterns(call.command, settings.GatedCommands)) == 0 {
		return nil, nil
	}
	guard, err := registry.GuardFor(ctx, directory, settings.Grants, call.request.Key)
	if err != nil {
		return nil, err
	}
	action := types.GrantAction{Kind: "command.run", Params: map[string]string{"command": call.command, "cwd": call.request.Cwd}}
	key := call.request.Key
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
	ruling := refusal(fmt.Sprintf("this command is in gated_commands and needs the human's approval. Ask the human to run: orch grant %s\nThen run the exact same command again.", asked.ID))
	return &ruling, nil
}

// lockedRuling is `locked_commands`: a command that runs under `orch lock`, so no two holders run
// it at once.
func lockedRuling(settings types.OrchSettings, call shellCall) (*wire.ToolGateResult, error) {
	command, err := policy.LockedCommandLine(call.command, settings.LockedCommands.Commands)
	if err != nil {
		return nil, err
	}
	if command == nil {
		return nil, nil
	}
	lockWaitMs := settings.Timeouts.LockWaitMs
	return &wire.ToolGateResult{Ruling: "lock", Command: command, LockWaitMs: &lockWaitMs}, nil
}

// GateToolCall refuses the call, runs it under `orch lock`, or lets it run as it is. `settings` are
// the agent's project's.
func GateToolCall(ctx context.Context, directory types.OrchDir, db *store.Store, settings types.OrchSettings, request wire.ToolGateParams) (wire.ToolGateResult, error) {
	view, err := db.AgentView(ctx, request.Key)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if view == nil {
		return refusal(fmt.Sprintf("agent %s does not exist", request.Key)), nil
	}
	reason, err := readOnlyReason(ctx, db, request)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if reason != nil {
		return refusal(*reason), nil
	}
	if request.Command == nil || len(policy.MatchedPatterns(*request.Command, policy.GatedPatterns(settings))) == 0 {
		return wire.ToolGateResult{Ruling: "run"}, nil
	}
	call := shellCall{command: *request.Command, request: request}
	denied, err := deniedRuling(ctx, db, settings, call)
	if err != nil {
		return wire.ToolGateResult{}, err
	}
	if denied != nil {
		return *denied, nil
	}
	gated, err := gatedRuling(ctx, directory, settings, call)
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
	return wire.ToolGateResult{Ruling: "run"}, nil
}
