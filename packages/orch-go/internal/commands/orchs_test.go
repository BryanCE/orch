package commands_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestMatchOrchs(t *testing.T) {
	label := "lead"
	orchs := []orchd.PeerOrch{
		{Id: "a1", Name: "alpha", Label: orchd.Some(label), Project: "/work/one", Cwd: "/work/one/src"},
		{Id: "b2", Name: "beta", Project: "/work/two", Cwd: "/work/two"},
	}
	if got := commands.MatchOrchs(orchs, "alpha"); len(got) != 1 || got[0].Id != "a1" {
		t.Fatalf("by name: %v", got)
	}
	if got := commands.MatchOrchs(orchs, "lead"); len(got) != 1 || got[0].Id != "a1" {
		t.Fatalf("by label: %v", got)
	}
	if got := commands.MatchOrchs(orchs, "two"); len(got) != 1 || got[0].Id != "b2" {
		t.Fatalf("by project: %v", got)
	}
	if got := commands.MatchOrchs(orchs, "nobody"); len(got) != 0 {
		t.Fatalf("none: %v", got)
	}
}

func TestOnlyOrch(t *testing.T) {
	if _, err := commands.OnlyOrch(nil, "x"); err == nil || err.Error() != commands.NoOrchs {
		t.Fatalf("got %v", err)
	}
	orchs := []orchd.PeerOrch{{Id: "a", Name: "same", Project: "p"}, {Id: "b", Name: "same", Project: "q"}}
	if _, err := commands.OnlyOrch(orchs, "same"); err == nil {
		t.Fatal("expected ambiguity")
	}
}

func TestOrchRow(t *testing.T) {
	label := "lead"
	row := commands.OrchRow(orchd.PeerOrch{Name: "alpha", Label: orchd.Some(label), Project: "p"})
	if row[0] != "alpha (lead)" || row[2] != "-" {
		t.Fatalf("got %v", row)
	}
}
