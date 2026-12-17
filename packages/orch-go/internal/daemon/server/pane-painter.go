package server

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type paneSink func(snapshot types.PaneStatusSnapshot)

// CreatePanePainter paints one agent's pane with its current state. Each sink suppresses an unchanged
// status line, so it is retained by agent and pane; an agent that moves gets a sink for its new pane.
func CreatePanePainter(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book) func(agentID types.AgentId, snapshot types.PaneStatusSnapshot) error {
	var mu sync.Mutex
	sinks := make(map[string]paneSink)
	return func(agentID types.AgentId, snapshot types.PaneStatusSnapshot) error {
		pane := paneHere(ctx, thisHost, db, agentID)
		if !pane.Set {
			return nil
		}
		sinkKey := string(agentID) + " " + pane.Value
		mu.Lock()
		sink := sinks[sinkKey]
		if sink == nil {
			hud := backends.ActivePaneHud(ctx, book.Records(), (*string)(&agentID))
			sink = hud.StatusReporter(pane)
			sinks[sinkKey] = sink
		}
		mu.Unlock()
		sink(snapshot)
		return nil
	}
}

// paneHere is the pane an agent sits in on this machine; an agent on another host has none here to paint.
func paneHere(ctx context.Context, thisHost hosts.Here, db *store.Store, agentID types.AgentId) orchd.Optional[string] {
	agent, err := processplace.HereAgentIfAny(ctx, thisHost, db, string(agentID))
	if err != nil || agent == nil {
		return orchd.Optional[string]{}
	}
	pane, err := db.PaneOf(ctx, *agent)
	if err != nil {
		return orchd.Optional[string]{}
	}
	return pane.Handle
}
