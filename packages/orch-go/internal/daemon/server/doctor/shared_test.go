package doctor_test

import (
	"context"
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// The TypeScript commandOutput returns a Promise, so the script records no result. It runs
// the command and resolves {ok: true, output: stdout trimmed}.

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
