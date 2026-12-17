// Package types holds protocol types represented by generated orchd shapes.
package types

import (
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TaskRec is a queued task and its current state.
type TaskRec = orchd.Task

// staleTaskAge is how long a task stays queued before it reads as stale.
const staleTaskAge = 24 * time.Hour

// TaskIsStale reports whether a task is still queued a day after it was made, as of now. Age
// alone never deletes a task: a stale task is still claimable.
func TaskIsStale(task TaskRec, now time.Time) bool {
	if task.State != orchd.TaskStateQueued {
		return false
	}
	created, err := time.Parse(time.RFC3339Nano, task.CreatedAt)
	return err == nil && now.Sub(created) >= staleTaskAge
}
