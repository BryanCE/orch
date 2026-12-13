// Package processplace says where a recorded process and an agent run, decided once, from the store.
package processplace

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlaceProcess says where a recorded process runs, from here: a local process the OS here answers for, a
// process on a linked host that only its link may be asked about, or a process on a host orch has no way
// to reach. linked is the linked hosts, read once by a caller that places many processes.
func PlaceProcess(process orchd.HostedProcess, linked map[orchd.HostId]store.LinkedHost) (types.ProcessPlace, error) {
	local, err := localprocess.LocalProcessOf(process)
	if err != nil {
		return nil, err
	}
	if local != nil {
		return types.LocalProcessPlace{Process: ToTypes(*local)}, nil
	}
	if host, ok := linked[process.Host]; ok {
		return types.LinkedProcessPlace{Host: linkedHostOf(host), Process: process}, nil
	}
	return types.UnreachableProcessPlace{Process: process}, nil
}

// ToTypes is a process the OS here answers for, in the branded shape the placement carries.
func ToTypes(local localprocess.LocalProcess) types.LocalProcess {
	return types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: local.Pid, StartToken: local.StartToken}, Brand: "LocalProcess"}
}

// linkedHostOf is a linked host as a placement names it.
func linkedHostOf(host store.LinkedHost) types.LinkedHost {
	return types.LinkedHost{ID: types.HostId(host.ID), Name: host.Name}
}

// PlaceLocation places an agent from its open host row: here on this orchd's own host, on a linked host, or on a
// host this orchd cannot reach. linked is the linked hosts, read once by a caller that places many agents.
func PlaceLocation(id string, location types.AgentLocation, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	agentID, err := shared.AgentIdFromRow(id)
	if err != nil {
		return nil, err
	}
	self, err := hosts.HostIdentity()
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
	here, ok := place.(types.HereAgentPlace)
	if !ok {
		return nil
	}
	agent := here.Agent
	return &agent
}

// PlaceAgent places an agent, from its open host row. Total for every agent the store holds; an unknown id is an
// error.
func PlaceAgent(ctx context.Context, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	location, err := s.AgentHost(ctx, id)
	if err != nil {
		return nil, err
	}
	return PlaceLocation(id, location, linked)
}

// PlaceHere returns the agent that must run here, for code that only ever acts on its own agents: a spawn this
// orchd just recorded, a process it holds. One on another host is refused by name.
func PlaceHere(ctx context.Context, s *store.Store, id string) (types.HereAgent, error) {
	var here types.HereAgent
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		here, err = PlaceHereIn(ctx, tx, id)
		return err
	})
	return here, err
}

// PlaceHereIn is PlaceHere inside tx, so a caller that just wrote an agent places it before its transaction
// commits.
func PlaceHereIn(ctx context.Context, tx *sql.Tx, id string) (types.HereAgent, error) {
	linked, err := store.LinkedHostsIn(ctx, tx)
	if err != nil {
		return types.HereAgent{}, err
	}
	location, err := store.AgentHostIn(ctx, tx, id)
	if err != nil {
		return types.HereAgent{}, err
	}
	place, err := PlaceLocation(id, location, linked)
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
	row, err := store.HostByIDIn(ctx, tx, host)
	if err != nil {
		return types.HereAgent{}, err
	}
	if row != nil {
		name = row.Name
	}
	return types.HereAgent{}, fmt.Errorf("%s runs on host %s, not on this one; only that host's orchd acts on it", id, name)
}

// PlaceAgentIfAny places an agent, or returns nil when the store holds no agent with this id.
func PlaceAgentIfAny(ctx context.Context, s *store.Store, id string, linked map[orchd.HostId]store.LinkedHost) (types.AgentPlace, error) {
	location, err := s.AgentLocation(ctx, id)
	if err != nil {
		return nil, err
	}
	if location == nil {
		row, err := s.AgentByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, nil
		}
		return PlaceAgent(ctx, s, id, linked)
	}
	return PlaceLocation(id, *location, linked)
}

// HereAgentIfAny is the agent with this id, when the store holds it and it runs here; nil otherwise.
func HereAgentIfAny(ctx context.Context, s *store.Store, id string) (*types.HereAgent, error) {
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	place, err := PlaceAgentIfAny(ctx, s, id, linked)
	if err != nil || place == nil {
		return nil, err
	}
	return HereOrNull(place), nil
}

// HereAgents places every agent among ids that runs here, in one read of the open host rows. An agent on
// another host, and an id the store does not hold, is left out.
func HereAgents(ctx context.Context, s *store.Store, ids []string) ([]types.HereAgent, error) {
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
		place, err := PlaceLocation(id, location, linked)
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
func livenessAt(place types.ProcessPlace) (orchd.Liveness, error) {
	switch p := place.(type) {
	case types.LocalProcessPlace:
		if processidentity.RecordedInstanceIsLive(p.Process, processidentity.OSProbe) {
			return orchd.LivenessAlive, nil
		}
		return orchd.LivenessDead, nil
	case types.LinkedProcessPlace, types.UnreachableProcessPlace:
		return orchd.LivenessUnknown, nil
	}
	return "", fmt.Errorf("unknown process place %v", place)
}

// ProcessLiveness is whether a recorded process is alive, wherever it runs.
func ProcessLiveness(process orchd.HostedProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	place, err := PlaceProcess(process, linked)
	if err != nil {
		return "", err
	}
	return livenessAt(place)
}

// AgentLiveness is whether an agent is alive, read from here. Here: its recorded process, and none is dead.
// On a linked host: alive while that host's link is up, its state then the latest its events said; unknown
// while the link is down. On a host orch cannot reach: unknown. Never dead anywhere but here: only its
// ending says an agent elsewhere is gone.
func AgentLiveness(ctx context.Context, s *store.Store, place types.AgentPlace, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	var process *store.StoredProcess
	if here := HereOrNull(place); here != nil {
		current, err := s.CurrentProcess(ctx, *here)
		if err != nil {
			return "", err
		}
		process = current
	}
	return PlacedLiveness(ctx, s, place, process, linked)
}

// PlacedLiveness is AgentLiveness for a fleet reader that read every process here in one query: process is
// the agent's open process when it runs here, and nil otherwise.
func PlacedLiveness(ctx context.Context, s *store.Store, place types.AgentPlace, process *store.StoredProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	switch p := place.(type) {
	case types.HereAgentPlace:
		if process == nil {
			return orchd.LivenessDead, nil
		}
		return ProcessLiveness(process.HostedProcess, linked)
	case types.LinkedAgentPlace:
		offline, err := s.HostOffline(ctx, orchd.HostId(p.Host.ID))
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

// RecordedProcessIsLive is whether an agent counts as live: the one spelling the lease gate (`orchd`), the
// drive-state renderer and the doctor all ask, so they never disagree about whether a holder is dead.
//
// An agent here is live while its recorded process instance is: the start token is checked, so a pid
// reused by an unrelated process reads as DEAD. An agent on another host is live until its ending is
// recorded: unknown is never dead. An id the store does not hold is not live.
func RecordedProcessIsLive(ctx context.Context, s *store.Store, agentID string, linked map[orchd.HostId]store.LinkedHost) (bool, error) {
	place, err := PlaceAgentIfAny(ctx, s, agentID, linked)
	if err != nil || place == nil {
		return false, err
	}
	if here := HereOrNull(place); here != nil {
		return HereIsLive(ctx, s, *here)
	}
	row, err := s.AgentByID(ctx, agentID)
	if err != nil {
		return false, err
	}
	return row != nil && row.Ending == nil, nil
}

// HereIsLive is whether an agent this orchd runs is live: its recorded process instance is, start token
// checked. The OS here answers for it.
func HereIsLive(ctx context.Context, s *store.Store, agent types.HereAgent) (bool, error) {
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	liveness, err := AgentLiveness(ctx, s, types.HereAgentPlace{Agent: agent}, linked)
	if err != nil {
		return false, err
	}
	return liveness != orchd.LivenessDead, nil
}

// LinkedProcessProbe asks a linked host, over its link, whether a process instance runs there. orchd sets
// it; anywhere else there is no link to ask, and the answer is no.
type LinkedProcessProbe func(host orchd.HostId, process orchd.HostedProcess) (bool, error)

var (
	linkedProbeMu sync.Mutex
	linkedProbe   LinkedProcessProbe
)

// SetLinkedProcessProbe sets, or with nil clears, the probe that asks a linked host.
func SetLinkedProcessProbe(probe func(host orchd.HostId, process orchd.HostedProcess) (bool, error)) {
	linkedProbeMu.Lock()
	defer linkedProbeMu.Unlock()
	linkedProbe = probe
}

// ProcessIsLiveNow is whether a placed process is alive, asked now: the OS here, or its host over the link.
func ProcessIsLiveNow(ctx context.Context, place types.ProcessPlace) (bool, error) {
	switch p := place.(type) {
	case types.LocalProcessPlace:
		return processidentity.RecordedInstanceIsLive(p.Process, processidentity.OSProbe), nil
	case types.LinkedProcessPlace:
		linkedProbeMu.Lock()
		probe := linkedProbe
		linkedProbeMu.Unlock()
		if probe == nil {
			return false, nil
		}
		return probe(orchd.HostId(p.Host.ID), p.Process)
	case types.UnreachableProcessPlace:
		return false, nil
	}
	return false, fmt.Errorf("unknown process place %v", place)
}
