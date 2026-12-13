// Command orch is one controller for coding agents, in any harness and any plexer.
//
// The CLI is a client of orchd: it never opens the store, so the store's handle cleanup lives in
// orchd's entry, not here.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func main() {
	executable, err := os.Executable()
	if err != nil {
		fail(err)
	}
	root, err := util.PackageRoot(executable)
	if err != nil {
		fail(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	index.RunCommand(context.Background(), index.Deps{
		Getenv:      os.Getenv,
		Cwd:         cwd,
		Files:       os.DirFS(root),
		PackageRoot: root,
		StdinIsTTY:  commands.IsTerminal(os.Stdin),
		Prompter:    setup.DefaultPrompter,
	}, os.Args[1:])
	// The exit code is read after the command unwinds, so buffered output has been written.
	os.Exit(commands.ExitCode)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
