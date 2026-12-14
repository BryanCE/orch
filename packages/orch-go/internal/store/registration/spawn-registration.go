// Package registration writes what a spawn or a session registers: the agent's identity, its environment, and
// where it runs. Placement reads the store, so it lives here, outside package store.
package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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
	Key       string
	HarnessID string
	Cwd       string
	Project   *string
	Name      string
	Spawner   *string
}

// RegisterSpawnedAgent writes the normalized agent model for one successfully spawned process. Identity is the minted
// id in input.Key and nothing else; every environment axis is stated by the caller and written to the table that owns
// it, so an agent that moves keeps the identity it was minted with. One transaction: the daemon reaps any agent row
// without a live process on its liveness tick, so the row and its process must land together.
func RegisterSpawnedAgent(ctx context.Context, s *store.Store, input types.SpawnRegistration) (string, error) {
	var key string
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		key, err = writeSpawnedAgent(ctx, tx, input)
		return err
	})
	if err != nil {
		return "", err
	}
	if err := s.RefreshAgent(ctx, key); err != nil {
		return "", err
	}
	return key, nil
}

// RegisterHostedAgent records the reference for an agent a linked host runs for this orchd: the agent row, the host it
// runs on, the tuning it was launched with, and its spawner's lease. Its process, environment, logs and runs are that
// host's to record; nothing here names a pid.
func RegisterHostedAgent(ctx context.Context, s *store.Store, input types.HostedSpawnRegistration) (string, error) {
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		now := nowOf(input.Now)
		spawnerID, err := insertSpawnedAgentRow(ctx, tx, input.Key, input.HarnessID, input.Cwd, input.Project, input.Name, input.Spawner, input.Host, now)
		if err != nil {
			return err
		}
		if err := store.SetFormIn(ctx, tx, input.Key, now, input.Form); err != nil {
			return err
		}
		if err := store.SetTuningIn(ctx, tx, input.Key, now, types.TuningValues{Model: input.Model, Thinking: thinkingOf(input.Thinking)}); err != nil {
			return err
		}
		return holdSpawned(ctx, tx, input.Key, spawnerID, now)
	})
	if err != nil {
		return "", err
	}
	if err := s.RefreshAgent(ctx, input.Key); err != nil {
		return "", err
	}
	return input.Key, nil
}

// writeSpawnedAgent writes one placed spawn's agent model inside tx.
func writeSpawnedAgent(ctx context.Context, tx *sql.Tx, input types.SpawnRegistration) (string, error) {
	agentID := input.Key
	now := nowOf(input.Now)
	if input.Placed && input.Handle == nil {
		return "", errors.New("a placed agent requires a handle")
	}
	// orchd records a process only for an agent on its own host; one another host runs is that host's orchd's to
	// record, and here it is a reference (registerHostedAgent).
	host, err := hosts.HostIdentity()
	if err != nil {
		return "", err
	}
	if input.Process.Host != host.Id {
		return "", fmt.Errorf("orch: %s runs on host %s, not on this one; only that host's orchd records its process", agentID, input.Process.Host)
	}
	// A space is USER-CREATED: a spawn naming one that does not exist is a refusal, never a licence to conjure the
	// place.
	if input.Space != nil {
		exists, err := store.SpaceExistsIn(ctx, tx, *input.Space)
		if err != nil {
			return "", err
		}
		if !exists {
			return "", fmt.Errorf("orch: no space named %q. Create it first with 'orch space create %s'.", *input.Space, *input.Space)
		}
	}
	// The plexer is STATED, never derived from whether a pane exists: a headless agent runs in the headless plexer
	// just as truly as a pane agent runs in its plexer, and a capless agent states none.
	if input.BackendID != nil {
		if err := store.EnsurePlexerIn(ctx, tx, *input.BackendID, *input.BackendID, &now); err != nil {
			return "", err
		}
	}
	spawnerID, err := insertSpawnedAgentRow(ctx, tx, input.Key, input.HarnessID, input.Cwd, input.Project, input.Name, input.Spawner, host, now)
	if err != nil {
		return "", err
	}
	// Provenance: stated by a spawn another host asked for, inherited from a spawner that carries one, so the asking
	// host's whole tree stays its own.
	origin := input.Origin
	if origin == nil && spawnerID != nil {
		inherited, err := store.OriginOfIn(ctx, tx, *spawnerID)
		if err != nil {
			return "", err
		}
		origin = inherited
	}
	if origin != nil {
		if err := store.SetOriginIn(ctx, tx, agentID, *origin); err != nil {
			return "", err
		}
	}
	if err := store.SetFormIn(ctx, tx, agentID, now, input.Form); err != nil {
		return "", err
	}
	agent, err := processplace.PlaceHereIn(ctx, tx, agentID)
	if err != nil {
		return "", err
	}
	if err := writeEnvironment(ctx, tx, agent, now, input); err != nil {
		return "", err
	}
	owner := input.Owner
	if owner == nil {
		owner = spawnerID
	}
	if err := holdSpawned(ctx, tx, agentID, owner, now); err != nil {
		return "", err
	}
	return agentID, nil
}

// insertSpawnedAgentRow builds the common spawn row from the registration fields and writes it.
func insertSpawnedAgentRow(ctx context.Context, tx *sql.Tx, key, harnessID, cwd string, project *string, name string, spawner *string, host orchd.HostIdentity, now int64) (*string, error) {
	row := spawnRow{Key: key, HarnessID: harnessID, Cwd: cwd, Project: project, Name: name, Spawner: spawner}
	return insertSpawnedRow(ctx, tx, row, host, now)
}

// insertSpawnedRow writes the agent row every spawn writes, wherever the agent runs, with its harness and the host it
// runs on recorded. It answers the spawner, when it is an agent registered here.
func insertSpawnedRow(ctx context.Context, tx *sql.Tx, row spawnRow, host orchd.HostIdentity, now int64) (*string, error) {
	var spawnerID *string
	if row.Spawner != nil {
		spawner, err := store.AgentByIDIn(ctx, tx, *row.Spawner)
		if err != nil {
			return nil, err
		}
		if spawner != nil {
			spawnerID = row.Spawner
		}
	}
	if err := store.EnsureHarnessIn(ctx, tx, row.HarnessID, row.HarnessID, &now); err != nil {
		return nil, err
	}
	if _, err := store.InsertAgentIn(ctx, tx, types.AgentInput{
		ID: row.Key, SpawnedBy: spawnerID, HarnessID: row.HarnessID, Host: host, Cwd: row.Cwd, Name: row.Name, CreatedAt: float64(now),
	}); err != nil {
		return nil, err
	}
	if row.Project != nil {
		if err := store.SetProjectIn(ctx, tx, row.Key, *row.Project); err != nil {
			return nil, err
		}
	}
	return spawnerID, nil
}

// holdSpawned makes holder the agent's lease holder. Ownership is the last word: holder is who holds the agent now,
// the spawner only the fallback for a launch that named nobody else. An agent never holds its own lease, and a holder
// is an agent orch already registered; orch never conjures one.
func holdSpawned(ctx context.Context, tx *sql.Tx, agentID string, holder *string, now int64) error {
	if holder == nil || *holder == agentID {
		return nil
	}
	holderRow, err := store.AgentByIDIn(ctx, tx, *holder)
	if err != nil {
		return err
	}
	if holderRow == nil {
		return fmt.Errorf("orch: holder %s is not a registered agent", *holder)
	}
	_, err = store.AcquireLeaseIn(ctx, tx, agentID, *holder, now)
	return err
}

// writeEnvironment writes every environment axis a spawn states, each on its own interval table: plexer, handle,
// process, space, tuning, read-only, role, worktree. The agent runs here, so it has all of them.
func writeEnvironment(ctx context.Context, tx *sql.Tx, agent types.HereAgent, now int64, input types.SpawnRegistration) error {
	agentID := string(agent.ID)
	if input.BackendID != nil {
		if err := store.SetAgentPlexerIn(ctx, tx, agentID, *input.BackendID); err != nil {
			return err
		}
	}
	if input.Handle != nil {
		if err := store.SetHandleIn(ctx, tx, agentID, now, *input.Handle); err != nil {
			return err
		}
	}
	process := orchd.HostedProcess{Host: agent.Host, Pid: input.Process.Pid, StartToken: input.Process.StartToken}
	if err := store.RecordCallerProcessIn(ctx, tx, agentID, now, process); err != nil {
		return err
	}
	if input.Space != nil {
		if err := store.SetSpaceIn(ctx, tx, agentID, now, *input.Space); err != nil {
			return err
		}
	}
	if err := store.SetTuningIn(ctx, tx, agentID, now, types.TuningValues{Model: input.Model, Thinking: thinkingOf(input.Thinking)}); err != nil {
		return err
	}
	if input.ReadOnly != nil {
		if err := store.SetReadOnlyIn(ctx, tx, agentID, now, policy.ReadOnly(*input.ReadOnly)); err != nil {
			return err
		}
	}
	if input.Worker {
		if err := store.SetWorkerIn(ctx, tx, agentID, now); err != nil {
			return err
		}
	}
	if input.Lane != nil {
		if err := store.SetLaneIn(ctx, tx, agentID, now, string(*input.Lane)); err != nil {
			return err
		}
	}
	if input.Extension != nil {
		if err := store.SetExtensionIn(ctx, tx, agentID, now, *input.Extension); err != nil {
			return err
		}
	}
	if input.Worktree != nil {
		if err := store.SetWorktreeIn(ctx, tx, agentID, *input.Worktree); err != nil {
			return err
		}
	}
	return nil
}

// nowOf is the instant a registration is stamped with: the caller's when it supplies one, else the clock's.
func nowOf(now *float64) int64 {
	if now != nil {
		return int64(*now)
	}
	return time.Now().UnixMilli()
}

// thinkingOf is a thinking level as the tuning row stores it: its text, or nil for none.
func thinkingOf(thinking *types.ThinkingLevel) *string {
	if thinking == nil {
		return nil
	}
	value := string(*thinking)
	return &value
}
