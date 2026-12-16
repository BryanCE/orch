// Package pty provides the native process and terminal providers.
package pty

import (
	"errors"
	"fmt"
	"io"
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
	streams, err := startPiped(cmd, request)
	if err != nil {
		return types.PipesProcess{}, err
	}
	fanout := &stderrFanout{}
	go fanout.pump(streams.stderr, logger)
	exited := make(chan types.PipesExit, 1)
	go func() {
		exited <- waitExit(cmd)
		close(exited)
	}()
	return types.PipesProcess{PID: int64(cmd.Process.Pid), Input: streams.input, Output: streams.output,
		OnStderr: fanout.add,
		Exited:   exited, Kill: func() error {
			if err := cmd.Process.Kill(); !errors.Is(err, os.ErrProcessDone) {
				return err
			}
			return nil
		}}, nil
}

// pipedStreams are the parent's ends of a started program's standard streams.
type pipedStreams struct {
	input  io.WriteCloser
	output *os.File
	stderr *os.File
}

// startPiped wires cmd's standard streams to pipes and starts it, closing every pipe when it cannot.
func startPiped(cmd *exec.Cmd, request types.PipesSpawn) (pipedStreams, error) {
	input, err := cmd.StdinPipe()
	if err != nil {
		return pipedStreams{}, err
	}
	output, outputWriter, err := os.Pipe()
	if err != nil {
		return pipedStreams{}, errors.Join(err, input.Close())
	}
	stderr, stderrWriter, err := os.Pipe()
	if err != nil {
		return pipedStreams{}, errors.Join(err, input.Close(), output.Close(), outputWriter.Close())
	}
	cmd.Stdout, cmd.Stderr = outputWriter, stderrWriter
	if err := cmd.Start(); err != nil {
		return pipedStreams{}, errors.Join(err, input.Close(), output.Close(), outputWriter.Close(), stderr.Close(), stderrWriter.Close())
	}
	if cmd.Process == nil {
		return pipedStreams{}, errors.Join(
			fmt.Errorf("could not start %s in %s", request.Argv[0], request.Cwd),
			input.Close(), output.Close(), outputWriter.Close(), stderr.Close(), stderrWriter.Close(),
		)
	}
	if closeErr := errors.Join(outputWriter.Close(), stderrWriter.Close()); closeErr != nil {
		return pipedStreams{}, errors.Join(closeErr, cmd.Process.Kill(), cmd.Wait(), input.Close(), output.Close(), stderr.Close())
	}
	return pipedStreams{input: input, output: output, stderr: stderr}, nil
}

// stderrFanout hands each chunk a program writes to standard error to every listener added so far.
type stderrFanout struct {
	mu        sync.Mutex
	listeners []func(string)
}

// add registers a listener for the chunks still to come.
func (fanout *stderrFanout) add(listener func(string)) {
	fanout.mu.Lock()
	fanout.listeners = append(fanout.listeners, listener)
	fanout.mu.Unlock()
}

// pump reads stderr until it ends, handing each chunk to the listeners, then closes it.
func (fanout *stderrFanout) pump(stderr *os.File, logger types.Logger) {
	defer func() {
		if err := stderr.Close(); err != nil {
			logger.Warn("pipes.stderr-close-failed", orchlog.Text("error", err.Error()))
		}
	}()
	buf := make([]byte, 4096)
	for {
		n, readErr := stderr.Read(buf)
		if n > 0 {
			fanout.mu.Lock()
			listeners := append([]func(string){}, fanout.listeners...)
			fanout.mu.Unlock()
			for _, listener := range listeners {
				listener(string(buf[:n]))
			}
		}
		if readErr != nil {
			return
		}
	}
}

// waitExit waits for cmd and says how it ended: its exit code, or the wait error as the signal.
func waitExit(cmd *exec.Cmd) types.PipesExit {
	err := cmd.Wait()
	exit := types.PipesExit{}
	if state := cmd.ProcessState; state != nil {
		if code := state.ExitCode(); code >= 0 {
			exit.Code = orchd.Some(int64(code))
		}
	}
	if err != nil && !exit.Code.Set {
		exit.Signal = orchd.Some(err.Error())
	}
	return exit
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
