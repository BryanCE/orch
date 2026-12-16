package entities_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestResolvePureFunctions(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/entities/resolve.ts") {
		if call.Fn != "refuseForeignTarget" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.SameError(t, call, entities.RefuseForeignTarget(parity.Arg[string](t, call, 0)))
	}
}

func TestMatchInPool(t *testing.T) {
	pane := "pane-1"
	name := "worker"
	agent := "harness-agent"
	pool := []orchd.Entity{
		{Key: "agent:alpha", PaneId: orchd.Some(pane), Name: orchd.Some(name), Agent: orchd.Some(agent)},
		{Key: "agent:beta"},
	}
	for _, target := range []string{"agent:alpha", "pane-1", "alpha", "harness-agent", "worker"} {
		entity, err := entities.MatchInPool(pool, target)
		if err != nil {
			t.Fatalf("matchInPool(%q): %v", target, err)
		}
		if entity == nil || entity.Key != "agent:alpha" {
			t.Fatalf("matchInPool(%q) = %#v, want agent:alpha", target, entity)
		}
	}
	if entity, err := entities.MatchInPool(pool, "missing"); err != nil || entity != nil {
		t.Fatalf("missing target = %#v, %v; want nil, nil", entity, err)
	}
}

func TestNameHoldersPrefersRunning(t *testing.T) {
	name := "reused"
	pool := []orchd.Entity{
		{Key: "old", Name: orchd.Some(name), Ended: true},
		{Key: "current", Name: orchd.Some(name)},
	}
	got := entities.NameHolders(pool, name)
	if len(got) != 1 || got[0].Key != "current" {
		t.Fatalf("nameHolders = %#v, want current only", got)
	}
}
