// Command orch-claude-hook is the hook command Claude Code runs for each hook event. Claude Code names the event
// as the argument and sends its JSON payload on stdin. The command reports the event to this machine's orchd, and
// for a tool call it prints orchd's ruling on stdout. A failure exits 1 with the error on stderr.
//
// Claude Code's settings.json runs it as:
//
//	orch-claude-hook <HookEvent>
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func main() {
	reg, err := settings.LoadRegistry()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
	facts := machine.FromOS()
	if err := claude.RunHook(context.Background(), reg, os.Args[1:], os.Stdin, os.Stdout, facts.Getenv, facts.Now); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
}
