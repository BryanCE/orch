package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// traceRecorder is a logger that keeps the fields of each trace record.
type traceRecorder struct {
	traces map[string]map[string]types.LogValue
}

func (r *traceRecorder) SetLevel(types.LogLevel)                                    {}
func (r *traceRecorder) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (r *traceRecorder) Warn(string, map[string]types.LogValue, *types.LogContext)  {}
func (r *traceRecorder) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (r *traceRecorder) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (r *traceRecorder) ForCorrelation(string) types.Logger                         { return r }
func (r *traceRecorder) ForAgent(string) types.Logger                               { return r }
func (r *traceRecorder) Trace(event string, fields map[string]types.LogValue, _ *types.LogContext) {
	r.traces[event] = fields
}

func TestFleetStatusOfAnEmptyStoreLogsItsPhases(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	logger := &traceRecorder{traces: map[string]map[string]types.LogValue{}}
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
	phases, logged := logger.traces["status.phases"]
	if !logged {
		t.Fatal("the phases were not logged")
	}
	for _, phase := range []string{"leases", "index", "entities", "rows", "names"} {
		if _, spent := phases[phase]; !spent {
			t.Fatalf("phase %q is missing from %v", phase, phases)
		}
	}
}
