package doctor

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func humanAge(ms float64) string {
	if math.IsNaN(ms) || math.IsInf(ms, 0) || ms < 0 {
		return "unknown"
	}
	sec := math.Floor(ms / float64(units.MSPerSecond))
	if sec < float64(units.SecondsPerMinute) {
		return fmt.Sprintf("%.0fs ago", sec)
	}
	min := math.Floor(sec / float64(units.SecondsPerMinute))
	if min < float64(units.MinutesPerHour) {
		return fmt.Sprintf("%.0fm ago", min)
	}
	hr := math.Floor(min / float64(units.MinutesPerHour))
	if hr < float64(units.HoursPerDay) {
		return fmt.Sprintf("%.0fh ago", hr)
	}
	return fmt.Sprintf("%.0fd ago", math.Floor(hr/float64(units.HoursPerDay)))
}

// CheckMalformedPresenceRecords reports presence directories whose names do not identify an agent.
func CheckMalformedPresenceRecords(orchDir types.OrchDir) (types.CheckResult, error) {
	dir := presence.PresenceDir(orchDir)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return types.CheckResult{ID: "malformed-presence", Label: "Malformed presence records", Status: types.CheckStatusOk, Detail: "no presence records", IgnoredRecords: []types.IgnoredPresenceRecord{}}, nil
	} else if err != nil {
		return types.CheckResult{}, err
	}
	malformed, err := presence.MalformedPresenceDirs(orchDir)
	if err != nil {
		return types.CheckResult{}, err
	}
	ignored := make([]types.IgnoredPresenceRecord, 0, len(malformed))
	for _, record := range malformed {
		ignored = append(ignored, types.IgnoredPresenceRecord{Path: record.Dir, Reason: "malformed identity key"})
	}
	if len(ignored) == 0 {
		return types.CheckResult{ID: "malformed-presence", Label: "Malformed presence records", Status: types.CheckStatusOk, Detail: "no malformed presence records", IgnoredRecords: ignored}, nil
	}
	count := util.CountOf(float64(len(ignored)), "malformed presence record")
	lines := make([]string, 0, len(ignored))
	for _, record := range ignored {
		lines = append(lines, record.Path+": "+record.Reason)
	}
	fixCount := util.CountOf(float64(len(ignored)), "malformed presence record")
	fix := &types.FixDescriptor{
		Description: "Reap " + fixCount,
		Destructive: boolPointer(true),
		Apply: func() error {
			for _, record := range ignored {
				if err := os.RemoveAll(record.Path); err != nil {
					return err
				}
			}
			return nil
		},
	}
	return types.CheckResult{
		ID:             "malformed-presence",
		Label:          "Malformed presence records",
		Status:         types.CheckStatusFail,
		Detail:         count + "; orch clean can reap them\n    " + strings.Join(lines, "\n    "),
		IgnoredRecords: ignored,
		Fix:            fix,
	}, nil
}

// CheckUnscopedTasks reports queue tasks that do not have exactly one typed scope.
func CheckUnscopedTasks(ctx context.Context, db *store.Store, now time.Time) types.CheckResult {
	tasks, err := queue.ListTasks(ctx, db)
	if err != nil {
		return types.CheckResult{ID: "unscoped-tasks", Label: "Unscoped queue tasks", Status: types.CheckStatusOk, Detail: "no queue"}
	}
	unscoped := make([]orchd.Task, 0)
	for _, task := range tasks {
		scopeCount := 0
		if task.ScopeAgentId != nil {
			scopeCount++
		}
		if task.ScopePackId != nil {
			scopeCount++
		}
		if task.ScopeSpaceId != nil {
			scopeCount++
		}
		if scopeCount != 1 {
			unscoped = append(unscoped, task)
		}
	}
	if len(unscoped) == 0 {
		return types.CheckResult{ID: "unscoped-tasks", Label: "Unscoped queue tasks", Status: types.CheckStatusOk, Detail: "no unscoped tasks"}
	}
	lines := make([]string, 0, len(unscoped))
	for _, task := range unscoped {
		lines = append(lines, describeUnscopedTask(task, now))
	}
	return types.CheckResult{
		ID: "unscoped-tasks", Label: "Unscoped queue tasks", Status: types.CheckStatusWarn,
		Detail: fmt.Sprintf("%s (exactly one scope is required; orch clean can reap them):\n    %s", util.CountOf(float64(len(unscoped)), "malformed-scope task"), strings.Join(lines, "\n    ")),
	}
}

func describeUnscopedTask(task orchd.Task, now time.Time) string {
	created, err := time.Parse(time.RFC3339Nano, task.CreatedAt)
	seen := "unknown"
	if err == nil {
		seen = humanAge(float64(now.Sub(created).Milliseconds()))
	}
	return fmt.Sprintf("%s | %s | queued %s | %s", task.Id, task.State, seen, text.Truncate(task.Text, 60))
}

// CheckDeadAgents reports dead agents whose rows remain in the store.
func CheckDeadAgents(ctx context.Context, db *store.Store, now time.Time) (types.CheckResult, error) {
	entries, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return types.CheckResult{}, err
	}
	dead := make([]types.PresenceEntry, 0)
	for _, entry := range entries {
		if entry.Liveness == orchd.LivenessDead {
			dead = append(dead, entry)
		}
	}
	if len(dead) == 0 {
		return types.CheckResult{ID: "dead-agents", Label: "Dead agent rows", Status: types.CheckStatusOk, Detail: "no dead agents in the store"}, nil
	}
	lines := make([]string, 0, len(dead))
	for _, entry := range dead {
		view, err := db.AgentView(ctx, entry.Key)
		if err != nil {
			return types.CheckResult{}, err
		}
		name := entry.Key
		project := "unknown"
		if view != nil {
			name = view.Name
			project = filepath.Base(view.Environment.Cwd)
		}
		if entry.Status != nil && entry.Status.Project != nil {
			project = *entry.Status.Project
		}
		seen := "unknown"
		if entry.Status != nil {
			seen = humanAge(now.Sub(time.UnixMilli(int64(entry.Status.UpdatedAt))).Seconds() * 1000)
		}
		lines = append(lines, fmt.Sprintf("%s | project %s | last seen %s", name, project, seen))
	}
	return types.CheckResult{
		ID: "dead-agents", Label: "Dead agent rows", Status: types.CheckStatusWarn,
		Detail: fmt.Sprintf("%s still in the store; orchd reaps each one once no queued task or open grant holds it:\n    %s", util.CountOf(float64(len(dead)), "dead agent"), strings.Join(lines, "\n    ")),
	}, nil
}

func boolPointer(value bool) *bool { return &value }
