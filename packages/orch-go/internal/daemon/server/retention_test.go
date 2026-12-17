package server_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

func openRetentionStore(t *testing.T) (types.OrchDir, *store.Store, *presence.Book) {
	t.Helper()
	dir := types.OrchDir(t.TempDir())
	handle := storetest.Handle(t, string(dir))
	return dir, handle.Get(), presence.NewBook(handle, dir, processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {})
}

func TestSweepExpiredRowsRemovesAnExpiredLog(t *testing.T) {
	dir, db, book := openRetentionStore(t)
	file := log.LogFile(dir)
	if err := os.WriteFile(file, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-10 * 24 * time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	counts := server.SweepExpiredRows(context.Background(), dir, db, book, registry.NewRegistryOf(), server.SweepSettings{Retention: types.OrchSettingsRetention{QueueDays: 1, EventsDays: 1, RunsDays: 1, OutboxDays: 1, ControlOutcomesDays: 1, LogsDays: 1}}, time.Now(), nil)
	if counts.Logs != 1 {
		t.Fatalf("logs swept = %d, want 1", counts.Logs)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("log still there: %v", err)
	}
}

func TestSweepExpiredRowsRemovesAnOversizedLog(t *testing.T) {
	dir, db, book := openRetentionStore(t)
	file := log.LogFile(dir)
	if err := os.WriteFile(file, []byte(strings.Repeat("x", server.Orch_log_max_bytes+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	counts := server.SweepExpiredRows(context.Background(), dir, db, book, registry.NewRegistryOf(), server.SweepSettings{Retention: types.OrchSettingsRetention{QueueDays: 1, EventsDays: 1, RunsDays: 1, OutboxDays: 1, ControlOutcomesDays: 1, LogsDays: 1}}, time.Now(), nil)
	if counts.Logs != 1 {
		t.Fatalf("logs swept = %d, want 1", counts.Logs)
	}
}

func TestSweepExpiredRowsKeepsAFreshLog(t *testing.T) {
	dir, db, book := openRetentionStore(t)
	file := log.LogFile(dir)
	if err := os.WriteFile(file, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	counts := server.SweepExpiredRows(context.Background(), dir, db, book, registry.NewRegistryOf(), server.SweepSettings{Retention: types.OrchSettingsRetention{QueueDays: 1, EventsDays: 1, RunsDays: 1, OutboxDays: 1, ControlOutcomesDays: 1, LogsDays: 1}}, time.Now(), nil)
	if counts != (types.SweepCounts{}) {
		t.Fatalf("counts = %+v, want none", counts)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("fresh log removed: %v", err)
	}
}

func TestOrchLogMaxBytesIsTenMebibytes(t *testing.T) {
	if server.Orch_log_max_bytes != 10*units.BytesPerMiB {
		t.Fatalf("ORCH_LOG_MAX_BYTES = %d", server.Orch_log_max_bytes)
	}
}
