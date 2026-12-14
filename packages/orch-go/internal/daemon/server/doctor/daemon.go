// Package doctor contains daemon health checks.
package doctor

import (
	"os"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CheckDaemonRegistration verifies the machine declaration independently from any project's ORCH_DIR.
func CheckDaemonRegistration(getenv func(string) string, hostOS string, tempDir, home string, alive func(int64) bool) types.CheckResult {
	registration := client.ReadDaemonRegistration(getenv, hostOS, tempDir, home)
	if registration == nil {
		return types.CheckResult{ID: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusOk, Detail: "no daemon is registered on this machine"}
	}
	live := client.LiveDaemonRegistration(getenv, hostOS, tempDir, home, nil)
	if live != nil && alive(registration.Pid) {
		return types.CheckResult{ID: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusOk,
			Detail: "live-and-registered daemon (pid " + itoa(registration.Pid) + ") at socket " + registration.Socket + "; token " + registration.Token}
	}
	path := client.DaemonDiscoveryFiles(getenv, hostOS, tempDir, home).Registration
	return types.CheckResult{ID: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusWarn,
		Detail: "registered-but-dead daemon (pid " + itoa(registration.Pid) + ") at socket " + registration.Socket + "; token " + registration.Token,
		Fix:    &types.FixDescriptor{Description: "Remove the dead orchd machine registration", Destructive: boolPointer(true), Apply: func() error { return os.Remove(path) }}}
}

// CheckOsExecutors reports which OS side orch can actually run something on.
func CheckOsExecutors(getenv func(string) string, hostOS string, tempDir, home string, alive func(int64) bool) types.CheckResult {
	id, label, here := "os-executors", "OS-side executors", string(host.HostOsCurrent())
	registration := client.LiveDaemonRegistration(getenv, hostOS, tempDir, home, nil)
	if registration == nil || !alive(registration.Pid) {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "orch runs processes on the " + here + " side; no daemon is registered on this machine"}
	}
	if string(registration.OsSide) != here {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn,
			Detail: "the live daemon (pid " + itoa(registration.Pid) + ") is hosted on the " + string(registration.OsSide) + " side: no executor is available; orch on the " + here + " side can dial it at " + registration.Socket + ", but can neither start nor stop it."}
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk,
		Detail: "orch runs processes on the " + here + " side, where the registered daemon (pid " + itoa(registration.Pid) + ") is live."}
}

// CheckDaemonPresence reports whether orchd is absent, invalid, stale, or running.
func CheckDaemonPresence(orchDir types.OrchDir, alive func(int64) bool) types.CheckResult {
	files := client.DaemonRuntimeFiles(orchDir)
	_, statErr := os.Stat(files.Lock)
	exists := statErr == nil
	lock := client.ReadDaemonLock(orchDir)
	if !exists {
		return types.CheckResult{ID: "orchd", Label: "orchd presence", Status: types.CheckStatusOk, Detail: "orchd is absent (daemon is optional)"}
	}
	if lock == nil {
		return types.CheckResult{ID: "orchd", Label: "orchd presence", Status: types.CheckStatusWarn, Detail: "orchd lock is present but invalid"}
	}
	if !alive(lock.Pid) {
		return types.CheckResult{ID: "orchd", Label: "orchd presence", Status: types.CheckStatusWarn, Detail: "orchd is stale (lock for dead pid " + itoa(lock.Pid) + "); run orch daemon start"}
	}
	return types.CheckResult{ID: "orchd", Label: "orchd presence", Status: types.CheckStatusOk, Detail: "orchd is running (pid " + itoa(lock.Pid) + ")"}
}

// CheckDaemonStaleness reports whether the running daemon's code differs from the file it runs from.
func CheckDaemonStaleness(orchDir types.OrchDir, alive func(int64) bool) (types.CheckResult, error) {
	lock := client.ReadDaemonLock(orchDir)
	if lock == nil || !alive(lock.Pid) {
		return types.CheckResult{ID: "orchd-staleness", Label: "orchd code", Status: types.CheckStatusSkip, Detail: "orchd is not running"}, nil
	}
	skew, err := client.ReadDaemonCodeSkew(orchDir)
	if err != nil {
		return types.CheckResult{}, err
	}
	if skew != nil {
		return types.CheckResult{ID: "orchd-staleness", Label: "orchd code", Status: types.CheckStatusWarn, Detail: "orchd code is stale (lock " + skew.DaemonHash + ", disk " + skew.DiskHash + "); run orch daemon reload"}, nil
	}
	return types.CheckResult{ID: "orchd-staleness", Label: "orchd code", Status: types.CheckStatusOk, Detail: "orchd code is current (" + lock.CodeHash + ")"}, nil
}

func staleLockResult(lockFile, why string) types.CheckResult {
	return types.CheckResult{ID: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusFail, Detail: "stale orchd lock " + lockFile + " (" + why + ")",
		Fix: &types.FixDescriptor{Description: "Remove stale orchd lock " + lockFile + " (" + why + ")", Apply: func() error { return os.Remove(lockFile) }}}
}

// CheckDaemonLock reports whether the orchd lock belongs to a live daemon.
func CheckDaemonLock(orchDir types.OrchDir, alive func(int64) bool) types.CheckResult {
	files := client.DaemonRuntimeFiles(orchDir)
	_, statErr := os.Stat(files.Lock)
	if os.IsNotExist(statErr) {
		return types.CheckResult{ID: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusOk, Detail: "no orchd lock"}
	}
	lock := client.ReadDaemonLock(orchDir)
	if lock == nil {
		return staleLockResult(files.Lock, "names no verifiable daemon")
	}
	if alive(lock.Pid) {
		return types.CheckResult{ID: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusOk, Detail: "lock belongs to live pid " + itoa(lock.Pid)}
	}
	return staleLockResult(files.Lock, "dead pid "+itoa(lock.Pid))
}

// CheckDaemonSocket reports whether orchd has a bound transport.
func CheckDaemonSocket(transport *string, pid int64) types.CheckResult {
	if transport == nil {
		return types.CheckResult{ID: "orchd-socket", Label: "orchd socket", Status: types.CheckStatusFail, Detail: "orchd pid " + itoa(pid) + " has no socket bound; try orch daemon start"}
	}
	return types.CheckResult{ID: "orchd-socket", Label: "orchd socket", Status: types.CheckStatusOk, Detail: "orchd pid " + itoa(pid) + " answers on " + *transport}
}

func itoa(value int64) string { return strconv.FormatInt(value, 10) }
