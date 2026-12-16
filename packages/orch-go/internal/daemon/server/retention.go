package server

import (
	"context"
	"os"
	"sort"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// orch_log_max_bytes is the maximum size for each orch-owned JSONL log before the next retention sweep.
const orch_log_max_bytes = 10 * units.BytesPerKiB * units.KiBPerMiB

// sweepSettings is the part of the settings a sweep reads: the retention section. A parameter
// wider than its use forces every caller that is not the daemon to build a whole settings value
// it has no opinion about.
type sweepSettings struct {
	Retention types.OrchSettingsRetention
}

// sweepEntry is one independent sweep: the area it names in a failure, where its count goes, and
// how it removes.
type sweepEntry struct {
	name   string
	assign func(counts *types.SweepCounts, removed int64)
	remove func() (int64, error)
}

// removeExpiredLogs asks each backend that owns logs to prune its stale artifacts.
func removeExpiredLogs(ctx context.Context, orchDir types.OrchDir, book *presence.Book, backends *registry.Registry, cutoff time.Time, logger types.Logger) (int64, error) {
	removed := removeStaleLogFiles(orchDir, cutoff)
	entries, err := book.LoadPresence(ctx)
	if err != nil {
		return 0, err
	}
	liveKeys := []string{}
	for _, entry := range entries {
		if entry.Liveness != "dead" {
			liveKeys = append(liveKeys, entry.Key)
		}
	}
	sort.Strings(liveKeys)
	backendRemoved := pruneLogBackends(ctx, backends, cutoff, liveKeys, orchDir, logger)
	return removed + backendRemoved, nil
}

// removeStaleLogFiles removes the orch log file when it is older than the cutoff or over the size cap,
// and reports how many files it removed.
func removeStaleLogFiles(orchDir types.OrchDir, cutoff time.Time) int64 {
	var removed int64
	for _, file := range []string{log.LogFile(orchDir)} {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}
		modifiedMs := float64(info.ModTime().UnixNano()) / float64(units.NSPerMS)
		if modifiedMs < float64(cutoff.UnixMilli()) || info.Size() > orch_log_max_bytes {
			if os.Remove(file) == nil {
				removed++
			}
		}
	}
	return removed
}

// pruneLogBackends prunes the logs of every backend that owns them, and reports how many it removed.
// A backend that fails is logged and skipped.
func pruneLogBackends(ctx context.Context, backends *registry.Registry, cutoff time.Time, liveKeys []string, orchDir types.OrchDir, logger types.Logger) int64 {
	var backendRemoved int64
	for _, backend := range backends.AllBackends() {
		pruning := backend.Roles().LogPruning
		if pruning == nil || logger == nil {
			continue
		}
		pruned, err := (*pruning)(ctx, cutoff, liveKeys, orchDir, logger)
		if err != nil {
			logger.Warn("retention.sweep-failed", log.Text("area", "logs"), log.Text("backend", string(backend.ID())), log.Text("error", err.Error()))
			continue
		}
		backendRemoved += pruned
	}
	return backendRemoved
}

// sweepExpiredRows removes rows and disk artifacts outside each configured retention window.
// Each entry is independent: one broken table or filesystem sweep never stops the remaining
// entries.
//
// Takes the retention section rather than the whole settings because that is all it reads.
func sweepExpiredRows(ctx context.Context, orchDir types.OrchDir, db *store.Store, book *presence.Book, backends *registry.Registry, settings sweepSettings, now time.Time, logger types.Logger) types.SweepCounts {
	var counts types.SweepCounts
	cutoff := func(days float64) time.Time {
		return time.UnixMilli(now.UnixMilli() - int64(days*units.MSPerDay))
	}
	retention := settings.Retention
	entries := []sweepEntry{
		{"queue", func(c *types.SweepCounts, n int64) { c.Queue = n }, func() (int64, error) {
			return db.DeleteSettledTasksBefore(ctx, cutoff(float64(retention.QueueDays)).UnixMilli())
		}},
		{"outbox", func(c *types.SweepCounts, n int64) { c.Outbox = n }, func() (int64, error) {
			return db.DeleteDeliveredBefore(ctx, float64(cutoff(float64(retention.OutboxDays)).UnixMilli()))
		}},
		{"control_outcomes", func(c *types.SweepCounts, n int64) { c.ControlOutcomes = n }, func() (int64, error) {
			return db.DeleteControlOutcomesBefore(ctx, cutoff(float64(retention.ControlOutcomesDays)).UnixMilli())
		}},
		{"events", func(c *types.SweepCounts, n int64) { c.Events = n }, func() (int64, error) {
			return db.DeleteEventsBefore(ctx, float64(cutoff(float64(retention.EventsDays)).UnixMilli()))
		}},
		{"runs", func(c *types.SweepCounts, n int64) { c.Runs = n }, func() (int64, error) {
			return db.DeleteRunsBefore(ctx, float64(cutoff(float64(retention.RunsDays)).UnixMilli()))
		}},
		// A gone agent's rows leave on the daemon's liveness tick, not here. Only its
		// JSONL history ages, and a null window keeps that history forever.
		{"ended_agents", func(c *types.SweepCounts, n int64) { c.EndedAgents = n }, func() (int64, error) {
			if !retention.EndedAgentsDays.Set {
				return 0, nil
			}
			reaped, err := book.ReapExpiredPresenceDirs(ctx, cutoff(retention.EndedAgentsDays.Value))
			return int64(len(reaped)), err
		}},
		{"logs", func(c *types.SweepCounts, n int64) { c.Logs = n }, func() (int64, error) {
			return removeExpiredLogs(ctx, orchDir, book, backends, cutoff(float64(retention.LogsDays)), logger)
		}},
	}
	for _, entry := range entries {
		removed, err := entry.remove()
		if err != nil {
			if logger != nil {
				logger.Warn("retention.sweep-failed", log.Text("area", entry.name), log.Text("error", err.Error()))
			}
			continue
		}
		entry.assign(&counts, removed)
	}
	return counts
}
