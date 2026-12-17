package backends

import (
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"os"
	"os/exec"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// isOwnProcess reports whether pid is this process or its parent.
// LaunchIn builds an adapter command and selects its working directory.
func LaunchIn(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (command, cwd string, err error) {
	command, err = launchCommand(adapter, opts)
	if err != nil {
		return "", "", err
	}
	if opts.Cwd != "" {
		return command, opts.Cwd, nil
	}
	cwd, err = os.Getwd()
	return command, cwd, err
}

func isOwnProcess(pid int64) bool { return pid == int64(os.Getpid()) || pid == int64(os.Getppid()) }

// SignalOsProcess sends sig to the operating system process with pid.
func SignalOsProcess(pid int, sig os.Signal) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Signal(sig)
}

// SignalOtherProcess signals a process that is not orch or its parent, through signalProcess.
func SignalOtherProcess(target types.LocalProcess, signal string, signalProcess func(int, os.Signal) error) error {
	if isOwnProcess(target.Pid) {
		return fmt.Errorf("cannot signal process %d: orch is running in it", target.Pid)
	}
	return signalProcess(int(target.Pid), signalValue(signal))
}

// localOS is the operating system a local process role starts, probes and signals processes on.
type localOS interface {
	IsAlive(pid int64) bool
	StartToken(ctx context.Context, pid int64) orchd.Optional[string]
	Spawn(ctx context.Context, request types.StartRequest) (types.StartedProcess, error)
	Signal(process types.LocalProcess, signal string) error
}

// localProcessRole implements process operations for one backend's handles.
type localProcessRole[Handle comparable] struct {
	pidOf  func(context.Context, Handle) orchd.Optional[int64]
	system localOS
}

// NewLocalProcessRole composes a process role for backend handles on an operating system.
func NewLocalProcessRole[Handle comparable](pidOf func(Handle) orchd.Optional[int64], system localOS) *localProcessRole[Handle] {
	return &localProcessRole[Handle]{pidOf: func(_ context.Context, handle Handle) orchd.Optional[int64] { return pidOf(handle) }, system: system}
}

// SystemOS is the operating system this process runs on.
type SystemOS struct {
	Environ func() []string
	Starter func(context.Context, string, ...string) *exec.Cmd
}

// IsAlive reports whether the process is running.
func (SystemOS) IsAlive(pid int64) bool { return util.PIDAlive(int(pid)) }

// Signal signals a process that is not orch or its parent.
func (SystemOS) Signal(process types.LocalProcess, signal string) error {
	return SignalOtherProcess(process, signal, SignalOsProcess)
}

// ShellProcessRole is the process role of a backend whose pane process is the pane's own shell: the
// shell pid its foreground read gives. A failed read reports no pid, so the role answers that the
// environment reports no process for the handle.
func ShellProcessRole[Handle comparable](readForeground func(context.Context, Handle) (types.ForegroundProcesses, error)) *localProcessRole[Handle] {
	return &localProcessRole[Handle]{pidOf: func(ctx context.Context, handle Handle) orchd.Optional[int64] {
		foreground, err := readForeground(ctx, handle)
		if err != nil {
			return orchd.Optional[int64]{}
		}
		return foreground.ShellPID
	}, system: SystemOS{}}
}

// Spawn starts a detached process and returns it with its start token.
func (system SystemOS) Spawn(ctx context.Context, request types.StartRequest) (types.StartedProcess, error) {
	if len(request.Argv) == 0 || request.Argv[0] == "" {
		return types.StartedProcess{}, fmt.Errorf("process start requires a non-empty argv")
	}
	if system.Starter == nil {
		return types.StartedProcess{}, fmt.Errorf("process starter is required")
	}
	startCtx := ctx
	if !request.Detached.Set || request.Detached.Value {
		startCtx = context.WithoutCancel(ctx)
	}
	cmd := system.Starter(startCtx, request.Argv[0], request.Argv[1:]...)
	if request.Cwd.Set {
		cmd.Dir = request.Cwd.Value
	}
	cmd.Env = mergedEnvironment(system.Environ, request.Env)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if !request.Detached.Set || request.Detached.Value {
		run.Detach(cmd)
	}
	if err := cmd.Start(); err != nil {
		return types.StartedProcess{}, err
	}
	pid := int64(cmd.Process.Pid)
	token := system.StartToken(ctx, pid)
	if !token.Set {
		return types.StartedProcess{}, errors.Join(
			fmt.Errorf("process %s did not provide a start token", request.Argv[0]),
			cmd.Process.Kill(),
			cmd.Process.Release(),
		)
	}
	if err := cmd.Process.Release(); err != nil {
		return types.StartedProcess{}, err
	}
	return types.StartedProcess{LocalProcess: types.LocalProcess{ProcessInstance: processInstance(pid, token)}, StartToken: token.Value}, nil
}

func mergedEnvironment(environ func() []string, extra map[string]string) []string {
	var env []string
	if environ != nil {
		env = environ()
	}
	for key, value := range extra {
		prefix := key + "="
		replaced := false
		for i, entry := range env {
			if len(entry) >= len(prefix) && entry[:len(prefix)] == prefix {
				env[i] = prefix + value
				replaced = true
				break
			}
		}
		if !replaced {
			env = append(env, prefix+value)
		}
	}
	return env
}

// StartToken is the process's start token, or absent when it has none.
func (SystemOS) StartToken(ctx context.Context, pid int64) orchd.Optional[string] {
	return orchd.Maybe(processidentity.OSProbe{}.StartToken(ctx, int(pid)))
}
func processInstance(pid int64, token orchd.Optional[string]) types.ProcessInstance {
	return types.ProcessInstance{Pid: pid, StartToken: token}
}

// Start starts one local process.
func (role *localProcessRole[Handle]) Start(ctx context.Context, request types.StartRequest) (types.StartedProcess, error) {
	if err := ctx.Err(); err != nil {
		return types.StartedProcess{}, err
	}
	return role.system.Spawn(ctx, request)
}

// Running returns the local process reported by a backend handle.
func (role *localProcessRole[Handle]) Running(ctx context.Context, handle Handle) (types.LocalProcess, error) {
	if err := ctx.Err(); err != nil {
		return types.LocalProcess{}, err
	}
	pid := role.pidOf(ctx, handle)
	if !pid.Set {
		return types.LocalProcess{}, fmt.Errorf("this environment reports no process for %s", fmt.Sprint(handle))
	}
	return types.LocalProcess{ProcessInstance: processInstance(pid.Value, role.system.StartToken(ctx, pid.Value))}, nil
}

// IsAlive reports whether a pid is alive, through the role's injected dependency.
func (role *localProcessRole[Handle]) IsAlive(pid int) bool { return role.system.IsAlive(int64(pid)) }

// StartToken reads a pid's start token, through the role's injected dependency.
func (role *localProcessRole[Handle]) StartToken(ctx context.Context, pid int) (string, bool) {
	value := role.system.StartToken(ctx, int64(pid))
	return value.Value, value.Set
}

// State reports whether the recorded process instance is alive, dead, or replaced.
func (role *localProcessRole[Handle]) State(ctx context.Context, process types.LocalProcess) (types.ProcessState, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if processidentity.RecordedInstanceIsLive(ctx, process, role) {
		return types.ProcessStateAlive, nil
	}
	if role.system.IsAlive(process.Pid) {
		return types.ProcessStateReplaced, nil
	}
	return types.ProcessStateDead, nil
}

// Kill signals a process only while its recorded instance is alive.
func (role *localProcessRole[Handle]) Kill(ctx context.Context, process types.LocalProcess, signal string) error {
	state, err := role.State(ctx, process)
	if err != nil {
		return err
	}
	if state != types.ProcessStateAlive {
		return fmt.Errorf("cannot kill process %d: process instance is %s", process.Pid, state)
	}
	return role.system.Signal(process, signal)
}

// placedShellPid reads the shell process of a handle from its foreground role.
func placedShellPid[Handle any](handle Handle, foreground func(Handle) (int64, error)) (orchd.Optional[int64], error) {
	pid, err := foreground(handle)
	if err != nil {
		return orchd.Optional[int64]{}, err
	}
	return orchd.Some(pid), nil
}
