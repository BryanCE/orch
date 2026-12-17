// Adopting an agent orch did not spawn: one found in a pane on this machine. orchd reads the
// process its pane runs, which is the one liveness source for the row it records.
package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AdoptPaneAgent is `adopt-agent`: it records the agent with the process its pane runs. An agent in a
// pane orch cannot read has no process orch can watch, and a row for it would read as dead at once.
func AdoptPaneAgent(ctx context.Context, state *server.DaemonState, params wire.AdoptAgentParams) (wire.AdoptAgentResult, error) {
	registered, found := state.Backends.GetBackend(types.BackendId(params.BackendId))
	if !found {
		return wire.AdoptAgentResult{}, fmt.Errorf("cannot adopt %s: it sits in no pane orch can read, so orch cannot watch it. Spawn it with orch instead.", params.Name)
	}
	backend, err := registry.AgentBackend(ctx, registered)
	if err != nil {
		return wire.AdoptAgentResult{}, err
	}
	running, err := backend.Process().Running(ctx, types.PlacedHandle(params.Handle))
	if err != nil {
		return wire.AdoptAgentResult{}, err
	}
	process, err := processidentity.HostedHere(state.Here, running.Pid, running.StartToken)
	if err != nil {
		return wire.AdoptAgentResult{}, err
	}
	backendID := params.BackendId
	handle := params.Handle
	input := types.SpawnRegistration{
		Form:      types.FormId(params.Form),
		Key:       params.Key,
		HarnessID: types.AdapterId(params.HarnessId),
		BackendID: orchd.Some(backendID),
		Handle:    orchd.Some(handle),
		Cwd:       params.Cwd,
		Name:      params.Name,
		Model:     params.Model,
		Spawner:   params.Spawner,
		// orch did not launch it, so it reports its own project.
		Space: params.Space,
		Owner: params.Owner,
		// orch did not place this agent, so it claims no place for it: the handle is the address the
		// environment already had.
		Placed: false,
		// The pane is on this machine, so its process runs on this host.
		Process: process,
	}
	if params.Thinking != "" {
		thinking := types.ThinkingLevel(params.Thinking)
		input.Thinking = orchd.Some(thinking)
	}
	input.Worktree = params.Worktree
	input.Now = orchd.Some(types.Millis(state.Clock()))
	if _, err := registration.RegisterSpawnedAgent(ctx, state.Here, state.Store.Get(), input); err != nil {
		return wire.AdoptAgentResult{}, err
	}
	state.Waits.Agent.Changed(params.Key)
	return wire.AdoptAgentResult{Ok: true}, nil
}
