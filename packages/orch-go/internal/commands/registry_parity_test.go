package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type invocationParityView struct {
	Command    orchd.CommandSpec             `json:"command"`
	Path       []string                      `json:"path"`
	Positional []string                      `json:"positional"`
	Undeclared map[string]cli.UndeclaredFlag `json:"undeclared"`
}

func invocationView(invocation cli.Invocation) invocationParityView {
	return invocationParityView{
		Command: invocation.Command, Path: invocation.Path,
		Positional: invocation.Positional, Undeclared: invocation.Undeclared,
	}
}

func TestRegistryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/registry.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			runRegistryCall(t, call)
		})
	}
}

// runRegistryCall runs one registry parity function and compares its result with the TypeScript side.
func runRegistryCall(t *testing.T, call parity.Call) {
	switch call.Fn {
	case "commandSpec":
		word := parity.Arg[string](t, call, 0)
		parity.Same(t, call, specOf(t, word))
	case "parseCommandWithoutPositionals":
		name := parity.Arg[string](t, call, 0)
		args := parity.Arg[[]string](t, call, 1)
		invocation, _, err := commands.ParseCommandWithoutPositionals(name, args)
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, invocationView(invocation))
	case "parseCommand":
		name := parity.Arg[string](t, call, 0)
		args := parity.Arg[[]string](t, call, 1)
		invocation, err := commands.ParseCommand(name, args)
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, invocationView(invocation))
	case "parseCommandJson":
		name := parity.Arg[string](t, call, 0)
		args := parity.Arg[[]string](t, call, 1)
		invocation, jsonOut, err := commands.ParseCommandJson(name, args)
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, struct {
			Invocation invocationParityView `json:"invocation"`
			JSON       bool                 `json:"json"`
		}{invocationView(invocation), jsonOut})
	case "twoWords":
		invocation := parity.Arg[cli.Invocation](t, call, 0)
		first, second, err := commands.TwoWords(invocation)
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, []string{first, second})
	case "firstPositional":
		invocation := parity.Arg[cli.Invocation](t, call, 0)
		word, err := commands.FirstPositional(invocation)
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, word)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}
