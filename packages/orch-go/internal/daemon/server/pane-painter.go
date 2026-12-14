package server

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type paneSink func(snapshot types.PaneStatusSnapshot)

// CreatePanePainter paints one agent's pane with its current state. Each sink suppresses an unchanged
// status line, so it is retained by agent and pane; an agent that moves gets a sink for its new pane.
func CreatePanePainter(ctx context.Context, backends *registry.Registry, directory types.OrchDir, db *store.Store) func(agentID string, snapshot types.PaneStatusSnapshot) error {
	var mu sync.Mutex
	sinks := make(map[string]paneSink)
	return func(agentID string, snapshot types.PaneStatusSnapshot) error {
		pane := paneHere(ctx, db, agentID)
		if pane == nil {
			return nil
		}
		sinkKey := agentID + " " + *pane
		mu.Lock()
		sink := sinks[sinkKey]
		if sink == nil {
			hud := backends.ActivePaneHud(ctx, presence.AgentRecords(func() *store.Store { return db }), &agentID)
			sink = hud.StatusReporter(pane)
			sinks[sinkKey] = sink
		}
		mu.Unlock()
		sink(snapshot)
		return nil
	}
}

// paneHere is the pane an agent sits in on this machine; an agent on another host has none here to paint.
func paneHere(ctx context.Context, db *store.Store, agentID string) *string {
	agent, err := processplace.HereAgentIfAny(ctx, db, agentID)
	if err != nil || agent == nil {
		return nil
	}
	pane, err := db.PaneOf(ctx, *agent)
	if err != nil || pane.Handle == nil {
		return nil
	}
	return pane.Handle
}
