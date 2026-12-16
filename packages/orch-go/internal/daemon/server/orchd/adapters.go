package orchd

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// discardInput is the input of a program that never started: what is written to it is dropped.
type discardInput struct{}

func (discardInput) Write(data []byte) (int, error) { return len(data), nil }

func (discardInput) Close() error { return nil }

// nodePipesProvider starts programs on pipes. A program that cannot start comes back already ended, with the
// reason on its standard error.
type nodePipesProvider struct{ logger types.Logger }

func (provider nodePipesProvider) Spawn(request types.PipesSpawn) types.PipesProcess {
	process, err := pty.NodePipes(request, provider.logger)
	if err == nil {
		return process
	}
	reason := err.Error()
	exited := make(chan types.PipesExit, 1)
	exited <- types.PipesExit{Signal: orchd.Some(reason)}
	close(exited)
	return types.PipesProcess{
		Input:    discardInput{},
		Output:   strings.NewReader(""),
		OnStderr: func(listener func(text string)) { listener(reason) },
		Exited:   exited,
		Kill:     func() error { return nil },
	}
}
