// Package registration writes what a spawn or a session registers: the agent's identity, its environment, and
// where it runs. Placement reads the store, so it lives here, outside package store.
package registration

import (
	"context"
	"errors"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// spawnRow is the part of a registration every spawn writes: the agent row's identity, harness, directory, project,
// name and spawner.
type spawnRow struct {
	Key       types.AgentId
	harnessID types.AdapterId
	Cwd       string
	Project   string
	Name      string
	spawner   orchd.Optional[string]
}

// RegisterSpawnedAgent writes the normalized agent model for one successfully spawned process. Identity is the minted
// id in input.Key and nothing else; every environment axis is stated by the caller and written to the table that owns
// it, so an agent that moves keeps the identity it was minted with. One transaction: the daemon reaps any agent row
// without a live process on its liveness tick, so the row and its process must land together.
func RegisterSpawnedAgent(ctx context.Context, thisHost hosts.Here, s *store.Store, input types.SpawnRegistration) (string, error) {
	var key string
	err := s.Atomically(ctx, func(ctx context.Context) error {
		var err error
		key, err = writeSpawnedAgent(ctx, thisHost, s, input)
		return err
	})
	if err != nil {
		return "", err
	}
	if err := s.RefreshAgent(ctx, types.AgentId(key)); err != nil {
		return "", err
	}
	return key, nil
}

// RegisterHostedAgent records the reference for an agent a linked host runs for this orchd: the agent row, the host it
// runs on, the tuning it was launched with, and its spawner's lease. Its process, environment, logs and runs are that
// host's to record; nothing here names a pid.
func RegisterHostedAgent(ctx context.Context, s *store.Store, input types.HostedSpawnRegistration) (string, error) {
	err := s.Atomically(ctx, func(ctx context.Context) error {
		now, err := nowOf(input.Now)
		if err != nil {
			return err
		}
		spawnerID, err := insertSpawnedAgentRow(ctx, s, types.AgentId(input.Key), input.HarnessID, input.Cwd, input.Project, input.Name, input.Spawner, input.Host, now)
		if err != nil {
			return err
		}
		if err := s.SetForm(ctx, types.AgentId(input.Key), now, input.Form); err != nil {
			return err
		}
		if err := s.SetTuning(ctx, types.AgentId(input.Key), now, types.TuningValues{Model: input.Model, Thinking: thinkingOf(input.Thinking)}); err != nil {
			return err
		}
		return holdSpawned(ctx, s, types.AgentId(input.Key), types.AgentId(spawnerID), now)
	})
	if err != nil {
		return "", err
	}
	if err := s.RefreshAgent(ctx, types.AgentId(input.Key)); err != nil {
		return "", err
	}
	return input.Key, nil
}

// writeSpawnedAgent writes one placed spawn's agent model in one unit of s.
func writeSpawnedAgent(ctx context.Context, thisHost hosts.Here, s *store.Store, input types.SpawnRegistration) (string, error) {
	agentID := types.AgentId(input.Key)
	now, err := nowOf(input.Now)
	if err != nil {
		return "", err
	}
	host, err := checkSpawnRegistration(ctx, thisHost, s, input)
	if err != nil {
		return "", err
	}
	if err := ensureSpawnPlexer(ctx, s, input, now); err != nil {
		return "", err
	}
	spawnerID, err := insertSpawnedAgentRow(ctx, s, types.AgentId(input.Key), input.HarnessID, input.Cwd, input.Project.Value, input.Name, input.Spawner, host, now)
	if err != nil {
		return "", err
	}
	if err := writeSpawnOrigin(ctx, s, agentID, types.AgentId(spawnerID), input.Origin); err != nil {
		return "", err
	}
	if err := s.SetForm(ctx, agentID, now, input.Form); err != nil {
		return "", err
	}
	agent, err := processplace.PlaceHere(ctx, thisHost, s, string(agentID))
	if err != nil {
		return "", err
	}
	if err := writeEnvironment(ctx, s, agent, now, input); err != nil {
		return "", err
	}
	owner := input.Owner
	if owner == "" {
		owner = spawnerID
	}
	if err := holdSpawned(ctx, s, agentID, types.AgentId(owner), now); err != nil {
		return "", err
	}
	return string(agentID), nil
}

// checkSpawnRegistration refuses a spawn that states something orch cannot record before anything is written, and
// answers the host the spawn runs on.
func checkSpawnRegistration(ctx context.Context, thisHost hosts.Here, s *store.Store, input types.SpawnRegistration) (orchd.HostIdentity, error) {
	agentID := input.Key
	if input.Placed && !input.Handle.Set {
		return orchd.HostIdentity{}, errors.New("a placed agent requires a handle")
	}
	// orchd records a process only for an agent on its own host; one another host runs is that host's orchd's to
	// record, and here it is a reference (registerHostedAgent).
	host, err := thisHost.Identity()
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	if input.Process.Host != host.Id {
		return orchd.HostIdentity{}, fmt.Errorf("orch: %s runs on host %s, not on this one; only that host's orchd records its process", agentID, input.Process.Host)
	}
	// A space is USER-CREATED: a spawn naming one that does not exist is a refusal, never a licence to conjure the
	// place.
	if input.Space != "" {
		exists, err := s.SpaceExists(ctx, types.SpaceId(input.Space))
		if err != nil {
			return orchd.HostIdentity{}, err
		}
		if !exists {
			return orchd.HostIdentity{}, fmt.Errorf("orch: no space named %q. Create it first with 'orch space create %s'.", input.Space, input.Space)
		}
	}
	return host, nil
}

// ensureSpawnPlexer records the plexer a spawn states. The plexer is STATED, never derived from whether a pane exists:
// a headless agent runs in the headless plexer just as truly as a pane agent runs in its plexer, and a capless agent
// states none.
func ensureSpawnPlexer(ctx context.Context, s *store.Store, input types.SpawnRegistration, now int64) error {
	if !input.BackendID.Set {
		return nil
	}
	return s.EnsurePlexer(ctx, input.BackendID.Value, input.BackendID.Value, &now)
}

// writeSpawnOrigin records where the agent came from. Provenance is stated by a spawn another host asked for, and
// inherited from a spawner that carries one, so the asking host's whole tree stays its own.
func writeSpawnOrigin(ctx context.Context, s *store.Store, agentID types.AgentId, spawnerID types.AgentId, stated *types.AgentOrigin) error {
	origin := stated
	if origin == nil && spawnerID != "" {
		inherited, err := s.OriginOf(ctx, spawnerID)
		if err != nil {
			return err
		}
		origin = inherited
	}
	if origin == nil {
		return nil
	}
	return s.SetOrigin(ctx, agentID, *origin)
}

// insertSpawnedAgentRow builds the common spawn row from the registration fields and writes it.
func insertSpawnedAgentRow(ctx context.Context, s *store.Store, key types.AgentId, harnessID types.AdapterId, cwd, project, name string, spawner orchd.Optional[string], host orchd.HostIdentity, now int64) (string, error) {
	row := spawnRow{Key: key, harnessID: harnessID, Cwd: cwd, Project: project, Name: name, spawner: spawner}
	return insertSpawnedRow(ctx, s, row, host, now)
}

// insertSpawnedRow writes the agent row every spawn writes, wherever the agent runs, with its harness and the host it
// runs on recorded. It answers the spawner's id, "" when the spawner is not an agent registered here.
func insertSpawnedRow(ctx context.Context, s *store.Store, row spawnRow, host orchd.HostIdentity, now int64) (string, error) {
	var spawnedBy orchd.Optional[string]
	spawnerID := ""
	if row.spawner.Set {
		spawner, err := s.AgentByID(ctx, types.AgentId(row.spawner.Value))
		if err != nil {
			return "", err
		}
		if spawner != nil {
			spawnedBy = row.spawner
			spawnerID = row.spawner.Value
		}
	}
	if err := s.EnsureHarness(ctx, string(row.harnessID), string(row.harnessID), &now); err != nil {
		return "", err
	}
	if _, err := s.InsertAgent(ctx, types.AgentInput{
		ID: row.Key, SpawnedBy: spawnedBy, HarnessID: row.harnessID, Host: host, Cwd: row.Cwd, Name: row.Name, CreatedAt: float64(now),
	}); err != nil {
		return "", err
	}
	if row.Project != "" {
		if err := s.SetProject(ctx, row.Key, row.Project); err != nil {
			return "", err
		}
	}
	return spawnerID, nil
}

// holdSpawned makes holder the agent's lease holder. Ownership is the last word: holder is who holds the agent now,
// the spawner only the fallback for a launch that named nobody else. An agent never holds its own lease, and a holder
// is an agent orch already registered; orch never conjures one.
func holdSpawned(ctx context.Context, s *store.Store, agentID types.AgentId, holder types.AgentId, now int64) error {
	if holder == "" || holder == agentID {
		return nil
	}
	holderRow, err := s.AgentByID(ctx, holder)
	if err != nil {
		return err
	}
	if holderRow == nil {
		return fmt.Errorf("orch: holder %s is not a registered agent", holder)
	}
	_, err = s.AcquireLease(ctx, agentID, types.OrchId(holder), now)
	return err
}

// writeEnvironment writes every environment axis a spawn states, each on its own interval table: plexer, handle,
// process, space, tuning, read-only, role, worktree. The agent runs here, so it has all of them.
func writeEnvironment(ctx context.Context, s *store.Store, agent types.HereAgent, now int64, input types.SpawnRegistration) error {
	agentID := string(agent.ID)
	if err := writeRunPlace(ctx, s, agent, now, input); err != nil {
		return err
	}
	if err := writeAgentSettings(ctx, s, types.AgentId(agentID), now, input); err != nil {
		return err
	}
	if err := writeLaneAndExtension(ctx, s, types.AgentId(agentID), now, input); err != nil {
		return err
	}
	if input.Worktree != nil {
		if err := s.SetWorktree(ctx, agent, *input.Worktree); err != nil {
			return err
		}
	}
	return nil
}

// writeRunPlace writes where the agent runs: the plexer and handle it has in the pane, and the process it runs as.
func writeRunPlace(ctx context.Context, s *store.Store, agent types.HereAgent, now int64, input types.SpawnRegistration) error {
	if input.BackendID.Set {
		if err := s.SetAgentPlexer(ctx, agent, types.BackendId(input.BackendID.Value)); err != nil {
			return err
		}
	}
	if input.Handle.Set {
		if err := s.SetHandle(ctx, agent, now, input.Handle.Value); err != nil {
			return err
		}
	}
	return s.RecordProcess(ctx, agent, now, orchd.ProcessInstance{Pid: input.Process.Pid, StartToken: input.Process.StartToken})
}

// writeAgentSettings writes the space the agent is in, its tuning, its read-only policy and whether it is a worker.
func writeAgentSettings(ctx context.Context, s *store.Store, agentID types.AgentId, now int64, input types.SpawnRegistration) error {
	if input.Space != "" {
		if err := s.SetSpace(ctx, agentID, now, types.SpaceId(input.Space)); err != nil {
			return err
		}
	}
	if err := s.SetTuning(ctx, agentID, now, types.TuningValues{Model: input.Model, Thinking: thinkingOf(input.Thinking)}); err != nil {
		return err
	}
	if input.ReadOnly != nil {
		if err := s.SetReadOnly(ctx, agentID, now, policy.ReadOnly(*input.ReadOnly)); err != nil {
			return err
		}
	}
	if input.Worker {
		return s.SetWorker(ctx, agentID, now)
	}
	return nil
}

// writeLaneAndExtension writes the lane and the extension the agent was launched with, where a spawn states them.
func writeLaneAndExtension(ctx context.Context, s *store.Store, agentID types.AgentId, now int64, input types.SpawnRegistration) error {
	if input.Lane.Set {
		if err := s.SetLane(ctx, agentID, now, string(input.Lane.Value)); err != nil {
			return err
		}
	}
	if input.Extension.Set {
		return s.SetExtension(ctx, agentID, now, types.ExtensionName(input.Extension.Value))
	}
	return nil
}

// nowOf is the instant a registration is stamped with: the caller's, from its root's clock.
func nowOf(now orchd.Optional[float64]) (int64, error) {
	if !now.Set {
		return 0, errors.New("a registration requires the caller's time")
	}
	return int64(now.Value), nil
}

// thinkingOf is a thinking level as the tuning row stores it: its text, or absent for none.
func thinkingOf(thinking orchd.Optional[types.ThinkingLevel]) orchd.Optional[string] {
	return orchd.Maybe(string(thinking.Value), thinking.Set)
}
