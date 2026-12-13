// Command orchd is orch's daemon: it holds an orch dir's store and does the work every orch
// command asks for.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
)

func main() {
	state, err := server.StartDaemon(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// StartDaemon returns once orchd serves. The process lives until its work is stopped: a
	// signal, or a stop asked over the socket.
	<-state.Work.Done()
}
