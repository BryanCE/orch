// Package pty provides the native process and terminal providers.
package pty

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NodePipes starts a program with piped standard streams.
func NodePipes(request types.PipesSpawn, logger types.Logger) (types.PipesProcess, error) {
	if len(request.Argv) == 0 || request.Argv[0] == "" {
		return types.PipesProcess{}, fmt.Errorf("a pipes program needs an executable")
	}
	cmd := exec.Command(request.Argv[0], request.Argv[1:]...)
	cmd.Dir, cmd.Env = request.Cwd, environment(request.Env)
	input, err := cmd.StdinPipe()
	if err != nil {
		return types.PipesProcess{}, err
	}
	output, outputWriter, err := os.Pipe()
	if err != nil {
		return types.PipesProcess{}, errors.Join(err, input.Close())
	}
	stderr, stderrWriter, err := os.Pipe()
	if err != nil {
		return types.PipesProcess{}, errors.Join(err, input.Close(), output.Close(), outputWriter.Close())
	}
	cmd.Stdout, cmd.Stderr = outputWriter, stderrWriter
	if err := cmd.Start(); err != nil {
		return types.PipesProcess{}, errors.Join(err, input.Close(), output.Close(), outputWriter.Close(), stderr.Close(), stderrWriter.Close())
	}
	if cmd.Process == nil {
		return types.PipesProcess{}, errors.Join(
			fmt.Errorf("could not start %s in %s", request.Argv[0], request.Cwd),
			input.Close(), output.Close(), outputWriter.Close(), stderr.Close(), stderrWriter.Close(),
		)
	}
	closeErr := errors.Join(outputWriter.Close(), stderrWriter.Close())
	if closeErr != nil {
		return types.PipesProcess{}, errors.Join(closeErr, cmd.Process.Kill(), cmd.Wait(), input.Close(), output.Close(), stderr.Close())
	}
	listeners := make([]func(string), 0)
	var mu sync.Mutex
	go func() {
		defer func() {
			if err := stderr.Close(); err != nil {
				logger.Warn("pipes.stderr-close-failed", orchlog.Text("error", err.Error()))
			}
		}()
		buf := make([]byte, 4096)
		for {
			n, readErr := stderr.Read(buf)
			if n > 0 {
				mu.Lock()
				copyListeners := append([]func(string){}, listeners...)
				mu.Unlock()
				for _, listener := range copyListeners {
					listener(string(buf[:n]))
				}
			}
			if readErr != nil {
				return
			}
		}
	}()
	exited := make(chan types.PipesExit, 1)
	go func() {
		err := cmd.Wait()
		exit := types.PipesExit{}
		if state := cmd.ProcessState; state != nil {
			if code := state.ExitCode(); code >= 0 {
				value := int64(code)
				exit.Code = orchd.Some(value)
			}
		}
		if err != nil && !exit.Code.Set {
			text := err.Error()
			exit.Signal = orchd.Some(text)
		}
		exited <- exit
		close(exited)
	}()
	return types.PipesProcess{PID: int64(cmd.Process.Pid), Input: input, Output: output,
		OnStderr: func(listener func(string)) { mu.Lock(); listeners = append(listeners, listener); mu.Unlock() },
		Exited:   exited, Kill: func() error {
			if err := cmd.Process.Kill(); !errors.Is(err, os.ErrProcessDone) {
				return err
			}
			return nil
		}}, nil
}

func environment(env map[string]string) []string {
	if env == nil {
		return nil
	}
	out := make([]string, 0, len(env))
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}
