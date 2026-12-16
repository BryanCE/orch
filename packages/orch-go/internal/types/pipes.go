// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/pipes.ts.
package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"io"
)

// PipesSpawn describes a program to run with piped standard streams.
type PipesSpawn struct {
	Argv []string          `json:"argv"`
	Cwd  string            `json:"cwd"`
	Env  map[string]string `json:"env"`
}

// PipesExit describes how a piped program ended.
type PipesExit struct {
	Code   orchd.Optional[int64]  `json:"code"`
	Signal orchd.Optional[string] `json:"signal"`
}

// PipesProcess is a running program and its standard streams.
type PipesProcess struct {
	PID      int64                            `json:"pid"`
	Input    io.WriteCloser                   `json:"-"`
	Output   io.Reader                        `json:"-"`
	OnStderr func(listener func(text string)) `json:"-"`
	Exited   <-chan PipesExit                 `json:"-"`
	Kill     func() error                     `json:"-"`
}

// PipesProvider starts programs with pipes.
type PipesProvider interface {
	Spawn(request PipesSpawn) PipesProcess
}
