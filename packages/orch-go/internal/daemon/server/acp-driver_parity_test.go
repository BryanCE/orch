package server_test

import (
	"os/exec"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityACPProcess struct {
	t *testing.T
}

func (p *parityACPProcess) Spawn(request types.PipesSpawn) types.PipesProcess {
	command := exec.Command(request.Argv[0], request.Argv[1:]...)
	command.Dir = request.Cwd
	for key, value := range request.Env {
		command.Env = append(command.Env, key+"="+value)
	}
	stdin, err := command.StdinPipe()
	if err != nil {
		p.t.Fatalf("open fake ACP stdin: %v", err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		p.t.Fatalf("open fake ACP stdout: %v", err)
	}
	if err := command.Start(); err != nil {
		p.t.Fatalf("start fake ACP agent: %v", err)
	}
	exited := make(chan types.PipesExit, 1)
	go func() {
		err := command.Wait()
		var code orchd.Optional[int64]
		if err == nil {
			code = orchd.Some[int64](0)
		}
		exited <- types.PipesExit{Code: code}
		close(exited)
	}()
	return types.PipesProcess{PID: int64(command.Process.Pid), Input: stdin, Output: stdout, OnStderr: func(func(string)) {}, Exited: exited, Kill: command.Process.Kill}
}
