package spawn_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestResolveSpawnNamesParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/commands/spawn/names.ts") {
		if testCall.Fn != "resolveSpawnNames" {
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
		got, err := spawn.ResolveSpawnNames(parity.Arg[cli.CommandAt](t, testCall, 0), parity.Arg[[]string](t, testCall, 1))
		if err != nil {
			parity.SameError(t, testCall, err)
		} else {
			parity.Same(t, testCall, got)
		}
	}
}

func TestResolveSpawnNamesCopiesNames(t *testing.T) {
	at := cli.CommandAt{Command: orchd.CommandSpec{}, Path: []string{"spawn"}}
	names := []string{"alpha"}
	got, err := spawn.ResolveSpawnNames(at, names)
	if err != nil {
		t.Fatal(err)
	}
	got[0] = "changed"
	if names[0] != "alpha" {
		t.Fatalf("input was mutated: %v", names)
	}
}
