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
	taskID string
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
		row := item.TaskRow
		for _, ref := range []struct {
			id   orchd.Optional[string]
			kind string
		}{
			{row.ScopeAgentId, "agent"}, {row.ScopePackId, "pack"},
		} {
			if !ref.id.Set {
				continue
			}
			agent, err := s.AgentByID(ctx, ref.id.Value)
			if err != nil {
				return nil, err
			}
			if agent == nil {
				missing = append(missing, missingScope{taskID: row.Id, kind: ref.kind, scope: ref.id.Value})
				break
			}
		}
		if len(missing) > 0 && missing[len(missing)-1].taskID == row.Id {
			continue
		}
		if row.ScopeSpaceId.Set {
			spaces, err := s.ListSpaces(ctx)
			if err != nil {
				return nil, err
			}
			found := false
			for _, space := range spaces {
				if space.Id == row.ScopeSpaceId.Value {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, missingScope{taskID: row.Id, kind: "space", scope: row.ScopeSpaceId.Value})
			}
		}
	}
	sort.SliceStable(missing, func(i, j int) bool { return missing[i].taskID < missing[j].taskID })
	return missing, nil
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
	missingIDs := make(map[string]struct{}, len(missing))
	for _, item := range missing {
		missingIDs[item.taskID] = struct{}{}
	}
	lines := make([]string, 0)
	for _, item := range missing {
		lines = append(lines, fmt.Sprintf("task %s: recorded %s scope=%s, but the real %s row no longer exists; task is unrunnable. Fix: deliberately take it on, leave it, or reap it (never automatic)", item.taskID, item.kind, item.scope, item.kind))
	}
	for _, task := range tasks {
		if _, absent := missingIDs[task.Id]; absent || task.State != "unrunnable" {
			continue
		}
		lines = append(lines, fmt.Sprintf("task %s | %s | %s: no live agent remains in its recorded scope. Fix: deliberately take it on, leave it, or reap it (never automatic)", task.Id, task.State, text.Truncate(task.Text, 60)))
	}
	for _, task := range tasks {
		if _, absent := missingIDs[task.Id]; absent || !task.Stale || task.State != "queued" {
			continue
		}
		created, parseErr := time.Parse(time.RFC3339Nano, task.CreatedAt)
		age := "unknown age"
		if parseErr == nil {
			days := int64(math.Floor(float64(now.Sub(created).Milliseconds()) / units.MSPerDay))
			if days < 0 {
				days = 0
			}
			age = fmt.Sprintf("%dd", days)
		}
		lines = append(lines, fmt.Sprintf("task %s | %s | %s: queued for %s and still claimable (stale, not unrunnable). Fix: dispatch or claim it; never delete it on age", task.Id, task.State, text.Truncate(task.Text, 60), age))
	}
	result := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "unrunnable-tasks", Label: "Unrunnable queue tasks", Status: types.CheckStatusOk, Detail: "no unrunnable or stale tasks"}}
	if len(lines) > 0 {
		result.Status = types.CheckStatusWarn
		result.Detail = strings.Join(lines, "\n    ")
	}
	return result, nil
}
