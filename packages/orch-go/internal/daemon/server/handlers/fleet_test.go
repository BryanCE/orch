package handlers

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestRunOfAndAgentStatusOfMissing(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	db := state.Store.Get()
	run, err := RunOf(ctx, db, wire.RunParams{DispatchId: "none"})
	if err != nil || run.Run != nil {
		t.Fatalf("RunOf = %+v, %v", run, err)
	}
	status, err := AgentStatusOf(ctx, db, wire.AgentStatusParams{Target: "none"})
	if err != nil || status.Status != nil {
		t.Fatalf("AgentStatusOf = %+v, %v", status, err)
	}
}

func TestProcessLiveWithoutAProcess(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", orchd.Optional[string]{})
	got, err := ProcessLive(ctx, state.Liveness, db, wire.ProcessLiveParams{Target: "agent-a"})
	if err != nil || got.Live {
		t.Fatalf("ProcessLive = %+v, %v", got, err)
	}
}

func TestRunsOfNoTarget(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	got, err := RunsOf(ctx, state, wire.RunsParams{})
	if err != nil || len(got.Runs) != 0 {
		t.Fatalf("RunsOf = %+v, %v", got, err)
	}
}
