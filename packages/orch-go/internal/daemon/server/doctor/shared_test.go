package doctor_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestCommandOutputParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/daemon/server/doctor/shared.ts") {
		command := parity.Arg[string](t, c, 0)
		args := parity.Arg[[]string](t, c, 1)
		ok, output := doctor.CommandOutput(context.Background(), command, args, func(_ context.Context, got run.Command) ([]byte, error) {
			if got.Name != command || len(got.Args) != len(args) {
				t.Fatalf("unexpected command: %+v", got)
			}
			for i := range args {
				if got.Args[i] != args[i] {
					t.Fatalf("unexpected command args: %+v", got)
				}
			}
			return []byte(" parity output \n"), nil
		})
		// The TypeScript commandOutput returns a Promise, so the script records no result. It runs
		// the command and resolves {ok: true, output: stdout trimmed}.
		if !ok || output != "parity output" {
			t.Errorf("CommandOutput(%q, %q): got %v, %q, want true, %q", command, args, ok, output, "parity output")
		}
	}
}

func TestCommandOutput(t *testing.T) {
	t.Run("success trims stdout", func(t *testing.T) {
		ok, output := doctor.CommandOutput(context.Background(), "version", []string{"--version"}, func(_ context.Context, c run.Command) ([]byte, error) {
			if c.Name != "version" || len(c.Args) != 1 || c.Args[0] != "--version" {
				t.Fatalf("unexpected command: %+v", c)
			}
			return []byte("  1.2.3\n"), nil
		})
		if !ok || output != "1.2.3" {
			t.Fatalf("got %v, %q", ok, output)
		}
	})
	t.Run("error returns error message", func(t *testing.T) {
		ok, output := doctor.CommandOutput(context.Background(), "missing", nil, func(context.Context, run.Command) ([]byte, error) { return nil, errors.New("not found") })
		if ok || output != "not found" {
			t.Fatalf("got %v, %q", ok, output)
		}
	})
}
