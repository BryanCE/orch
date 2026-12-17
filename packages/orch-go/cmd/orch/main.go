// Command orch is one controller for coding agents, in any harness and any plexer.
//
// The CLI is a client of orchd: it never opens the store, so the store's handle cleanup lives in
// orchd's entry, not here.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	out := output.New(os.Stdout)
	code := index.CommandLine{
		Machine:    machine.Facts{Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname},
		Cwd:        cwd,
		Files:      assets.Files,
		StdinIsTTY: util.IsTerminal(os.Stdin),
		Prompter:   setup.TerminalPrompter(out),
		Stdout:     out,
	}.Run(context.Background(), os.Args[1:])
	if err := out.Err(); err != nil {
		fail(err)
	}
	os.Exit(code)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(orchd.ExitCodeFailure)
}
