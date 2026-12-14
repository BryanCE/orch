package client

// Reaching orchd: probing it, starting one when nothing holds its lock, and
// saying in a human sentence why it stayed silent.
//
// This is its own layer because the transport below it must not depend on it.
// rpc.go speaks the wire and owns the error vocabulary; identity
// registration needs a daemon to be RUNNING first, so it reaches up into the commands
// for EnsureDaemon and the two files imported each other. Rule 9's stack runs
// one way — transport, then reachability, then the CLI verb — so the function
// that starts a daemon lives between them and nothing above it is imported here.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// reachMachineFacts returns the host operating system, temp directory and home the daemon's discovery files are found by.
func reachMachineFacts(getenv func(string) string) (hostOS, tempDir, home string) {
	return runtime.GOOS, os.TempDir(), getenv("HOME")
}

// DaemonLockPid is the pid in the daemon lock, once the lifecycle layer has vetted the record.
// A pid alone is never authority to signal — see ProvenDaemonPid. It is nil when there is none.
func DaemonLockPid(getenv func(string) string, directory types.OrchDir) *int64 {
	if lock := ReadDaemonLock(directory); lock != nil {
		pid := lock.Pid
		return &pid
	}
	hostOS, tempDir, home := reachMachineFacts(getenv)
	if registration := LiveDaemonRegistration(getenv, hostOS, tempDir, home, &directory); registration != nil {
		pid := registration.Pid
		return &pid
	}
	return nil
}

// DaemonProbe is orchd's liveness. `not-listening` is proof nothing holds its endpoints and is the
// ONLY verdict that may cost a daemon its life; `unreachable` means the probe outran
// its budget, which on a loaded machine a perfectly healthy daemon does constantly.
// An RPC error still means it answered, and anything unclassifiable stays unreachable.
type DaemonProbe string

const (
	DaemonProbeAnswered     DaemonProbe = "answered"
	DaemonProbeNotListening DaemonProbe = "not-listening"
	DaemonProbeUnreachable  DaemonProbe = "unreachable"
)

// Valid reports whether the probe verdict is one of the declared verdicts.
func (v DaemonProbe) Valid() bool {
	return v == DaemonProbeAnswered || v == DaemonProbeNotListening || v == DaemonProbeUnreachable
}

// BIND_GRACE_MS is how long orchd may hold the lock before it has bound its socket.
const BIND_GRACE_MS int64 = 1_000

// START_GRACE_MS is how long a daemon just started, or just reloaded, has to answer.
const START_GRACE_MS int64 = 5_000

// probeFloorMS is the least a probe waits, however near the deadline is.
const probeFloorMS int64 = 50

// terminateGrace is how long a wedged daemon has to exit once it is told to.
const terminateGrace int64 = 3_000

// probeBudgetMs is the time a probe waits for orchd to answer. It is generous on purpose: a busy orchd blocks for seconds,
// and this budget is what a starved probe used to mistake for a dead daemon. Idle answers cost ~2ms.
func probeBudgetMs(directory types.OrchDir) (int64, error) {
	current, err := settings.FileSettingsManager(directory).CurrentOrNull()
	if err != nil {
		return 0, err
	}
	if current == nil {
		return settings.SettingsDefaults().Timeouts.DaemonProbeMs, nil
	}
	return current.Timeouts.DaemonProbeMS, nil
}

// ProbeDaemon asks orchd whether it is there. A nil timeoutMs is the probe budget of the settings.
func ProbeDaemon(ctx context.Context, getenv func(string) string, directory types.OrchDir, timeoutMs *int64) (DaemonProbe, error) {
	var budget int64
	if timeoutMs != nil {
		budget = *timeoutMs
	} else {
		fromSettings, err := probeBudgetMs(directory)
		if err != nil {
			return "", err
		}
		budget = fromSettings
	}
	_, err := RpcCall[types.DaemonStatus](ctx, string(directory), "daemon-status", nil, budget)
	if err == nil {
		return DaemonProbeAnswered, nil
	}
	var rpcError *RpcError
	if errors.As(err, &rpcError) {
		return DaemonProbeAnswered, nil
	}
	var absent *DaemonAbsentError
	if errors.As(err, &absent) {
		return DaemonProbeNotListening, nil
	}
	return DaemonProbeUnreachable, nil
}

func probeBudget(directory types.OrchDir, deadline int64) (int64, error) {
	budget, err := probeBudgetMs(directory)
	if err != nil {
		return 0, err
	}
	return max(probeFloorMS, min(budget, deadline-time.Now().UnixMilli())), nil
}

// AwaitDaemonProbe probes until orchd answers or the deadline, in epoch milliseconds, passes, reporting the last verdict —
// covers the window where it holds the lock but has not finished binding its socket.
func AwaitDaemonProbe(ctx context.Context, getenv func(string) string, directory types.OrchDir, deadline int64) (DaemonProbe, error) {
	pollMs, err := SpawnAttachPollMs(directory)
	if err != nil {
		return "", err
	}
	return UntilReached(ctx, time.UnixMilli(deadline), pollMs, func() (DaemonProbe, error) {
		budget, err := probeBudget(directory, deadline)
		if err != nil {
			return "", err
		}
		return ProbeDaemon(ctx, getenv, directory, &budget)
	}, func(verdict DaemonProbe) bool { return verdict == DaemonProbeAnswered })
}

// ProbeSilence is a probe that went unanswered: it never reached a command, so nothing was done.
func ProbeSilence(directory types.OrchDir) (DaemonSilence, error) {
	budget, err := probeBudgetMs(directory)
	if err != nil {
		return DaemonSilence{}, err
	}
	return DaemonSilence{Stage: DaemonSilenceStageConnect, TimeoutMs: budget}, nil
}

// silentOutcome is what became of the command when orchd went silent, by how far its request got.
var silentOutcome = map[DaemonSilenceStage]string{
	DaemonSilenceStageConnect:  "so this command did nothing; run it again",
	DaemonSilenceStageResponse: "after it took the request, so it may have done it; check its effect before you run it again",
}

// StarvedDaemonRefusal is what orch says instead of killing a daemon it merely could not reach in time.
func StarvedDaemonRefusal(directory types.OrchDir, lockPid *int64, silence DaemonSilence) string {
	owner := "orchd"
	if lockPid != nil {
		owner = fmt.Sprintf("orchd pid %d", *lockPid)
	}
	return fmt.Sprintf("%s did not answer within %dms, %s. ", owner, silence.TimeoutMs, silentOutcome[silence.Stage]) +
		fmt.Sprintf("orchd was NOT stopped — a timeout is no proof it died. orchd is busy: read %s", orchlog.LogFile(directory))
}

// logTailBytes is how far back the log is read for the one line that says why orchd went.
const logTailBytes int64 = 4_096

// describeRecord is one record as one line a human reads: its event, and the message a crash carries.
func describeRecord(record orchd.LogRecord) string {
	if record.Fields != nil {
		if value := (*record.Fields)["message"]; value != nil {
			if message, ok := (*value).(string); ok {
				return record.Event + ": " + util.Collapse(message)
			}
		}
	}
	return record.Event
}

// orchdRecord reads one log line as an orchd record, or nil when it is none.
func orchdRecord(line string) *orchd.LogRecord {
	var record orchd.LogRecord
	if json.Unmarshal([]byte(line), &record) != nil {
		return nil
	}
	if record.Proc != orchd.LogRecordProc(types.LogProcOrchd) || !record.Level.Valid() || record.Event == "" {
		return nil
	}
	return &record
}

// LastDaemonEvent is what orchd logged last, read from the tail so a long log stays cheap. It is nil when there is none.
func LastDaemonEvent(directory types.OrchDir) *string {
	file, err := os.Open(orchlog.LogFile(directory))
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil
	}
	size := info.Size()
	from := max(0, size-logTailBytes)
	tail := make([]byte, size-from)
	if _, err := file.ReadAt(tail, from); err != nil && !errors.Is(err, io.EOF) {
		return nil
	}
	// filter first: an all-blank tail must read as "orchd logged nothing", not as an empty line.
	var lines []string
	for _, line := range strings.Split(js.TrimEnd(string(tail)), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line != "" {
			lines = append(lines, line)
		}
	}
	for index := len(lines) - 1; index >= 0; index-- {
		if record := orchdRecord(lines[index]); record != nil {
			described := describeRecord(*record)
			return &described
		}
	}
	return nil
}

// departedDaemonRefusal is what orch says when nothing answered and no process was alive to answer. The pid
// is knowable without waiting, so a departed daemon must never be reported as a
// timeout: that wording sends the operator to the log to learn what orch already knew.
func departedDaemonRefusal(directory types.OrchDir, lockPid *int64) string {
	owner := "orchd holds no lock and nothing answered"
	if lockPid != nil {
		owner = fmt.Sprintf("orchd pid %d is not running", *lockPid)
	}
	seen := ""
	if lastEvent := LastDaemonEvent(directory); lastEvent != nil && *lastEvent != "" {
		seen = fmt.Sprintf("orchd last logged %s. ", *lastEvent)
	}
	return fmt.Sprintf("%s; its endpoint is stale, not busy. %s", owner, seen) +
		fmt.Sprintf("Start a fresh one with 'orch daemon start'; %s has the rest.", orchlog.LogFile(directory))
}

// LiveDaemonPid is the lock's pid, but only while that process is running. A dial that times out
// with none leaves nothing that could have been starved: orchd is gone.
func LiveDaemonPid(getenv func(string) string, directory types.OrchDir) *int64 {
	lockPid := DaemonLockPid(getenv, directory)
	if lockPid != nil && util.PIDAlive(int(*lockPid)) {
		return lockPid
	}
	return nil
}

// UnreachableRefusal is why orchd stayed silent past its budget — a live daemon starved, or a departed one.
func UnreachableRefusal(getenv func(string) string, directory types.OrchDir, silence DaemonSilence) string {
	lockPid := DaemonLockPid(getenv, directory)
	if lockPid != nil && util.PIDAlive(int(*lockPid)) {
		return StarvedDaemonRefusal(directory, lockPid, silence)
	}
	return departedDaemonRefusal(directory, lockPid)
}

// DaemonOutage is orchd's silence as text a human should read, or nil when it answers.
func DaemonOutage(ctx context.Context, getenv func(string) string, directory types.OrchDir) (*string, error) {
	probe, err := ProbeDaemon(ctx, getenv, directory, nil)
	if err != nil {
		return nil, err
	}
	if probe == DaemonProbeAnswered {
		return nil, nil
	}
	if probe == DaemonProbeUnreachable {
		silence, err := ProbeSilence(directory)
		if err != nil {
			return nil, err
		}
		refusal := UnreachableRefusal(getenv, directory, silence)
		return &refusal, nil
	}
	outage := fmt.Sprintf("orchd is not listening (%s); run 'orch daemon start'", directory)
	return &outage, nil
}

func reachLogNumber(value int64) types.LogValue {
	return types.LogValue(strconv.FormatInt(value, 10))
}

func reachLogText(value string) types.LogValue {
	encoded, err := json.Marshal(value)
	if err != nil {
		return types.LogValue(`""`)
	}
	return types.LogValue(encoded)
}

// TerminateWedgedDaemon stops a daemon that holds the lock while nothing listens on its endpoints, so a fresh
// one can take it. Callers owe a `not-listening` verdict first — never a timeout.
// Announced: a daemon killed in silence is indistinguishable from one that crashed.
func TerminateWedgedDaemon(ctx context.Context, getenv func(string) string, directory types.OrchDir, logger types.Logger, lockPid int64, graceMs int64, exitPollMs int64, stdout io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hostOS, tempDir, home := reachMachineFacts(getenv)
	wedged := ProvenDaemonPid(directory, getenv, hostOS, tempDir, home)
	if wedged == nil {
		return errors.New(UnprovenLockRefusal(directory, lockPid))
	}
	logger.Warn("daemon.wedged-stopping", map[string]types.LogValue{"pid": reachLogNumber(*wedged)}, nil)
	_, _ = fmt.Fprintf(stdout, "orchd pid %d holds the lock but did not answer; stopping it\n", *wedged)
	TerminateDaemon(int(*wedged), graceMs, exitPollMs)
	return nil
}

// SpawnAttachPollMs is the gap between attempts to reach orchd: the settings file's spawn attach poll, or the defaults
// when none is written.
func SpawnAttachPollMs(directory types.OrchDir) (int64, error) {
	current, err := settings.FileSettingsManager(directory).CurrentOrNull()
	if err != nil {
		return 0, err
	}
	if current == nil {
		return settings.SettingsDefaults().Timeouts.SpawnAttachPollMs, nil
	}
	return current.Timeouts.SpawnAttachPollMS, nil
}

// exitPollMsOf is how often a wait for a process to exit looks again: the settings file's, or the defaults when none is written.
func exitPollMsOf(directory types.OrchDir) (int64, error) {
	current, err := settings.FileSettingsManager(directory).CurrentOrNull()
	if err != nil {
		return 0, err
	}
	if current == nil {
		return settings.SettingsDefaults().Timeouts.ExitPollMs, nil
	}
	return current.Timeouts.ExitPollMS, nil
}

// reachDaemonEnvironment is the environment orchd starts with: this process's, without the package runner's node_modules/.bin folders on PATH.
func reachDaemonEnvironment() []string {
	source := map[string]*string{}
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			held := value
			source[name] = &held
		}
	}
	env := []string{}
	for name, value := range DaemonEnv(source, string(os.PathListSeparator)) {
		if value != nil {
			env = append(env, name+"="+*value)
		}
	}
	return env
}

// EnsureDaemon reaches orchd, starting one when nothing holds its lock. It RETURNS an error when it cannot be
// reached: whether an unreachable daemon ends the command is the caller's ruling, and
// exiting from in here is what killed a spawn that had already placed its panes.
func EnsureDaemon(ctx context.Context, getenv func(string) string, directory types.OrchDir, logger types.Logger, stdout io.Writer) error {
	probe, err := ProbeDaemon(ctx, getenv, directory, nil)
	if err != nil {
		return err
	}
	if probe == DaemonProbeAnswered {
		return nil
	}
	livePid := LiveDaemonPid(getenv, directory)
	// A timeout only leaves liveness unknown while some process is alive to be starved.
	// With none, a stale endpoint file swallowed the dial, and orch owes a fresh daemon
	// rather than a refusal — refusing is what left every later command timing out at a
	// daemon that had been dead for hours.
	if probe == DaemonProbeUnreachable && livePid != nil {
		silence, err := ProbeSilence(directory)
		if err != nil {
			return err
		}
		return errors.New(StarvedDaemonRefusal(directory, livePid, silence))
	}
	if livePid != nil {
		// Lock taken but nothing listening: it may still be binding its socket.
		graced, err := AwaitDaemonProbe(ctx, getenv, directory, time.Now().UnixMilli()+BIND_GRACE_MS)
		if err != nil {
			return err
		}
		if graced == DaemonProbeAnswered {
			return nil
		}
		if graced == DaemonProbeUnreachable {
			silence, err := ProbeSilence(directory)
			if err != nil {
				return err
			}
			return errors.New(StarvedDaemonRefusal(directory, livePid, silence))
		}
		exitPollMS, err := exitPollMsOf(directory)
		if err != nil {
			return err
		}
		if err := TerminateWedgedDaemon(ctx, getenv, directory, logger, *livePid, terminateGrace, exitPollMS, stdout); err != nil {
			return err
		}
	} else if probe == DaemonProbeUnreachable {
		if _, err := ClearDaemonRuntime(directory); err != nil {
			return err
		}
	}
	entrypoint, err := DaemonEntrypoint(getenv)
	if err != nil {
		return err
	}
	if _, err := Daemonize(directory, entrypoint, []string{}, reachDaemonEnvironment()); err != nil {
		return err
	}
	started, err := AwaitDaemonProbe(ctx, getenv, directory, time.Now().UnixMilli()+START_GRACE_MS)
	if err != nil {
		return err
	}
	if started == DaemonProbeAnswered {
		return nil
	}
	if started == DaemonProbeUnreachable {
		silence, err := ProbeSilence(directory)
		if err != nil {
			return err
		}
		return errors.New(UnreachableRefusal(getenv, directory, silence))
	}
	return NewDaemonAbsentError(directory, LastDaemonEvent(directory))
}

// EnsureDaemonOrWarn reaches orchd, or warns and carries on. For the commands specified to work with the
// daemon absent, where its silence costs its rows and never the whole command.
func EnsureDaemonOrWarn(ctx context.Context, getenv func(string) string, directory types.OrchDir, logger types.Logger, stdout io.Writer) {
	err := EnsureDaemon(ctx, getenv, directory, logger, stdout)
	if err == nil {
		return
	}
	message := util.ErrorMessage(err)
	logger.Warn("daemon.unavailable", map[string]types.LogValue{"error": reachLogText(message)}, nil)
	_, _ = fmt.Fprintf(stdout, "warning: %s\n", message)
}

// TranslateDaemonError translates daemon liveness failures once at the command boundary.
func TranslateDaemonError(getenv func(string) string, directory types.OrchDir, err error) error {
	var absent *DaemonAbsentError
	if errors.As(err, &absent) {
		hint := "orchd did not start"
		if absent.LastEvent == nil {
			hint = "run 'orch daemon start'"
		}
		return fmt.Errorf("orch daemon unavailable; %s: %s", hint, util.ErrorMessage(err))
	}
	var unreachable *DaemonUnreachableError
	if errors.As(err, &unreachable) {
		return errors.New(UnreachableRefusal(getenv, directory, unreachable.Silence))
	}
	return err
}

// RpcRegisterSession registers a driving session and returns the identity issued by the daemon.
func RpcRegisterSession(ctx context.Context, getenv func(string) string, orchDir types.OrchDir, logger types.Logger, timeoutMs int64, label *string, stdout io.Writer) (orchd.RegisteredSession, error) {
	if err := EnsureDaemon(ctx, getenv, orchDir, logger, stdout); err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(getenv, orchDir, err)
	}
	claim, err := SessionClaim(getenv, orchDir, label, nil)
	if err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(getenv, orchDir, err)
	}
	identity, err := RpcCall[orchd.RegisteredSession](ctx, string(orchDir), "register-session", claim, timeoutMs)
	if err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(getenv, orchDir, err)
	}
	if identity.RegistrationWarning != nil && *identity.RegistrationWarning != "" {
		logger.Warn("daemon.registration-warning", map[string]types.LogValue{"warning": reachLogText(*identity.RegistrationWarning)}, nil)
		_, _ = fmt.Fprintf(stdout, "warning: %s\n", *identity.RegistrationWarning)
	}
	return identity, nil
}
