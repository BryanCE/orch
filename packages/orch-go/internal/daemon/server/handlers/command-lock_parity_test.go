package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCommandLockParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/command-lock.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "lockCommand":
				params := parity.Arg[handlers.LockRequest](t, call, 0)
				got, err := handlers.LockCommand(state, ctx, state.Store.Get(), state.Presence, handlers.LockSettings{
					LockedCommands: types.OrchSettingsCommandPolicy{Commands: []string{"bun test"}, AppliesTo: []types.Role{"slave"}},
					LockWaitMs:     1000,
				}, params, false, func(orchd.NotifyEvent) {})
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
