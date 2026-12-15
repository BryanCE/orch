package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func statusReportStore(t *testing.T) (context.Context, types.OrchDir, *store.Store) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return ctx, types.OrchDir(dir), db
}

func statusReportText(value string) *string { return &value }

func statusReportNumber(value float64) *float64 { return &value }

func TestChangedFieldsHoldsOnlyWhatMoved(t *testing.T) {
	before := orchd.AgentStatusRow{AgentId: "a1", State: "working", UpdatedAt: 1, Task: statusReportText("same")}
	after := orchd.AgentStatusRow{AgentId: "a1", State: "done", UpdatedAt: 2, Task: statusReportText("same"), LastText: statusReportText("fin")}
	changed, err := changedFields(&before, after)
	if err != nil {
		t.Fatal(err)
	}
	if _, held := changed["agentId"]; held {
		t.Fatal("the agent id is on the line already")
	}
	if _, held := changed["updatedAt"]; held {
		t.Fatal("the update time is on the line already")
	}
	if _, held := changed["task"]; held {
		t.Fatal("an unchanged field was repeated")
	}
	if string(changed["state"]) != `"done"` || string(changed["lastText"]) != `"fin"` {
		t.Fatalf("changed = %v", changed)
	}
	first, err := changedFields(nil, after)
	if err != nil {
		t.Fatal(err)
	}
	if string(first["task"]) != `"same"` {
		t.Fatalf("a first line holds every field: %v", first)
	}
}

func TestRunFromRowOpensARunOnlyForADispatch(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	idle := orchd.AgentStatusRow{AgentId: "a1", State: "idle", DispatchId: statusReportText("d1")}
	if run, err := runFromRow(ctx, db, idle, 5); err != nil || run != nil {
		t.Fatalf("an idle row opened a run: %v %v", run, err)
	}
	if run, err := runFromRow(ctx, db, orchd.AgentStatusRow{AgentId: "a1", State: "working"}, 5); err != nil || run != nil {
		t.Fatalf("a row with no dispatch opened a run: %v %v", run, err)
	}
	row := orchd.AgentStatusRow{
		AgentId: "a1", State: "done", DispatchId: statusReportText("d1"), ModelId: statusReportText("m"), Task: statusReportText("t"),
		FinishedAt: statusReportNumber(9), TokensIn: statusReportNumber(1), TokensOut: statusReportNumber(2),
		CacheRead: statusReportNumber(3), CacheWrite: statusReportNumber(4), Cost: statusReportNumber(0.5),
		Turns: statusReportNumber(6), LastError: statusReportText("boom"),
	}
	run, err := runFromRow(ctx, db, row, 5)
	if err != nil || run == nil {
		t.Fatalf("run = %v %v", run, err)
	}
	if run.DispatchId != "d1" || run.AgentKey != "a1" || run.State != "done" || run.StartedAt != 5 {
		t.Fatalf("run = %+v", run)
	}
	if run.FinishedAt == nil || *run.FinishedAt != 9 || run.Model == nil || *run.Model != "m" || run.Turns == nil || *run.Turns != 6 || run.LastError == nil {
		t.Fatalf("run fields lost: %+v", run)
	}
	working := orchd.AgentStatusRow{AgentId: "a1", State: "working", DispatchId: statusReportText("d1"), FinishedAt: statusReportNumber(9), StartedAt: statusReportNumber(3)}
	run, err = runFromRow(ctx, db, working, 5)
	if err != nil || run == nil || run.StartedAt != 3 || run.FinishedAt != nil {
		t.Fatalf("a working run ended or lost its start: %+v %v", run, err)
	}
}

func TestLockWaitKeptLeavesAnyOtherPatchAlone(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	working, done := orchd.AgentState("working"), orchd.AgentState("done")
	patch, err := lockWaitKept(ctx, db, "a1", types.StatusPatch{State: &done})
	if err != nil || patch.State == nil || *patch.State != "done" {
		t.Fatalf("a done patch changed: %+v %v", patch, err)
	}
	patch, err = lockWaitKept(ctx, db, "a1", types.StatusPatch{State: &working})
	if err != nil || patch.State == nil || *patch.State != "working" {
		t.Fatalf("with no stored status a working patch changed: %+v %v", patch, err)
	}
	patch, err = lockWaitKept(ctx, db, "a1", types.StatusPatch{})
	if err != nil || patch.State != nil {
		t.Fatalf("a patch with no state changed: %+v %v", patch, err)
	}
}

func TestWaitingRunAndRunIsOpen(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	if waitingRun(nil) != nil {
		t.Fatal("no row has no waiting run")
	}
	waiting := &orchd.AgentStatusRow{DispatchId: statusReportText("d1")}
	if got := waitingRun(waiting); got == nil || *got != "d1" {
		t.Fatalf("waiting run = %v", got)
	}
	started := &orchd.AgentStatusRow{DispatchId: statusReportText("d1"), StartedAt: statusReportNumber(1)}
	if waitingRun(started) != nil {
		t.Fatal("a started run is not waiting")
	}
	for name, row := range map[string]*orchd.AgentStatusRow{"nil": nil, "no dispatch": {StartedAt: statusReportNumber(1)}, "not started": waiting} {
		if open, err := runIsOpen(ctx, db, row); err != nil || open {
			t.Fatalf("%s: open = %v, %v", name, open, err)
		}
	}
	if open, err := runIsOpen(ctx, db, started); err != nil || open {
		t.Fatalf("a run the store does not hold is open: %v %v", open, err)
	}
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d1", AgentKey: "a1", State: "working", StartedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if open, err := runIsOpen(ctx, db, started); err != nil || !open {
		t.Fatalf("a working run is not open: %v %v", open, err)
	}
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d1", AgentKey: "a1", State: "done", StartedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if open, err := runIsOpen(ctx, db, started); err != nil || open {
		t.Fatalf("a done run is open: %v %v", open, err)
	}
}

func TestPromptStatus(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	message := &PromptDeliveryValue{Action: "message", Id: "m1"}
	status, err := promptStatus(ctx, db, "a1", "hello", message, 7)
	if err != nil || status.State == nil || *status.State != "working" || status.Task.Ptr() != nil || status.DispatchId.Ptr() != nil {
		t.Fatalf("a message opened a run: %+v %v", status, err)
	}
	dispatch := &PromptDeliveryValue{Action: "dispatch", Id: "d1"}
	status, err = promptStatus(ctx, db, "a1", "do it", dispatch, 7)
	if err != nil || status.DispatchId.Ptr() == nil || *status.DispatchId.Ptr() != "d1" || status.Task.Ptr() == nil || status.StartedAt.Ptr() == nil || *status.StartedAt.Ptr() != 7 {
		t.Fatalf("a dispatch did not bind its id: %+v %v", status, err)
	}
	status, err = promptStatus(ctx, db, "a1", "typed", nil, 7)
	if err != nil || status.State == nil || status.Task.Ptr() == nil || status.DispatchId.Ptr() != nil {
		t.Fatalf("a prompt no delivery carried: %+v %v", status, err)
	}
}

func TestEchoedDeliveryMapsARunToADispatch(t *testing.T) {
	prompts := control.NewPrompts()
	if echoedDelivery(prompts, "echo-none", "text") != nil {
		t.Fatal("nothing was typed, yet a delivery was echoed")
	}
	prompts.ExpectEcho("echo-key", control.TypedPrompt{ID: "r1", Kind: "run", Text: "text"})
	got := echoedDelivery(prompts, "echo-key", "text")
	if got == nil || got.Id != "r1" || got.Action != "dispatch" {
		t.Fatalf("delivery = %+v", got)
	}
	prompts.ExpectEcho("echo-key", control.TypedPrompt{ID: "m1", Kind: "message", Text: "other"})
	got = echoedDelivery(prompts, "echo-key", "other")
	if got == nil || got.Id != "m1" || got.Action != "message" {
		t.Fatalf("delivery = %+v", got)
	}
}

func TestRequireOwnDispatch(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	if err := requireOwnDispatch(ctx, db, "a1", &PromptDeliveryValue{Action: "answer", Id: "q1"}); err != nil {
		t.Fatalf("an answer binds nothing: %v", err)
	}
	err := requireOwnDispatch(ctx, db, "a1", &PromptDeliveryValue{Action: "dispatch", Id: "d1"})
	if err == nil || err.Error() != "delivery d1 is not a dispatch for a1" {
		t.Fatalf("a dispatch with no outbox row: %v", err)
	}
}

func TestResultRecordAndRunFromResult(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	result := types.ResultReport{Text: "all done", FinishedAt: 20, Task: orchd.PatchSet("t"), Cost: orchd.PatchSet(1.5), Turns: orchd.PatchSet(3.0)}
	result.Model = orchd.PatchSet(orchd.ModelRef{Provider: "p", Id: "m"})
	result.Tokens = orchd.PatchSet(orchd.ReportedTokens{Input: 1, Output: 2, CacheRead: 3, CacheWrite: 4})
	record, err := resultRecord("a1", result, 99)
	if err != nil {
		t.Fatal(err)
	}
	if string(record["ts"]) != "99" || string(record["key"]) != `"a1"` || string(record["text"]) != `"all done"` {
		t.Fatalf("record = %v", record)
	}
	run, err := runFromResult(ctx, db, "d1", "a1", result, 50)
	if err != nil {
		t.Fatal(err)
	}
	if run.State != "done" || run.StartedAt != 50 || run.FinishedAt == nil || *run.FinishedAt != 20 || run.Model == nil || *run.Model != "m" {
		t.Fatalf("run = %+v", run)
	}
	if run.TokensIn == nil || *run.TokensIn != 1 || run.CacheWrite == nil || *run.CacheWrite != 4 || run.Cost == nil || run.Turns == nil || run.Result.Ptr() == nil {
		t.Fatalf("run fields lost: %+v", run)
	}
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d2", AgentKey: "a1", State: "working", StartedAt: 7, Task: statusReportText("kept")}); err != nil {
		t.Fatal(err)
	}
	bare := types.ResultReport{Text: "x", FinishedAt: 8}
	run, err = runFromResult(ctx, db, "d2", "a1", bare, 50)
	if err != nil || run.StartedAt != 7 || run.Task == nil || *run.Task != "kept" {
		t.Fatalf("a result with no task lost the run's: %+v %v", run, err)
	}
}

func TestReportsAboutAnAgentTheStoreDoesNotHoldAreRefused(t *testing.T) {
	ctx, orchDir, db := statusReportStore(t)
	state := &DaemonState{Wake: CreateWakeSignal(), Events: NewEvents(), StatusLog: NewStatusLog()}
	publish := func(orchd.NotifyEvent) { t.Fatal("a refused report published") }
	if _, err := AcceptStatusReport(state, ctx, orchDir, db, control.NewPrompts(), "ghost", types.StatusPatch{}, publish, 1); err == nil || err.Error() != "agent ghost does not exist" {
		t.Fatalf("status: %v", err)
	}
	if _, err := AcceptResultReport(state, ctx, orchDir, db, "ghost", types.ResultReport{Text: "x", FinishedAt: 1}, 1); err == nil || err.Error() != "agent ghost does not exist" {
		t.Fatalf("result: %v", err)
	}
	if _, err := AcceptPromptReport(state, ctx, orchDir, db, control.NewPrompts(), "ghost", "p", &PromptDeliveryValue{Action: "dispatch", Id: "d1"}, publish, 1); err == nil || err.Error() != "delivery d1 is not a dispatch for ghost" {
		t.Fatalf("prompt: %v", err)
	}
	if err := OpenLaunchRun(state, ctx, db, "ghost", "p", 1); err == nil {
		t.Fatal("a launch run was opened for an agent the store does not hold")
	}
}

func TestLivenessTickStopsWhenAsked(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tick := StartLivenessTick(&DaemonState{Wake: CreateWakeSignal(), Events: NewEvents(), StatusLog: NewStatusLog()}, ctx, "", nil, nil, control.NewPrompts(), func() int64 { return 3600000 }, func(orchd.NotifyEvent) {}, nil, func() int64 { return 0 })
	tick.Stop()
	tick.Stop()
}
