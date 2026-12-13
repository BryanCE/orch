// Command orch is one controller for coding agents, in any harness and any plexer. It is a
// client of orchd: it never opens the store.
package main

import (
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

func main() {
	commands.RunCommand(os.Args[1:])
}
