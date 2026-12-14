package spawn

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type worktreeFlagsCall struct {
	Has      []string `json:"has"`
	Provider *string  `json:"provider"`
}

type resolveWorktreeCall struct {
	At struct {
		Command orchd.CommandSpec `json:"command"`
		Path    []string          `json:"path"`
	} `json:"at"`
	Flags    WorktreeFlags      `json:"flags"`
	Settings types.OrchSettings `json:"settings"`
}

func TestSpawnFlagsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/flags.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "worktreeFlags":
				input := parity.Arg[worktreeFlagsCall](t, call, 0)
				store := map[string]any{}
				for _, name := range input.Has {
					store[name] = true
				}
				if input.Provider != nil {
					store["--worktree-provider"] = *input.Provider
				}
				parity.Same(t, call, WorktreeFlagsOf(cli.ParsedFlags{Store: store}))
			case "resolveWorktreeIntent":
				input := parity.Arg[resolveWorktreeCall](t, call, 0)
				at := cli.CommandAt{Command: input.At.Command, Path: input.At.Path}
				got, err := ResolveWorktreeIntent(at, input.Flags, input.Settings)
				if err != nil {
					parity.Same(t, call, err)
				} else {
					parity.Same(t, call, got)
				}
			case "formFlag":
				args := parity.Arg[[]string](t, call, 0)
				invocation, err := commands.ParseCommand("spawn", args)
				if err != nil {
					parity.Same(t, call, err)
					return
				}
				got, err := FormFlag(invocation)
				if err != nil {
					parity.Same(t, call, err)
				} else {
					parity.Same(t, call, got)
				}
			case "resolveLaunchAgent":
				flags := parity.Arg[types.AgentFlags](t, call, 0)
				settings := parity.Arg[types.OrchSettings](t, call, 1)
				got, err := ResolveLaunchAgent(flags, settings)
				if err != nil {
					parity.Same(t, call, err)
				} else {
					parity.Same(t, call, got)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
