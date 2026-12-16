package server_test

import (
	"context"
	"os"
	"os/exec"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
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

func TestAcpDriverParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/acp-driver.ts", "live") {
		t.Run(call.Fn, func(t *testing.T) {
			fixture := parity.ScriptPath(t, "scripts/parity/daemon/server/fake-acp-agent.ts")
			bun, err := exec.LookPath("bun")
			if err != nil {
				t.Fatalf("find bun: %v", err)
			}
			cwd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			role := acpFakeRole{argv: []string{bun, "run", fixture}}
			pipes := &parityACPProcess{t: t}
			hooks := server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }}
			hooks.getwd = func() (string, error) { return cwd, nil }
			hooks.manifest = func() (util.PackageManifest, error) {
				return util.PackageManifest{Name: "orch-test", Version: "test"}, nil
			}
			switch call.Fn {
			case "probeBinding":
				answer, err := server.ProbeBindingWithHooks(context.Background(), pipes, role, 5000, hooks)
				parity.SameResult(t, call, answer, err)
			case "driverShape":
				driver := server.NewAcpDriver(role)
				parity.Same(t, call, struct {
					SharesSessions bool                      `json:"sharesSessions"`
					Terminal       *types.TerminalAttachRole `json:"terminal"`
				}{SharesSessions: driver.SharesSessions(), Terminal: driver.Terminal()})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
