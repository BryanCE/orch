package presence

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// StatusWrite is a recorded status: the row it replaced, when there was one, and the row now held.
type StatusWrite struct {
	Previous *orchd.AgentStatusRow `json:"previous,omitempty"`
	Current  orchd.AgentStatusRow  `json:"current"`
}

// malformedPresenceDir is a presence directory whose name is not a minted id, with its path.
type malformedPresenceDir struct {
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

// msOf is a time as Unix milliseconds, with its fraction.
func msOf(t time.Time) float64 { return float64(t.UnixNano()) / float64(time.Millisecond) }

// PresenceRootFault says what is wrong with the presence root, or nil when it is usable. A file where the agents
// directory belongs holds no presence and can never receive any, which reads as an empty fleet unless a check
// names it.
func PresenceRootFault(root types.OrchDir) *string {
	dir := PresenceRoot(root)
	info, err := os.Stat(dir)
	if err != nil || info.IsDir() {
		return nil
	}
	message := dir + " is a file where the agents directory belongs"
	return &message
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
func ReapAgentRecord(ctx context.Context, db *store.Store, prompts *control.Prompts, agentID types.AgentId) error {
	if err := db.DeleteSettledTasksOf(ctx, agentID); err != nil {
		return err
	}
	if err := db.DeleteAgentRow(ctx, agentID); err != nil {
		return err
	}
	if err := db.RefreshAgent(ctx, agentID); err != nil {
		return err
	}
	if _, err := db.CloseOutboxForTarget(ctx, string(agentID)); err != nil {
		return err
	}
	prompts.ForgetEchoes(string(agentID))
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
	return util.StringSet(ids), nil
}

// placeAgentIfAny is where an agent runs, or nil when the store holds no such agent.
func placeAgentIfAny(ctx context.Context, thisHost hosts.Here, db *store.Store, agentID types.AgentId) (types.AgentPlace, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	return processplace.PlaceAgentIfAny(ctx, thisHost, db, string(agentID), linked)
}

// reapedHere is whether this orchd alone decides when an agent's rows go: only an agent that runs here. Another
// host follows an agent that runs there (this row is its reference) and an agent it asked this host to run (its
// run records are read from here), so those rows stay after the agent ends, until a reap.
func reapedHere(ctx context.Context, thisHost hosts.Here, db *store.Store, agentID types.AgentId) (bool, error) {
	origin, err := db.OriginOf(ctx, agentID)
	if err != nil {
		return false, err
	}
	if origin != nil {
		return false, nil
	}
	place, err := placeAgentIfAny(ctx, thisHost, db, agentID)
	if err != nil {
		return false, err
	}
	switch place.(type) {
	case types.HereAgentPlace:
		return true, nil
	case types.LinkedAgentPlace, types.UnreachableAgentPlace:
		return false, nil
	}
	return false, nil
}

func partitionPresenceRows(presence []types.PresenceEntry) ([]types.PresenceEntry, []types.PresenceEntry) {
	live := []types.PresenceEntry{}
	dead := []types.PresenceEntry{}
	for _, entry := range presence {
		if entry.Liveness == orchd.LivenessDead {
			dead = append(dead, entry)
		} else {
			live = append(live, entry)
		}
	}
	return live, dead
}

// EndDeadAgents ends every agent whose process is gone and that owns no agent still running: nothing it spawned
// at any depth, nothing it holds. The ending is what says it is gone, because its rows can outlast it for as
// long as another row points at them. One that still owns a running agent stays open, so the same session coming
// back finds its fleet. Only an agent here is ever dead without an ending. It answers with the ids ended.
func (book *Book) EndDeadAgents(ctx context.Context, now int64) ([]string, error) {
	db := book.db()
	presence, err := book.PresenceList(ctx)
	if err != nil {
		return nil, err
	}
	live, dead := partitionPresenceRows(presence)
	running := make([]string, len(live))
	for i, entry := range live {
		running[i] = entry.Key
	}
	ended := []string{}
	for _, entry := range dead {
		view, err := db.AgentView(ctx, types.AgentId(entry.Key))
		if err != nil {
			return nil, err
		}
		if view == nil || view.EndedAt.Set {
			continue
		}
		owned := false
		for _, id := range running {
			swept, err := authority.Sweeps(ctx, db, types.AgentId(entry.Key), types.AgentId(id))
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
		if err := db.EndAgent(ctx, types.AgentId(entry.Key), now, ""); err != nil {
			return nil, err
		}
		ended = append(ended, entry.Key)
	}
	return ended, nil
}

// keptAfterEnding is whether an agent that ended is still inside keepMs of its ending, so `orch status` and
// `orch result` still name it.
func keptAfterEnding(ctx context.Context, db *store.Store, agentID types.AgentId, keepMs, now int64) (bool, error) {
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return false, err
	}
	if view == nil || !view.EndedAt.Set {
		return false, nil
	}
	return float64(now)-view.EndedAt.Value < float64(keepMs), nil
}

// ReapDeadAgentRecords deletes the rows of every agent whose process is gone and that ended at least keepMs before
// now, children before parents. An agent a remaining row still points at stays for a later sweep; that is a
// reference holding, never a failure. It answers with the ids removed.
func (book *Book) ReapDeadAgentRecords(ctx context.Context, prompts *control.Prompts, keepMs, now int64) ([]string, error) {
	db := book.db()
	dead, err := book.deadAgentsToReap(ctx, db, keepMs, now)
	if err != nil {
		return nil, err
	}
	removed := []string{}
	for len(dead) > 0 {
		leaves, reaped, err := reapLeafWave(ctx, db, prompts, dead)
		if err != nil {
			return nil, err
		}
		if len(leaves) == 0 {
			break
		}
		removed = append(removed, reaped...)
		dead = withoutIDs(dead, leaves)
	}
	return removed, nil
}

// deadAgentsToReap lists the agents whose process is gone and that ended at least keepMs before now, and whose
// records are still here.
func (book *Book) deadAgentsToReap(ctx context.Context, db *store.Store, keepMs, now int64) ([]string, error) {
	presence, err := book.PresenceList(ctx)
	if err != nil {
		return nil, err
	}
	_, deadPresence := partitionPresenceRows(presence)
	dead := []string{}
	for _, entry := range deadPresence {
		here, err := reapedHere(ctx, book.liveness.Here(), db, types.AgentId(entry.Key))
		if err != nil {
			return nil, err
		}
		if !here {
			continue
		}
		kept, err := keptAfterEnding(ctx, db, types.AgentId(entry.Key), keepMs, now)
		if err != nil {
			return nil, err
		}
		if !kept {
			dead = append(dead, entry.Key)
		}
	}
	return dead, nil
}

// reapLeafWave reaps every dead agent that no remaining row points at. It answers with the agents it found
// unreferenced, and the ids it removed; a foreign key refusal leaves that agent for a later sweep.
func reapLeafWave(ctx context.Context, db *store.Store, prompts *control.Prompts, dead []string) ([]string, []string, error) {
	referenced, err := spawnerIDs(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	leaves := []string{}
	for _, id := range dead {
		if _, named := referenced[id]; !named {
			leaves = append(leaves, id)
		}
	}
	removed := []string{}
	for _, id := range leaves {
		if err := ReapAgentRecord(ctx, db, prompts, types.AgentId(id)); err != nil {
			if !isForeignKeyRefusal(err) {
				return nil, nil, err
			}
			continue
		}
		removed = append(removed, id)
	}
	return leaves, removed, nil
}

// withoutIDs is the ids of list that are not in drop, in their order.
func withoutIDs(list, drop []string) []string {
	remaining := []string{}
	for _, id := range list {
		if !slices.Contains(drop, id) {
			remaining = append(remaining, id)
		}
	}
	return remaining
}

// CloseOutboxForDeadTargets closes every open write whose target is dead or gone, answering with how many rows
// closed. The daemon retries an open write on every drain tick; a target that is dead, or whose directory is
// already gone, never acks one. A target orch cannot ask about right now keeps its writes until it can.
func (book *Book) CloseOutboxForDeadTargets(ctx context.Context) (int64, error) {
	db := book.db()
	presence, err := book.LoadPresence(ctx)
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
	entries, err := os.ReadDir(PresenceRoot(root))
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
func MalformedPresenceDirs(root types.OrchDir) ([]malformedPresenceDir, error) {
	names, err := presenceDirectoryNames(root)
	if err != nil {
		return nil, err
	}
	found := []malformedPresenceDir{}
	for _, name := range names {
		if shared.IsAgentId(name) {
			continue
		}
		found = append(found, malformedPresenceDir{Name: name, Dir: filepath.Join(PresenceRoot(root), name)})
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
		if err := os.RemoveAll(entry.Dir); err != nil {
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
func (book *Book) ReapExpiredPresenceDirs(ctx context.Context, olderThan time.Time) ([]string, error) {
	root := book.orchDir
	removed, err := ReapMalformedPresenceDirs(root)
	if err != nil {
		return nil, err
	}
	presence, err := book.PresenceList(ctx)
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
		dir := filepath.Join(PresenceRoot(root), name)
		last, err := lastWriteMs(dir)
		if err != nil {
			return nil, err
		}
		if last >= cutoff {
			continue
		}
		if err := os.RemoveAll(dir); err != nil {
			return nil, err
		}
		removed = append(removed, name)
	}
	return removed, nil
}

// heldIfLoaded is the presence a store holds, or nil when none has been read yet.
func (book *Book) heldIfLoaded(db *store.Store) *heldPresence {
	book.heldMu.Lock()
	defer book.heldMu.Unlock()
	return book.held[db]
}

// livenessOf is whether an agent's process is alive, dead or unknown. An agent being swapped is unknown.
func (book *Book) livenessOf(ctx context.Context, db *store.Store, agentID types.AgentId, place types.AgentPlace, process *store.StoredProcess, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	book.heldMu.Lock()
	_, swapped := book.swapping[db][string(agentID)]
	book.heldMu.Unlock()
	if swapped {
		return orchd.LivenessUnknown, nil
	}
	return book.liveness.Placed(ctx, place, process, linked)
}

// WhileSwappingProcess swaps an agent's program: swap ends the old process and records the new one. Until it
// settles the agent's liveness is unknown, which is never dead, so no liveness tick ends it, reaps it or closes
// its writes in the gap.
func (book *Book) WhileSwappingProcess(ctx context.Context, agentID types.AgentId, swap func() error) (err error) {
	db := book.db()
	book.heldMu.Lock()
	ids := book.swapping[db]
	if ids == nil {
		ids = map[string]struct{}{}
		book.swapping[db] = ids
	}
	ids[string(agentID)] = struct{}{}
	book.heldMu.Unlock()
	defer func() {
		book.heldMu.Lock()
		if open := book.swapping[db]; open != nil {
			delete(open, string(agentID))
			if len(open) == 0 {
				delete(book.swapping, db)
			}
		}
		book.heldMu.Unlock()
		if refreshErr := book.refreshProcess(ctx, db, agentID); refreshErr != nil && err == nil {
			err = refreshErr
		}
	}()
	if refreshErr := book.refreshProcess(ctx, db, agentID); refreshErr != nil {
		return refreshErr
	}
	return swap()
}

// heldPresenceOf is the presence a store holds, read from the store the first time it is asked for.
func (book *Book) heldPresenceOf(ctx context.Context, db *store.Store) (*heldPresence, error) {
	if current := book.heldIfLoaded(db); current != nil {
		return current, nil
	}
	current, err := book.readHeldPresence(ctx, db)
	if err != nil {
		return nil, err
	}
	book.heldMu.Lock()
	if existing, ok := book.held[db]; ok {
		book.heldMu.Unlock()
		return existing, nil
	}
	book.held[db] = current
	book.heldMu.Unlock()
	// Store listeners outlive the request that first loaded presence, so detach their work from its cancellation.
	listenerCtx := context.WithoutCancel(ctx)
	db.OnAgentRefreshed(func(agentID types.AgentId) {
		if err := book.refreshProcess(listenerCtx, db, agentID); err != nil {
			book.reportFailure(err)
		}
	})
	db.OnRunUpserted(func(s *store.Store, run orchd.RunRecord) {
		if err := book.applyRun(listenerCtx, s, run); err != nil {
			book.reportFailure(err)
		}
	})
	return current, nil
}

// readHeldPresence reads the presence a store holds from the store.
func (book *Book) readHeldPresence(ctx context.Context, db *store.Store) (*heldPresence, error) {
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
		statuses:  statusesByAgent(statusRows),
		results:   results,
		settled:   settled,
		places:    map[string]types.AgentPlace{},
		processes: map[string]store.StoredProcess{},
		liveness:  map[string]orchd.Liveness{},
	}
	for agentID, location := range locations {
		if err := book.placeHeldAgent(ctx, db, current, types.AgentId(agentID), location, linked, recorded); err != nil {
			return nil, err
		}
	}
	return current, nil
}

// statusesByAgent indexes the status rows by the agent each one belongs to.
func statusesByAgent(rows []orchd.AgentStatusRow) map[string]orchd.AgentStatusRow {
	statuses := make(map[string]orchd.AgentStatusRow, len(rows))
	for _, row := range rows {
		statuses[row.AgentId] = row
	}
	return statuses
}

// placeHeldAgent records where one agent is, the process it runs as when that process is here, and whether it
// is alive, into the held presence.
func (book *Book) placeHeldAgent(ctx context.Context, db *store.Store, current *heldPresence, agentID types.AgentId, location types.AgentLocation, linked map[orchd.HostId]store.LinkedHost, recorded map[string]store.StoredProcess) error {
	place, err := processplace.PlaceLocation(book.liveness.Here(), string(agentID), location, linked)
	if err != nil {
		return err
	}
	var process *store.StoredProcess
	switch place.(type) {
	case types.HereAgentPlace:
		if found, ok := recorded[string(agentID)]; ok {
			process = &found
			current.processes[string(agentID)] = found
		}
	case types.LinkedAgentPlace, types.UnreachableAgentPlace:
	}
	liveness, err := book.livenessOf(ctx, db, agentID, place, process, linked)
	if err != nil {
		return err
	}
	current.places[string(agentID)] = place
	current.liveness[string(agentID)] = liveness
	return nil
}

// applyRun applies a recorded run to the held presence. A run with a text result is the newest for its agent. A
// run that lost its result may leave an older text result as the newest, so that case re-reads the agent's newest
// from the store.
func (book *Book) applyRun(ctx context.Context, db *store.Store, run orchd.RunRecord) error {
	current := book.heldIfLoaded(db)
	if current == nil {
		return nil
	}
	if run.Result.Ptr() != nil {
		if text, err := run.Result.Ptr().AsJsonValue3(); err == nil {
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
// where it runs. The presence reads through to the store: a commit publishes the fleet before its listeners place
// the agents it wrote, so a live agent not placed yet is placed first, and one with no place there has no presence.
func (book *Book) entryFor(ctx context.Context, db *store.Store, view orchd.AgentView, current *heldPresence) (types.PresenceEntry, error) {
	current.mu.Lock()
	_, placed := current.liveness[view.Id]
	current.mu.Unlock()
	if !view.EndedAt.Set && !placed {
		if err := book.refreshProcess(ctx, db, types.AgentId(view.Id)); err != nil {
			return types.PresenceEntry{}, err
		}
	}
	current.mu.Lock()
	liveness, placed := current.liveness[view.Id]
	statusRow, hasStatus := current.statuses[view.Id]
	result, hasResult := current.results[view.Id]
	current.mu.Unlock()
	if !view.EndedAt.Set && !placed {
		return types.PresenceEntry{}, fmt.Errorf("orch: agent %s was never placed", view.Id)
	}
	entry := types.PresenceEntry{Key: view.Id, Liveness: orchd.LivenessDead}
	if hasStatus {
		entry.Status = &statusRow
	}
	if hasResult {
		entry.Result = orchd.Some(result)
	}
	if !view.EndedAt.Set {
		entry.Liveness = liveness
	}
	return entry, nil
}

// PresenceList is the presence entry of every agent, in the order the store lists the agents.
func (book *Book) PresenceList(ctx context.Context) ([]types.PresenceEntry, error) {
	db := book.db()
	current, err := book.heldPresenceOf(ctx, db)
	if err != nil {
		return nil, err
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]types.PresenceEntry, 0, len(views))
	for _, view := range views {
		entry, err := book.entryFor(ctx, db, view, current)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// LoadPresence is the presence entry of every agent, by its id.
func (book *Book) LoadPresence(ctx context.Context) (map[string]types.PresenceEntry, error) {
	entries, err := book.PresenceList(ctx)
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
func (book *Book) PresenceEntry(ctx context.Context, agentID types.AgentId) (*types.PresenceEntry, error) {
	db := book.db()
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, nil
	}
	current, err := book.heldPresenceOf(ctx, db)
	if err != nil {
		return nil, err
	}
	entry, err := book.entryFor(ctx, db, *view, current)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// RecordAgentStatus records a status an agent here reported about itself, machine fields included.
func (book *Book) RecordAgentStatus(ctx context.Context, agent types.HereAgent, patch types.StatusPatch, now int64) (StatusWrite, error) {
	return book.writeStatus(ctx, book.db(), agent.ID, patch, now)
}

// RecordAgentState records a status that names no machine, for an agent wherever it runs.
func (book *Book) RecordAgentState(ctx context.Context, agentID types.AgentId, patch types.PlaceFreeStatusPatch, now int64) (StatusWrite, error) {
	return book.writeStatus(ctx, book.db(), agentID, patch, now)
}

// writeStatus merges a patch into an agent's status and holds the row the merge leaves.
func (book *Book) writeStatus(ctx context.Context, db *store.Store, agentID types.AgentId, patch orchd.StatusPatch, now int64) (StatusWrite, error) {
	current, err := book.heldPresenceOf(ctx, db)
	if err != nil {
		return StatusWrite{}, err
	}
	current.mu.Lock()
	var previous *orchd.AgentStatusRow
	if row, ok := current.statuses[string(agentID)]; ok {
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
	book.patchStatus(db, *merged)
	return StatusWrite{Previous: previous, Current: *merged}, nil
}

// patchStatus replaces the held status row of its agent, when this store holds a presence yet.
func (book *Book) patchStatus(db *store.Store, row orchd.AgentStatusRow) {
	current := book.heldIfLoaded(db)
	if current == nil {
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	current.statuses[row.AgentId] = row
}

// RunIsSettled is whether a dispatch has a result.
func (book *Book) RunIsSettled(ctx context.Context, dispatchID types.DispatchId) (bool, error) {
	current, err := book.heldPresenceOf(ctx, book.db())
	if err != nil {
		return false, err
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	_, settled := current.settled[string(dispatchID)]
	return settled, nil
}

// refreshProcess re-reads one agent's place and open process from the store, and its liveness, when this store
// holds a presence. An agent with no place is forgotten.
func (book *Book) refreshProcess(ctx context.Context, db *store.Store, agentID types.AgentId) error {
	current := book.heldIfLoaded(db)
	if current == nil {
		return nil
	}
	var place types.AgentPlace
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return err
	}
	if view != nil {
		place, err = placeAgentIfAny(ctx, book.liveness.Here(), db, agentID)
		if err != nil {
			return err
		}
	}
	if place == nil {
		current.mu.Lock()
		delete(current.statuses, string(agentID))
		delete(current.results, string(agentID))
		delete(current.places, string(agentID))
		delete(current.processes, string(agentID))
		delete(current.liveness, string(agentID))
		current.mu.Unlock()
		return nil
	}
	var process *store.StoredProcess
	switch here := place.(type) {
	case types.HereAgentPlace:
		found, err := db.CurrentProcess(ctx, here.Agent)
		if err != nil {
			return err
		}
		process = found
	case types.LinkedAgentPlace, types.UnreachableAgentPlace:
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	liveness, err := book.livenessOf(ctx, db, agentID, place, process, linked)
	if err != nil {
		return err
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	current.places[string(agentID)] = place
	if process == nil {
		delete(current.processes, string(agentID))
	} else {
		current.processes[string(agentID)] = *process
	}
	current.liveness[string(agentID)] = liveness
	return nil
}

// ProbeAllProcesses re-asks about every held agent: one here from its process, one on another host from that
// host's link. It is true when any agent's liveness changed.
func (book *Book) ProbeAllProcesses(ctx context.Context) (bool, error) {
	db := book.db()
	current := book.heldIfLoaded(db)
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
		liveness, err := book.livenessOf(ctx, db, types.AgentId(agentID), place, process, linked)
		if err != nil {
			return changed, err
		}
		current.mu.Lock()
		if current.liveness[string(agentID)] != liveness {
			changed = true
		}
		current.liveness[string(agentID)] = liveness
		current.mu.Unlock()
	}
	return changed, nil
}
