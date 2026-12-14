package server

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBuildFleetStatusEmptyStore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	phases := []string{}
	status, err := BuildFleetStatus(ctx, types.OrchDir(dir), db, types.OrchSettings{}, fleetStatusOptions{
		OnPhase: func(phase string) { phases = append(phases, phase) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Rows) != 0 {
		t.Fatalf("rows = %d, want 0", len(status.Rows))
	}
	want := []string{"index", "entities", "rows", "names"}
	if !reflect.DeepEqual(phases, want) {
		t.Fatalf("phases = %v, want %v", phases, want)
	}
}

func TestProcessLookupUnknownAgent(t *testing.T) {
	lookup := processLookup(context.Background(), nil, nil, nil)
	process, err := lookup("nobody")
	if err != nil {
		t.Fatal(err)
	}
	if process != nil {
		t.Fatalf("process = %v, want nil for an agent with no view", process)
	}
}
