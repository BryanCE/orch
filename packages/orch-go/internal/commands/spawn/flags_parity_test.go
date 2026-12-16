package spawn_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type worktreeFlagsCall struct {
	Has      []string `json:"has"`
	Provider *string  `json:"provider"`
}

type resolveWorktreeCall struct {
	Wanted           bool                   `json:"wanted"`
	Provider         orchd.Optional[string] `json:"provider"`
	DefaultsWorktree bool                   `json:"defaultsWorktree"`
	Configured       string                 `json:"configured"`
}

func TestSpawnFlagsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/flags.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			checkSpawnFlagsCall(t, call)
		})
	}
}

// checkSpawnFlagsCall replays one recorded call of the TypeScript flags module against the Go port.
func checkSpawnFlagsCall(t *testing.T, call parity.Call) {
	switch call.Fn {
	case "worktreeFlags":
		checkWorktreeFlagsParity(t, call)
	case "resolveWorktreeIntent":
		checkResolveWorktreeParity(t, call)
	case "formFlag":
		checkFormFlagParity(t, call)
	case "resolveLaunchAgent":
		checkResolveLaunchAgentParity(t, call)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

func checkWorktreeFlagsParity(t *testing.T, call parity.Call) {
	input := parity.Arg[worktreeFlagsCall](t, call, 0)
	flags := cli.ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}}
	for _, name := range input.Has {
		flags.Switches[name] = true
	}
	if input.Provider != nil {
		flags.Singles["--worktree-provider"] = *input.Provider
	}
	parity.Same(t, call, spawn.WorktreeFlagsOf(flags))
}

func checkResolveWorktreeParity(t *testing.T, call parity.Call) {
	input := parity.Arg[resolveWorktreeCall](t, call, 0)
	invocation, err := commands.ParseCommand("spawn", nil)
	if err != nil {
		t.Fatal(err)
	}
	settings := types.OrchSettings{}
	settings.Defaults.Worktree = input.DefaultsWorktree
	settings.Worktrees.Provider = orchd.WorktreeProvider(input.Configured)
	at := cli.CommandAt{Command: invocation.Command, Path: invocation.Path}
	got, err := spawn.ResolveWorktreeIntent(at, spawn.WorktreeFlags{Wanted: input.Wanted, Provider: input.Provider}, settings)
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	parity.Same(t, call, got)
}

func checkFormFlagParity(t *testing.T, call parity.Call) {
	args := parity.Arg[[]string](t, call, 0)
	invocation, err := commands.ParseCommand("spawn", args)
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	got, err := spawn.FormFlag(invocation)
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	parity.Same(t, call, got)
}

func checkResolveLaunchAgentParity(t *testing.T, call parity.Call) {
	flags := parity.Arg[types.AgentFlags](t, call, 0)
	settings := parity.Arg[types.OrchSettings](t, call, 1)
	got, err := spawn.ResolveLaunchAgent(flags, settings)
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	parity.Same(t, call, got)
}
