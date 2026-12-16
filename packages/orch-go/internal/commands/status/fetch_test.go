package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func kindOf(kind string) orchd.Optional[orchd.CallerKind] {
	value := orchd.CallerKind(kind)
	return orchd.Some(value)
}

func TestRowCounts(t *testing.T) {
	backend := "tmux"
	rows := []status.StatusRow{
		{Key: "t1", Kind: kindOf("operator"), Alive: true},
		{Key: "t2", Kind: kindOf("operator"), Alive: true},
		{Key: "s1", Kind: kindOf("session"), Alive: true},
		{Key: "s2", Kind: kindOf("session"), Alive: false},
		{Key: "a1", Kind: kindOf("agent"), Alive: true, Managed: true, Owned: true},
		{Key: "a2", Kind: kindOf("agent"), Alive: true, Managed: true, Owned: false, Backend: orchd.Some(backend)},
		{Key: "a3", Kind: kindOf("agent"), Alive: false, Managed: true},
	}
	caller := "t2"
	got := status.RowCounts(rows, orchd.Some(caller))
	if got.Alive != 5 || got.OtherLive != 1 || !got.BackendAnswered {
		t.Fatalf("got = %+v", got)
	}
	if !got.Roots.Terminals.Yours || got.Roots.Terminals.Others != 1 || got.Roots.Sessions.Yours || got.Roots.Sessions.Others != 1 {
		t.Fatalf("roots = %+v", got.Roots)
	}
	empty := status.RowCounts(nil, orchd.Optional[string]{})
	if empty.Alive != 0 || empty.OtherLive != 0 || empty.BackendAnswered || empty.Roots.Terminals.Yours {
		t.Fatalf("empty = %+v", empty)
	}
}

func TestSnapshotCountsNormalizedRows(t *testing.T) {
	fleet := status.FleetStatus{Names: status.EmptyFleetNames, Rows: []status.StatusRow{{Key: "a", Kind: kindOf("agent"), Alive: true, Managed: true}}}
	got := status.Snapshot(fleet, orchd.Optional[string]{})
	if got.AgentsSeen != 1 || got.Alive != 1 || got.OtherLive != 1 || len(got.Names.Agents) != 0 {
		t.Fatalf("got = %+v", got)
	}
}

func TestSpansHosts(t *testing.T) {
	one := status.StatusRow{}
	one.Host.Id = "a"
	two := status.StatusRow{}
	two.Host.Id = "b"
	if status.SpansHosts([]status.StatusRow{one, one}) || status.SpansHosts(nil) {
		t.Fatal("one host does not span")
	}
	if !status.SpansHosts([]status.StatusRow{one, two}) {
		t.Fatal("two hosts span")
	}
}
