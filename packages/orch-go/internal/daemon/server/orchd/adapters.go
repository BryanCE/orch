package orchd

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// wakeSignal is the work loop's view of orchd's wake signal: it waits in milliseconds.
type wakeSignal struct {
	*server.WakeSignal
}

func (w wakeSignal) Next(ctx context.Context, timeoutMs int64) error {
	return w.WakeSignal.Next(ctx, time.Duration(timeoutMs)*time.Millisecond)
}

// discardInput is the input of a program that never started: what is written to it is dropped.
type discardInput struct{ io.Writer }

func (discardInput) Close() error { return nil }

// nodePipesProvider starts programs on pipes. A program that cannot start comes back already ended, with the
// reason on its standard error.
type nodePipesProvider struct{}

func (nodePipesProvider) Spawn(request types.PipesSpawn) types.PipesProcess {
	process, err := pty.NodePipes(request)
	if err == nil {
		return process
	}
	reason := util.ErrorMessage(err)
	exited := make(chan types.PipesExit, 1)
	exited <- types.PipesExit{Signal: &reason}
	close(exited)
	return types.PipesProcess{
		Input:    discardInput{io.Discard},
		Output:   strings.NewReader(""),
		OnStderr: func(listener func(text string)) { listener(reason) },
		Exited:   exited,
		Kill:     func() {},
	}
}
