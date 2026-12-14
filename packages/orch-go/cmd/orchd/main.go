// Command orchd is orch's daemon: it holds an orch dir's store and does the work every orch
// command asks for.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/orchd"
	protocolorchd "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func main() {
	state, err := orchd.StartDaemon(context.Background(), true)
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
