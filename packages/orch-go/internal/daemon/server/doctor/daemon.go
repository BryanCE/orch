// Package doctor contains daemon health checks.
package doctor

import (
	"context"
	"os"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// checkDaemonRegistration verifies the machine declaration independently from any project's ORCH_DIR.
func checkDaemonRegistration(ctx context.Context, getenv func(string) string, hostOS string, tempDir, home string, alive func(int64) bool) types.CheckResult {
	registration := client.ReadDaemonRegistration(getenv, hostOS, tempDir, home)
	if registration == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusOk, Detail: "no daemon is registered on this machine"}}
	}
	live := client.LiveDaemonRegistration(ctx, getenv, hostOS, tempDir, home, nil)
	if live != nil && alive(registration.Pid) {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusOk, Detail: "live-and-registered daemon (pid " + itoa(registration.Pid) + ") at socket " + registration.Socket + "; token " + registration.Token}}
	}
	path := client.DaemonDiscoveryFiles(getenv, hostOS, tempDir, home).Registration
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-registration", Label: "orchd registration", Status: types.CheckStatusWarn, Detail: "registered-but-dead daemon (pid " + itoa(registration.Pid) + ") at socket " + registration.Socket + "; token " + registration.Token, Fix: &orchd.CheckFix{Description: "Remove the dead orchd machine registration", Destructive: orchd.Some(true)}}, Apply: func() error { return os.Remove(path) }}
}

// checkOsExecutors reports which OS side orch can actually run something on.
func checkOsExecutors(ctx context.Context, getenv func(string) string, hostOS string, tempDir, home string, alive func(int64) bool) types.CheckResult {
	id, label, here := "os-executors", "OS-side executors", string(host.HostOsCurrent())
	registration := client.LiveDaemonRegistration(ctx, getenv, hostOS, tempDir, home, nil)
	if registration == nil || !alive(registration.Pid) {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "orch runs processes on the " + here + " side; no daemon is registered on this machine"}}
	}
	if string(registration.OsSide) != here {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "the live daemon (pid " + itoa(registration.Pid) + ") is hosted on the " + string(registration.OsSide) + " side: no executor is available; orch on the " + here + " side can dial it at " + registration.Socket + ", but can neither start nor stop it."}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "orch runs processes on the " + here + " side, where the registered daemon (pid " + itoa(registration.Pid) + ") is live."}}
}

// checkDaemonPresence reports whether orchd is absent, invalid, stale, or running.
func checkDaemonPresence(ctx context.Context, orchDir types.OrchDir, alive func(int64) bool) types.CheckResult {
	files := client.DaemonRuntimeFiles(orchDir)
	_, statErr := os.Stat(files.Lock)
	exists := statErr == nil
	lock := client.ReadDaemonLock(ctx, orchDir)
	if !exists {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd", Label: "orchd presence", Status: types.CheckStatusOk, Detail: "orchd is absent (daemon is optional)"}}
	}
	if lock == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd", Label: "orchd presence", Status: types.CheckStatusWarn, Detail: "orchd lock is present but invalid"}}
	}
	if !alive(lock.Pid) {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd", Label: "orchd presence", Status: types.CheckStatusWarn, Detail: "orchd is stale (lock for dead pid " + itoa(lock.Pid) + "); run orch daemon start"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd", Label: "orchd presence", Status: types.CheckStatusOk, Detail: "orchd is running (pid " + itoa(lock.Pid) + ")"}}
}

// checkDaemonStaleness reports whether the running daemon's code differs from the file it runs from.
func checkDaemonStaleness(ctx context.Context, orchDir types.OrchDir) (types.CheckResult, error) {
	code, err := client.ReadDaemonCode(ctx, orchDir)
	if err != nil {
		return types.CheckResult{}, err
	}
	check := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-staleness", Label: "orchd code"}}
	switch code.State() {
	case client.DaemonCodeAbsent:
		check.Status, check.Detail = types.CheckStatusSkip, "orchd is not running"
	case client.DaemonCodeCurrent:
		check.Status, check.Detail = types.CheckStatusOk, "orchd code is current ("+code.Running()+")"
	case client.DaemonCodeStale:
		check.Status, check.Detail = types.CheckStatusWarn, "orchd code is stale (lock "+code.Running()+", disk "+code.Disk()+"); run orch daemon reload"
	}
	return check, nil
}

func staleLockResult(lockFile, why string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusFail, Detail: "stale orchd lock " + lockFile + " (" + why + ")", Fix: &orchd.CheckFix{Description: "Remove stale orchd lock " + lockFile + " (" + why + ")"}}, Apply: func() error { return os.Remove(lockFile) }}
}

// checkDaemonLock reports whether the orchd lock belongs to a live daemon.
func checkDaemonLock(ctx context.Context, orchDir types.OrchDir, alive func(int64) bool) types.CheckResult {
	files := client.DaemonRuntimeFiles(orchDir)
	_, statErr := os.Stat(files.Lock)
	if os.IsNotExist(statErr) {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusOk, Detail: "no orchd lock"}}
	}
	lock := client.ReadDaemonLock(ctx, orchDir)
	if lock == nil {
		return staleLockResult(files.Lock, "names no verifiable daemon")
	}
	if alive(lock.Pid) {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-lock", Label: "orchd lock", Status: types.CheckStatusOk, Detail: "lock belongs to live pid " + itoa(lock.Pid)}}
	}
	return staleLockResult(files.Lock, "dead pid "+itoa(lock.Pid))
}

// checkDaemonSocket reports whether orchd has a bound transport.
func checkDaemonSocket(transport orchd.Optional[string], pid int64) types.CheckResult {
	if !transport.Set {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-socket", Label: "orchd socket", Status: types.CheckStatusFail, Detail: "orchd pid " + itoa(pid) + " has no socket bound; try orch daemon start"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "orchd-socket", Label: "orchd socket", Status: types.CheckStatusOk, Detail: "orchd pid " + itoa(pid) + " answers on " + transport.Value}}
}

func itoa(value int64) string { return strconv.FormatInt(value, 10) }
