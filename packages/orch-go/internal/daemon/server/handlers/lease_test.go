package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// leaseTestAgent records one agent, spawned by spawnedBy or a root when that is absent.
func leaseTestAgent(ctx context.Context, t *testing.T, db *store.Store, id types.AgentId, spawnedBy orchd.Optional[string]) {
	t.Helper()
	if err := db.EnsureHarness(ctx, "pi", "pi", nil); err != nil {
		t.Fatal(err)
	}
	// The agent runs on this host: one on a host orch cannot reach counts as live until it ends.
	here, err := hoststest.Here(t).Identity()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.InsertAgent(ctx, types.AgentInput{
		ID: id, SpawnedBy: spawnedBy, HarnessID: "pi", Host: here,
		Cwd: "/work", Name: string(id), CreatedAt: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func expectError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want one containing %q", err, want)
	}
}

func TestResolveTarget(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	_, err := handlers.XResolveTarget(ctx, db, "nobody")
	expectError(t, err, `No agent matches "nobody".`)
	leaseTestAgent(ctx, t, db, "agent-a", orchd.Optional[string]{})
	row, err := handlers.XResolveTarget(ctx, db, "agent-a")
	if err != nil || row.ID != "agent-a" {
		t.Fatalf("ResolveTarget = %v, %v", row, err)
	}
}

func TestDetachAgentUnleased(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(ctx, t, db, "agent-a", orchd.Optional[string]{})
	got, err := handlers.XDetachAgent(ctx, state.Liveness, db, "agent-a", "orch-1", types.LeaseOptions{})
	if err != nil || got.Released || got.Id != "agent-a" || got.Name != "agent-a" {
		t.Fatalf("DetachAgent = %+v, %v", got, err)
	}
}

func TestAdoptAgentRefusals(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(ctx, t, db, "root", orchd.Optional[string]{})
	_, err := handlers.AdoptAgent(ctx, state.Liveness, db, "root", "orch-1", types.LeaseOptions{})
	expectError(t, err, "is a root (a terminal or a harness session); orch adopts only spawned agents.")
	_, err = handlers.AdoptAgent(ctx, state.Liveness, db, "root", "root", types.LeaseOptions{})
	expectError(t, err, "Cannot adopt the calling orch agent root.")
	parent := "root"
	leaseTestAgent(ctx, t, db, "child", orchd.Some(parent))
	leaseTestAgent(ctx, t, db, "orch-1", orchd.Optional[string]{})
	got, err := handlers.AdoptAgent(ctx, state.Liveness, db, "child", "orch-1", types.LeaseOptions{})
	if err != nil || !got.Adopted {
		t.Fatalf("AdoptAgent = %+v, %v", got, err)
	}
	again, err := handlers.AdoptAgent(ctx, state.Liveness, db, "child", "orch-1", types.LeaseOptions{})
	if err != nil || again.Adopted {
		t.Fatalf("AdoptAgent again = %+v, %v", again, err)
	}
}

func TestRenameTarget(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(ctx, t, db, "agent-a", orchd.Optional[string]{})
	caller := "agent-a"
	got, err := handlers.XRenameTarget(ctx, state.Liveness, db, state.Presence, "agent-a", types.AgentId(caller), "renamed")
	if err != nil || got.Id != "agent-a" || got.Name != "renamed" {
		t.Fatalf("RenameTarget = %+v, %v", got, err)
	}
}

func TestReapAgent(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(ctx, t, db, "agent-a", orchd.Optional[string]{})
	got, err := handlers.XReapAgent(ctx, state.Liveness, db, state.Control, "agent-a")
	if err != nil || got.Id != "agent-a" {
		t.Fatalf("ReapAgent = %+v, %v", got, err)
	}
	_, err = handlers.XReapAgent(ctx, state.Liveness, db, state.Control, "agent-a")
	expectError(t, err, `No agent matches "agent-a".`)
}

func TestReapCandidates(t *testing.T) {
	leased := leasedReapOwnershipForTest(t, "orch-1")
	unleased := unleasedReapOwnershipForTest(t, orchd.ReapOwnershipUnleasedReasonNone)
	gone := unleasedReapOwnershipForTest(t, orchd.ReapOwnershipUnleasedReasonHolderGone)
	got, err := handlers.ReapCandidates([]orchd.ReapCandidate{
		{Id: "a", Name: "a", HarnessId: "pi", CreatedAt: 5, Ownership: leased, ProcessLive: true},
		{Id: "b", Name: "b", HarnessId: "pi", CreatedAt: 6, Ownership: unleased, ProcessLive: true},
		{Id: "c", Name: "c", HarnessId: "pi", CreatedAt: 7, Ownership: gone, ProcessLive: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []orchd.ReapCandidateClassification{orchd.ReapCandidateClassificationHeld, orchd.ReapCandidateClassificationIdle, orchd.ReapCandidateClassificationDead}
	for index, candidate := range got {
		if candidate.Classification != want[index] {
			t.Fatalf("candidate %s classified %s, want %s", candidate.Id, candidate.Classification, want[index])
		}
	}
	empty, err := handlers.ReapCandidates(nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("ReapCandidates(nil) = %v, %v", empty, err)
	}
}

func leasedReapOwnershipForTest(t *testing.T, holder string) orchd.ReapOwnership {
	t.Helper()
	var ownership orchd.ReapOwnership
	if err := ownership.FromReapOwnershipLeased(orchd.ReapOwnershipLeased{Holder: holder, Kind: orchd.ReapOwnershipLeasedKindLeased}); err != nil {
		t.Fatal(err)
	}
	return ownership
}

func unleasedReapOwnershipForTest(t *testing.T, reason orchd.ReapOwnershipUnleasedReason) orchd.ReapOwnership {
	t.Helper()
	var ownership orchd.ReapOwnership
	if err := ownership.FromReapOwnershipUnleased(orchd.ReapOwnershipUnleased{Kind: orchd.ReapOwnershipUnleasedKindUnleased, Reason: reason}); err != nil {
		t.Fatal(err)
	}
	return ownership
}

func TestReapForPeerMissing(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	got, err := handlers.XReapForPeer(ctx, state.Liveness, state.Store.Get(), state.Control, "gone")
	if err != nil || len(got) != 0 {
		t.Fatalf("ReapForPeer = %v, %v", got, err)
	}
}

func TestLeaseVerbsNeedAnActor(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	const noRow = "orch has no row for this caller; run orch whoami to register it."
	_, err := handlers.Detach(ctx, state, wire.DetachParams{Target: "x"})
	expectError(t, err, noRow)
	_, err = handlers.Adopt(ctx, state, wire.AdoptParams{})
	expectError(t, err, noRow)
	_, err = handlers.ReapCandidateList(ctx, state, wire.ReapCandidatesParams{})
	expectError(t, err, noRow)
	dead := true
	_, err = handlers.Reap(ctx, state, wire.ReapParams{Dead: orchd.Some(dead)})
	expectError(t, err, noRow)
}

func TestAdoptNamesTargetsOrAll(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	actor := "orch-1"
	_, err := handlers.Adopt(ctx, state, wire.AdoptParams{Actor: actor})
	expectError(t, err, "adopt names its targets or asks for --all")
	all := true
	got, err := handlers.Adopt(ctx, state, wire.AdoptParams{Actor: actor, All: orchd.Some(all)})
	if err != nil || len(got.Results) != 0 {
		t.Fatalf("Adopt --all = %+v, %v", got, err)
	}
}

func TestOrphansEmpty(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	got, err := handlers.Orphans(ctx, state)
	if err != nil || len(got.Agents) != 0 {
		t.Fatalf("Orphans = %+v, %v", got, err)
	}
}

func TestReapNamesATarget(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	_, err := handlers.Reap(ctx, state, wire.ReapParams{})
	expectError(t, err, "reap names a target or asks for --dead")
	actor := "orch-1"
	dead := true
	got, err := handlers.Reap(ctx, state, wire.ReapParams{Actor: actor, Dead: orchd.Some(dead)})
	if err != nil || len(got.Reaped) != 0 {
		t.Fatalf("Reap --dead = %+v, %v", got, err)
	}
}

func TestRenameMissingTarget(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	_, err := handlers.Rename(ctx, state, wire.RenameParams{Target: "nobody", Name: "x"})
	expectError(t, err, `No agent matches "nobody".`)
}

func TestRenameHereMissingAgent(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	_, err := handlers.XRenameHere(ctx, state, types.HereAgent{ID: "ghost", Host: "host-a"}, "worker")
	expectError(t, err, `No agent matches "ghost".`)
}
