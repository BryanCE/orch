// Every orch command, read from orchd.CLI, the catalogue the TypeScript registry generates. The parser reads the flags; `orch help` and every usage line read all of it.
package commands

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CommandSpec returns the top-level spec a command word names, by name or alias, or nil.
func CommandSpec(word string) (*orchd.CommandSpec, error) {
	catalogue, err := orchd.CLI()
	if err != nil {
		return nil, err
	}
	return cli.FindByNameOrAlias(catalogue.Commands, word, func(spec orchd.CommandSpec) string { return spec.Name }, func(spec orchd.CommandSpec) []string { return spec.Aliases }), nil
}

// ParseCommand parses a command's own argv against its spec. The one parse every `cmd*` does first.
func ParseCommand(name string, args []string) (cli.Invocation, error) {
	spec, err := CommandSpec(name)
	if err != nil {
		return cli.Invocation{}, err
	}
	if spec == nil {
		return cli.Invocation{}, fmt.Errorf("no command spec named %s", name)
	}
	catalogue, err := orchd.CLI()
	if err != nil {
		return cli.Invocation{}, err
	}
	return cli.ParseInvocation(*spec, args, catalogue.GlobalFlags)
}

// ParseCommandWithoutPositionals parses a command whose grammar has no positional arguments.
func ParseCommandWithoutPositionals(name string, args []string) (cli.Invocation, cli.ParsedFlags, error) {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return cli.Invocation{}, cli.ParsedFlags{}, err
	}
	flags, err := cli.NoPositionals(invocation)
	if err != nil {
		return cli.Invocation{}, cli.ParsedFlags{}, err
	}
	return invocation, flags, nil
}

// ParseCommandJson parses a command and reports whether --json is set.
func ParseCommandJson(name string, args []string) (cli.Invocation, bool, error) {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return cli.Invocation{}, false, err
	}
	return invocation, invocation.Flags.Has("--json"), nil
}

// FirstPositional is the first positional, else the invocation's usage error.
func FirstPositional(invocation cli.Invocation) (string, error) {
	if len(invocation.Positional) == 0 || invocation.Positional[0] == "" {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return invocation.Positional[0], nil
}

// TwoWords is an invocation's first two positionals, both required and non-empty, else its usage error.
func TwoWords(invocation cli.Invocation) (string, string, error) {
	positional := invocation.Positional
	if len(positional) < 2 || positional[0] == "" || positional[1] == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return positional[0], positional[1], nil
}
