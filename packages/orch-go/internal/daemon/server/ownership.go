package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ownershipDeps supplies the machine facts and effects used to own the daemon rendezvous.
type ownershipDeps struct {
	Getenv           func(string) string
	HostOS           string
	TempDir          string
	Home             string
	Pid              int64
	StartToken       func(int) (string, bool)
	ProcessLive      func(types.LocalProcess) bool
	Probe            processidentity.InstanceProbe
	LockHolderIsLive func(types.OrchDir) bool
	SocketProbe      types.SocketProbe
	Args             []string
	Executable       string
	Environment      []string
	Start            func(executable string, args []string, env []string) error
	Exit             func(code int)
}

// DefaultOwnershipDeps is the machine's own values for daemon ownership: its environment, this process's
// id, start token and executable, and the effects that start a replacement and end this process.
func DefaultOwnershipDeps(probe processidentity.InstanceProbe) ownershipDeps {
	executable, err := util.Executable()
	if err != nil {
		executable = os.Args[0]
	}
	return ownershipDeps{
		Getenv:      os.Getenv,
		HostOS:      string(host.HostOsCurrent()),
		TempDir:     os.TempDir(),
		Home:        shared.HomeDir(os.Getenv),
		Pid:         int64(os.Getpid()),
		StartToken:  probe.StartToken,
		Probe:       probe,
		Args:        os.Args[1:],
		Executable:  executable,
		Environment: os.Environ(),
		Start: func(executable string, args []string, env []string) error {
			replacement := exec.Command(executable, args...)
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

func processStartToken(deps ownershipDeps, pid int) *string {
	read := deps.StartToken
	if read == nil {
		return nil
	}
	value, ok := read(pid)
	if !ok || value == "" {
		return nil
	}
	return &value
}

func recordedLive(deps ownershipDeps, pid int64, token *string) bool {
	if pid <= 0 {
		return false
	}
	observed := types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: pid, StartToken: token}}
	if deps.ProcessLive != nil {
		return deps.ProcessLive(observed)
	}
	return deps.Probe != nil && processidentity.RecordedInstanceIsLive(observed, deps.Probe)
}

func getenv(deps ownershipDeps, name string) string {
	if deps.Getenv == nil {
		return ""
	}
	return deps.Getenv(name)
}

func registrationPath(deps ownershipDeps) string {
	return client.DaemonDiscoveryFiles(func(name string) string { return getenv(deps, name) }, deps.HostOS, deps.TempDir, deps.Home).Registration
}

// AcquireDaemonRegistration atomically claims the machine rendezvous, evicting only a dead holder.
func AcquireDaemonRegistration(orchDir types.OrchDir, deps ownershipDeps) (types.DaemonRegistrationResult, error) {
	if deps.Pid <= 0 {
		return types.DaemonRegistrationResult{}, errors.New("cannot register orchd without a process start token")
	}
	token := processStartToken(deps, int(deps.Pid))
	if token == nil {
		return types.DaemonRegistrationResult{}, errors.New("cannot register orchd without a process start token")
	}
	runtime := client.DaemonRuntimeFiles(orchDir)
	absolute, err := filepath.Abs(string(orchDir))
	if err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	registration := types.DaemonRegistration{OrchDir: absolute, Pid: deps.Pid, StartToken: *token, OsSide: orchd.HostOs(deps.HostOS), Socket: runtime.Socket, Token: runtime.Token, Port: runtime.Port}
	file := registrationPath(deps)
	if err := os.MkdirAll(filepath.Dir(file), units.PrivateDirMode); err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	payload, err := json.Marshal(registration)
	if err != nil {
		return types.DaemonRegistrationResult{}, err
	}
	var blockedRegistration *types.DaemonRegistration
	acquired, blocked, err := acquireExclusiveFile(file, string(payload)+"\n", func() (bool, error) {
		existing := client.ReadDaemonRegistration(func(name string) string { return getenv(deps, name) }, deps.HostOS, deps.TempDir, deps.Home)
		if existing != nil && recordedLive(deps, existing.Pid, &existing.StartToken) {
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

// ReleaseDaemonRegistration removes this process's live machine-wide registration.
func ReleaseDaemonRegistration(deps ownershipDeps) error {
	existing := client.ReadDaemonRegistration(func(name string) string { return getenv(deps, name) }, deps.HostOS, deps.TempDir, deps.Home)
	if existing == nil || existing.Pid != deps.Pid || !recordedLive(deps, existing.Pid, &existing.StartToken) {
		return nil
	}
	if err := os.Remove(registrationPath(deps)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func canReclaim(probe types.SocketProbe, orchDir types.OrchDir, live func(types.OrchDir) bool, socket string) bool {
	if live(orchDir) {
		return false
	}
	if probe == nil {
		return true
	}
	return !probeSocket(probe, socket)
}

func probeSocket(probe types.SocketProbe, socket string) (alive bool) {
	defer func() {
		if recover() != nil {
			alive = true
		}
	}()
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

// AcquireDaemonLock acquires the one-per-host daemon lock for the orchd boot describes, returning false
// when another instance owns it.
func AcquireDaemonLock(orchDir types.OrchDir, boot Boot, deps ownershipDeps) (bool, error) {
	if err := util.EnsurePrivateDir(string(orchDir), units.PrivateDirMode); err != nil {
		return false, err
	}
	files := client.DaemonRuntimeFiles(orchDir)
	record := orchd.LockRecord{Pid: deps.Pid, CodeHash: boot.CodeHash, Entrypoint: boot.Entrypoint, StartedAt: boot.StartedAt.UTC().Format(time.RFC3339Nano), StartToken: processStartToken(deps, int(deps.Pid))}
	payload, err := json.Marshal(record)
	if err != nil {
		return false, err
	}
	probe := deps.SocketProbe
	lockLive := deps.LockHolderIsLive
	if lockLive == nil {
		lockLive = client.LockHolderIsLive
	}
	acquired, _, err := acquireExclusiveFile(files.Lock, string(payload)+"\n", func() (bool, error) {
		return canReclaim(probe, orchDir, lockLive, files.Socket), nil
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
func reexecSelf(orchDir types.OrchDir, deps ownershipDeps) error {
	if err := ReleaseDaemonLock(orchDir); err != nil {
		return err
	}
	if err := ReleaseDaemonRegistration(deps); err != nil {
		return err
	}
	if deps.Start == nil {
		return errors.New("re-exec start function is required")
	}
	if err := deps.Start(deps.Executable, deps.Args, deps.Environment); err != nil {
		return err
	}
	if deps.Exit != nil {
		deps.Exit(0)
	}
	return nil
}
