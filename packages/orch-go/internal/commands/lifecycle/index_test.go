package lifecycle_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStateUntilCarriesTheStatus(t *testing.T) {
	until, err := lifecycle.StateUntil("done")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(until)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"kind":"state","status":"done"}`; string(raw) != want {
		t.Errorf("stateUntil marshals to %s, want %s", raw, want)
	}
}

func TestLifecycleTargetsNamed(t *testing.T) {
	invocation := cli.Invocation{Positional: []string{"a", "b"}}
	targets, all, err := lifecycle.LifecycleTargets(context.Background(), output.New(&strings.Builder{}), types.DaemonClient{}, commands.CallerSelf{}, invocation)
	if err != nil || all || len(targets) != 2 || targets[0] != "a" || targets[1] != "b" {
		t.Fatalf("got %v %v %v", targets, all, err)
	}
}

func TestLifecycleTargetsAllRefusesNonOperator(t *testing.T) {
	invocation := cli.Invocation{Flags: cli.ParsedFlags{Switches: map[string]bool{"--all": true}}}
	if _, _, err := lifecycle.LifecycleTargets(context.Background(), output.New(&strings.Builder{}), types.DaemonClient{}, commands.CallerSelf{}, invocation); err == nil {
		t.Fatal("expected the non-operator refusal")
	}
}
