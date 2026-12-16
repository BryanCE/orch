package doctor

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

type missingScope struct {
	taskID types.TaskId
	kind   string
	scope  string
}

func missingScopes(ctx context.Context, s *store.Store) ([]missingScope, error) {
	tasks, err := s.AllTasks(ctx)
	if err != nil {
		return nil, err
	}
	missing := make([]missingScope, 0)
	for _, item := range tasks {
		gone, err := taskMissingScope(ctx, s, item.TaskRow)
		if err != nil {
			return nil, err
		}
		if gone != nil {
			missing = append(missing, *gone)
		}
	}
	sort.SliceStable(missing, func(i, j int) bool { return missing[i].taskID < missing[j].taskID })
	return missing, nil
}

// taskMissingScope is the first scope a task records whose row no longer exists: its agent, its pack,
// then its space. Nil when every recorded scope exists.
func taskMissingScope(ctx context.Context, s *store.Store, row types.TaskRow) (*missingScope, error) {
	for _, ref := range []struct {
		id   orchd.Optional[string]
		kind string
	}{
		{row.ScopeAgentId, "agent"}, {row.ScopePackId, "pack"},
	} {
		if !ref.id.Set {
			continue
		}
		agent, err := s.AgentByID(ctx, types.AgentId(ref.id.Value))
		if err != nil {
			return nil, err
		}
		if agent == nil {
			return &missingScope{taskID: row.Id, kind: ref.kind, scope: ref.id.Value}, nil
		}
	}
	if !row.ScopeSpaceId.Set {
		return nil, nil
	}
	found, err := spaceExists(ctx, s, row.ScopeSpaceId.Value)
	if err != nil || found {
		return nil, err
	}
	return &missingScope{taskID: row.Id, kind: "space", scope: row.ScopeSpaceId.Value}, nil
}

// spaceExists reports whether the store lists a space with this id.
func spaceExists(ctx context.Context, s *store.Store, id string) (bool, error) {
	spaces, err := s.ListSpaces(ctx)
	if err != nil {
		return false, err
	}
	for _, space := range spaces {
		if space.Id == id {
			return true, nil
		}
	}
	return false, nil
}

// checkUnrunnableTasks reports unrunnable and stale queue work without attaching an automatic fix.
func checkUnrunnableTasks(ctx context.Context, s *store.Store, now time.Time) (types.CheckResult, error) {
	tasks, err := queue.ListTasks(ctx, s, now)
	if err != nil {
		return types.CheckResult{}, err
	}
	missing, err := missingScopes(ctx, s)
	if err != nil {
		return types.CheckResult{}, err
	}
	missingIDs := make(map[types.TaskId]struct{}, len(missing))
	for _, item := range missing {
		missingIDs[item.taskID] = struct{}{}
	}
	lines := make([]string, 0)
	for _, item := range missing {
		lines = append(lines, fmt.Sprintf("task %s: recorded %s scope=%s, but the real %s row no longer exists; task is unrunnable. Fix: deliberately take it on, leave it, or reap it (never automatic)", item.taskID, item.kind, item.scope, item.kind))
	}
	lines = append(lines, unrunnableTaskLines(tasks, missingIDs)...)
	lines = append(lines, staleTaskLines(tasks, missingIDs, now)...)
	result := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "unrunnable-tasks", Label: "Unrunnable queue tasks", Status: types.CheckStatusOk, Detail: "no unrunnable or stale tasks"}}
	if len(lines) > 0 {
		result.Status = types.CheckStatusWarn
		result.Detail = strings.Join(lines, "\n    ")
	}
	return result, nil
}

// unrunnableTaskLines reports each unrunnable task whose scope still exists but holds no live agent.
func unrunnableTaskLines(tasks []orchd.Task, missingIDs map[types.TaskId]struct{}) []string {
	lines := make([]string, 0)
	for _, task := range tasks {
		if _, absent := missingIDs[types.TaskId(task.Id)]; absent || task.State != "unrunnable" {
			continue
		}
		lines = append(lines, fmt.Sprintf("task %s | %s | %s: no live agent remains in its recorded scope. Fix: deliberately take it on, leave it, or reap it (never automatic)", task.Id, task.State, text.Truncate(task.Text, 60)))
	}
	return lines
}

// staleTaskLines reports each stale task that is still queued and claimable, with its age.
func staleTaskLines(tasks []orchd.Task, missingIDs map[types.TaskId]struct{}, now time.Time) []string {
	lines := make([]string, 0)
	for _, task := range tasks {
		if _, absent := missingIDs[types.TaskId(task.Id)]; absent || !task.Stale || task.State != "queued" {
			continue
		}
		lines = append(lines, fmt.Sprintf("task %s | %s | %s: queued for %s and still claimable (stale, not unrunnable). Fix: dispatch or claim it; never delete it on age", task.Id, task.State, text.Truncate(task.Text, 60), queuedAge(task.CreatedAt, now)))
	}
	return lines
}

// queuedAge is how many whole days ago a task was created, or "unknown age" when its time cannot be read.
func queuedAge(createdAt string, now time.Time) string {
	created, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return "unknown age"
	}
	days := int64(math.Floor(float64(now.Sub(created).Milliseconds()) / units.MSPerDay))
	if days < 0 {
		days = 0
	}
	return fmt.Sprintf("%dd", days)
}
