package handlers

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// leaseTestState opens an empty store and the daemon state over it.
func leaseTestState(t *testing.T) (context.Context, *server.DaemonState) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	return ctx, &server.DaemonState{Directory: types.OrchDir(dir), Store: handle}
}

// leaseTestAgent records one agent, spawned by spawnedBy or a root when that is nil.
func leaseTestAgent(t *testing.T, ctx context.Context, db *store.Store, id string, spawnedBy *string) {
	t.Helper()
	if err := db.EnsureHarness(ctx, "pi", "pi", nil); err != nil {
		t.Fatal(err)
	}
	// The agent runs on this host: one on a host orch cannot reach counts as live until it ends.
	here, err := hosts.HostIdentity()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.InsertAgent(ctx, types.AgentInput{
		ID: id, SpawnedBy: spawnedBy, HarnessID: "pi", Host: here,
		Cwd: "/work", Name: id, CreatedAt: 1,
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
	ctx, state := leaseTestState(t)
	db := state.Store.Get()
	_, err := ResolveTarget(ctx, db, "nobody")
	expectError(t, err, `No agent matches "nobody".`)
	leaseTestAgent(t, ctx, db, "agent-a", nil)
	row, err := ResolveTarget(ctx, db, "agent-a")
	if err != nil || row.ID != "agent-a" {
		t.Fatalf("ResolveTarget = %v, %v", row, err)
	}
}

func TestDetachAgentUnleased(t *testing.T) {
	ctx, state := leaseTestState(t)
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", nil)
	got, err := DetachAgent(ctx, db, "agent-a", "orch-1", types.LeaseOptions{})
	if err != nil || got.Released || got.Id != "agent-a" || got.Name != "agent-a" {
		t.Fatalf("DetachAgent = %+v, %v", got, err)
	}
}

func TestAdoptAgentRefusals(t *testing.T) {
	ctx, state := leaseTestState(t)
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "root", nil)
	_, err := AdoptAgent(ctx, db, "root", "orch-1", types.LeaseOptions{})
	expectError(t, err, "is a root (a terminal or a harness session); orch adopts only spawned agents.")
	_, err = AdoptAgent(ctx, db, "root", "root", types.LeaseOptions{})
	expectError(t, err, "Cannot adopt the calling orch agent root.")
	parent := "root"
	leaseTestAgent(t, ctx, db, "child", &parent)
	leaseTestAgent(t, ctx, db, "orch-1", nil)
	got, err := AdoptAgent(ctx, db, "child", "orch-1", types.LeaseOptions{})
	if err != nil || !got.Adopted {
		t.Fatalf("AdoptAgent = %+v, %v", got, err)
	}
	again, err := AdoptAgent(ctx, db, "child", "orch-1", types.LeaseOptions{})
	if err != nil || again.Adopted {
		t.Fatalf("AdoptAgent again = %+v, %v", again, err)
	}
}

func TestRenameTarget(t *testing.T) {
	ctx, state := leaseTestState(t)
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", nil)
	caller := "agent-a"
	got, err := RenameTarget(ctx, db, "agent-a", &caller, "renamed")
	if err != nil || got.Id != "agent-a" || got.Name != "renamed" {
		t.Fatalf("RenameTarget = %+v, %v", got, err)
	}
}

func TestLeasedAgents(t *testing.T) {
	ctx, state := leaseTestState(t)
	rows, err := LeasedAgents(ctx, state.Store.Get(), "orch-1")
	if err != nil || len(rows) != 0 {
		t.Fatalf("LeasedAgents = %v, %v", rows, err)
	}
}

func TestReapAgent(t *testing.T) {
	ctx, state := leaseTestState(t)
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", nil)
	got, err := ReapAgent(ctx, db, "agent-a")
	if err != nil || got.Id != "agent-a" {
		t.Fatalf("ReapAgent = %+v, %v", got, err)
	}
	_, err = ReapAgent(ctx, db, "agent-a")
	expectError(t, err, `No agent matches "agent-a".`)
}

func TestReapCandidates(t *testing.T) {
	got, err := ReapCandidates([]types.ReapCandidateInput{
		{Id: "a", Name: "a", HarnessId: "pi", CreatedAt: 5, Ownership: ReapOwnershipLeased{Holder: "orch-1"}, ProcessLive: true},
		{Id: "b", Name: "b", HarnessId: "pi", CreatedAt: 6, Ownership: ReapOwnershipUnleased{Reason: "none"}, ProcessLive: true},
		{Id: "c", Name: "c", HarnessId: "pi", CreatedAt: 7, Ownership: ReapOwnershipUnleased{Reason: "holder-gone"}, ProcessLive: false},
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
	empty, err := ReapCandidates(nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("ReapCandidates(nil) = %v, %v", empty, err)
	}
}

func TestReapForPeerMissing(t *testing.T) {
	ctx, state := leaseTestState(t)
	got, err := ReapForPeer(ctx, state.Store.Get(), "gone")
	if err != nil || len(got) != 0 {
		t.Fatalf("ReapForPeer = %v, %v", got, err)
	}
}

func TestLeaseVerbsNeedAnActor(t *testing.T) {
	ctx, state := leaseTestState(t)
	const noRow = "orch has no row for this caller; run orch whoami to register it."
	_, err := Detach(ctx, state, wire.DetachParams{Target: "x"})
	expectError(t, err, noRow)
	_, err = Adopt(ctx, state, wire.AdoptParams{})
	expectError(t, err, noRow)
	_, err = ReapCandidateList(ctx, state, wire.ReapCandidatesParams{})
	expectError(t, err, noRow)
	dead := true
	_, err = Reap(ctx, state, wire.ReapParams{Dead: &dead})
	expectError(t, err, noRow)
}

func TestAdoptNamesTargetsOrAll(t *testing.T) {
	ctx, state := leaseTestState(t)
	actor := "orch-1"
	_, err := Adopt(ctx, state, wire.AdoptParams{Actor: &actor})
	expectError(t, err, "adopt names its targets or asks for --all")
	all := true
	got, err := Adopt(ctx, state, wire.AdoptParams{Actor: &actor, All: &all})
	if err != nil || len(got.Results) != 0 {
		t.Fatalf("Adopt --all = %+v, %v", got, err)
	}
}

func TestOrphansEmpty(t *testing.T) {
	ctx, state := leaseTestState(t)
	got, err := Orphans(ctx, state)
	if err != nil || len(got.Agents) != 0 {
		t.Fatalf("Orphans = %+v, %v", got, err)
	}
}

func TestReapNamesATarget(t *testing.T) {
	ctx, state := leaseTestState(t)
	_, err := Reap(ctx, state, wire.ReapParams{})
	expectError(t, err, "reap names a target or asks for --dead")
	actor := "orch-1"
	dead := true
	got, err := Reap(ctx, state, wire.ReapParams{Actor: &actor, Dead: &dead})
	if err != nil || len(got.Reaped) != 0 {
		t.Fatalf("Reap --dead = %+v, %v", got, err)
	}
}

func TestRenameMissingTarget(t *testing.T) {
	ctx, state := leaseTestState(t)
	_, err := Rename(ctx, state, wire.RenameParams{Target: "nobody", Name: "x"})
	expectError(t, err, `No agent matches "nobody".`)
}

func TestRenameHereMissingAgent(t *testing.T) {
	ctx, state := leaseTestState(t)
	_, err := RenameHere(ctx, state, types.HereAgent{ID: "ghost", Host: "host-a"}, "worker")
	expectError(t, err, `No agent matches "ghost".`)
}
