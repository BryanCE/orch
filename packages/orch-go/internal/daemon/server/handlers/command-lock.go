package handlers

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// LockRequest is one lock request, with the caller's process as orchd read it from the OS.
type LockRequest struct {
	Command      string
	Cwd          string
	Agent        orchd.Optional[string]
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
		return orchd.HostId(row.HostID) == process.Host && row.Pid == process.Pid && row.StartToken == process.StartToken
	}
}

func holderName(ctx context.Context, db *store.Store, row store.CommandLockRow) (string, error) {
	if !row.AgentID.Set {
		return fmt.Sprintf("pid %d", row.Pid), nil
	}
	view, err := db.AgentView(ctx, types.AgentId(row.AgentID.Value))
	if err != nil {
		return "", err
	}
	if view == nil {
		return row.AgentID.Value, nil
	}
	return view.Name, nil
}

func seconds(ms int64) string {
	return fmt.Sprintf("%ds", int64(math.Round(float64(ms)/float64(units.MSPerSecond))))
}

func lockStateOf(ctx context.Context, book *presence.Book, agent types.AgentId) (*orchd.AgentState, error) {
	entry, err := book.PresenceEntry(ctx, agent)
	if err != nil {
		return nil, err
	}
	if entry == nil || entry.Status == nil || !orchd.AgentState(entry.Status.State).Valid() {
		return nil, nil
	}
	state := orchd.AgentState(entry.Status.State)
	return &state, nil
}

// moveAgent records the agent's lock state and publishes the move, with why in `reason`.
func moveAgent(state *server.DaemonState, ctx context.Context, db *store.Store, agent types.AgentId, from orchd.AgentState, to orchd.AgentState, reason string, publish lockPublish) error {
	now := state.Clock()
	write, err := server.WriteAgentState(state, ctx, db, agent, types.PlaceFreeStatusPatch{State: to}, now.UnixMilli())
	if err != nil {
		return err
	}
	event, err := server.TransitionEventFromRow(ctx, db, write.Current, from, orchd.TransitionState(to), now)
	if err != nil {
		return err
	}
	variant, err := event.Variant()
	if err != nil {
		return err
	}
	switch transition := variant.(type) {
	case orchd.NotifyEventTransition:
		transition.Reason = reason
		event, err = orchd.NewNotifyEventTransition(transition)
		if err != nil {
			return err
		}
		publish(event)
		return nil
	case orchd.NotifyEventAsking, orchd.NotifyEventClosed, orchd.NotifyEventHarness, orchd.NotifyEventMessage, orchd.NotifyEventTask:
		return fmt.Errorf("move of %s: %v is not a transition", agent, variant)
	}
	return fmt.Errorf("move of %s: %v is not a transition", agent, variant)
}

// runVerdict is the lock result of a command that may run now, holding its patterns.
func runVerdict(patterns []string) (wire.CommandLockResult, error) {
	return orchd.NewCommandLockResultRun(orchd.CommandLockResultRun{Patterns: patterns, Verdict: orchd.CommandLockResultRunVerdictRun})
}

// waitVerdict is the lock result of a command that waits on a live holder since a time.
func waitVerdict(pattern string, holder string, since float64) (wire.CommandLockResult, error) {
	return orchd.NewCommandLockResultWait(orchd.CommandLockResultWait{Holder: holder, Pattern: pattern, Since: since, Verdict: orchd.CommandLockResultWaitVerdictWait})
}

// gaveUpVerdict is the lock result of a command that gave up waiting on a live holder.
func gaveUpVerdict(pattern string, holder string, waitedMs float64) (wire.CommandLockResult, error) {
	return orchd.NewCommandLockResultGaveUp(orchd.CommandLockResultGaveUp{Holder: holder, Pattern: pattern, Verdict: orchd.GaveUp, WaitedMs: waitedMs})
}

// blockedVerdict: a live holder blocks, so wait, or give up once `timeouts.lock_wait_ms` has
// passed.
func blockedVerdict(state *server.DaemonState, ctx context.Context, db *store.Store, book *presence.Book, limitMs int64, waitedMs int64, blocking store.CommandLockRow, agent orchd.Optional[string], publish lockPublish) (wire.CommandLockResult, error) {
	holder, err := holderName(ctx, db, blocking)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	if waitedMs >= limitMs {
		if agent.Set {
			if err := moveAgent(state, ctx, db, types.AgentId(agent.Value), orchd.AgentStateWaiting, orchd.AgentStateWorking, fmt.Sprintf(`gave up on "%s" after %s, held by %s`, blocking.Pattern, seconds(waitedMs), holder), publish); err != nil {
				return wire.CommandLockResult{}, err
			}
		}
		return gaveUpVerdict(blocking.Pattern, holder, float64(waitedMs))
	}
	var lockState *orchd.AgentState
	if agent.Set {
		lockState, err = lockStateOf(ctx, book, types.AgentId(agent.Value))
		if err != nil {
			return wire.CommandLockResult{}, err
		}
	}
	if agent.Set && lockState != nil && *lockState != orchd.AgentStateWaiting {
		if err := moveAgent(state, ctx, db, types.AgentId(agent.Value), *lockState, orchd.AgentStateWaiting, fmt.Sprintf(`waiting for "%s", held by %s`, blocking.Pattern, holder), publish); err != nil {
			return wire.CommandLockResult{}, err
		}
	}
	return waitVerdict(blocking.Pattern, holder, float64(blocking.AcquiredAt))
}

// wantedPatterns are the locked patterns this command must hold and does not yet. An agent outside
// `locked_commands.applies_to` holds none; the human's own `orch lock` always waits.
func wantedPatterns(ctx context.Context, db *store.Store, locked types.OrchSettingsCommandPolicy, params LockRequest, agent orchd.Optional[string]) ([]string, error) {
	if agent.Set {
		covered, err := coversAgent(ctx, db, locked.AppliesTo, types.AgentId(agent.Value))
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

// LockCommand answers `orch lock`. Without hold it returns the ruling as it stands now. With hold, while
// the ruling is wait, it waits on the blocking pattern until a change of that pattern or the wait limit,
// and rules again, so its reply is run or gave-up.
func LockCommand(state *server.DaemonState, ctx context.Context, db *store.Store, book *presence.Book, settings LockSettings, params LockRequest, hold bool, publish lockPublish) (wire.CommandLockResult, error) {
	ruling, err := ruleLock(state, ctx, db, book, settings, params, publish)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	if !hold {
		return ruling, nil
	}
	for {
		pattern, waiting, err := waitOn(ruling)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		if !waiting {
			return ruling, nil
		}
		waitedMs := state.Clock().UnixMilli() - int64(params.WaitingSince)
		held, err := state.Waits.Lock.SettledWithin(ctx, []string{pattern}, time.Duration(settings.LockWaitMs-waitedMs)*time.Millisecond, func() (bool, error) {
			next, err := ruleLock(state, ctx, db, book, settings, params, publish)
			if err != nil {
				return false, err
			}
			ruling = next
			nextPattern, nextWaiting, err := waitOn(next)
			if err != nil {
				return false, err
			}
			return !nextWaiting || nextPattern != pattern, nil
		})
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		if !held {
			ruling, err = ruleLock(state, ctx, db, book, settings, params, publish)
			if err != nil {
				return wire.CommandLockResult{}, err
			}
		}
	}
}

// waitOn is the pattern a ruling waits on, and whether the ruling is a wait at all.
func waitOn(ruling wire.CommandLockResult) (string, bool, error) {
	variant, err := ruling.Variant()
	if err != nil {
		return "", false, err
	}
	switch v := variant.(type) {
	case orchd.CommandLockResultWait:
		return v.Pattern, v.Verdict == orchd.CommandLockResultWaitVerdictWait, nil
	case orchd.CommandLockResultRun:
	case orchd.CommandLockResultGaveUp:
	}
	return "", false, nil
}

// ruleLock is the ruling on the lock as it stands now: run and take it, or wait or give up. A live
// holder is any holder the liveness test does not call dead.
func ruleLock(state *server.DaemonState, ctx context.Context, db *store.Store, book *presence.Book, settings LockSettings, params LockRequest, publish lockPublish) (wire.CommandLockResult, error) {
	agent, err := knownLockAgent(ctx, db, params)
	if err != nil {
		return wire.CommandLockResult{}, err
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
	blocking, err := firstLiveBlocker(ctx, state, db, rows, own)
	if err != nil {
		return wire.CommandLockResult{}, err
	}
	waitedMs := state.Clock().UnixMilli() - int64(params.WaitingSince)
	if blocking != nil {
		return blockedVerdict(state, ctx, db, book, settings.LockWaitMs, waitedMs, *blocking, agent, publish)
	}
	if err := takeWantedLocks(ctx, state, db, params, agent, wanted, rows, own); err != nil {
		return wire.CommandLockResult{}, err
	}
	if agent.Set {
		if err := resumeWaitingAgent(state, ctx, db, book, types.AgentId(agent.Value), wanted, waitedMs, publish); err != nil {
			return wire.CommandLockResult{}, err
		}
	}
	return runVerdict(wanted)
}

// knownLockAgent is the request's agent when the store knows it, and unset otherwise.
func knownLockAgent(ctx context.Context, db *store.Store, params LockRequest) (orchd.Optional[string], error) {
	var agent orchd.Optional[string]
	if !params.Agent.Set {
		return agent, nil
	}
	view, err := db.AgentView(ctx, types.AgentId(params.Agent.Value))
	if err != nil {
		return agent, err
	}
	if view != nil {
		agent = params.Agent
	}
	return agent, nil
}

// firstLiveBlocker is the first lock row held by another process that the liveness test does not call
// dead, or nil when none blocks.
func firstLiveBlocker(ctx context.Context, state *server.DaemonState, db *store.Store, rows []store.CommandLockRow, own func(store.CommandLockRow) bool) (*store.CommandLockRow, error) {
	linked, err := linkedOf(ctx, db)
	if err != nil {
		return nil, err
	}
	for index := range rows {
		row := rows[index]
		if own(row) {
			continue
		}
		dead, err := server.HolderIsDead(state.Liveness, linked, row)
		if err != nil {
			return nil, err
		}
		if !dead {
			return &row, nil
		}
	}
	return nil, nil
}

// takeWantedLocks takes every wanted pattern the process does not hold yet, and drops the stale rows
// other processes left.
func takeWantedLocks(ctx context.Context, state *server.DaemonState, db *store.Store, params LockRequest, agent orchd.Optional[string], wanted []string, rows []store.CommandLockRow, own func(store.CommandLockRow) bool) error {
	acquiredAt := state.Clock().UnixMilli()
	taken := []store.CommandLockRow{}
	for _, pattern := range wanted {
		if !holdsPattern(rows, pattern, own) {
			taken = append(taken, store.CommandLockRow{Pattern: pattern, HostID: params.Process.Host, Pid: params.Process.Pid, StartToken: params.Process.StartToken, AgentID: agent, Command: params.Command, AcquiredAt: acquiredAt})
		}
	}
	stale := []string{}
	for _, row := range rows {
		if !own(row) {
			stale = append(stale, row.Pattern)
		}
	}
	return db.TakeCommandLocks(ctx, taken, stale)
}

// holdsPattern reports whether one of the process's own rows holds pattern.
func holdsPattern(rows []store.CommandLockRow, pattern string, own func(store.CommandLockRow) bool) bool {
	for _, row := range rows {
		if row.Pattern == pattern && own(row) {
			return true
		}
	}
	return false
}

// resumeWaitingAgent moves an agent that waited on the lock back to working, saying what it got.
func resumeWaitingAgent(state *server.DaemonState, ctx context.Context, db *store.Store, book *presence.Book, agentID types.AgentId, wanted []string, waitedMs int64, publish lockPublish) error {
	lockState, err := lockStateOf(ctx, book, agentID)
	if err != nil {
		return err
	}
	if lockState == nil || *lockState != orchd.AgentStateWaiting {
		return nil
	}
	joined := strings.Join(wanted, `", "`)
	return moveAgent(state, ctx, db, agentID, orchd.AgentStateWaiting, orchd.AgentStateWorking, fmt.Sprintf(`got "%s" after %s`, joined, seconds(waitedMs)), publish)
}

// UnlockCommand releases every lock a process holds, and wakes the requests waiting on locks for each
// pattern released.
func UnlockCommand(ctx context.Context, db *store.Store, locks *server.Waiters, process orchd.HostedProcess) (wire.CommandUnlockResult, error) {
	patterns, err := db.ReleaseCommandLocks(ctx, process)
	if err != nil {
		return wire.CommandUnlockResult{}, err
	}
	for _, pattern := range patterns {
		locks.Changed(pattern)
	}
	return wire.CommandUnlockResult{Ok: true}, nil
}
