package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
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
	db, err := store.Open(ctx, dir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	return ctx, types.OrchDir(dir), db
}

func TestChangedFieldsHoldsOnlyWhatMoved(t *testing.T) {
	before := orchd.AgentStatusRow{AgentId: "a1", State: "working", UpdatedAt: 1, Task: orchd.Some("same")}
	after := orchd.AgentStatusRow{AgentId: "a1", State: "done", UpdatedAt: 2, Task: orchd.Some("same"), LastText: orchd.Some("fin")}
	changed, err := server.ChangedFields(&before, after)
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
	first, err := server.ChangedFields(nil, after)
	if err != nil {
		t.Fatal(err)
	}
	if string(first["task"]) != `"same"` {
		t.Fatalf("a first line holds every field: %v", first)
	}
}

func TestRunFromRowOpensARunOnlyForADispatch(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	requireNoRunFromRow(ctx, t, db, orchd.AgentStatusRow{AgentId: "a1", State: "idle", DispatchId: orchd.Some("d1")}, "an idle row")
	requireNoRunFromRow(ctx, t, db, orchd.AgentStatusRow{AgentId: "a1", State: "working"}, "a row with no dispatch")
	row := orchd.AgentStatusRow{
		AgentId: "a1", State: "done", DispatchId: orchd.Some("d1"), ModelId: orchd.Some("m"), Task: orchd.Some("t"),
		FinishedAt: orchd.Some[float64](9), TokensIn: orchd.Some[float64](1), TokensOut: orchd.Some[float64](2),
		CacheRead: orchd.Some[float64](3), CacheWrite: orchd.Some[float64](4), Cost: orchd.Some(0.5),
		Turns: orchd.Some[float64](6), LastError: orchd.Some("boom"),
	}
	run, err := server.RunFromRow(ctx, db, row, 5)
	if err != nil || run == nil {
		t.Fatalf("run = %v %v", run, err)
	}
	requireDoneRunFields(t, run)
	working := orchd.AgentStatusRow{AgentId: "a1", State: "working", DispatchId: orchd.Some("d1"), FinishedAt: orchd.Some[float64](9), StartedAt: orchd.Some[float64](3)}
	run, err = server.RunFromRow(ctx, db, working, 5)
	if err != nil || run == nil || run.StartedAt != 3 || run.FinishedAt.Set {
		t.Fatalf("a working run ended or lost its start: %+v %v", run, err)
	}
}

func requireNoRunFromRow(ctx context.Context, t *testing.T, db *store.Store, row orchd.AgentStatusRow, what string) {
	t.Helper()
	if run, err := server.RunFromRow(ctx, db, row, 5); err != nil || run != nil {
		t.Fatalf("%s opened a run: %v %v", what, run, err)
	}
}

func requireDoneRunFields(t *testing.T, run *orchd.RunRecord) {
	t.Helper()
	if run.DispatchId != "d1" || run.AgentKey != "a1" || run.State != "done" || run.StartedAt != 5 {
		t.Fatalf("run = %+v", run)
	}
	if !run.FinishedAt.Set || run.FinishedAt.Value != 9 || run.Model != "m" || !run.Turns.Set || run.Turns.Value != 6 || run.LastError == "" {
		t.Fatalf("run fields lost: %+v", run)
	}
}

func TestLockWaitKeptLeavesAnyOtherPatchAlone(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	working, done := orchd.AgentState("working"), orchd.AgentState("done")
	patch, err := server.LockWaitKept(ctx, db, "a1", types.StatusPatch{State: done})
	if err != nil || patch.State != "done" {
		t.Fatalf("a done patch changed: %+v %v", patch, err)
	}
	patch, err = server.LockWaitKept(ctx, db, "a1", types.StatusPatch{State: working})
	if err != nil || patch.State != "working" {
		t.Fatalf("with no stored status a working patch changed: %+v %v", patch, err)
	}
	patch, err = server.LockWaitKept(ctx, db, "a1", types.StatusPatch{})
	if err != nil || patch.State != "" {
		t.Fatalf("a patch with no state changed: %+v %v", patch, err)
	}
}

func TestWaitingRunAndRunIsOpen(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	checkWaitingRun(t)
	checkRunIsOpen(ctx, t, db)
}

func checkWaitingRun(t *testing.T) {
	t.Helper()
	if server.WaitingRun(nil).Set {
		t.Fatal("no row has no waiting run")
	}
	waiting := &orchd.AgentStatusRow{DispatchId: orchd.Some("d1")}
	if got := server.WaitingRun(waiting); !got.Set || got.Value != "d1" {
		t.Fatalf("waiting run = %v", got)
	}
	started := &orchd.AgentStatusRow{DispatchId: orchd.Some("d1"), StartedAt: orchd.Some[float64](1)}
	if server.WaitingRun(started).Set {
		t.Fatal("a started run is not waiting")
	}
}

func checkRunIsOpen(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	started := &orchd.AgentStatusRow{DispatchId: orchd.Some("d1"), StartedAt: orchd.Some[float64](1)}
	for name, row := range map[string]*orchd.AgentStatusRow{"nil": nil, "no dispatch": {StartedAt: orchd.Some[float64](1)}, "not started": {DispatchId: orchd.Some("d1")}} {
		if open, err := server.RunIsOpen(ctx, db, row); err != nil || open {
			t.Fatalf("%s: open = %v, %v", name, open, err)
		}
	}
	if open, err := server.RunIsOpen(ctx, db, started); err != nil || open {
		t.Fatalf("a run the store does not hold is open: %v %v", open, err)
	}
	checkRunOpenWhileStored(ctx, t, db, started)
}

func checkRunOpenWhileStored(ctx context.Context, t *testing.T, db *store.Store, started *orchd.AgentStatusRow) {
	t.Helper()
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d1", AgentKey: "a1", State: "working", StartedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if open, err := server.RunIsOpen(ctx, db, started); err != nil || !open {
		t.Fatalf("a working run is not open: %v %v", open, err)
	}
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d1", AgentKey: "a1", State: "done", StartedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if open, err := server.RunIsOpen(ctx, db, started); err != nil || open {
		t.Fatalf("a done run is open: %v %v", open, err)
	}
}

func TestPromptStatus(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	checkMessagePromptStatus(ctx, t, db)
	checkDispatchPromptStatus(ctx, t, db)
	checkTypedPromptStatus(ctx, t, db)
}

func checkMessagePromptStatus(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	message := &server.PromptDeliveryValue{Action: "message", Id: "m1"}
	status, err := server.PromptStatus(ctx, db, "a1", "hello", message, 7)
	if err != nil || status.State != "working" || status.Task.Ptr() != nil || status.DispatchId.Ptr() != nil {
		t.Fatalf("a message opened a run: %+v %v", status, err)
	}
}

func checkDispatchPromptStatus(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	dispatch := &server.PromptDeliveryValue{Action: "dispatch", Id: "d1"}
	status, err := server.PromptStatus(ctx, db, "a1", "do it", dispatch, 7)
	if err != nil || status.DispatchId.Ptr() == nil || *status.DispatchId.Ptr() != "d1" || status.Task.Ptr() == nil || status.StartedAt.Ptr() == nil || *status.StartedAt.Ptr() != 7 {
		t.Fatalf("a dispatch did not bind its id: %+v %v", status, err)
	}
}

func checkTypedPromptStatus(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	status, err := server.PromptStatus(ctx, db, "a1", "typed", nil, 7)
	if err != nil || status.State == "" || status.Task.Ptr() == nil || status.DispatchId.Ptr() != nil {
		t.Fatalf("a prompt no delivery carried: %+v %v", status, err)
	}
}

func TestEchoedDeliveryMapsARunToADispatch(t *testing.T) {
	prompts := control.NewPrompts()
	if server.EchoedDelivery(prompts, "echo-none", "text") != nil {
		t.Fatal("nothing was typed, yet a delivery was echoed")
	}
	prompts.ExpectEcho("echo-key", control.TypedPrompt{ID: "r1", Kind: "run", Text: "text"})
	got := server.EchoedDelivery(prompts, "echo-key", "text")
	if got == nil || got.Id != "r1" || got.Action != "dispatch" {
		t.Fatalf("delivery = %+v", got)
	}
	prompts.ExpectEcho("echo-key", control.TypedPrompt{ID: "m1", Kind: "message", Text: "other"})
	got = server.EchoedDelivery(prompts, "echo-key", "other")
	if got == nil || got.Id != "m1" || got.Action != "message" {
		t.Fatalf("delivery = %+v", got)
	}
}

func TestRequireOwnDispatch(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	if err := server.RequireOwnDispatch(ctx, db, "a1", &server.PromptDeliveryValue{Action: "answer", Id: "q1"}); err != nil {
		t.Fatalf("an answer binds nothing: %v", err)
	}
	err := server.RequireOwnDispatch(ctx, db, "a1", &server.PromptDeliveryValue{Action: "dispatch", Id: "d1"})
	if err == nil || err.Error() != "delivery d1 is not a dispatch for a1" {
		t.Fatalf("a dispatch with no outbox row: %v", err)
	}
}

func TestResultRecordAndRunFromResult(t *testing.T) {
	ctx, _, db := statusReportStore(t)
	result := types.ResultReport{Text: "all done", FinishedAt: 20, Task: orchd.PatchSet("t"), Cost: orchd.PatchSet(1.5), Turns: orchd.PatchSet(3.0)}
	result.Model = orchd.PatchSet(orchd.ModelRef{Provider: "p", Id: "m"})
	result.Tokens = orchd.PatchSet(orchd.ReportedTokens{Input: 1, Output: 2, CacheRead: 3, CacheWrite: 4})
	checkResultRecord(t, result)
	checkResultRunFields(ctx, t, db, result)
	checkBareResultKeepsRun(ctx, t, db)
}

func checkResultRecord(t *testing.T, result types.ResultReport) {
	t.Helper()
	record, err := server.ResultRecord("a1", result, 99)
	if err != nil {
		t.Fatal(err)
	}
	if string(record["ts"]) != "99" || string(record["key"]) != `"a1"` || string(record["text"]) != `"all done"` {
		t.Fatalf("record = %v", record)
	}
}

func checkResultRunFields(ctx context.Context, t *testing.T, db *store.Store, result types.ResultReport) {
	t.Helper()
	run, err := server.RunFromResult(ctx, db, "d1", "a1", result, 50)
	if err != nil {
		t.Fatal(err)
	}
	if run.State != "done" || run.StartedAt != 50 || !run.FinishedAt.Set || run.FinishedAt.Value != 20 || run.Model != "m" {
		t.Fatalf("run = %+v", run)
	}
	checkResultRunTokens(t, run)
}

func checkResultRunTokens(t *testing.T, run orchd.RunRecord) {
	t.Helper()
	if !run.TokensIn.Set || run.TokensIn.Value != 1 || !run.CacheWrite.Set || run.CacheWrite.Value != 4 || !run.Cost.Set || !run.Turns.Set || run.Result.Ptr() == nil {
		t.Fatalf("run fields lost: %+v", run)
	}
}

func checkBareResultKeepsRun(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	if err := db.UpsertRun(ctx, orchd.RunRecord{DispatchId: "d2", AgentKey: "a1", State: "working", StartedAt: 7, Task: "kept"}); err != nil {
		t.Fatal(err)
	}
	bare := types.ResultReport{Text: "x", FinishedAt: 8}
	run, err := server.RunFromResult(ctx, db, "d2", "a1", bare, 50)
	if err != nil || run.StartedAt != 7 || run.Task != "kept" {
		t.Fatalf("a result with no task lost the run's: %+v %v", run, err)
	}
}

func TestReportsAboutAnAgentTheStoreDoesNotHoldAreRefused(t *testing.T) {
	ctx, orchDir, db := statusReportStore(t)
	state := &server.DaemonState{Wake: server.CreateWakeSignal(), Events: server.NewEvents(), StatusLog: server.NewStatusLog()}
	publish := func(orchd.NotifyEvent) { t.Fatal("a refused report published") }
	if _, err := server.AcceptStatusReport(ctx, state, orchDir, db, control.NewPrompts(), "ghost", types.StatusPatch{}, publish, 1); err == nil || err.Error() != "agent ghost does not exist" {
		t.Fatalf("status: %v", err)
	}
	if _, err := server.AcceptResultReport(ctx, state, orchDir, db, "ghost", types.ResultReport{Text: "x", FinishedAt: 1}, 1); err == nil || err.Error() != "agent ghost does not exist" {
		t.Fatalf("result: %v", err)
	}
	if _, err := server.AcceptPromptReport(ctx, state, orchDir, db, control.NewPrompts(), "ghost", "p", &server.PromptDeliveryValue{Action: "dispatch", Id: "d1"}, publish, 1); err == nil || err.Error() != "delivery d1 is not a dispatch for ghost" {
		t.Fatalf("prompt: %v", err)
	}
	if err := server.OpenLaunchRun(ctx, state, db, "ghost", "p", 1); err == nil {
		t.Fatal("a launch run was opened for an agent the store does not hold")
	}
}

func TestLivenessTickStopsWhenAsked(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tick := server.StartLivenessTick(ctx, &server.DaemonState{Wake: server.CreateWakeSignal(), Events: server.NewEvents(), StatusLog: server.NewStatusLog()}, "", nil, nil, control.NewPrompts(), func() int64 { return 3600000 }, func(orchd.NotifyEvent) {}, nil, func() int64 { return 0 })
	tick.Stop()
	tick.Stop()
}
