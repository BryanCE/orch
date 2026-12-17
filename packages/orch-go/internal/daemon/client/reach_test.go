package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func advancingClock() func() time.Time {
	current := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time {
		current = current.Add(24 * time.Hour)
		return current
	}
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
	if pid := client.DaemonLockPid(t.Context(), getenv, directory); pid != nil {
		t.Fatalf("DaemonLockPid = %d with nothing running", *pid)
	}
	if pid := client.LiveDaemonPid(t.Context(), getenv, directory); pid != nil {
		t.Fatalf("LiveDaemonPid = %d with nothing running", *pid)
	}
}

func TestProbeDaemonFindsNothingListening(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	budget := int64(500)
	verdict, err := client.ProbeDaemon(context.Background(), source, getenv, directory, &budget)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != client.DaemonProbeNotListening {
		t.Fatalf("verdict = %s", verdict)
	}
	if !verdict.Valid() || client.DaemonProbe("nope").Valid() {
		t.Fatal("Valid does not tell the declared verdicts from others")
	}
}

func TestAwaitDaemonProbeStopsAtThePassedDeadline(t *testing.T) {
	fixedNow := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	verdict, err := client.AwaitDaemonProbe(context.Background(), func() time.Time { return fixedNow }, source, getenv, directory, fixedNow.UnixMilli()-1)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != client.DaemonProbeNotListening {
		t.Fatalf("verdict = %s", verdict)
	}
}

func TestProbeSilenceIsAConnectStage(t *testing.T) {
	_, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	silence, err := client.ProbeSilence(source)
	if err != nil {
		t.Fatal(err)
	}
	if silence.Stage != client.DaemonSilenceStageConnect || silence.TimeoutMs <= 0 {
		t.Fatalf("silence = %+v", silence)
	}
}

func TestStarvedDaemonRefusal(t *testing.T) {
	directory := types.OrchDir("/orch")
	pid := int64(42)
	got := client.StarvedDaemonRefusal(directory, &pid, client.DaemonSilence{Stage: client.DaemonSilenceStageConnect, TimeoutMs: 900})
	want := "orchd pid 42 did not answer within 900ms, so this command did nothing; run it again. " +
		"orchd was NOT stopped — a timeout is no proof it died. orchd is busy: read " + orchlog.LogFile(directory)
	if got != want {
		t.Fatalf("refusal = %q, want %q", got, want)
	}
	got = client.StarvedDaemonRefusal(directory, nil, client.DaemonSilence{Stage: client.DaemonSilenceStageResponse, TimeoutMs: 5})
	if !strings.HasPrefix(got, "orchd did not answer within 5ms, after it took the request, so it may have done it;") {
		t.Fatalf("refusal = %q", got)
	}
}

func TestLastDaemonEvent(t *testing.T) {
	directory := types.OrchDir(t.TempDir())
	if client.LastDaemonEvent(directory).Set {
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
	got := client.LastDaemonEvent(directory)
	if got != orchd.Some("daemon.crashed: boom bang") {
		t.Fatalf("LastDaemonEvent = %v", got)
	}
	if err := os.WriteFile(orchlog.LogFile(directory), []byte("  \n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if client.LastDaemonEvent(directory).Set {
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
	got := client.UnreachableRefusal(t.Context(), getenv, directory, client.DaemonSilence{Stage: client.DaemonSilenceStageConnect, TimeoutMs: 10})
	want := "orchd holds no lock and nothing answered; its endpoint is stale, not busy. orchd last logged daemon.stopped. " +
		"Start a fresh one with 'orch daemon start'; " + orchlog.LogFile(directory) + " has the rest."
	if got != want {
		t.Fatalf("refusal = %q, want %q", got, want)
	}
}

func TestDaemonOutageWhenNothingListens(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	outage, err := client.DaemonOutage(context.Background(), source, getenv, directory)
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
	err := client.TerminateWedgedDaemon(context.Background(), getenv, directory, logtest.NewRecorder(), 12345, 10, 5, &out)
	if err == nil || err.Error() != client.UnprovenLockRefusal(directory, 12345) {
		t.Fatalf("error = %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a refused stop printed %q", out.String())
	}
}

func TestEnsureDaemonReportsAnEntrypointThatCannotStart(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	var out bytes.Buffer
	err = client.EnsureDaemon(context.Background(), advancingClock(), source, getenv, os.Environ, run.Start, directory, logtest.NewRecorder(), &out)
	if err == nil {
		t.Fatal("EnsureDaemon reached a daemon that was never started")
	}
}

func TestEnsureDaemonOrWarnWarnsInsteadOfFailing(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	var out bytes.Buffer
	logger := logtest.NewRecorder()
	if err := client.EnsureDaemonOrWarn(context.Background(), advancingClock(), source, getenv, os.Environ, run.Start, directory, logger, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "warning: ") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("output = %q", out.String())
	}
	if warnings := logger.Events(types.LogLevelWarn); len(warnings) != 1 || warnings[0] != "daemon.unavailable" {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestTranslateDaemonError(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	absent := client.NewDaemonAbsentError(directory, orchd.Optional[string]{})
	got := client.TranslateDaemonError(t.Context(), source, getenv, directory, absent)
	want := "orch daemon unavailable; run 'orch daemon start': " + absent.Error()
	if got == nil || got.Error() != want {
		t.Fatalf("absent = %v, want %q", got, want)
	}
	event := "daemon.crashed"
	started := client.NewDaemonAbsentError(directory, orchd.Some(event))
	got = client.TranslateDaemonError(t.Context(), source, getenv, directory, started)
	want = "orch daemon unavailable; orchd did not start: " + started.Error()
	if got == nil || got.Error() != want {
		t.Fatalf("absent with an event = %v, want %q", got, want)
	}
	silence := client.DaemonSilence{Stage: client.DaemonSilenceStageResponse, TimeoutMs: 7}
	got = client.TranslateDaemonError(t.Context(), source, getenv, directory, client.NewDaemonUnreachableError(silence))
	if got == nil || got.Error() != client.UnreachableRefusal(t.Context(), getenv, directory, silence) {
		t.Fatalf("unreachable = %v", got)
	}
	other := os.ErrClosed
	if client.TranslateDaemonError(t.Context(), source, getenv, directory, other) != other {
		t.Fatal("an error that is no liveness failure was changed")
	}
}

func TestRpcRegisterSessionReportsAnEntrypointThatCannotStart(t *testing.T) {
	getenv, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	source := settings.FileSettingsManager(reg, directory)
	var out bytes.Buffer
	_, err = client.RpcRegisterSession(context.Background(), advancingClock(), source, getenv, os.Environ, run.Start, directory, logtest.NewRecorder(), 100, "", &out)
	if err == nil {
		t.Fatal("RpcRegisterSession registered with no daemon")
	}
}

func TestTimeoutsOfDefaultsWhenNoFileIsWritten(t *testing.T) {
	_, directory := reachEnvironment(t)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	timeouts, err := settings.FileSettingsManager(reg, directory).Timeouts()
	if err != nil {
		t.Fatal(err)
	}
	if timeouts.DaemonBindGraceMS != 1000 || timeouts.DaemonConnectPollMS != 50 || timeouts.DaemonStopExitMS != 5000 {
		t.Fatalf("timeouts = %+v", timeouts)
	}
}
