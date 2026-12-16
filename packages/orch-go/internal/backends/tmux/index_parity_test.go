package tmux_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// homeReplying is a tmux backend whose home commands answer reply, or fail with failure when it is set.
// Every argv it is asked to run is appended to argv.
func homeReplying(reply string, failure *string, argv *[][]string) *tmux.TmuxBackend {
	observe := func(types.ToolExecRecord) {}
	homeExec := func(_ context.Context, args []string) (string, error) {
		*argv = append(*argv, args)
		if failure != nil {
			return "", errors.New(*failure)
		}
		return reply, nil
	}
	return tmux.TmuxBackendOf(nil, func(string) string { return "" }, homeExec, observe, time.Now)
}

func TestTmuxBackendParity(t *testing.T) {
	ctx := context.Background()
	noEnv := func(string) string { return "" }
	for _, call := range parity.Calls(t, "scripts/parity/backends/tmux/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "tmuxBackend.id":
				parity.Same(t, call, tmux.NewTmuxBackend(noEnv, time.Now, func(types.ToolExecRecord) {}).ID())
			case "tmuxBackend.offers":
				parity.Same(t, call, tmux.NewTmuxBackend(noEnv, time.Now, func(types.ToolExecRecord) {}).Offers())
			case "tmuxBackend.install":
				parity.Same(t, call, tmux.NewTmuxBackend(noEnv, time.Now, func(types.ToolExecRecord) {}).Install())
			case "createHome":
				reply := parity.Arg[string](t, call, 0)
				failure := parity.Arg[*string](t, call, 1)
				subject, err := types.ParseHomeSubject(call.Args[2])
				if err != nil {
					t.Fatal(err)
				}
				request := parity.Arg[types.CreateHomeRequest](t, call, 3)
				var argv [][]string
				home, err := (*homeReplying(reply, failure, &argv).Roles().SpaceHome).Create(ctx, subject, request)
				parity.SameResult(t, call, map[string]any{"home": home, "argv": argv}, err)
			case "listHomes":
				reply := parity.Arg[string](t, call, 0)
				failure := parity.Arg[*string](t, call, 1)
				var argv [][]string
				homes, err := (*homeReplying(reply, failure, &argv).Roles().SpaceHome).List(ctx)
				parity.SameResult(t, call, map[string]any{"homes": homes, "argv": argv}, err)
			case "renameHome":
				failure := parity.Arg[*string](t, call, 0)
				coordinate := parity.Arg[string](t, call, 1)
				label := parity.Arg[string](t, call, 2)
				var argv [][]string
				err := (*homeReplying("", failure, &argv).Roles().SpaceHome).Rename(ctx, coordinate, label)
				parity.SameResult(t, call, map[string]any{"argv": argv}, err)
			case "closeHome":
				failure := parity.Arg[*string](t, call, 0)
				coordinate := parity.Arg[string](t, call, 1)
				var argv [][]string
				err := (*homeReplying("", failure, &argv).Roles().SpaceHome).Close(ctx, coordinate)
				parity.SameResult(t, call, map[string]any{"argv": argv}, err)
			case "focusHome":
				failure := parity.Arg[*string](t, call, 0)
				coordinate := parity.Arg[string](t, call, 1)
				var argv [][]string
				err := (*homeReplying("", failure, &argv).Roles().SpaceHome).Focus(ctx, coordinate)
				parity.SameResult(t, call, map[string]any{"argv": argv}, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
