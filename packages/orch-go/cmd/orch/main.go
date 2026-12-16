// Command orch is one controller for coding agents, in any harness and any plexer.
//
// The CLI is a client of orchd: it never opens the store, so the store's handle cleanup lives in
// orchd's entry, not here.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	index.CommandLine{
		Getenv:     os.Getenv,
		Cwd:        cwd,
		Files:      assets.Files,
		StdinIsTTY: util.IsTerminal(os.Stdin),
		Prompter:   setup.TerminalPrompter(commands.Stdout),
	}.Run(context.Background(), os.Args[1:])
	// The exit code is read after the command unwinds, so buffered output has been written.
	if err := commands.Stdout.Err(); err != nil {
		fail(err)
	}
	os.Exit(commands.ExitCode)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(orchd.ExitCodeFailure)
}
