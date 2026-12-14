package server_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTerminalRelaunchParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/terminal-relaunch.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "clearPrompt":
				handle := types.PlacedHandle(parity.Arg[string](t, call, 0))
				input := &keysTaken{}
				pane := server.InputPane{Input: input, Handle: handle}
				if err := server.ClearPrompt(ctx, state, pane); err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, struct {
					Handle string     `json:"handle"`
					Keys   [][]string `json:"keys"`
				}{Handle: string(handle), Keys: input.keys})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

// keysTaken is an agent input that keeps the keys it was sent.
type keysTaken struct{ keys [][]string }

func (*keysTaken) Shell() types.ShellDialect { return types.ShellDialectPosix }
func (*keysTaken) Submit(context.Context, types.PlacedHandle, string) error {
	return nil
}
func (k *keysTaken) SendKeys(_ context.Context, _ types.PlacedHandle, keys []string) error {
	k.keys = append(k.keys, keys)
	return nil
}
func (*keysTaken) Focus(context.Context, types.PlacedHandle) error { return nil }
