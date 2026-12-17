package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Subcommands maps command names to their handlers.
type Subcommands map[string]func(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error

// RunSubcommand parses a command's argv and runs the subcommand it names, or returns its usage
// error when the table has none.
func RunSubcommand(ctx context.Context, out *output.Output, services types.Services, name string, args []string, table Subcommands) error {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return err
	}
	if run, ok := table[invocation.Command.Name]; ok {
		return run(ctx, out, services, invocation)
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
}
