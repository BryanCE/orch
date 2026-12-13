// Package pty provides the native process and terminal providers.
package pty

import (
	"fmt"
	"os/exec"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NodePipes starts a program with piped standard streams.
func NodePipes(request types.PipesSpawn) (types.PipesProcess, error) {
	if len(request.Argv) == 0 || request.Argv[0] == "" {
		return types.PipesProcess{}, fmt.Errorf("a pipes program needs an executable")
	}
	cmd := exec.Command(request.Argv[0], request.Argv[1:]...)
	cmd.Dir, cmd.Env = request.Cwd, environment(request.Env)
	input, err := cmd.StdinPipe()
	if err != nil {
		return types.PipesProcess{}, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		return types.PipesProcess{}, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return types.PipesProcess{}, err
	}
	if err := cmd.Start(); err != nil {
		return types.PipesProcess{}, err
	}
	if cmd.Process == nil {
		return types.PipesProcess{}, fmt.Errorf("could not start %s in %s", request.Argv[0], request.Cwd)
	}
	listeners := make([]func(string), 0)
	var mu sync.Mutex
	go func() {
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
				exit.Code = &value
			}
		}
		if err != nil && exit.Code == nil {
			text := err.Error()
			exit.Signal = &text
		}
		exited <- exit
		close(exited)
	}()
	return types.PipesProcess{PID: int64(cmd.Process.Pid), Input: input, Output: output,
		OnStderr: func(listener func(string)) { mu.Lock(); listeners = append(listeners, listener); mu.Unlock() },
		Exited:   exited, Kill: func() { _ = cmd.Process.Kill() }}, nil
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
