package spawn_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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
