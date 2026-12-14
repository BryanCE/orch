package backends

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"os"
	"os/exec"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IsOwnProcess reports whether pid is this process or its parent.
// LaunchIn builds an adapter command and selects its working directory.
func LaunchIn(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (command, cwd string, err error) {
	command, err = LaunchCommand(adapter, opts)
	if err != nil {
		return "", "", err
	}
	if opts.Cwd != nil {
		return command, *opts.Cwd, nil
	}
	cwd, err = os.Getwd()
	return command, cwd, err
}

func IsOwnProcess(pid int64) bool { return pid == int64(os.Getpid()) || pid == int64(os.Getppid()) }

// SignalOtherProcess signals a process that is not orch or its parent.
func SignalOtherProcess(target types.LocalProcess, signal string, signalProcess func(int, os.Signal) error) error {
	if IsOwnProcess(target.Pid) {
		return fmt.Errorf("cannot signal process %d: orch is running in it", target.Pid)
	}
	if signalProcess == nil {
		signalProcess = func(pid int, sig os.Signal) error {
			process, err := os.FindProcess(pid)
			if err != nil {
				return err
			}
			return process.Signal(sig)
		}
	}
	return signalProcess(int(target.Pid), signalValue(signal))
}

// LocalProcessDeps provides the OS operations used by LocalProcessRole.
type LocalProcessDeps struct {
	IsAlive    func(int64) bool
	StartToken func(int64) *string
	Spawn      func(types.StartRequest) (types.StartedProcess, error)
	Signal     func(types.LocalProcess, string) error
}

// LocalProcessRole implements process operations for one backend's handles.
type LocalProcessRole[Handle comparable] struct {
	pidOf func(Handle) *int64
	deps  LocalProcessDeps
}

// NewLocalProcessRole composes a process role for backend handles.
func NewLocalProcessRole[Handle comparable](pidOf func(Handle) *int64, deps LocalProcessDeps) *LocalProcessRole[Handle] {
	if deps.IsAlive == nil {
		deps.IsAlive = func(pid int64) bool { return processidentity.ProcessIsAlive(int(pid)) }
	}
	if deps.StartToken == nil {
		deps.StartToken = func(pid int64) *string {
			value, ok := processidentity.FreshStartToken(int(pid))
			if !ok {
				return nil
			}
			return &value
		}
	}
	if deps.Spawn == nil {
		deps.Spawn = startLocalProcess
	}
	if deps.Signal == nil {
		deps.Signal = func(process types.LocalProcess, signal string) error { return SignalOtherProcess(process, signal, nil) }
	}
	return &LocalProcessRole[Handle]{pidOf: pidOf, deps: deps}
}

// ShellProcessRole is the process role of a backend whose pane process is the pane's own shell: the
// shell pid its foreground read gives. A failed read reports no pid, so the role answers that the
// environment reports no process for the handle.
func ShellProcessRole[Handle comparable](readForeground func(context.Context, Handle) (types.ForegroundProcesses, error)) *LocalProcessRole[Handle] {
	return NewLocalProcessRole(func(handle Handle) *int64 {
		foreground, err := readForeground(context.Background(), handle)
		if err != nil {
			return nil
		}
		return foreground.ShellPID
	}, LocalProcessDeps{})
}

func startLocalProcess(request types.StartRequest) (types.StartedProcess, error) {
	if len(request.Argv) == 0 || request.Argv[0] == "" {
		return types.StartedProcess{}, fmt.Errorf("process start requires a non-empty argv")
	}
	cmd := exec.Command(request.Argv[0], request.Argv[1:]...)
	if request.Cwd != nil {
		cmd.Dir = *request.Cwd
	}
	cmd.Env = mergedEnvironment(request.Env)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if request.Detached == nil || *request.Detached {
		run.Detach(cmd)
	}
	if err := cmd.Start(); err != nil {
		return types.StartedProcess{}, err
	}
	pid := int64(cmd.Process.Pid)
	token := freshToken(pid)
	if token == nil {
		_ = cmd.Process.Kill()
		_ = cmd.Process.Release()
		return types.StartedProcess{}, fmt.Errorf("process %s did not provide a start token", request.Argv[0])
	}
	if err := cmd.Process.Release(); err != nil {
		return types.StartedProcess{}, err
	}
	return types.StartedProcess{LocalProcess: types.LocalProcess{ProcessInstance: processInstance(pid, token), Brand: "LocalProcess"}, StartToken: *token}, nil
}

func mergedEnvironment(extra map[string]string) []string {
	env := os.Environ()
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

func freshToken(pid int64) *string {
	value, ok := processidentity.FreshStartToken(int(pid))
	if !ok {
		return nil
	}
	return &value
}
func processInstance(pid int64, token *string) types.ProcessInstance {
	return types.ProcessInstance{Pid: pid, StartToken: token}
}

// Start starts one local process.
func (role *LocalProcessRole[Handle]) Start(ctx context.Context, request types.StartRequest) (types.StartedProcess, error) {
	if err := ctx.Err(); err != nil {
		return types.StartedProcess{}, err
	}
	return role.deps.Spawn(request)
}

// Running returns the local process reported by a backend handle.
func (role *LocalProcessRole[Handle]) Running(ctx context.Context, handle Handle) (types.LocalProcess, error) {
	if err := ctx.Err(); err != nil {
		return types.LocalProcess{}, err
	}
	pid := role.pidOf(handle)
	if pid == nil {
		return types.LocalProcess{}, fmt.Errorf("this environment reports no process for %s", fmt.Sprint(handle))
	}
	return types.LocalProcess{ProcessInstance: processInstance(*pid, role.deps.StartToken(*pid)), Brand: "LocalProcess"}, nil
}

// State reports whether the recorded process instance is alive, dead, or replaced.
func (role *LocalProcessRole[Handle]) State(ctx context.Context, process types.LocalProcess) (types.ProcessState, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	probe := processidentity.InstanceProbe{IsAlive: func(pid int) bool { return role.deps.IsAlive(int64(pid)) }, StartToken: func(pid int) (string, bool) {
		value := role.deps.StartToken(int64(pid))
		if value == nil {
			return "", false
		}
		return *value, true
	}}
	if processidentity.RecordedInstanceIsLive(process, probe) {
		return types.ProcessStateAlive, nil
	}
	if role.deps.IsAlive(process.Pid) {
		return types.ProcessStateReplaced, nil
	}
	return types.ProcessStateDead, nil
}

// Kill signals a process only while its recorded instance is alive.
func (role *LocalProcessRole[Handle]) Kill(ctx context.Context, process types.LocalProcess, signal string) error {
	state, err := role.State(ctx, process)
	if err != nil {
		return err
	}
	if state != types.ProcessStateAlive {
		return fmt.Errorf("cannot kill process %d: process instance is %s", process.Pid, state)
	}
	return role.deps.Signal(process, signal)
}

// PlacedShellPid reads the shell process of a handle from its foreground role.
func PlacedShellPid[Handle any](handle Handle, foreground func(Handle) (int64, error)) (*int64, error) {
	pid, err := foreground(handle)
	if err != nil {
		return nil, err
	}
	return &pid, nil
}
