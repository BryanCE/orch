package processplace

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// HerePane is the pane an agent sits in on this machine, read through the agent placed here; nil when
// the store holds no such agent or it runs on another host, which has no pane here.
func HerePane(ctx context.Context, thisHost hosts.Here, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (*store.AgentPane, error) {
	place, err := PlaceAgentIfAny(ctx, thisHost, s, id, linked)
	if err != nil || place == nil {
		return nil, err
	}
	here := HereOrNull(place)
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
func HerePanes(ctx context.Context, thisHost hosts.Here, s *store.Store, ids []string) (map[string]store.AgentPane, error) {
	here, err := HereAgents(ctx, thisHost, s, ids)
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
