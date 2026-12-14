package client

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reachLogger records the warnings it is given.
type reachLogger struct{ warnings []string }

func (l *reachLogger) SetLevel(types.LogLevel)                                    {}
func (l *reachLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (l *reachLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (l *reachLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (l *reachLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (l *reachLogger) ForCorrelation(string) types.Logger                         { return l }
func (l *reachLogger) ForAgent(string) types.Logger                               { return l }
func (l *reachLogger) Warn(event string, _ map[string]types.LogValue, _ *types.LogContext) {
	l.warnings = append(l.warnings, event)
}

// reachEnvironment is an environment whose home is a directory of its own and whose orchd entrypoint
// is a file that does not exist, so nothing it starts can run.
func reachEnvironment(t *testing.T) (func(string) string, types.OrchDir) {
	t.Helper()
	root := t.TempDir()
	values := map[string]string{"HOME": root, "ORCHD_ENTRYPOINT": filepath.Join(root, "no-such-orchd")}
	return func(name string) string { return values[name] }, types.OrchDir(filepath.Join(root, "orch"))
}

func TestDaemonLockPidWithNoDaemon(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	if pid := DaemonLockPid(getenv, directory); pid != nil {
		t.Fatalf("DaemonLockPid = %d with nothing running", *pid)
	}
	if pid := LiveDaemonPid(getenv, directory); pid != nil {
		t.Fatalf("LiveDaemonPid = %d with nothing running", *pid)
	}
}

func TestProbeDaemonFindsNothingListening(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	budget := int64(500)
	verdict, err := ProbeDaemon(context.Background(), getenv, directory, &budget)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != DaemonProbeNotListening {
		t.Fatalf("verdict = %s", verdict)
	}
	if !verdict.Valid() || DaemonProbe("nope").Valid() {
		t.Fatal("Valid does not tell the declared verdicts from others")
	}
}

func TestAwaitDaemonProbeStopsAtThePassedDeadline(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	verdict, err := AwaitDaemonProbe(context.Background(), getenv, directory, time.Now().UnixMilli()-1)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != DaemonProbeNotListening {
		t.Fatalf("verdict = %s", verdict)
	}
}

func TestProbeSilenceIsAConnectStage(t *testing.T) {
	_, directory := reachEnvironment(t)
	silence, err := ProbeSilence(directory)
	if err != nil {
		t.Fatal(err)
	}
	if silence.Stage != DaemonSilenceStageConnect || silence.TimeoutMs <= 0 {
		t.Fatalf("silence = %+v", silence)
	}
}

func TestStarvedDaemonRefusal(t *testing.T) {
	directory := types.OrchDir("/orch")
	pid := int64(42)
	got := StarvedDaemonRefusal(directory, &pid, DaemonSilence{Stage: DaemonSilenceStageConnect, TimeoutMs: 900})
	want := "orchd pid 42 did not answer within 900ms, so this command did nothing; run it again. " +
		"orchd was NOT stopped — a timeout is no proof it died. orchd is busy: read " + orchlog.LogFile(directory)
	if got != want {
		t.Fatalf("refusal = %q, want %q", got, want)
	}
	got = StarvedDaemonRefusal(directory, nil, DaemonSilence{Stage: DaemonSilenceStageResponse, TimeoutMs: 5})
	if !strings.HasPrefix(got, "orchd did not answer within 5ms, after it took the request, so it may have done it;") {
		t.Fatalf("refusal = %q", got)
	}
}

func TestLastDaemonEvent(t *testing.T) {
	directory := types.OrchDir(t.TempDir())
	if LastDaemonEvent(directory) != nil {
		t.Fatal("a missing log named an event")
	}
	lines := []string{
		`{"proc":"orchd","pid":1,"at":1,"level":"info","event":"daemon.started"}`,
		`{"proc":"cli","pid":2,"at":2,"level":"info","event":"cli.ran"}`,
		`{"proc":"orchd","pid":1,"at":3,"level":"error","event":"daemon.crashed","fields":{"message":"boom\n  bang"}}`,
		`{"proc":"cli","pid":2,"at":4,"level":"info","event":"cli.ran"}`,
		`not json`,
		``,
	}
	if err := os.WriteFile(orchlog.LogFile(directory), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := LastDaemonEvent(directory)
	if got == nil || *got != "daemon.crashed: boom bang" {
		t.Fatalf("LastDaemonEvent = %v", got)
	}
	if err := os.WriteFile(orchlog.LogFile(directory), []byte("  \n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if LastDaemonEvent(directory) != nil {
		t.Fatal("an all-blank log named an event")
	}
}

func TestUnreachableRefusalNamesADepartedDaemon(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	if err := os.MkdirAll(string(directory), 0o700); err != nil {
		t.Fatal(err)
	}
	line := `{"proc":"orchd","pid":1,"at":1,"level":"info","event":"daemon.stopped"}` + "\n"
	if err := os.WriteFile(orchlog.LogFile(directory), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	got := UnreachableRefusal(getenv, directory, DaemonSilence{Stage: DaemonSilenceStageConnect, TimeoutMs: 10})
	want := "orchd holds no lock and nothing answered; its endpoint is stale, not busy. orchd last logged daemon.stopped. " +
		"Start a fresh one with 'orch daemon start'; " + orchlog.LogFile(directory) + " has the rest."
	if got != want {
		t.Fatalf("refusal = %q, want %q", got, want)
	}
}

func TestDaemonOutageWhenNothingListens(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	outage, err := DaemonOutage(context.Background(), getenv, directory)
	if err != nil {
		t.Fatal(err)
	}
	want := "orchd is not listening (" + string(directory) + "); run 'orch daemon start'"
	if outage == nil || *outage != want {
		t.Fatalf("outage = %v, want %q", outage, want)
	}
}

func TestTerminateWedgedDaemonRefusesAnUnprovenPid(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	var out bytes.Buffer
	err := TerminateWedgedDaemon(context.Background(), getenv, directory, &reachLogger{}, 12345, 10, 5, &out)
	if err == nil || err.Error() != UnprovenLockRefusal(directory, 12345) {
		t.Fatalf("error = %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a refused stop printed %q", out.String())
	}
}

func TestEnsureDaemonReportsAnEntrypointThatCannotStart(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	var out bytes.Buffer
	err := EnsureDaemon(context.Background(), getenv, directory, &reachLogger{}, &out)
	if err == nil {
		t.Fatal("EnsureDaemon reached a daemon that was never started")
	}
}

func TestEnsureDaemonOrWarnWarnsInsteadOfFailing(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	var out bytes.Buffer
	logger := &reachLogger{}
	EnsureDaemonOrWarn(context.Background(), getenv, directory, logger, &out)
	if !strings.HasPrefix(out.String(), "warning: ") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("output = %q", out.String())
	}
	if len(logger.warnings) != 1 || logger.warnings[0] != "daemon.unavailable" {
		t.Fatalf("warnings = %v", logger.warnings)
	}
}

func TestTranslateDaemonError(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	absent := NewDaemonAbsentError(directory, nil)
	got := TranslateDaemonError(getenv, directory, absent)
	want := "orch daemon unavailable; run 'orch daemon start': " + absent.Error()
	if got == nil || got.Error() != want {
		t.Fatalf("absent = %v, want %q", got, want)
	}
	event := "daemon.crashed"
	started := NewDaemonAbsentError(directory, &event)
	got = TranslateDaemonError(getenv, directory, started)
	want = "orch daemon unavailable; orchd did not start: " + started.Error()
	if got == nil || got.Error() != want {
		t.Fatalf("absent with an event = %v, want %q", got, want)
	}
	silence := DaemonSilence{Stage: DaemonSilenceStageResponse, TimeoutMs: 7}
	got = TranslateDaemonError(getenv, directory, NewDaemonUnreachableError(silence))
	if got == nil || got.Error() != UnreachableRefusal(getenv, directory, silence) {
		t.Fatalf("unreachable = %v", got)
	}
	other := os.ErrClosed
	if TranslateDaemonError(getenv, directory, other) != other {
		t.Fatal("an error that is no liveness failure was changed")
	}
}

func TestRpcRegisterSessionReportsAnEntrypointThatCannotStart(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	var out bytes.Buffer
	_, err := RpcRegisterSession(context.Background(), getenv, directory, &reachLogger{}, 100, nil, &out)
	if err == nil {
		t.Fatal("RpcRegisterSession registered with no daemon")
	}
}

func TestTimeoutsOfDefaultsWhenNoFileIsWritten(t *testing.T) {
	_, directory := reachEnvironment(t)
	timeouts, err := TimeoutsOf(directory)
	if err != nil {
		t.Fatal(err)
	}
	if timeouts.DaemonBindGraceMS != 1000 || timeouts.DaemonConnectPollMS != 50 || timeouts.DaemonStopExitMS != 5000 {
		t.Fatalf("timeouts = %+v", timeouts)
	}
}
