package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestStatusEventsParity(t *testing.T) {
	ctx := context.Background()
	orchDir := t.TempDir()
	db, err := store.Open(ctx, orchDir, 0)
	if err != nil {
		t.Fatalf("open parity store: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()

	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/status-events.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			key := parity.Arg[string](t, call, 1)
			switch call.Fn {
			case "eventHost":
				host, err := server.EventHost(ctx, db, key)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, host)
				}
			case "heldAgentHost":
				host, err := server.HeldAgentHost(ctx, db, key)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, host)
				}
			case "harnessEventFromReport":
				reported := parity.Arg[server.ReportedHarnessEvent](t, call, 2)
				summaryChars := parity.Arg[int](t, call, 3)
				event, err := server.HarnessEventFromReport(ctx, db, key, reported, summaryChars)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, event)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
