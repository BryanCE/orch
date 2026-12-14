package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFleetStatusOfAnEmptyStoreLogsItsPhases(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	logger := logtest.NewRecorder()
	state := &DaemonState{
		Directory: types.OrchDir(dir),
		Store:     handle,
		Services: types.DaemonServices{
			OrchDir:     types.OrchDir(dir),
			Logger:      logger,
			SettingsFor: func(*string) (types.ProjectSettings, error) { return types.ProjectSettings{}, nil },
		},
	}
	fleet, err := FleetStatus(ctx, state, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fleet.Rows) != 0 {
		t.Fatalf("rows = %+v", fleet.Rows)
	}
	phases, logged := logger.Last("status.phases")
	if !logged {
		t.Fatal("the phases were not logged")
	}
	for _, phase := range []string{"leases", "index", "entities", "rows", "names"} {
		if _, spent := phases.Fields[phase]; !spent {
			t.Fatalf("phase %q is missing from %v", phase, phases)
		}
	}
}
