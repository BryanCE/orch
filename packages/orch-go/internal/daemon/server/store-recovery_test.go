package server

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type recoveryLogger struct {
	event  string
	fields map[string]types.LogValue
}

func (l *recoveryLogger) SetLevel(types.LogLevel)                                    {}
func (l *recoveryLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recoveryLogger) Warn(event string, fields map[string]types.LogValue, _ *types.LogContext) {
	l.event, l.fields = event, fields
}
func (l *recoveryLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (l *recoveryLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recoveryLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recoveryLogger) ForCorrelation(string) types.Logger                         { return l }
func (l *recoveryLogger) ForAgent(string) types.Logger                               { return l }

func TestReopenReplacedStoreLogsAndReopens(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	logger := &recoveryLogger{}
	if err := ReopenReplacedStore(ctx, handle, types.OrchDir(dir), logger); err != nil {
		t.Fatal(err)
	}
	if logger.event != "store.replaced" {
		t.Fatalf("event = %q", logger.event)
	}
	var path string
	if err := json.Unmarshal(logger.fields["path"], &path); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "orch.db"); path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
	var count int
	if err := json.Unmarshal(logger.fields["bridgesDropped"], &count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("bridgesDropped = %d, want 0", count)
	}
}
