// Package client implements the daemon process lifecycle helpers.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const hashLength = 12

// DaemonEntrypoint returns the orchd this CLI starts: ORCHD_ENTRYPOINT when it is set, else the orchd
// binary installed beside the running executable.
func DaemonEntrypoint(getenv func(string) string) (string, error) {
	if value := getenv("ORCHD_ENTRYPOINT"); value != "" {
		return value, nil
	}
	return util.Sibling(util.BinaryOrchd)
}

// daemonCodeState is where the code the live orchd runs stands against the file it runs from.
type daemonCodeState int

const (
	// DaemonCodeAbsent is no live orchd holding the lock. It is the zero value.
	DaemonCodeAbsent daemonCodeState = iota
	// DaemonCodeCurrent is an orchd that runs the code its file holds.
	DaemonCodeCurrent
	// DaemonCodeStale is an orchd whose file changed under it.
	DaemonCodeStale
)

// daemonCode is the code the live orchd runs against its file on disk now. Only ReadDaemonCode builds one,
// so its state and hashes agree; the zero value is no live orchd.
type daemonCode struct {
	state   daemonCodeState
	running string
	disk    string
}

// State is where the orchd's code stands.
func (code daemonCode) State() daemonCodeState { return code.state }

// Running is the hash of the code the orchd runs.
func (code daemonCode) Running() string { return code.running }

// Disk is the hash of the code its file holds now.
func (code daemonCode) Disk() string { return code.disk }

// ReadDaemonCode returns the code the live orchd runs against the file it runs from as that file is on
// disk now. The lock names the file, so either CLI gets the same answer for either orchd. A file that is
// gone has no hash to compare: that is an error naming the fix.
func ReadDaemonCode(ctx context.Context, orchDir types.OrchDir) (daemonCode, error) {
	lock := ReadDaemonLock(ctx, orchDir)
	if lock == nil || !util.PIDAlive(int(lock.Pid)) {
		return daemonCode{}, nil
	}
	disk, err := ComputeCodeHash(lock.Entrypoint)
	if errors.Is(err, fs.ErrNotExist) {
		return daemonCode{}, fmt.Errorf("orchd (pid %d) runs %s, which is gone; fix: orch daemon reload", lock.Pid, lock.Entrypoint)
	}
	if err != nil {
		return daemonCode{}, err
	}
	if disk == lock.CodeHash {
		return daemonCode{state: DaemonCodeCurrent, running: disk, disk: disk}, nil
	}
	return daemonCode{state: DaemonCodeStale, running: lock.CodeHash, disk: disk}, nil
}

// ReadDaemonRegistration reads the machine-wide daemon registration without checking liveness.
func ReadDaemonRegistration(getenv func(string) string, hostOS string, tempDir, home string) *orchd.DaemonRegistration {
	path := DaemonDiscoveryFiles(getenv, hostOS, tempDir, home).Registration
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	if wire.Conforms("DaemonRegistration", data) != nil {
		return nil
	}
	var record orchd.DaemonRegistration
	if json.Unmarshal(data, &record) != nil {
		return nil
	}
	return &record
}

func recordedDaemonIsLive(ctx context.Context, record *orchd.DaemonRegistration) bool {
	if !util.PIDAlive(int(record.Pid)) {
		return false
	}
	token, ok := util.StartToken(ctx, int(record.Pid))
	return ok && token == record.StartToken
}

// LiveDaemonRegistration returns the registration only while its recorded process is live.
func LiveDaemonRegistration(ctx context.Context, getenv func(string) string, hostOS string, tempDir, home string, orchDir *types.OrchDir) *orchd.DaemonRegistration {
	record := ReadDaemonRegistration(getenv, hostOS, tempDir, home)
	if record == nil || !recordedDaemonIsLive(ctx, record) {
		return nil
	}
	if orchDir != nil {
		left, _ := filepath.Abs(record.OrchDir)
		right, _ := filepath.Abs(string(*orchDir))
		if left != right {
			return nil
		}
	}
	return record
}

// DaemonStartRefusal returns the shared refusal message for an already-running daemon.
func DaemonStartRefusal(live orchd.DaemonRegistration) string {
	return fmt.Sprintf("orchd is already running on this machine (pid %d on the %s side, store %s); start refused. Dial it at socket %s with token %s, or stop it with 'orch daemon stop'.", live.Pid, live.OsSide, live.OrchDir, live.Socket, live.Token)
}

// ProvenDaemonPid returns a pid only when the process is proven to own the daemon lock.
func ProvenDaemonPid(ctx context.Context, orchDir types.OrchDir, getenv func(string) string, hostOS string, tempDir, home string) *int64 {
	lock := readLock(DaemonRuntimeFiles(orchDir).Lock)
	if lock != nil {
		if lock.StartToken == "" || !util.PIDAlive(int(lock.Pid)) {
			return nil
		}
		token, ok := util.StartToken(ctx, int(lock.Pid))
		if ok && token == lock.StartToken {
			return &lock.Pid
		}
		return nil
	}
	registration := LiveDaemonRegistration(ctx, getenv, hostOS, tempDir, home, &orchDir)
	if registration != nil {
		return &registration.Pid
	}
	return nil
}

// readLock reads a lock record, returning nil when the file is absent or fails the LockRecord schema.
func readLock(file string) *orchd.LockRecord {
	data, err := os.ReadFile(file)
	if err != nil || wire.Conforms("LockRecord", data) != nil {
		return nil
	}
	var record orchd.LockRecord
	if json.Unmarshal(data, &record) != nil {
		return nil
	}
	return &record
}

// ReadDaemonLock reads the lock identity, returning nil when absent or recycled.
func ReadDaemonLock(ctx context.Context, orchDir types.OrchDir) *orchd.LockRecord {
	record := readLock(DaemonRuntimeFiles(orchDir).Lock)
	if record == nil {
		return nil
	}
	if util.PIDAlive(int(record.Pid)) && record.StartToken != "" {
		token, ok := util.StartToken(ctx, int(record.Pid))
		if ok && token != record.StartToken {
			return nil
		}
	}
	return record
}

// LockHolderIsLive reports whether a readable lock names a live process. A lock without a start
// token, or whose process has a start token the OS cannot report, is live when its pid is running.
func LockHolderIsLive(ctx context.Context, orchDir types.OrchDir) bool {
	record := readLock(DaemonRuntimeFiles(orchDir).Lock)
	if record == nil || !util.PIDAlive(int(record.Pid)) {
		return false
	}
	if record.StartToken == "" {
		return true
	}
	token, ok := util.StartToken(ctx, int(record.Pid))
	return !ok || token == record.StartToken
}

// ClearDaemonRuntime removes the daemon ownership files and returns the paths removed.
func ClearDaemonRuntime(orchDir types.OrchDir) ([]string, error) {
	removed := make([]string, 0, 4)
	for _, file := range daemonOwnershipFiles(orchDir) {
		err := os.Remove(file)
		if err == nil {
			removed = append(removed, file)
		} else if !errors.Is(err, os.ErrNotExist) {
			return removed, err
		}
	}
	return removed, nil
}

// TerminateDaemon sends SIGTERM and waits up to graceMs for the process to exit, looking again every exitPollMs.
func TerminateDaemon(ctx context.Context, pid int, graceMs int64, exitPollMs int64) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find daemon %d: %w", pid, err)
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return nil
		}
		return fmt.Errorf("signal daemon %d: %w", pid, err)
	}
	attempts := max(int64(1), (graceMs+exitPollMs-1)/exitPollMs)
	policy := types.RetryPolicy{Attempts: attempts, DelayMs: exitPollMs, Backoff: 1, Retryable: retry.EachError}
	_, err = retry.RetryingSync(ctx, fmt.Sprintf("wait for daemon %d to exit", pid), func() (struct{}, error) {
		if !util.PIDAlive(pid) {
			return struct{}{}, nil
		}
		return struct{}{}, errors.New("daemon is still alive")
	}, retry.NewPolicy(policy), retry.Options[struct{}]{})
	return err
}

// UnprovenLockRefusal explains why orch will not signal an unverified lock pid.
func UnprovenLockRefusal(orchDir types.OrchDir, pid int64) string {
	return fmt.Sprintf("orchd.lock names live pid %d, which orch cannot verify is its daemon - refusing to signal it. Stop that process yourself, or delete %s if it is stale.", pid, DaemonRuntimeFiles(orchDir).Lock)
}

// daemonEnv removes package-runner node_modules/.bin directories from PATH.
func daemonEnv(env map[string]*string) map[string]*string {
	out := make(map[string]*string, len(env))
	for k, v := range env {
		out[k] = v
	}
	separator := string(os.PathListSeparator)
	for name, value := range env {
		if strings.ToUpper(name) != "PATH" || value == nil {
			continue
		}
		parts := strings.Split(*value, separator)
		kept := parts[:0]
		for _, dir := range parts {
			normalized := strings.TrimSuffix(strings.ReplaceAll(dir, "\\", "/"), "/")
			if strings.HasSuffix(normalized, "/node_modules/.bin") || normalized == "node_modules/.bin" {
				continue
			}
			kept = append(kept, dir)
		}
		joined := strings.Join(kept, separator)
		out[name] = &joined
	}
	return out
}

// Daemonize starts orchd detached and returns its process id.
func Daemonize(ctx context.Context, starter func(context.Context, string, ...string) *exec.Cmd, orchDir types.OrchDir, entrypoint string, args []string, env []string) (pid int, err error) {
	if err := os.MkdirAll(string(orchDir), 0700); err != nil {
		return 0, err
	}
	if err := os.Chmod(string(orchDir), 0700); err != nil {
		return 0, err
	}
	log, err := os.OpenFile(filepath.Join(string(orchDir), "orch.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	cmd := starter(context.WithoutCancel(ctx), entrypoint, args...)
	cmd.Env = env
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	run.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	if cmd.Process == nil {
		return 0, fmt.Errorf("daemon process did not provide a pid")
	}
	pid = cmd.Process.Pid
	if err := cmd.Process.Release(); err != nil {
		return 0, fmt.Errorf("release daemon process: %w", err)
	}
	return pid, nil
}

// RunForeground starts orchd attached to the current terminal and returns its exit code.
func RunForeground(ctx context.Context, starter func(context.Context, string, ...string) *exec.Cmd, entrypoint string, args, env []string) int {
	cmd := starter(ctx, entrypoint, args...)
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return 1
	}
	err := cmd.Wait()
	if err == nil {
		return 0
	}
	if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() >= 0 {
		return cmd.ProcessState.ExitCode()
	}
	return 1
}

// ComputeCodeHash returns the leading twelve hexadecimal characters of the entrypoint SHA-256.
func ComputeCodeHash(entryFile string) (string, error) {
	return shared.CodeHash(entryFile, hashLength)
}
