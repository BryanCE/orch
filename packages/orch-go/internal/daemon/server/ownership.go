package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// daemonOwner owns the daemon rendezvous for one process: the registration and the lock that say which
// orchd serves an orch dir, over that process's machine facts and the effects that replace and end it.
type daemonOwner struct {
	Getenv           func(string) string
	HostOS           string
	TempDir          string
	Home             string
	Pid              int64
	StartToken       func(context.Context, int) (string, bool)
	ProcessLive      func(context.Context, types.LocalProcess) bool
	Probe            processidentity.InstanceProbe
	LockHolderIsLive func(context.Context, types.OrchDir) bool
	SocketProbe      types.SocketProbe
	Args             []string
	Executable       string
	Environment      []string
	Start            func(executable string, args []string, env []string) error
	Exit             func(code int)
}

// NewDaemonOwner is the owner for this process, over the machine's own values: its environment, this process's
// id, start token and executable, and the effects that start a replacement and end this process.
func NewDaemonOwner(ctx context.Context, probe processidentity.InstanceProbe, facts machine.Facts, starter func(context.Context, string, ...string) *exec.Cmd) daemonOwner {
	executable, err := util.Executable()
	if err != nil {
		executable = os.Args[0]
	}
	return daemonOwner{
		Getenv:      facts.Getenv,
		HostOS:      string(host.HostOsCurrent()),
		TempDir:     os.TempDir(),
		Home:        shared.HomeDir(facts.Getenv),
		Pid:         int64(os.Getpid()),
		StartToken:  probe.StartToken,
		Probe:       probe,
		Args:        os.Args[1:],
		Executable:  executable,
		Environment: facts.Environ(),
		Start: func(executable string, args []string, env []string) error {
			replacement := starter(context.WithoutCancel(ctx), executable, args...)
			replacement.Env = env
			replacement.Stdin, replacement.Stdout, replacement.Stderr = os.Stdin, os.Stdout, os.Stderr
			// The replacement outlives this orchd: it starts in its own session, as the TypeScript spawn's `detached`.
			run.Detach(replacement)
			if err := replacement.Start(); err != nil {
				return err
			}
			return replacement.Process.Release()
		},
		Exit: os.Exit,
	}
}

func (o daemonOwner) processStartToken(ctx context.Context, pid int) string {
	read := o.StartToken
	if read == nil {
		return ""
	}
	value, ok := read(ctx, pid)
	if !ok || value == "" {
		return ""
	}
	return value
}

func (o daemonOwner) recordedLive(ctx context.Context, pid int64, token orchd.Optional[string]) bool {
	if pid <= 0 {
		return false
	}
	observed := types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: pid, StartToken: token}}
	if o.ProcessLive != nil {
		return o.ProcessLive(ctx, observed)
	}
	return o.Probe != nil && processidentity.RecordedInstanceIsLive(ctx, observed, o.Probe)
}

func (o daemonOwner) getenv(name string) string {
	if o.Getenv == nil {
		return ""
	}
	return o.Getenv(name)
}

func (o daemonOwner) registrationPath() string {
	return client.DaemonDiscoveryFiles(func(name string) string { return o.getenv(name) }, o.HostOS, o.TempDir, o.Home).Registration
}

// AcquireRegistration atomically claims the machine rendezvous, evicting only a dead holder.
func (o daemonOwner) AcquireRegistration(ctx context.Context, orchDir types.OrchDir) (types.DaemonRegistrationResult, error) {
	if o.Pid <= 0 {
		return types.DaemonRegistrationResult{}, errors.New("cannot register orchd without a process start token")
	}
	token := o.processStartToken(ctx, int(o.Pid))
	if token == "" {
		return types.DaemonRegistrationResult{}, errors.New("cannot register orchd without a process start token")
	}
	runtime := client.DaemonRuntimeFiles(orchDir)
	absolute, err := filepath.Abs(string(orchDir))
	if err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	registration := types.DaemonRegistration{OrchDir: absolute, Pid: o.Pid, StartToken: token, OsSide: orchd.HostOs(o.HostOS), Socket: runtime.Socket, Token: runtime.Token, Port: runtime.Port}
	file := o.registrationPath()
	if err := os.MkdirAll(filepath.Dir(file), units.PrivateDirMode); err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	payload, err := json.Marshal(registration)
	if err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	var blockedRegistration *types.DaemonRegistration
	acquired, blocked, err := acquireExclusiveFile(file, string(payload)+"\n", func() (bool, error) {
		existing := client.ReadDaemonRegistration(func(name string) string { return o.getenv(name) }, o.HostOS, o.TempDir, o.Home)
		if existing != nil && o.recordedLive(ctx, existing.Pid, orchd.Some(existing.StartToken)) {
			blockedRegistration = existing
			return false, nil
		}
		return true, nil
	})
	if err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	if acquired {
		return types.DaemonRegistrationResult{Acquired: true, Registration: &registration}, nil
	}
	result := types.DaemonRegistrationResult{Acquired: false}
	if blocked {
		result.Registration = blockedRegistration
	}
	return result, nil
}

// ReleaseRegistration removes this process's live machine-wide registration.
func (o daemonOwner) ReleaseRegistration(ctx context.Context) error {
	existing := client.ReadDaemonRegistration(func(name string) string { return o.getenv(name) }, o.HostOS, o.TempDir, o.Home)
	if existing == nil || existing.Pid != o.Pid || !o.recordedLive(ctx, existing.Pid, orchd.Some(existing.StartToken)) {
		return nil
	}
	if err := os.Remove(o.registrationPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func canReclaim(ctx context.Context, probe types.SocketProbe, orchDir types.OrchDir, live func(context.Context, types.OrchDir) bool, socket string) bool {
	if live(ctx, orchDir) {
		return false
	}
	if probe == nil {
		return true
	}
	return !probeSocket(probe, socket)
}

func probeSocket(probe types.SocketProbe, socket string) bool {
	return probe(socket)
}

func acquireExclusiveFile(file, payload string, mayEvict func() (bool, error)) (bool, bool, error) {
	for attempt := 0; attempt < 2; attempt++ {
		acquired, err := util.CreateFileExclusively(file, payload, units.PrivateFileMode)
		if err != nil {
			return false, false, err
		}
		if acquired {
			return true, false, nil
		}
		may, err := mayEvict()
		if err != nil {
			return false, false, err
		}
		if !may {
			return false, true, nil
		}
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			return false, false, nil
		}
	}
	return false, false, fmt.Errorf("ownership file acquisition exhausted")
}

// AcquireLock acquires the one-per-host daemon lock for the orchd boot describes, returning false
// when another instance owns it.
func (o daemonOwner) AcquireLock(ctx context.Context, orchDir types.OrchDir, boot Boot) (bool, error) {
	if err := util.EnsurePrivateDir(string(orchDir), units.PrivateDirMode); err != nil {
		return false, err
	}
	files := client.DaemonRuntimeFiles(orchDir)
	record := orchd.LockRecord{Pid: o.Pid, CodeHash: boot.CodeHash, Entrypoint: boot.entrypoint, StartedAt: boot.StartedAt.UTC().Format(time.RFC3339Nano), StartToken: o.processStartToken(ctx, int(o.Pid))}
	payload, err := json.Marshal(record)
	if err != nil {
		return false, err
	}
	probe := o.SocketProbe
	lockLive := o.LockHolderIsLive
	if lockLive == nil {
		lockLive = client.LockHolderIsLive
	}
	acquired, _, err := acquireExclusiveFile(files.Lock, string(payload)+"\n", func() (bool, error) {
		return canReclaim(ctx, probe, orchDir, lockLive, files.Socket), nil
	})
	return acquired, err
}

// ReleaseDaemonLock releases the daemon lock. A missing lock is already released.
func ReleaseDaemonLock(orchDir types.OrchDir) error {
	if err := os.Remove(client.DaemonRuntimeFiles(orchDir).Lock); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// reexecSelf releases ownership, starts the replacement, and exits successfully.
func (o daemonOwner) reexecSelf(ctx context.Context, orchDir types.OrchDir) error {
	if err := ReleaseDaemonLock(orchDir); err != nil {
		return err
	}
	if err := o.ReleaseRegistration(ctx); err != nil {
		return err
	}
	if o.Start == nil {
		return errors.New("re-exec start function is required")
	}
	if err := o.Start(o.Executable, o.Args, o.Environment); err != nil {
		return err
	}
	if o.Exit != nil {
		o.Exit(0)
	}
	return nil
}
