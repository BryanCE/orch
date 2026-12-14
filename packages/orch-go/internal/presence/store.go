package presence

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// StatusWrite is a recorded status: the row it replaced, when there was one, and the row now held.
type StatusWrite struct {
	Previous *orchd.AgentStatusRow `json:"previous,omitempty"`
	Current  orchd.AgentStatusRow  `json:"current"`
}

// MalformedPresenceDir is a presence directory whose name is not a minted id, with its path.
type MalformedPresenceDir struct {
	Name string `json:"name"`
	Dir  string `json:"dir"`
}

// heldPresence is what this orchd holds of every agent's presence: the statuses, results, settled runs, places,
// open processes and liveness, read once from the store and then kept current by the store's listeners.
type heldPresence struct {
	mu        sync.Mutex
	statuses  map[string]orchd.AgentStatusRow
	results   map[string]string
	settled   map[string]struct{}
	places    map[string]types.AgentPlace
	processes map[string]store.StoredProcess
	liveness  map[string]orchd.Liveness
}

// heldMu guards held and swapping. It is never held across a store call, because a store call can refresh an
// agent and so reach the listeners, which take it.
var heldMu sync.Mutex

// held is the presence each open store holds, once it has been read.
var held = map[*store.Store]*heldPresence{}

// swapping is the agents here whose program is being swapped for a new one, by store. The old process is gone by
// design and the new one is not recorded yet, so nothing may read the agent as dead.
var swapping = map[*store.Store]map[string]struct{}{}

var presenceFailureMu sync.Mutex
var presenceFailureReporter = func(error) {}

// ReportPresenceFailures sets the function that receives an error a store listener cannot return, such as a
// failed read while a run is recorded.
func ReportPresenceFailures(report func(error)) {
	presenceFailureMu.Lock()
	defer presenceFailureMu.Unlock()
	presenceFailureReporter = report
}

func reportPresenceFailure(err error) {
	presenceFailureMu.Lock()
	report := presenceFailureReporter
	presenceFailureMu.Unlock()
	report(err)
}

// msOf is a time as Unix milliseconds, with its fraction.
func msOf(t time.Time) float64 { return float64(t.UnixNano()) / float64(time.Millisecond) }

// PresenceDir returns the directory that holds every agent's presence directory.
func PresenceDir(root types.OrchDir) string { return PresenceRoot(root) }

// PresenceRootFault says what is wrong with the presence root, or nil when it is usable. A file where the agents
// directory belongs holds no presence and can never receive any, which reads as an empty fleet unless a check
// names it.
func PresenceRootFault(root types.OrchDir) *string {
	dir := PresenceDir(root)
	info, err := os.Stat(dir)
	if err != nil || info.IsDir() {
		return nil
	}
	message := dir + " is a file where the agents directory belongs"
	return &message
}

// RemovePresenceAgentDir removes one presence directory and everything in it. A directory that is not there is
// not an error.
func RemovePresenceAgentDir(dir string) error {
	return os.RemoveAll(dir)
}

// SpawnedRecords is every agent that has NOT ended, indexed by its minted id. An ended agent is out, because this
// index is the live fleet.
func SpawnedRecords(ctx context.Context, db *store.Store) (map[string]orchd.AgentView, error) {
	index, err := db.AgentViewIndex(ctx)
	if err != nil {
		return nil, err
	}
	return store.LiveViews(index), nil
}

// ReapAgentRecord deletes one agent's hub row, which cascades every satellite, lease and ending, and closes its
// open writes: a reaped agent reads nothing, so a write left open would retry on every drain tick forever. The
// store holds only running state, so its settled tasks go too. Its grants stay in garm's history. Its history
// under the presence directory is untouched; that ages out on its own.
func ReapAgentRecord(ctx context.Context, db *store.Store, agentID string) error {
	if err := db.DeleteSettledTasksOf(ctx, agentID); err != nil {
		return err
	}
	if err := db.DeleteAgentRow(ctx, agentID); err != nil {
		return err
	}
	if err := db.RefreshAgent(ctx, agentID); err != nil {
		return err
	}
	if _, err := db.CloseOutboxForTarget(ctx, agentID); err != nil {
		return err
	}
	control.ForgetEchoes(agentID)
	return nil
}

// isForeignKeyRefusal reports whether a row that another row still points at refused the delete. sqlite says so
// through this one message, which the store wraps as the cause of its own error.
func isForeignKeyRefusal(err error) bool {
	for ; err != nil; err = errors.Unwrap(err) {
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return true
		}
	}
	return false
}

// spawnerIDs is every agent still named as a spawner by a remaining row. agents.spawned_by has no ON DELETE
// CASCADE, so a parent goes only after its children.
func spawnerIDs(ctx context.Context, db *store.Store) (map[string]struct{}, error) {
	ids, err := db.SpawnerIds(ctx)
	if err != nil {
		return nil, err
	}
	return StringSet(ids), nil
}

// StringSet returns the strings as a membership set.
func StringSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

// placeAgentIfAny is where an agent runs, or nil when the store holds no such agent.
func placeAgentIfAny(ctx context.Context, db *store.Store, agentID string) (types.AgentPlace, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	return processplace.PlaceAgentIfAny(ctx, db, agentID, linked)
}

// reapedHere is whether this orchd alone decides when an agent's rows go: only an agent that runs here. Another
// host follows an agent that runs there (this row is its reference) and an agent it asked this host to run (its
// run records are read from here), so those rows stay after the agent ends, until a reap.
func reapedHere(ctx context.Context, db *store.Store, agentID string) (bool, error) {
	origin, err := db.OriginOf(ctx, agentID)
	if err != nil {
		return false, err
	}
	if origin != nil {
		return false, nil
	}
	place, err := placeAgentIfAny(ctx, db, agentID)
	if err != nil {
		return false, err
	}
	_, here := place.(types.HereAgentPlace)
	return here, nil
}

// EndDeadAgents ends every agent whose process is gone and that owns no agent still running: nothing it spawned
// at any depth, nothing it holds. The ending is what says it is gone, because its rows can outlast it for as
// long as another row points at them. One that still owns a running agent stays open, so the same session coming
// back finds its fleet. Only an agent here is ever dead without an ending. It answers with the ids ended.
func EndDeadAgents(ctx context.Context, db *store.Store, now int64) ([]string, error) {
	presence, err := PresenceList(ctx, db)
	if err != nil {
		return nil, err
	}
	running := []string{}
	for _, entry := range presence {
		if entry.Liveness != orchd.LivenessDead {
			running = append(running, entry.Key)
		}
	}
	ended := []string{}
	for _, entry := range presence {
		if entry.Liveness != orchd.LivenessDead {
			continue
		}
		view, err := db.AgentView(ctx, entry.Key)
		if err != nil {
			return nil, err
		}
		if view == nil || view.EndedAt != nil {
			continue
		}
		owned := false
		for _, id := range running {
			swept, err := authority.Sweeps(ctx, db, entry.Key, id)
			if err != nil {
				return nil, err
			}
			if swept {
				owned = true
				break
			}
		}
		if owned {
			continue
		}
		if err := db.EndAgent(ctx, entry.Key, now, nil); err != nil {
			return nil, err
		}
		ended = append(ended, entry.Key)
	}
	return ended, nil
}

// keptAfterEnding is whether an agent that ended is still inside keepMs of its ending, so `orch status` and
// `orch result` still name it.
func keptAfterEnding(ctx context.Context, db *store.Store, agentID string, keepMs, now int64) (bool, error) {
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return false, err
	}
	if view == nil || view.EndedAt == nil {
		return false, nil
	}
	return float64(now)-*view.EndedAt < float64(keepMs), nil
}

// ReapDeadAgentRecords deletes the rows of every agent whose process is gone and that ended at least keepMs before
// now, children before parents. An agent a remaining row still points at stays for a later sweep; that is a
// reference holding, never a failure. It answers with the ids removed.
func ReapDeadAgentRecords(ctx context.Context, db *store.Store, keepMs, now int64) ([]string, error) {
	presence, err := PresenceList(ctx, db)
	if err != nil {
		return nil, err
	}
	dead := []string{}
	for _, entry := range presence {
		if entry.Liveness != orchd.LivenessDead {
			continue
		}
		here, err := reapedHere(ctx, db, entry.Key)
		if err != nil {
			return nil, err
		}
		if !here {
			continue
		}
		kept, err := keptAfterEnding(ctx, db, entry.Key, keepMs, now)
		if err != nil {
			return nil, err
		}
		if !kept {
			dead = append(dead, entry.Key)
		}
	}
	removed := []string{}
	for len(dead) > 0 {
		referenced, err := spawnerIDs(ctx, db)
		if err != nil {
			return nil, err
		}
		leaves := []string{}
		for _, id := range dead {
			if _, named := referenced[id]; !named {
				leaves = append(leaves, id)
			}
		}
		if len(leaves) == 0 {
			break
		}
		for _, id := range leaves {
			if err := ReapAgentRecord(ctx, db, id); err != nil {
				if !isForeignKeyRefusal(err) {
					return nil, err
				}
				continue
			}
			removed = append(removed, id)
		}
		remaining := []string{}
		for _, id := range dead {
			if !contains(leaves, id) {
				remaining = append(remaining, id)
			}
		}
		dead = remaining
	}
	return removed, nil
}

// contains is whether list holds value.
func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// CloseOutboxForDeadTargets closes every open write whose target is dead or gone, answering with how many rows
// closed. The daemon retries an open write on every drain tick; a target that is dead, or whose directory is
// already gone, never acks one. A target orch cannot ask about right now keeps its writes until it can.
func CloseOutboxForDeadTargets(ctx context.Context, db *store.Store) (int64, error) {
	presence, err := LoadPresence(ctx, db)
	if err != nil {
		return 0, err
	}
	targets, err := db.SelectOpenOutboxTargets(ctx)
	if err != nil {
		return 0, err
	}
	var closed int64
	for _, target := range targets {
		liveness := orchd.LivenessDead
		if entry, ok := presence[target]; ok {
			liveness = entry.Liveness
		}
		if liveness != orchd.LivenessDead {
			continue
		}
		n, err := db.CloseOutboxForTarget(ctx, target)
		if err != nil {
			return 0, err
		}
		closed += n
	}
	return closed, nil
}

// presenceDirectoryNames is the name of every entry in the presence root, in name order. A root that is not there,
// or is a file, holds none.
func presenceDirectoryNames(root types.OrchDir) ([]string, error) {
	entries, err := os.ReadDir(PresenceDir(root))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return []string{}, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

// MalformedPresenceDirs is every presence directory whose name is NOT a minted id, with the path it holds.
// LoadPresence skips these, because they are not presence; doctor, which exists to report them, reads them this
// way, with no pretence that any of them names an agent.
func MalformedPresenceDirs(root types.OrchDir) ([]MalformedPresenceDir, error) {
	names, err := presenceDirectoryNames(root)
	if err != nil {
		return nil, err
	}
	found := []MalformedPresenceDir{}
	for _, name := range names {
		if shared.IsAgentId(name) {
			continue
		}
		found = append(found, MalformedPresenceDir{Name: name, Dir: filepath.Join(PresenceDir(root), name)})
	}
	return found, nil
}

// ReapMalformedPresenceDirs removes every presence directory whose name is not a minted id, answering with the
// names removed. Existing directories are reaped, not migrated: a pid inside such a directory is not a reason to
// keep it. Whatever process that pid belongs to still has its own presence under the id orch minted for it, or it
// has none and orch cannot address it either way.
func ReapMalformedPresenceDirs(root types.OrchDir) ([]string, error) {
	malformed, err := MalformedPresenceDirs(root)
	if err != nil {
		return nil, err
	}
	removed := []string{}
	for _, entry := range malformed {
		if err := RemovePresenceAgentDir(entry.Dir); err != nil {
			return nil, err
		}
		removed = append(removed, entry.Name)
	}
	return removed, nil
}

// lastWriteMs is the instant of the last append into a history directory, in Unix milliseconds. The JSONL files are
// append-only, so the newest file mtime is the agent's last recorded activity.
func lastWriteMs(dir string) (float64, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return 0, err
	}
	latest := msOf(info.ModTime())
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	for _, entry := range entries {
		child, err := os.Stat(filepath.Join(dir, entry.Name()))
		if err != nil {
			return 0, err
		}
		if at := msOf(child.ModTime()); at > latest {
			latest = at
		}
	}
	return latest, nil
}

// ReapExpiredPresenceDirs removes the JSONL history of every agent that is not live, once its last write is older
// than the cutoff. A live agent's directory is never touched. A directory that names no agent is not history and
// goes at any age. It answers with the names removed.
func ReapExpiredPresenceDirs(ctx context.Context, root types.OrchDir, db *store.Store, olderThan time.Time) ([]string, error) {
	removed, err := ReapMalformedPresenceDirs(root)
	if err != nil {
		return nil, err
	}
	presence, err := PresenceList(ctx, db)
	if err != nil {
		return nil, err
	}
	live := map[string]struct{}{}
	for _, entry := range presence {
		if entry.Liveness != orchd.LivenessDead {
			live[entry.Key] = struct{}{}
		}
	}
	names, err := presenceDirectoryNames(root)
	if err != nil {
		return nil, err
	}
	cutoff := msOf(olderThan)
	for _, name := range names {
		if _, isLive := live[name]; isLive {
			continue
		}
		dir := filepath.Join(PresenceDir(root), name)
		last, err := lastWriteMs(dir)
		if err != nil {
			return nil, err
		}
		if last >= cutoff {
			continue
		}
		if err := RemovePresenceAgentDir(dir); err != nil {
			return nil, err
		}
		removed = append(removed, name)
	}
	return removed, nil
}

// heldIfLoaded is the presence a store holds, or nil when none has been read yet.
func heldIfLoaded(db *store.Store) *heldPresence {
	heldMu.Lock()
	defer heldMu.Unlock()
	return held[db]
}

// livenessOf is whether an agent's process is alive, dead or unknown. An agent being swapped is unknown.
func livenessOf(ctx context.Context, db *store.Store, agentID string, place types.AgentPlace, process *store.StoredProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	heldMu.Lock()
	_, swapped := swapping[db][agentID]
	heldMu.Unlock()
	if swapped {
		return orchd.LivenessUnknown, nil
	}
	return processplace.PlacedLiveness(ctx, db, place, process, linked)
}

// WhileSwappingProcess swaps an agent's program: swap ends the old process and records the new one. Until it
// settles the agent's liveness is unknown, which is never dead, so no liveness tick ends it, reaps it or closes
// its writes in the gap.
func WhileSwappingProcess[T any](ctx context.Context, db *store.Store, agentID string, swap func() (T, error)) (result T, err error) {
	heldMu.Lock()
	ids := swapping[db]
	if ids == nil {
		ids = map[string]struct{}{}
		swapping[db] = ids
	}
	ids[agentID] = struct{}{}
	heldMu.Unlock()
	defer func() {
		heldMu.Lock()
		if open := swapping[db]; open != nil {
			delete(open, agentID)
			if len(open) == 0 {
				delete(swapping, db)
			}
		}
		heldMu.Unlock()
		if refreshErr := RefreshProcess(ctx, db, agentID); refreshErr != nil && err == nil {
			err = refreshErr
		}
	}()
	if refreshErr := RefreshProcess(ctx, db, agentID); refreshErr != nil {
		var zero T
		return zero, refreshErr
	}
	return swap()
}

// heldPresenceOf is the presence a store holds, read from the store the first time it is asked for.
func heldPresenceOf(ctx context.Context, db *store.Store) (*heldPresence, error) {
	if current := heldIfLoaded(db); current != nil {
		return current, nil
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	locations, err := db.AgentLocations(ctx)
	if err != nil {
		return nil, err
	}
	recorded, err := db.CurrentProcesses(ctx)
	if err != nil {
		return nil, err
	}
	statusRows, err := db.SelectAgentStatuses(ctx)
	if err != nil {
		return nil, err
	}
	results, err := db.LatestResultTexts(ctx)
	if err != nil {
		return nil, err
	}
	settled, err := db.SettledDispatchIds(ctx)
	if err != nil {
		return nil, err
	}
	current := &heldPresence{
		statuses:  make(map[string]orchd.AgentStatusRow, len(statusRows)),
		results:   results,
		settled:   settled,
		places:    map[string]types.AgentPlace{},
		processes: map[string]store.StoredProcess{},
		liveness:  map[string]orchd.Liveness{},
	}
	for _, row := range statusRows {
		current.statuses[row.AgentId] = row
	}
	for agentID, location := range locations {
		place, err := processplace.PlaceLocation(agentID, location, linked)
		if err != nil {
			return nil, err
		}
		var process *store.StoredProcess
		if _, here := place.(types.HereAgentPlace); here {
			if found, ok := recorded[agentID]; ok {
				process = &found
				current.processes[agentID] = found
			}
		}
		liveness, err := livenessOf(ctx, db, agentID, place, process, linked)
		if err != nil {
			return nil, err
		}
		current.places[agentID] = place
		current.liveness[agentID] = liveness
	}
	heldMu.Lock()
	if existing, ok := held[db]; ok {
		heldMu.Unlock()
		return existing, nil
	}
	held[db] = current
	heldMu.Unlock()
	db.OnAgentRefreshed(func(agentID string) {
		if err := RefreshProcess(context.Background(), db, agentID); err != nil {
			reportPresenceFailure(err)
		}
	})
	db.OnRunUpserted(func(s *store.Store, run orchd.RunRecord) {
		if err := applyRun(context.Background(), s, run); err != nil {
			reportPresenceFailure(err)
		}
	})
	return current, nil
}

// applyRun applies a recorded run to the held presence. A run with a text result is the newest for its agent. A
// run that lost its result may leave an older text result as the newest, so that case re-reads the agent's newest
// from the store.
func applyRun(ctx context.Context, db *store.Store, run orchd.RunRecord) error {
	current := heldIfLoaded(db)
	if current == nil {
		return nil
	}
	if run.Result != nil {
		if text, err := run.Result.AsJsonValue3(); err == nil {
			current.mu.Lock()
			current.results[run.AgentKey] = text
			current.settled[run.DispatchId] = struct{}{}
			current.mu.Unlock()
			return nil
		}
	}
	current.mu.Lock()
	delete(current.settled, run.DispatchId)
	current.mu.Unlock()
	newest, err := db.LatestResultTexts(ctx)
	if err != nil {
		return err
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	if text, ok := newest[run.AgentKey]; ok {
		current.results[run.AgentKey] = text
	} else {
		delete(current.results, run.AgentKey)
	}
	return nil
}

// entryFor is one agent's presence entry. An ended agent is dead. A live one reads what was last learned of it
// where it runs. Every agent row is placed as it is written (RefreshProcess), so a live one always has a liveness.
func entryFor(view orchd.AgentView, current *heldPresence) (types.PresenceEntry, error) {
	current.mu.Lock()
	liveness, placed := current.liveness[view.Id]
	statusRow, hasStatus := current.statuses[view.Id]
	result, hasResult := current.results[view.Id]
	current.mu.Unlock()
	if view.EndedAt == nil && !placed {
		return types.PresenceEntry{}, fmt.Errorf("orch: agent %s was never placed", view.Id)
	}
	entry := types.PresenceEntry{Key: view.Id, Liveness: orchd.LivenessDead}
	if hasStatus {
		entry.Status = &statusRow
	}
	if hasResult {
		entry.Result = &result
	}
	if view.EndedAt == nil {
		entry.Liveness = liveness
	}
	return entry, nil
}

// PresenceList is the presence entry of every agent, in the order the store lists the agents.
func PresenceList(ctx context.Context, db *store.Store) ([]types.PresenceEntry, error) {
	current, err := heldPresenceOf(ctx, db)
	if err != nil {
		return nil, err
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]types.PresenceEntry, 0, len(views))
	for _, view := range views {
		entry, err := entryFor(view, current)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// LoadPresence is the presence entry of every agent, by its id.
func LoadPresence(ctx context.Context, db *store.Store) (map[string]types.PresenceEntry, error) {
	entries, err := PresenceList(ctx, db)
	if err != nil {
		return nil, err
	}
	presence := make(map[string]types.PresenceEntry, len(entries))
	for _, entry := range entries {
		presence[entry.Key] = entry
	}
	return presence, nil
}

// PresenceEntry is one agent's presence, or nil for an id the fleet does not hold.
func PresenceEntry(ctx context.Context, db *store.Store, agentID string) (*types.PresenceEntry, error) {
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, nil
	}
	current, err := heldPresenceOf(ctx, db)
	if err != nil {
		return nil, err
	}
	entry, err := entryFor(*view, current)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// RecordAgentStatus records a status an agent here reported about itself, machine fields included.
func RecordAgentStatus(ctx context.Context, db *store.Store, agent types.HereAgent, patch types.StatusPatch, now int64) (StatusWrite, error) {
	return writeStatus(ctx, db, string(agent.ID), patch, now)
}

// RecordAgentState records a status that names no machine, for an agent wherever it runs.
func RecordAgentState(ctx context.Context, db *store.Store, agentID string, patch types.PlaceFreeStatusPatch, now int64) (StatusWrite, error) {
	return writeStatus(ctx, db, agentID, patch, now)
}

// writeStatus merges a patch into an agent's status and holds the row the merge leaves.
func writeStatus(ctx context.Context, db *store.Store, agentID string, patch orchd.StatusPatch, now int64) (StatusWrite, error) {
	current, err := heldPresenceOf(ctx, db)
	if err != nil {
		return StatusWrite{}, err
	}
	current.mu.Lock()
	var previous *orchd.AgentStatusRow
	if row, ok := current.statuses[agentID]; ok {
		previous = &row
	}
	current.mu.Unlock()
	merged, err := db.MergeAgentStatus(ctx, agentID, previous, patch, float64(now))
	if err != nil {
		return StatusWrite{}, err
	}
	if merged == nil {
		return StatusWrite{}, fmt.Errorf("orch: agent %s has no status after a write", agentID)
	}
	PatchStatus(db, *merged)
	return StatusWrite{Previous: previous, Current: *merged}, nil
}

// PatchStatus replaces the held status row of its agent, when this store holds a presence yet.
func PatchStatus(db *store.Store, row orchd.AgentStatusRow) {
	current := heldIfLoaded(db)
	if current == nil {
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	current.statuses[row.AgentId] = row
}

// RunIsSettled is whether a dispatch has a result.
func RunIsSettled(ctx context.Context, db *store.Store, dispatchID string) (bool, error) {
	current, err := heldPresenceOf(ctx, db)
	if err != nil {
		return false, err
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	_, settled := current.settled[dispatchID]
	return settled, nil
}

// RefreshProcess re-reads one agent's place and open process from the store, and its liveness, when this store
// holds a presence. An agent with no place is forgotten.
func RefreshProcess(ctx context.Context, db *store.Store, agentID string) error {
	current := heldIfLoaded(db)
	if current == nil {
		return nil
	}
	var place types.AgentPlace
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return err
	}
	if view != nil {
		place, err = placeAgentIfAny(ctx, db, agentID)
		if err != nil {
			return err
		}
	}
	if place == nil {
		current.mu.Lock()
		delete(current.statuses, agentID)
		delete(current.results, agentID)
		delete(current.places, agentID)
		delete(current.processes, agentID)
		delete(current.liveness, agentID)
		current.mu.Unlock()
		return nil
	}
	var process *store.StoredProcess
	if here, ok := place.(types.HereAgentPlace); ok {
		found, err := db.CurrentProcess(ctx, here.Agent)
		if err != nil {
			return err
		}
		process = found
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	liveness, err := livenessOf(ctx, db, agentID, place, process, linked)
	if err != nil {
		return err
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	current.places[agentID] = place
	if process == nil {
		delete(current.processes, agentID)
	} else {
		current.processes[agentID] = *process
	}
	current.liveness[agentID] = liveness
	return nil
}

// ProbeAllProcesses re-asks about every held agent: one here from its process, one on another host from that
// host's link. It is true when any agent's liveness changed.
func ProbeAllProcesses(ctx context.Context, db *store.Store) (bool, error) {
	current := heldIfLoaded(db)
	if current == nil {
		return false, nil
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	current.mu.Lock()
	places := make(map[string]types.AgentPlace, len(current.places))
	for agentID, place := range current.places {
		places[agentID] = place
	}
	processes := make(map[string]store.StoredProcess, len(current.processes))
	for agentID, process := range current.processes {
		processes[agentID] = process
	}
	current.mu.Unlock()
	changed := false
	for agentID, place := range places {
		var process *store.StoredProcess
		if found, ok := processes[agentID]; ok {
			process = &found
		}
		liveness, err := livenessOf(ctx, db, agentID, place, process, linked)
		if err != nil {
			return changed, err
		}
		current.mu.Lock()
		if current.liveness[agentID] != liveness {
			changed = true
		}
		current.liveness[agentID] = liveness
		current.mu.Unlock()
	}
	return changed, nil
}
