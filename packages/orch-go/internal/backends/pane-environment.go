package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HerePane is the pane an agent sits in on this machine, read through the agent placed here; nil when
// the store holds no such agent or it runs on another host, which has no pane here.
func HerePane(ctx context.Context, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (*store.AgentPane, error) {
	place, err := processplace.PlaceAgentIfAny(ctx, s, id, linked)
	if err != nil || place == nil {
		return nil, err
	}
	here := processplace.HereOrNull(place)
	if here == nil {
		return nil, nil
	}
	pane, err := s.PaneOf(ctx, *here)
	if err != nil {
		return nil, err
	}
	return &pane, nil
}

// HerePanes is the pane of every agent among ids that runs here, by id. An agent on another host
// has no pane here and is absent, as is an id the store does not hold.
func HerePanes(ctx context.Context, s *store.Store, ids []string) (map[string]store.AgentPane, error) {
	here, err := processplace.HereAgents(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	panes := make(map[string]store.AgentPane, len(here))
	for _, agent := range here {
		pane, err := s.PaneOf(ctx, agent)
		if err != nil {
			return nil, err
		}
		panes[string(agent.ID)] = pane
	}
	return panes, nil
}

// ResolvePaneHandle is the handle of the pane an agent sits in on this machine, under backendID.
// An agent on another host has no pane here.
func ResolvePaneHandle(ctx context.Context, s *store.Store, id *string, backendID types.BackendId, linked map[orchd.HostId]store.LinkedHost) *string {
	if id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	pane, err := HerePane(ctx, s, *id, linked)
	if err != nil || pane == nil || pane.Plexer == nil || *pane.Plexer != string(backendID) {
		return nil
	}
	return pane.Handle
}

// HasPaneHandle reports whether ResolvePaneHandle finds a pane handle.
func HasPaneHandle(ctx context.Context, s *store.Store, id *string, backendID types.BackendId, linked map[orchd.HostId]store.LinkedHost) bool {
	return ResolvePaneHandle(ctx, s, id, backendID, linked) != nil
}
