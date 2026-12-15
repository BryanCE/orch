package server

import (
	"context"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func workLoopFloat(value float64) *float64 { return &value }

func workLoopText(value string) *string { return &value }

func claimedTask(since float64, dispatchID string) orchd.Task {
	return orchd.Task{Id: "task-1", State: orchd.TaskStateClaimed, Attempts: []orchd.TaskAttempt{{Since: since, AgentId: "agent-1", DispatchId: dispatchID}}}
}

func TestStatusSpeaksForTaskNeedsAStatus(t *testing.T) {
	if StatusSpeaksForTask(nil, claimedTask(10, "d1")) {
		t.Fatal("no status speaks for no task")
	}
}

func TestStatusSpeaksForTaskWhenTheIdsMatchOrNoneIsReported(t *testing.T) {
	task := claimedTask(10, "d1")
	if !StatusSpeaksForTask(&StatusStamp{DispatchId: workLoopText("d1")}, task) {
		t.Error("a status with this dispatch id speaks for the task")
	}
	if !StatusSpeaksForTask(&StatusStamp{}, task) {
		t.Error("a status with no dispatch id speaks for the task")
	}
	if StatusSpeaksForTask(&StatusStamp{DispatchId: workLoopText("other")}, task) {
		t.Error("a status with another dispatch id is another prompt's")
	}
}

func TestStatusSpeaksForTaskRefusesAStatusFromBeforeTheAttempt(t *testing.T) {
	task := claimedTask(10, "d1")
	if StatusSpeaksForTask(&StatusStamp{UpdatedAt: workLoopFloat(9)}, task) {
		t.Error("a status reported before the attempt began is the previous prompt's")
	}
	if !StatusSpeaksForTask(&StatusStamp{UpdatedAt: workLoopFloat(10)}, task) {
		t.Error("a status reported when the attempt began speaks for it")
	}
}

func TestStatusSpeaksForTaskOfATaskWithoutAnAttemptNeedsNoId(t *testing.T) {
	task := orchd.Task{Id: "task-2"}
	if !StatusSpeaksForTask(&StatusStamp{}, task) {
		t.Error("an unattributed status speaks for a task with no attempt")
	}
	if StatusSpeaksForTask(&StatusStamp{DispatchId: workLoopText("d1")}, task) {
		t.Error("an attributed status cannot match a task with no attempt")
	}
}

type reasked struct {
	id       string
	askCount int64
	gaveUp   bool
}

func question() store.PendingQuestionRow {
	var row store.PendingQuestionRow
	row.ID = "q1"
	return row
}

func TestReaskQuestionsAsksAgainOnceTheIntervalPasses(t *testing.T) {
	state := map[string]questionReaskState{}
	asked := []reasked{}
	run := func(nowMs int64, questions ...store.PendingQuestionRow) {
		ReaskQuestions(reaskQuestionsOptions{
			Questions:  questions,
			NowMs:      nowMs,
			IntervalMs: 100,
			Limit:      3,
			State:      state,
			Emit: func(row store.PendingQuestionRow, askCount int64, gaveUp bool) {
				asked = append(asked, reasked{row.ID, askCount, gaveUp})
			},
		})
	}
	run(50, question())
	if len(asked) != 0 {
		t.Fatalf("asked before the interval: %v", asked)
	}
	run(100, question())
	run(150, question())
	run(200, question())
	run(300, question())
	run(900, question())
	want := []reasked{{"q1", 2, false}, {"q1", 3, true}}
	if !reflect.DeepEqual(asked, want) {
		t.Fatalf("asked = %v, want %v", asked, want)
	}
}

func TestReaskQuestionsForgetsAnAnsweredQuestion(t *testing.T) {
	state := map[string]questionReaskState{}
	options := reaskQuestionsOptions{Questions: []store.PendingQuestionRow{question()}, NowMs: 10, IntervalMs: 100, Limit: 3, State: state, Emit: func(store.PendingQuestionRow, int64, bool) {}}
	ReaskQuestions(options)
	if _, held := state["q1"]; !held {
		t.Fatal("an open question is remembered")
	}
	options.Questions = nil
	ReaskQuestions(options)
	if len(state) != 0 {
		t.Fatalf("state = %v", state)
	}
}

func TestRunWorkLoopPassesWakeContextAndTick(t *testing.T) {
	ctx := context.Background()
	signal := context.WithValue(ctx, struct{}{}, "signal")
	var called bool
	err := waitForWork(ctx, signal, 25, func(gotContext context.Context, tickMs int64) error {
		called = true
		if gotContext != signal {
			t.Fatal("wake did not receive the signal context")
		}
		if tickMs != 25 {
			t.Fatalf("wake tick = %d, want 25", tickMs)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("wake was not called")
	}
}

func TestRunWorkLoopReturnsAtOnceWhenTheWorkWasToldToStop(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if err := RunWorkLoop(ctx, &DaemonState{}, types.WorkOptions{}, func(context.Context, int64) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
