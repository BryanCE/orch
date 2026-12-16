package orca_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type orcaParityResult[T any] struct {
	Value T          `json:"value"`
	Calls [][]string `json:"calls"`
}

type orcaParityError struct {
	Error string `json:"error"`
}

type orcaBackendDescription struct {
	ID      types.BackendId    `json:"id"`
	Offers  []types.StdioKind  `json:"offers"`
	Install types.Prerequisite `json:"install"`
}

func TestOrcaBackendParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/orca/index.ts") {
		switch call.Fn {
		case "backend":
			checkOrcaBackendDescription(t, call)
		case "submit", "interrupt", "keys":
			checkOrcaInputParity(t, call)
		case "placementCreate":
			checkOrcaPlacementCreateParity(t, call)
		case "placementSplit":
			checkOrcaPlacementSplitParity(t, call)
		case "inventory":
			checkOrcaInventoryParity(t, call)
		case "screen":
			checkOrcaScreenParity(t, call)
		case "groups":
			checkOrcaGroupsParity(t, call)
		case "move":
			checkOrcaMoveParity(t, call)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func checkOrcaBackendDescription(t *testing.T, call parity.Call) {
	backend := newBackend(&fakeOrca{}, nil)
	parity.Same(t, call, orcaBackendDescription{ID: backend.ID(), Offers: backend.Offers(), Install: backend.Install()})
}

func checkOrcaInputParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{}
	backend := newBackend(f, nil)
	var err error
	switch call.Fn {
	case "submit":
		err = (*backend.Roles().AgentInput).Submit(context.Background(), "h1", "hello")
	case "interrupt":
		err = (*backend.Roles().AgentInput).SendKeys(context.Background(), "h1", []string{"C-c"})
	case "keys":
		err = (*backend.Roles().AgentInput).SendKeys(context.Background(), "h1", []string{"Escape", "C-a", "é"})
	}
	parity.Same(t, call, result(t, json.RawMessage("null"), f.calls, err))
}

func checkOrcaPlacementCreateParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{answers: map[string]string{"terminal create": `{"handle":"h3","tabId":"t2"}`}}
	backend := newBackend(f, nil)
	workspace := "w1"
	placed, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", Workspace: orchd.Some(workspace)})
	parity.Same(t, call, result(t, placed, f.calls, err))
}

func checkOrcaPlacementSplitParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{answers: map[string]string{"terminal split": `{"handle":"h4"}`}}
	backend := newBackend(f, nil)
	target := orca.OrcaHandle("h1")
	direction := types.BackendSplitRight
	placed, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", TargetHandle: &target, Split: orchd.Some(direction)})
	parity.Same(t, call, result(t, placed, f.calls, err))
}

func checkOrcaInventoryParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{answers: map[string]string{"terminal list": terminalList}}
	backend := newBackend(f, nil)
	rows, err := (*backend.Roles().PlacementInventory).List(context.Background())
	parity.Same(t, call, result(t, rows, f.calls, err))
}

func checkOrcaScreenParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{answers: map[string]string{"terminal read": `{"tail":["a","b"]}`}}
	backend := newBackend(f, nil)
	text, err := (*backend.Roles().Screen).Read(context.Background(), "h1", 1)
	parity.Same(t, call, result(t, text, f.calls, err))
}

func checkOrcaGroupsParity(t *testing.T, call parity.Call) {
	f := &fakeOrca{answers: map[string]string{"terminal list": terminalList}}
	backend := newBackend(f, nil)
	groups, err := (*backend.Roles().GroupHome).List(context.Background())
	parity.Same(t, call, result(t, groups, f.calls, err))
}

func checkOrcaMoveParity(t *testing.T, call parity.Call) {
	backend := newBackend(&fakeOrca{}, nil)
	group := "t2"
	err := (*backend.Roles().GroupHome).Move(context.Background(), types.MoveRequest[orca.OrcaHandle]{Handle: "h1", Group: orchd.Some(group), Split: types.BackendSplitRight})
	parity.Same(t, call, result(t, json.RawMessage("null"), [][]string{}, err))
}

func result[T any](t *testing.T, value T, calls [][]string, err error) orcaParityResult[json.RawMessage] {
	t.Helper()
	if err != nil {
		encoded, marshalErr := json.Marshal(orcaParityError{Error: err.Error()})
		if marshalErr != nil {
			t.Fatalf("marshal error result: %v", marshalErr)
		}
		return orcaParityResult[json.RawMessage]{Value: encoded, Calls: calls}
	}
	encoded, marshalErr := json.Marshal(value)
	if marshalErr != nil {
		t.Fatalf("marshal parity result: %v", marshalErr)
	}
	return orcaParityResult[json.RawMessage]{Value: encoded, Calls: calls}
}
