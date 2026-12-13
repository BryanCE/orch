package handlers

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// LockRequest is one lock request, with the caller's process as orchd read it from the OS.
type LockRequest struct {
	Command      string
	Cwd          string
	Agent        *string
	Held         []string
	WaitingSince float64
	Process      orchd.HostedProcess
}

// LockSettings is the part of the settings a lock reads.
type LockSettings struct {
	LockedCommands types.OrchSettingsCommandPolicy
	LockWaitMs     int64
}

// lockPublish publishes the event of a move.
type lockPublish func(event orchd.NotifyEvent)

func heldBy(params LockRequest) func(row store.CommandLockRow) bool {
	process := params.Process
	return func(row store.CommandLockRow) bool {
		return row.HostID == process.Host && row.Pid == process.Pid && row.StartToken == process.StartToken
	}
}

func holderName(ctx context.Context, db *store.Store, row store.CommandLockRow) (string, error) {
	if row.AgentID == nil {
		return fmt.Sprintf("pid %d", row.Pid), nil
	}
	view, err := db.AgentView(ctx, *row.AgentID)
	if err != nil {
		return "", err
	}
	if view == nil {
		return *row.AgentID, nil
	}
	return view.Name, nil
}

func seconds(ms int64) string {
	return fmt.Sprintf("%ds", int64(math.Round(float64(ms)/float64(units.MSPerSecond))))
}

func lockStateOf(ctx context.Context, db *store.Store, agent string) (*orchd.AgentState, error) {
	entry, err := presence.PresenceEntry(ctx, db, agent)
	if err != nil {
		return nil, err
	}
	if entry == nil || entry.Status == nil || !agentstate.IsAgentState(string(entry.Status.State)) {
		return nil, nil
	}
	state := orchd.AgentState(entry.Status.State)
	return &state, nil
}

// moveAgent records the agent's lock state and publishes the move, with why in `reason`.
func moveAgent(ctx context.Context, db *store.Store, agent string, from orchd.AgentState, to orchd.AgentState, reason string, publish lockPublish) error {
	now := time.Now()
	write, err := presence.RecordAgentState(ctx, db, agent, types.PlaceFreeStatusPatch{State: &to}, now.UnixMilli())
	if err != nil {
		return err
	}
	event, err := server.TransitionEventFromRow(ctx, db, write.Current, from, orchd.TransitionState(to), now)
	if err != nil {
		return err
	}
	transition, err := event.AsNotifyEvent0()
	if err != nil {
		return err
	}
	transition.Reason = &reason
	if err := event.FromNotifyEvent0(transition); err != nil {
		return err
	}
	publish(event)
	return nil
}

// runVerdict is the lock result of a command that may run now, holding its patterns.
func runVerdict(patterns []string) (wire.CommandLockResult, error) {
	var result wire.CommandLockResult
	err := result.FromCommandLockResult0(orchd.CommandLockResult0{Patterns: patterns, Verdict: orchd.CommandLockResult0VerdictRun})
	return result, err
}

// waitVerdict is the lock result of a command that waits on a live holder since a time.
func waitVerdict(pattern string, holder string, since float64) (wire.CommandLockResult, error) {
	var result wire.CommandLockResult
	err := result.FromCommandLockResult1(orchd.CommandLockResult1{Holder: holder, Pattern: pattern, Since: since, Verdict: orchd.CommandLockResult1VerdictWait})
	return result, err
}

// gaveUpVerdict is the lock result of a command that gave up waiting on a live holder.
func gaveUpVerdict(pattern string, holder string, waitedMs float64) (wire.CommandLockResult, error) {
	var result wire.CommandLockResult
	err := result.FromCommandLockResult2(orchd.CommandLockResult2{Holder: holder, Pattern: pattern, Verdict: orchd.GaveUp, WaitedMs: waitedMs})
	return result, err
}

// blockedVerdict: a live holder blocks, so wait, or give up once `timeouts.lock_wait_ms` has
// passed.
func blockedVerdict(ctx context.Context, db *store.Store, limitMs int64, waitedMs int64, blocking store.CommandLockRow, agent *string, publish lockPublish) (wire.CommandLockResult, error) {
	holder, err := holderName(ctx, db, blocking)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	if waitedMs >= limitMs {
		if agent != nil {
			if err := moveAgent(ctx, db, *agent, orchd.AgentStateWaiting, orchd.AgentStateWorking, fmt.Sprintf(`gave up on "%s" after %s, held by %s`, blocking.Pattern, seconds(waitedMs), holder), publish); err != nil {
				return wire.CommandLockResult{}, err
			}
		}
		return gaveUpVerdict(blocking.Pattern, holder, float64(waitedMs))
	}
	var state *orchd.AgentState
	if agent != nil {
		state, err = lockStateOf(ctx, db, *agent)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
	}
	if agent != nil && state != nil && *state != orchd.AgentStateWaiting {
		if err := moveAgent(ctx, db, *agent, *state, orchd.AgentStateWaiting, fmt.Sprintf(`waiting for "%s", held by %s`, blocking.Pattern, holder), publish); err != nil {
			return wire.CommandLockResult{}, err
		}
	}
	return waitVerdict(blocking.Pattern, holder, float64(blocking.AcquiredAt))
}

// wantedPatterns are the locked patterns this command must hold and does not yet. An agent outside
// `locked_commands.applies_to` holds none; the human's own `orch lock` always waits.
func wantedPatterns(ctx context.Context, db *store.Store, locked types.OrchSettingsCommandPolicy, params LockRequest, agent *string) ([]string, error) {
	if agent != nil {
		covered, err := CoversAgent(ctx, db, locked.AppliesTo, *agent)
		if err != nil {
			return nil, err
		}
		if !covered {
			return []string{}, nil
		}
	}
	wanted := []string{}
	for _, pattern := range policy.MatchedPatterns(params.Command, locked.Commands) {
		if !containsString(params.Held, pattern) {
			wanted = append(wanted, pattern)
		}
	}
	return wanted, nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// LockCommand answers `orch lock`: make a locked command wait while a live process holds its
// pattern, else take every pattern at once so two wrappers can never each hold half of what the
// other needs.
func LockCommand(ctx context.Context, db *store.Store, settings LockSettings, params LockRequest, publish lockPublish) (wire.CommandLockResult, error) {
	var agent *string
	if params.Agent != nil {
		view, err := db.AgentView(ctx, *params.Agent)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		if view != nil {
			agent = params.Agent
		}
	}
	wanted, err := wantedPatterns(ctx, db, settings.LockedCommands, params, agent)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	rows, err := db.SelectCommandLocks(ctx, wanted)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	own := heldBy(params)
	linked, err := linkedOf(ctx, db)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	// A holder on a host orch cannot ask right now still holds: unknown is never dead.
	var blocking *store.CommandLockRow
	for index := range rows {
		row := rows[index]
		if own(row) {
			continue
		}
		liveness, err := processplace.ProcessLiveness(store.LockHolder(row), linked)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		if liveness != orchd.LivenessDead {
			blocking = &row
			break
		}
	}
	waitedMs := time.Now().UnixMilli() - int64(params.WaitingSince)
	if blocking != nil {
		return blockedVerdict(ctx, db, settings.LockWaitMs, waitedMs, *blocking, agent, publish)
	}
	acquiredAt := time.Now().UnixMilli()
	taken := []store.CommandLockRow{}
	for _, pattern := range wanted {
		held := false
		for _, row := range rows {
			if row.Pattern == pattern && own(row) {
				held = true
			}
		}
		if !held {
			taken = append(taken, store.CommandLockRow{Pattern: pattern, HostID: params.Process.Host, Pid: params.Process.Pid, StartToken: params.Process.StartToken, AgentID: agent, Command: params.Command, AcquiredAt: acquiredAt})
		}
	}
	stale := []string{}
	for _, row := range rows {
		if !own(row) {
			stale = append(stale, row.Pattern)
		}
	}
	if err := db.TakeCommandLocks(ctx, taken, stale); err != nil {
		return wire.CommandLockResult{}, err
	}
	if agent != nil {
		state, err := lockStateOf(ctx, db, *agent)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		if state != nil && *state == orchd.AgentStateWaiting {
			joined := ""
			for index, pattern := range wanted {
				if index > 0 {
					joined += `", "`
				}
				joined += pattern
			}
			if err := moveAgent(ctx, db, *agent, orchd.AgentStateWaiting, orchd.AgentStateWorking, fmt.Sprintf(`got "%s" after %s`, joined, seconds(waitedMs)), publish); err != nil {
				return wire.CommandLockResult{}, err
			}
		}
	}
	return runVerdict(wanted)
}

// UnlockCommand releases every lock a process holds.
func UnlockCommand(ctx context.Context, db *store.Store, process orchd.HostedProcess) (wire.CommandUnlockResult, error) {
	if err := db.ReleaseCommandLocks(ctx, process); err != nil {
		return wire.CommandUnlockResult{}, err
	}
	return wire.CommandUnlockResult{Ok: true}, nil
}
