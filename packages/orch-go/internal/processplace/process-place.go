// Package processplace says where a recorded process and an agent run, decided once, from the store.
package processplace

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlaceProcess says where a recorded process runs, from here: a local process the OS here answers for, a
// process on a linked host that only its link may be asked about, or a process on a host orch has no way
// to reach. linked is the linked hosts, read once by a caller that places many processes.
func PlaceProcess(thisHost hosts.Here, process orchd.HostedProcess, linked map[orchd.HostId]store.LinkedHost) (types.ProcessPlace, error) {
	local, err := processidentity.LocalProcessOf(thisHost, process)
	if err != nil {
		return nil, err
	}
	if local != nil {
		return types.LocalProcessPlace{Process: *local}, nil
	}
	if host, ok := linked[process.Host]; ok {
		return types.LinkedProcessPlace{Host: linkedHostOf(host), Process: process}, nil
	}
	return types.UnreachableProcessPlace{Process: process}, nil
}

// linkedHostOf is a linked host as a placement names it.
func linkedHostOf(host store.LinkedHost) types.LinkedHost {
	return types.LinkedHost{ID: orchd.HostId(host.ID), Name: host.Name}
}

// PlaceLocation places an agent from its open host row: here on this orchd's own host, on a linked host, or on a
// host this orchd cannot reach. linked is the linked hosts, read once by a caller that places many agents.
func PlaceLocation(thisHost hosts.Here, id string, location types.AgentLocation, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	agentID, err := shared.AgentIdFromRow(id)
	if err != nil {
		return nil, err
	}
	self, err := thisHost.Identity()
	if err != nil {
		return nil, err
	}
	if location.Host == self.Id {
		return types.HereAgentPlace{Agent: types.HereAgent{ID: types.AgentId(agentID), Host: location.Host}}, nil
	}
	host, ok := linked[location.Host]
	if !ok {
		return types.UnreachableAgentPlace{Agent: types.AgentId(agentID), Host: location.Host}, nil
	}
	return types.LinkedAgentPlace{Agent: types.AgentId(agentID), Host: linkedHostOf(host)}, nil
}

// HostOfPlace is the host an agent runs on, from any place.
func HostOfPlace(place types.AgentPlace) (orchd.HostId, error) {
	switch p := place.(type) {
	case types.HereAgentPlace:
		return p.Agent.Host, nil
	case types.LinkedAgentPlace:
		return orchd.HostId(p.Host.ID), nil
	case types.UnreachableAgentPlace:
		return p.Host, nil
	}
	return "", fmt.Errorf("unknown agent place %v", place)
}

// HereOrNull is the agent, when it runs here; nil when it runs on another host.
func HereOrNull(place types.AgentPlace) *types.HereAgent {
	switch here := place.(type) {
	case types.HereAgentPlace:
		agent := here.Agent
		return &agent
	default:
		return nil
	}
}

// PlaceAgent places an agent, from its open host row. Total for every agent the store holds; an unknown id is an
// error.
func PlaceAgent(ctx context.Context, thisHost hosts.Here, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	location, err := s.AgentHost(ctx, types.AgentId(id))
	if err != nil {
		return nil, err
	}
	return PlaceLocation(thisHost, id, location, linked)
}

// PlaceHere returns the agent that must run here, for code that only ever acts on its own agents: a spawn this
// orchd just recorded, a process it holds. One on another host is refused by name.
func PlaceHere(ctx context.Context, thisHost hosts.Here, s *store.Store, id string) (types.HereAgent, error) {
	var here types.HereAgent
	err := s.Atomically(ctx, func(ctx context.Context) error {
		var err error
		here, err = placeHere(ctx, thisHost, s, id)
		return err
	})
	return here, err
}

// placeHere reads the agent's place through reader, so a caller inside a unit of work that just wrote the agent
// places it before the work commits.
func placeHere(ctx context.Context, thisHost hosts.Here, reader *store.Store, id string) (types.HereAgent, error) {
	linked, err := reader.LinkedHosts(ctx)
	if err != nil {
		return types.HereAgent{}, err
	}
	location, err := reader.AgentHost(ctx, types.AgentId(id))
	if err != nil {
		return types.HereAgent{}, err
	}
	place, err := PlaceLocation(thisHost, id, location, linked)
	if err != nil {
		return types.HereAgent{}, err
	}
	if here := HereOrNull(place); here != nil {
		return *here, nil
	}
	host, err := HostOfPlace(place)
	if err != nil {
		return types.HereAgent{}, err
	}
	name := string(host)
	row, err := reader.HostByID(ctx, host)
	if err != nil {
		return types.HereAgent{}, err
	}
	if row != nil {
		name = row.Name
	}
	return types.HereAgent{}, fmt.Errorf("%s runs on host %s, not on this one; only that host's orchd acts on it", id, name)
}

// PlaceAgentIfAny places an agent, or returns nil when the store holds no agent with this id.
func PlaceAgentIfAny(ctx context.Context, thisHost hosts.Here, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	location, err := s.AgentLocation(ctx, types.AgentId(id))
	if err != nil {
		return nil, err
	}
	if location == nil {
		row, err := s.AgentByID(ctx, types.AgentId(id))
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, nil
		}
		return PlaceAgent(ctx, thisHost, s, id, linked)
	}
	return PlaceLocation(thisHost, id, *location, linked)
}

// HereAgentIfAny is the agent with this id, when the store holds it and it runs here; nil otherwise.
func HereAgentIfAny(ctx context.Context, thisHost hosts.Here, s *store.Store, id string) (*types.HereAgent, error) {
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	place, err := PlaceAgentIfAny(ctx, thisHost, s, id, linked)
	if err != nil || place == nil {
		return nil, err
	}
	return HereOrNull(place), nil
}

// HereAgents places every agent among ids that runs here, in one read of the open host rows. An agent on
// another host, and an id the store does not hold, is left out.
func HereAgents(ctx context.Context, thisHost hosts.Here, s *store.Store, ids []string) ([]types.HereAgent, error) {
	locations, err := s.AgentLocations(ctx)
	if err != nil {
		return nil, err
	}
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	here := []types.HereAgent{}
	for _, id := range ids {
		location, ok := locations[id]
		if !ok {
			continue
		}
		place, err := PlaceLocation(thisHost, id, location, linked)
		if err != nil {
			return nil, err
		}
		if agent := HereOrNull(place); agent != nil {
			here = append(here, *agent)
		}
	}
	return here, nil
}

// livenessAt is the liveness of a placed process. Only the OS here can say; a process anywhere else is
// unknown, never dead.
func livenessAt(ctx context.Context, probe processidentity.InstanceProbe, place types.ProcessPlace) (orchd.Liveness, error) {
	switch p := place.(type) {
	case types.LocalProcessPlace:
		if processidentity.RecordedInstanceIsLive(ctx, p.Process, probe) {
			return orchd.LivenessAlive, nil
		}
		return orchd.LivenessDead, nil
	case types.LinkedProcessPlace, types.UnreachableProcessPlace:
		return orchd.LivenessUnknown, nil
	}
	return "", fmt.Errorf("unknown process place %v", place)
}

// Liveness answers whether an agent or a recorded process is alive, wherever it runs. The OS answers for a
// process here, and the store for an agent on a linked host.
// Only its ending says an agent elsewhere is gone: unknown is never dead.
type Liveness struct {
	thisHost hosts.Here
	probe    processidentity.InstanceProbe
	handle   *store.Handle
}

// NewLiveness builds the one liveness owner over the OS probe here and orchd's store.
func NewLiveness(thisHost hosts.Here, probe processidentity.InstanceProbe, handle *store.Handle) *Liveness {
	return &Liveness{thisHost: thisHost, probe: probe, handle: handle}
}

// Here is the host whose processes this liveness owner probes.
func (liveness *Liveness) Here() hosts.Here { return liveness.thisHost }

// Process is whether a recorded process is alive, wherever it runs, given the linked hosts.
func (liveness *Liveness) Process(ctx context.Context, process orchd.HostedProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	place, err := PlaceProcess(liveness.thisHost, process, linked)
	if err != nil {
		return "", err
	}
	return livenessAt(ctx, liveness.probe, place)
}

// Placed is whether a placed agent is alive, for a fleet reader that read every process here in one query:
// process is the agent's open process when it runs here, and nil otherwise.
func (liveness *Liveness) Placed(ctx context.Context, place types.AgentPlace, process *store.StoredProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	switch p := place.(type) {
	case types.HereAgentPlace:
		if process == nil {
			return orchd.LivenessDead, nil
		}
		return liveness.Process(ctx, process.HostedProcess, linked)
	case types.LinkedAgentPlace:
		offline, err := liveness.handle.Get().HostOffline(ctx, orchd.HostId(p.Host.ID))
		if err != nil {
			return "", err
		}
		if offline == nil {
			return orchd.LivenessAlive, nil
		}
		return orchd.LivenessUnknown, nil
	case types.UnreachableAgentPlace:
		return orchd.LivenessUnknown, nil
	}
	return "", fmt.Errorf("unknown agent place %v", place)
}

// AgentIsLive is whether an agent counts as live: the one answer the lease gate, the drive-state renderer
// and the doctor all ask, so they never disagree about whether a holder is dead. An agent here is live
// while its recorded process instance is, start token checked, so a reused pid reads as dead. An agent on
// another host is live until its ending is recorded. An id the store does not hold is not live.
func (liveness *Liveness) AgentIsLive(ctx context.Context, agentID types.AgentId, linked map[orchd.HostId]store.LinkedHost) (bool, error) {
	db := liveness.handle.Get()
	place, err := PlaceAgentIfAny(ctx, liveness.thisHost, db, string(agentID), linked)
	if err != nil || place == nil {
		return false, err
	}
	if here := HereOrNull(place); here != nil {
		return liveness.HereIsLive(ctx, *here)
	}
	row, err := db.AgentByID(ctx, agentID)
	if err != nil {
		return false, err
	}
	return row != nil && row.Ending == nil, nil
}

// agent is whether a placed agent is alive, read from here: here, its recorded process, and none is dead.
func (liveness *Liveness) agent(ctx context.Context, place types.AgentPlace, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	var process *store.StoredProcess
	if here := HereOrNull(place); here != nil {
		current, err := liveness.handle.Get().CurrentProcess(ctx, *here)
		if err != nil {
			return "", err
		}
		process = current
	}
	return liveness.Placed(ctx, place, process, linked)
}

// HereIsLive is whether an agent this orchd runs is live: its recorded process instance is, start token
// checked. The OS here answers for it.
func (liveness *Liveness) HereIsLive(ctx context.Context, agent types.HereAgent) (bool, error) {
	linked, err := liveness.handle.Get().LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	state, err := liveness.agent(ctx, types.HereAgentPlace{Agent: agent}, linked)
	if err != nil {
		return false, err
	}
	return state != orchd.LivenessDead, nil
}
