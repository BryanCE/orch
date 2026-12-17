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
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// reachMachineFacts returns the host operating system, temp directory and home the daemon's discovery files are found by.
func reachMachineFacts(getenv func(string) string) (hostOS, tempDir, home string) {
	return runtime.GOOS, os.TempDir(), getenv("HOME")
}

// DaemonLockPid is the pid in the daemon lock, once the lifecycle layer has vetted the record.
// A pid alone is never authority to signal — see ProvenDaemonPid. It is absent when there is none.
func DaemonLockPid(ctx context.Context, getenv func(string) string, directory types.OrchDir) *int64 {
	if lock := ReadDaemonLock(ctx, directory); lock != nil {
		pid := lock.Pid
		return &pid
	}
	hostOS, tempDir, home := reachMachineFacts(getenv)
	if registration := LiveDaemonRegistration(ctx, getenv, hostOS, tempDir, home, &directory); registration != nil {
		pid := registration.Pid
		return &pid
	}
	return nil
}

// daemonProbe is orchd's liveness. `not-listening` is proof nothing holds its endpoints and is the
// ONLY verdict that may cost a daemon its life; `unreachable` means the probe outran
// its budget, which on a loaded machine a perfectly healthy daemon does constantly.
// An RPC error still means it answered, and anything unclassifiable stays unreachable.
type daemonProbe string

const (
	daemonProbeAnswered     daemonProbe = "answered"
	daemonProbeNotListening daemonProbe = "not-listening"
	daemonProbeUnreachable  daemonProbe = "unreachable"
)

// valid reports whether the probe verdict is one of the declared verdicts.
func (v daemonProbe) valid() bool {
	return v == daemonProbeAnswered || v == daemonProbeNotListening || v == daemonProbeUnreachable
}

// TimeoutsSource is where the daemon timeouts come from: the settings the process runs on.
type TimeoutsSource interface {
	Timeouts() (types.OrchSettingsTimeouts, error)
}

// probeBudgetMs is the time a probe waits for orchd to answer. It is generous on purpose: a busy orchd blocks for seconds,
// and this budget is what a starved probe used to mistake for a dead daemon. Idle answers cost ~2ms.
func probeBudgetMs(source TimeoutsSource) (int64, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return 0, err
	}
	return timeouts.DaemonProbeMS, nil
}

// ProbeDaemon asks orchd whether it is there. A nil timeoutMs is the probe budget of the settings.
func ProbeDaemon(ctx context.Context, source TimeoutsSource, getenv func(string) string, directory types.OrchDir, timeoutMs *int64) (daemonProbe, error) {
	var budget int64
	if timeoutMs != nil {
		budget = *timeoutMs
	} else {
		fromSettings, err := probeBudgetMs(source)
		if err != nil {
			return "", err
		}
		budget = fromSettings
	}
	_, err := RpcCall(ctx, string(directory), wire.DaemonStatusCall(), budget)
	if err == nil {
		return daemonProbeAnswered, nil
	}
	var rpcError *RpcError
	if errors.As(err, &rpcError) {
		return daemonProbeAnswered, nil
	}
	var absent *DaemonAbsentError
	if errors.As(err, &absent) {
		return daemonProbeNotListening, nil
	}
	return daemonProbeUnreachable, nil
}

func probeBudget(source TimeoutsSource, deadline int64, now func() time.Time) (int64, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return 0, err
	}
	return max(timeouts.DaemonProbeFloorMS, min(timeouts.DaemonProbeMS, deadline-now().UnixMilli())), nil
}

// AwaitDaemonProbe probes until orchd answers or the deadline, in epoch milliseconds, passes, reporting the last verdict —
// covers the window where it holds the lock but has not finished binding its socket.
func AwaitDaemonProbe(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, directory types.OrchDir, deadline int64) (daemonProbe, error) {
	pollMs, err := daemonConnectPollMs(source)
	if err != nil {
		return "", err
	}
	return untilReached(ctx, now, time.UnixMilli(deadline), pollMs, func() (daemonProbe, error) {
		budget, err := probeBudget(source, deadline, now)
		if err != nil {
			return "", err
		}
		return ProbeDaemon(ctx, source, getenv, directory, &budget)
	}, func(verdict daemonProbe) bool { return verdict == daemonProbeAnswered })
}

// ProbeSilence is a probe that went unanswered: it never reached a command, so nothing was done.
func ProbeSilence(source TimeoutsSource) (daemonSilence, error) {
	budget, err := probeBudgetMs(source)
	if err != nil {
		return daemonSilence{}, err
	}
	return daemonSilence{Stage: daemonSilenceStageConnect, TimeoutMs: budget}, nil
}

// silentOutcome is what became of the command when orchd went silent, by how far its request got.
func silentOutcome(stage daemonSilenceStage) string {
	switch stage {
	case daemonSilenceStageConnect:
		return "so this command did nothing; run it again"
	case daemonSilenceStageResponse:
		return "after it took the request, so it may have done it; check its effect before you run it again"
	}
	return ""
}

// StarvedDaemonRefusal is what orch says instead of killing a daemon it merely could not reach in time.
func StarvedDaemonRefusal(directory types.OrchDir, lockPid *int64, silence daemonSilence) string {
	owner := "orchd"
	if lockPid != nil {
		owner = fmt.Sprintf("orchd pid %d", *lockPid)
	}
	return fmt.Sprintf("%s did not answer within %dms, %s. ", owner, silence.TimeoutMs, silentOutcome(silence.Stage)) +
		fmt.Sprintf("orchd was NOT stopped — a timeout is no proof it died. orchd is busy: read %s", orchlog.LogFile(directory))
}

// logTailBytes is how far back the log is read for the one line that says why orchd went.
const logTailBytes int64 = 4_096

// describeRecord is one record as one line a human reads: its event, and the message a crash carries.
func describeRecord(record orchd.LogRecord) string {
	value := record.Fields["message"]
	if value == nil || *value == nil {
		return record.Event
	}
	raw, err := json.Marshal(*value)
	if err != nil {
		return record.Event
	}
	var message string
	if err := json.Unmarshal(raw, &message); err != nil {
		return record.Event
	}
	return record.Event + ": " + util.Collapse(message)
}

// orchdRecord reads one log line as an orchd record, or nil when it is none.
func orchdRecord(line string) *orchd.LogRecord {
	var record orchd.LogRecord
	if json.Unmarshal([]byte(line), &record) != nil {
		return nil
	}
	if record.Proc != orchd.Orchd || !record.Level.Valid() || record.Event == "" {
		return nil
	}
	return &record
}

// readLogTail is the last logTailBytes of the log at path.
func readLogTail(path string) (tail []byte, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	from := max(0, size-logTailBytes)
	tail = make([]byte, size-from)
	if _, err := file.ReadAt(tail, from); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return tail, nil
}

// lastDaemonEvent is what orchd logged last, read from the tail so a long log stays cheap. It is absent when there is none.
func lastDaemonEvent(directory types.OrchDir) orchd.Optional[string] {
	tail, err := readLogTail(orchlog.LogFile(directory))
	if err != nil {
		return orchd.Optional[string]{}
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
			return orchd.Some(described)
		}
	}
	return orchd.Optional[string]{}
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
	if lastEvent := lastDaemonEvent(directory); lastEvent.Value != "" {
		seen = fmt.Sprintf("orchd last logged %s. ", lastEvent.Value)
	}
	return fmt.Sprintf("%s; its endpoint is stale, not busy. %s", owner, seen) +
		fmt.Sprintf("Start a fresh one with 'orch daemon start'; %s has the rest.", orchlog.LogFile(directory))
}

// LiveDaemonPid is the lock's pid, but only while that process is running. A dial that times out
// with none leaves nothing that could have been starved: orchd is gone.
func LiveDaemonPid(ctx context.Context, getenv func(string) string, directory types.OrchDir) *int64 {
	lockPid := DaemonLockPid(ctx, getenv, directory)
	if lockPid != nil && util.PIDAlive(int(*lockPid)) {
		return lockPid
	}
	return nil
}

// UnreachableRefusal is why orchd stayed silent past its budget — a live daemon starved, or a departed one.
func UnreachableRefusal(ctx context.Context, getenv func(string) string, directory types.OrchDir, silence daemonSilence) string {
	lockPid := DaemonLockPid(ctx, getenv, directory)
	if lockPid != nil && util.PIDAlive(int(*lockPid)) {
		return StarvedDaemonRefusal(directory, lockPid, silence)
	}
	return departedDaemonRefusal(directory, lockPid)
}

// DaemonOutage is orchd's silence as text a human should read, or nil when it answers.
func DaemonOutage(ctx context.Context, source TimeoutsSource, getenv func(string) string, directory types.OrchDir) (*string, error) {
	probe, err := ProbeDaemon(ctx, source, getenv, directory, nil)
	if err != nil {
		return nil, err
	}
	if probe == daemonProbeAnswered {
		return nil, nil
	}
	if probe == daemonProbeUnreachable {
		silence, err := ProbeSilence(source)
		if err != nil {
			return nil, err
		}
		refusal := UnreachableRefusal(ctx, getenv, directory, silence)
		return &refusal, nil
	}
	outage := fmt.Sprintf("orchd is not listening (%s); run 'orch daemon start'", directory)
	return &outage, nil
}

// TerminateWedgedDaemon stops a daemon that holds the lock while nothing listens on its endpoints, so a fresh
// one can take it. Callers owe a `not-listening` verdict first — never a timeout.
// Announced: a daemon killed in silence is indistinguishable from one that crashed.
func TerminateWedgedDaemon(ctx context.Context, getenv func(string) string, directory types.OrchDir, logger types.Logger, lockPid int64, graceMs int64, exitPollMs int64, stdout io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hostOS, tempDir, home := reachMachineFacts(getenv)
	wedged := ProvenDaemonPid(ctx, directory, getenv, hostOS, tempDir, home)
	if wedged == nil {
		return errors.New(UnprovenLockRefusal(directory, lockPid))
	}
	logger.Warn("daemon.wedged-stopping", orchlog.Int("pid", *wedged))
	_, announceErr := fmt.Fprintf(stdout, "orchd pid %d holds the lock but did not answer; stopping it\n", *wedged)
	terminateErr := TerminateDaemon(ctx, int(*wedged), graceMs, exitPollMs)
	if announceErr != nil {
		announceErr = fmt.Errorf("announce wedged daemon: %w", announceErr)
	}
	return errors.Join(announceErr, terminateErr)
}

// daemonConnectPollMs is the gap between attempts to reach an orchd that is not answering yet.
func daemonConnectPollMs(source TimeoutsSource) (int64, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return 0, err
	}
	return timeouts.DaemonConnectPollMS, nil
}

// reachDaemonEnvironment is the environment orchd starts with: this process's, without the package runner's node_modules/.bin folders on PATH.
func reachDaemonEnvironment(environ func() []string) []string {
	source := map[string]*string{}
	for _, entry := range environ() {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			held := value
			source[name] = &held
		}
	}
	env := []string{}
	for name, value := range daemonEnv(source) {
		if value != nil {
			env = append(env, name+"="+*value)
		}
	}
	return env
}

// EnsureDaemon reaches orchd, starting one when nothing holds its lock. It RETURNS an error when it cannot be
// reached: whether an unreachable daemon ends the command is the caller's ruling, and
// exiting from in here is what killed a spawn that had already placed its panes.
func EnsureDaemon(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, directory types.OrchDir, logger types.Logger, stdout io.Writer) error {
	probe, err := ProbeDaemon(ctx, source, getenv, directory, nil)
	if err != nil {
		return err
	}
	if probe == daemonProbeAnswered {
		return nil
	}
	livePid := LiveDaemonPid(ctx, getenv, directory)
	// A timeout only leaves liveness unknown while some process is alive to be starved.
	// With none, a stale endpoint file swallowed the dial, and orch owes a fresh daemon
	// rather than a refusal — refusing is what left every later command timing out at a
	// daemon that had been dead for hours.
	if probe == daemonProbeUnreachable && livePid != nil {
		return starvedRefusal(source, directory, livePid)
	}
	if livePid != nil {
		done, err := settleLiveDaemon(ctx, now, source, getenv, directory, logger, livePid, stdout)
		if done || err != nil {
			return err
		}
	} else if probe == daemonProbeUnreachable {
		if _, err := ClearDaemonRuntime(directory); err != nil {
			return err
		}
	}
	return startDaemon(ctx, now, source, getenv, environ, start, directory)
}

// settleLiveDaemon gives a daemon that holds its lock but is not listening yet its bind grace. It reports done
// when the daemon answers or refuses, and terminates it when it stays silent and not starved.
func settleLiveDaemon(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, directory types.OrchDir, logger types.Logger, livePid *int64, stdout io.Writer) (bool, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return false, err
	}
	graced, err := AwaitDaemonProbe(ctx, now, source, getenv, directory, now().UnixMilli()+timeouts.DaemonBindGraceMS)
	if err != nil {
		return false, err
	}
	if graced == daemonProbeAnswered {
		return true, nil
	}
	if graced == daemonProbeUnreachable {
		return true, starvedRefusal(source, directory, livePid)
	}
	return false, TerminateWedgedDaemon(ctx, getenv, directory, logger, *livePid, timeouts.DaemonWedgedExitMS, timeouts.ExitPollMS, stdout)
}

// startDaemon starts a daemon and waits for it to answer.
func startDaemon(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, directory types.OrchDir) error {
	entrypoint, err := DaemonEntrypoint(getenv)
	if err != nil {
		return err
	}
	if _, err := Daemonize(ctx, start, directory, entrypoint, []string{}, reachDaemonEnvironment(environ)); err != nil {
		return err
	}
	timeouts, err := source.Timeouts()
	if err != nil {
		return err
	}
	started, err := AwaitDaemonProbe(ctx, now, source, getenv, directory, now().UnixMilli()+timeouts.DaemonStartGraceMS)
	if err != nil {
		return err
	}
	if started == daemonProbeAnswered {
		return nil
	}
	if started == daemonProbeUnreachable {
		return unreachableError(ctx, source, getenv, directory)
	}
	return newDaemonAbsentError(directory, lastDaemonEvent(directory))
}

// starvedRefusal is the refusal for a live daemon that answers too slowly to be reached.
func starvedRefusal(source TimeoutsSource, directory types.OrchDir, livePid *int64) error {
	silence, err := ProbeSilence(source)
	if err != nil {
		return err
	}
	return errors.New(StarvedDaemonRefusal(directory, livePid, silence))
}

// unreachableError is the refusal for a daemon that listens and does not answer.
func unreachableError(ctx context.Context, source TimeoutsSource, getenv func(string) string, directory types.OrchDir) error {
	silence, err := ProbeSilence(source)
	if err != nil {
		return err
	}
	return errors.New(UnreachableRefusal(ctx, getenv, directory, silence))
}

// EnsureDaemonOrWarn reaches orchd, or warns and carries on. For the commands specified to work with the
// daemon absent, where its silence costs its rows and never the whole command. The error is the warning's write.
func EnsureDaemonOrWarn(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, directory types.OrchDir, logger types.Logger, stdout io.Writer) error {
	err := EnsureDaemon(ctx, now, source, getenv, environ, start, directory, logger, stdout)
	if err == nil {
		return nil
	}
	message := err.Error()
	logger.Warn("daemon.unavailable", orchlog.Text("error", message))
	if _, err := fmt.Fprintf(stdout, "warning: %s\n", message); err != nil {
		return fmt.Errorf("warn daemon unavailable: %w", err)
	}
	return nil
}

// TranslateDaemonError translates daemon liveness failures once at the command boundary.
func TranslateDaemonError(ctx context.Context, source TimeoutsSource, getenv func(string) string, directory types.OrchDir, err error) error {
	var absent *DaemonAbsentError
	if errors.As(err, &absent) {
		hint := "orchd did not start"
		if !absent.LastEvent.Set {
			hint = "run 'orch daemon start'"
		}
		return fmt.Errorf("orch daemon unavailable; %s: %s", hint, err.Error())
	}
	var unreachable *DaemonUnreachableError
	if errors.As(err, &unreachable) {
		return errors.New(UnreachableRefusal(ctx, getenv, directory, unreachable.Silence))
	}
	return err
}

// RpcRegisterSession registers a driving session and returns the identity issued by the daemon.
func RpcRegisterSession(ctx context.Context, now func() time.Time, source TimeoutsSource, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, orchDir types.OrchDir, logger types.Logger, timeoutMs int64, label string, stdout io.Writer) (orchd.RegisteredSession, error) {
	if err := EnsureDaemon(ctx, now, source, getenv, environ, start, orchDir, logger, stdout); err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(ctx, source, getenv, orchDir, err)
	}
	claim, err := SessionClaim(ctx, getenv, environ, orchDir, label, nil)
	if err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(ctx, source, getenv, orchDir, err)
	}
	identity, err := RpcCall(ctx, string(orchDir), wire.RegisterSessionCall(claim), timeoutMs)
	if err != nil {
		return orchd.RegisteredSession{}, TranslateDaemonError(ctx, source, getenv, orchDir, err)
	}
	if identity.RegistrationWarning != "" {
		logger.Warn("daemon.registration-warning", orchlog.Text("warning", identity.RegistrationWarning))
		if _, err := fmt.Fprintf(stdout, "warning: %s\n", identity.RegistrationWarning); err != nil {
			return identity, fmt.Errorf("warn registration: %w", err)
		}
	}
	return identity, nil
}
