package types_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTaskIsStale(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	cases := []struct {
		name  string
		state orchd.TaskState
		now   time.Time
		want  bool
	}{
		{"queued for less than a day", orchd.TaskStateQueued, created.Add(day - time.Millisecond), false},
		{"queued for a day", orchd.TaskStateQueued, created.Add(day), true},
		{"claimed for a day", orchd.TaskStateClaimed, created.Add(day), false},
		{"done for a week", orchd.TaskStateDone, created.Add(7 * day), false},
	}
	for _, c := range cases {
		task := types.TaskRec{State: c.state, CreatedAt: created.Format("2006-01-02T15:04:05.000Z")}
		if got := types.TaskIsStale(task, c.now); got != c.want {
			t.Errorf("%s: stale = %v, want %v", c.name, got, c.want)
		}
	}
	if types.TaskIsStale(types.TaskRec{State: orchd.TaskStateQueued, CreatedAt: "not a time"}, created.Add(day)) {
		t.Error("a task whose time cannot be read is stale")
	}
}
