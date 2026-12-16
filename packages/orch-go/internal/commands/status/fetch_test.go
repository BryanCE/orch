package status

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func kindOf(kind string) *orchd.CallerKind {
	value := orchd.CallerKind(kind)
	return &value
}

func TestRowCounts(t *testing.T) {
	backend := "tmux"
	rows := []statusRow{
		{Key: "t1", Kind: orchd.OfPointer(kindOf("operator")), Alive: true},
		{Key: "t2", Kind: orchd.OfPointer(kindOf("operator")), Alive: true},
		{Key: "s1", Kind: orchd.OfPointer(kindOf("session")), Alive: true},
		{Key: "s2", Kind: orchd.OfPointer(kindOf("session")), Alive: false},
		{Key: "a1", Kind: orchd.OfPointer(kindOf("agent")), Alive: true, Managed: true, Owned: true},
		{Key: "a2", Kind: orchd.OfPointer(kindOf("agent")), Alive: true, Managed: true, Owned: false, Backend: orchd.Some(backend)},
		{Key: "a3", Kind: orchd.OfPointer(kindOf("agent")), Alive: false, Managed: true},
	}
	caller := "t2"
	got := RowCounts(rows, orchd.Some(caller))
	if got.Alive != 5 || got.OtherLive != 1 || !got.BackendAnswered {
		t.Fatalf("got = %+v", got)
	}
	if !got.Roots.Terminals.Yours || got.Roots.Terminals.Others != 1 || got.Roots.Sessions.Yours || got.Roots.Sessions.Others != 1 {
		t.Fatalf("roots = %+v", got.Roots)
	}
	empty := RowCounts(nil, orchd.Optional[string]{})
	if empty.Alive != 0 || empty.OtherLive != 0 || empty.BackendAnswered || empty.Roots.Terminals.Yours {
		t.Fatalf("empty = %+v", empty)
	}
}

func TestSnapshotCountsNormalizedRows(t *testing.T) {
	fleet := FleetStatus{Names: emptyFleetNames, Rows: []statusRow{{Key: "a", Kind: orchd.OfPointer(kindOf("agent")), Alive: true, Managed: true}}}
	got := snapshot(fleet, orchd.Optional[string]{})
	if got.AgentsSeen != 1 || got.Alive != 1 || got.OtherLive != 1 || len(got.Names.Agents) != 0 {
		t.Fatalf("got = %+v", got)
	}
}

func TestSpansHosts(t *testing.T) {
	one := statusRow{}
	one.Host.Id = "a"
	two := statusRow{}
	two.Host.Id = "b"
	if spansHosts([]statusRow{one, one}) || spansHosts(nil) {
		t.Fatal("one host does not span")
	}
	if !spansHosts([]statusRow{one, two}) {
		t.Fatal("two hosts span")
	}
}
