package server_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// emptyFleet is the fleet status over an empty store, with empty settings, a recording logger and a clock
// that stands still.
func emptyFleet(t *testing.T) (*server.Fleet, *logtest.Recorder) {
	t.Helper()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	book := presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {})
	logger := logtest.NewRecorder()
	settings := func() (types.OrchSettings, error) { return types.OrchSettings{}, nil }
	still := func() time.Time { return time.UnixMilli(0) }
	return server.NewFleet(&links.Held{}, handle, book, processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), entities.NewCensus(registry.NewRegistryOf()), settings, "", logger, still), logger
}

func TestFleetBuildOfAnEmptyStoreLapsEachPhase(t *testing.T) {
	fleet, _ := emptyFleet(t)
	phases := []string{}
	status, err := fleet.Build(context.Background(), orchd.Optional[string]{}, func(phase string) { phases = append(phases, phase) })
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Rows) != 0 {
		t.Fatalf("rows = %d, want 0", len(status.Rows))
	}
	want := []string{"leases", "index", "entities", "rows", "names"}
	if !reflect.DeepEqual(phases, want) {
		t.Fatalf("phases = %v, want %v", phases, want)
	}
}

func TestFleetStatusOfAnEmptyStoreLogsItsPhases(t *testing.T) {
	fleet, logger := emptyFleet(t)
	status, err := fleet.Status(context.Background(), orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Rows) != 0 {
		t.Fatalf("rows = %+v", status.Rows)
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

func TestProcessLookupUnknownAgent(t *testing.T) {
	lookup := server.ProcessLookup(context.Background(), hoststest.Here(t), nil, nil, nil)
	process, err := lookup("nobody")
	if err != nil {
		t.Fatal(err)
	}
	if process != nil {
		t.Fatalf("process = %v, want nil for an agent with no view", process)
	}
}
