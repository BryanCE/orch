package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// OwnershipDeps supplies the machine facts and effects used to own the daemon rendezvous.
type OwnershipDeps struct {
	Getenv           func(string) string
	HostOS           string
	TempDir          string
	Home             string
	Pid              int64
	StartToken       func(int) (string, bool)
	ProcessLive      func(types.LocalProcess) bool
	LockHolderIsLive func(types.OrchDir) bool
	SocketProbe      types.SocketProbe
	ComputeCodeHash  func(string) (string, error)
	EntryPoint       string
	Args             []string
	Executable       string
	Environment      []string
	Now              func() time.Time
	Start            func(executable string, args []string, env []string) error
	Exit             func(code int)
}

// DefaultOwnershipDeps is the machine's own values for daemon ownership: its environment, this process's
// id, start token and executable, and the effects that start a replacement and end this process.
func DefaultOwnershipDeps() OwnershipDeps {
	executable, err := os.Executable()
	if err != nil {
		executable = os.Args[0]
	}
	entrypoint, err := client.DaemonEntrypoint(os.Getenv)
	if err != nil {
		entrypoint = executable
	}
	return OwnershipDeps{
		Getenv:          os.Getenv,
		HostOS:          string(host.HostOsCurrent()),
		TempDir:         os.TempDir(),
		Home:            shared.HomeDir(os.Getenv),
		Pid:             int64(os.Getpid()),
		StartToken:      processidentity.ProcessStartToken,
		ComputeCodeHash: client.ComputeCodeHash,
		EntryPoint:      entrypoint,
		Args:            os.Args[1:],
		Executable:      executable,
		Environment:     os.Environ(),
		Now:             time.Now,
		Start: func(executable string, args []string, env []string) error {
			replacement := exec.Command(executable, args...)
			replacement.Env = env
			replacement.Stdin, replacement.Stdout, replacement.Stderr = os.Stdin, os.Stdout, os.Stderr
			// The replacement outlives this orchd: it starts in its own session, as the TypeScript spawn's `detached`.
			backends.ConfigureDetached(replacement, true)
			if err := replacement.Start(); err != nil {
				return err
			}
			return replacement.Process.Release()
		},
		Exit: os.Exit,
	}
}

func processStartToken(deps OwnershipDeps, pid int) *string {
	read := deps.StartToken
	if read == nil {
		read = processidentity.ProcessStartToken
	}
	value, ok := read(pid)
	if !ok || value == "" {
		return nil
	}
	return &value
}

func recordedLive(deps OwnershipDeps, pid int64, token *string) bool {
	if pid <= 0 {
		return false
	}
	observed := types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: pid, StartToken: token}, Brand: "local"}
	if deps.ProcessLive != nil {
		return deps.ProcessLive(observed)
	}
	return processidentity.RecordedInstanceIsLive(observed, processidentity.OSProbe)
}

func getenv(deps OwnershipDeps, name string) string {
	if deps.Getenv == nil {
		return ""
	}
	return deps.Getenv(name)
}

func registrationPath(deps OwnershipDeps) string {
	return client.DaemonDiscoveryFiles(func(name string) string { return getenv(deps, name) }, deps.HostOS, deps.TempDir, deps.Home).Registration
}

// AcquireDaemonRegistration atomically claims the machine rendezvous, evicting only a dead holder.
func AcquireDaemonRegistration(orchDir types.OrchDir, deps OwnershipDeps) (types.DaemonRegistrationResult, error) {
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
	registration := types.DaemonRegistration{OrchDir: string(orchdir.OrchDirAt(absolute)), Pid: deps.Pid, StartToken: *token, OsSide: orchd.HostOs(deps.HostOS), Socket: runtime.Socket, Token: runtime.Token, Port: runtime.Port}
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
func ReleaseDaemonRegistration(deps OwnershipDeps) error {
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

// AcquireDaemonLock acquires the one-per-host daemon lock, returning false when another instance owns it.
func AcquireDaemonLock(orchDir types.OrchDir, deps OwnershipDeps) (bool, error) {
	if err := util.EnsurePrivateDir(string(orchDir), units.PrivateDirMode); err != nil {
		return false, err
	}
	files := client.DaemonRuntimeFiles(orchDir)
	entrypoint := deps.EntryPoint
	if entrypoint == "" {
		if resolved, err := client.DaemonEntrypoint(func(name string) string { return getenv(deps, name) }); err == nil {
			entrypoint = resolved
		}
	}
	if entrypoint == "" && len(deps.Args) > 1 {
		entrypoint = deps.Args[1]
	}
	codeHash := "unknown"
	if entrypoint != "" {
		if _, err := os.Stat(entrypoint); err == nil && deps.ComputeCodeHash != nil {
			value, hashErr := deps.ComputeCodeHash(entrypoint)
			if hashErr != nil {
				return false, hashErr
			}
			codeHash = value
		}
	}
	now := time.Now
	if deps.Now != nil {
		now = deps.Now
	}
	record := orchd.LockRecord{Pid: deps.Pid, CodeHash: codeHash, StartedAt: now().UTC().Format(time.RFC3339Nano), StartToken: processStartToken(deps, int(deps.Pid))}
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

// ReexecSelf releases ownership, starts the replacement, and exits successfully.
func ReexecSelf(orchDir types.OrchDir, deps OwnershipDeps) error {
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
