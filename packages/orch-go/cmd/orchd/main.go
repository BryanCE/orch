// Command orchd is orch's daemon: it holds an orch dir's store and does the work every orch
// command asks for.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	protocolorchd "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func main() {
	reg, err := settings.LoadRegistry()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(protocolorchd.ExitCodeFailure)
	}
	state, err := orchd.StartDaemon(context.Background(), machine.Facts{Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname}, reg, true, os.Exit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(protocolorchd.ExitCodeFailure)
	}
	if state.Server == nil {
		return
	}
	// StartDaemon returns once orchd serves. A signal or a stop asked over the socket shuts it
	// down and ends the process.
	select {}
}
