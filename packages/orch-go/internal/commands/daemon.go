package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	logpkg "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// usageError is the one refusal for a malformed invocation.
func usageError(invocation cli.Invocation, reason ...string) error {
	if len(reason) > 0 {
		text := reason[0]
		return cli.UsageErrorFor(invocation.Command, invocation.Path, text)
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
}

// FetchDaemonStatus asks orchd for its status, waiting at most timeoutMs.
func FetchDaemonStatus(ctx context.Context, orchDir types.OrchDir, timeoutMs int64) (types.DaemonStatus, error) {
	return client.RpcCall(ctx, string(orchDir), wire.DaemonStatusCall(), timeoutMs)
}

// waitForDaemon waits until orchd answers `daemon-status`, and when previousStartedAt is given until it answers with a
// new start. It fails with "timed out waiting for orchd" when no such answer comes within the start grace.
func waitForDaemon(ctx context.Context, now func() time.Time, source client.TimeoutsSource, orchDir types.OrchDir, previousStartedAt *string) (types.DaemonStatus, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return types.DaemonStatus{}, err
	}
	status, err := client.RequestUntilAnswered(ctx, now, orchDir, wire.DaemonStatusCall(), now().UnixMilli()+timeouts.DaemonStartGraceMS, timeouts.DaemonStartAttemptMS, timeouts.DaemonConnectPollMS,
		func(answer types.DaemonStatus) bool {
			return previousStartedAt == nil || *previousStartedAt == "" || fmt.Sprint(answer.StartedAt) != *previousStartedAt
		})
	if err != nil {
		return types.DaemonStatus{}, err
	}
	if status == nil {
		return types.DaemonStatus{}, errors.New("timed out waiting for orchd")
	}
	return *status, nil
}

// GovernanceFlags returns the governance a command's parsed flags carry.
func GovernanceFlags(flags cli.ParsedFlags) types.WriteGovernance {
	gov := types.WriteGovernance{}
	if flags.Has("--steal") {
		gov.Steal = true
	}
	if space, _ := flags.Value("--space"); space != "" {
		gov.CrossSpace = true
	}
	return gov
}

// governed is the call with the caller's credential and the governance flags laid over its params.
func governed[R any](getenv func(string) string, call wire.Call[R], gov types.WriteGovernance) (wire.Call[R], error) {
	caller, err := json.Marshal(identity.CallerCredential(getenv))
	if err != nil {
		return call, err
	}
	fields := map[string]json.RawMessage{"caller": caller}
	if gov.Steal {
		fields["steal"] = json.RawMessage("true")
	}
	if gov.CrossSpace {
		fields["crossSpace"] = json.RawMessage("true")
	}
	return call.Over(fields)
}

// requestTimeoutMs is the timeout a call uses when it names none: the daemon's request timeout setting.
func requestTimeoutMs(services types.DaemonClient, timeoutMs *int64) (int64, error) {
	if timeoutMs != nil {
		return *timeoutMs, nil
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return 0, err
	}
	return settings.Daemon.RequestTimeoutMS, nil
}

// CallDaemon makes one write to orchd, carrying the caller's credential; orchd stamps the actor from it. It returns the refusal text a human should read; the caller owns what an unreachable daemon costs.
func CallDaemon[R any](ctx context.Context, out *output.Output, services types.DaemonClient, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	var zero R
	request, err := governed(services.Getenv, call, gov)
	if err != nil {
		return zero, err
	}
	return AskDaemon(ctx, out, services, request, timeoutMs)
}

// AskDaemon sends one call to this machine's orchd, starting it when it is not up, and words a
// failure to reach it for a human.
func AskDaemon[R any](ctx context.Context, out *output.Output, services types.DaemonClient, call wire.Call[R], timeoutMs *int64) (R, error) {
	var zero R
	directory := services.OrchDir
	limit, err := requestTimeoutMs(services, timeoutMs)
	if err != nil {
		return zero, err
	}
	if err := client.EnsureDaemon(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, directory, services.Logger, out); err != nil {
		return zero, client.TranslateDaemonError(ctx, services.Settings, services.Getenv, directory, err)
	}
	result, err := client.RpcCall(ctx, string(directory), call, limit)
	if err != nil {
		return zero, client.TranslateDaemonError(ctx, services.Settings, services.Getenv, directory, err)
	}
	return result, nil
}

// WriteRpc is the daemon write whose failure ends the command.
func WriteRpc[R any](ctx context.Context, out *output.Output, services types.DaemonClient, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	result, err := CallDaemon(ctx, out, services, call, gov, timeoutMs)
	if err != nil {
		var zero R
		return zero, refusal.Die(err.Error())
	}
	return result, nil
}

// ReadRpc is the daemon read whose failure ends the command.
func ReadRpc[R any](ctx context.Context, out *output.Output, services types.DaemonClient, call wire.Call[R], timeoutMs *int64) (R, error) {
	result, err := AskDaemon(ctx, out, services, call, timeoutMs)
	if err != nil {
		var zero R
		return zero, refusal.Die(err.Error())
	}
	return result, nil
}

func startDaemon(ctx context.Context, out *output.Output, now func() time.Time, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, source client.TimeoutsSource, orchDir types.OrchDir, logger types.Logger, foreground bool, timeouts types.OrchSettingsTimeouts, statusTimeoutMs int64, jsonOut bool) error {
	directory := orchDir
	if err := refuseOtherGlobalDaemon(ctx, getenv, directory); err != nil {
		return err
	}
	livePid := client.LiveDaemonPid(ctx, getenv, directory)
	probe, err := probeStartingDaemon(ctx, now, getenv, source, directory, livePid, timeouts)
	if err != nil {
		return err
	}
	if probe == "answered" {
		return reportDaemon(ctx, out, directory, statusTimeoutMs, jsonOut, false)
	}
	if probe == "unreachable" && livePid != nil {
		silence, err := client.ProbeSilence(source)
		if err != nil {
			return err
		}
		return refusal.Die(client.StarvedDaemonRefusal(directory, livePid, silence))
	}
	if err := clearDeadDaemon(ctx, out, getenv, directory, logger, livePid, probe, timeouts); err != nil {
		return err
	}
	entrypoint, err := client.DaemonEntrypoint(getenv)
	if err != nil {
		return err
	}
	if foreground {
		return runDaemonHere(ctx, start, entrypoint, environ())
	}
	return launchDaemon(ctx, out, now, start, source, directory, entrypoint, environ(), jsonOut)
}

// runDaemonHere runs orchd in this terminal until it exits, and fails with its exit code.
func runDaemonHere(ctx context.Context, start func(context.Context, string, ...string) *exec.Cmd, entrypoint string, env []string) error {
	if code := client.RunForeground(ctx, start, entrypoint, []string{}, env); code != 0 {
		return ExitStatus(code)
	}
	return nil
}

// launchDaemon starts orchd detached and announces it once it answers.
func launchDaemon(ctx context.Context, out *output.Output, now func() time.Time, start func(context.Context, string, ...string) *exec.Cmd, source client.TimeoutsSource, directory types.OrchDir, entrypoint string, env []string, jsonOut bool) error {
	if _, err := client.Daemonize(ctx, start, directory, entrypoint, []string{}, env); err != nil {
		return err
	}
	// Never announce a start the daemon did not make: it exits silently when it
	// cannot take the lock, and its reason is in the log.
	status, err := waitForDaemon(ctx, now, source, directory, nil)
	if err != nil {
		return refusal.Die("orchd did not answer after start; see " + logpkg.LogFile(directory))
	}
	printDaemonStart(out, status.Pid, jsonOut, true)
	return nil
}

// refuseOtherGlobalDaemon refuses a start while a live global daemon serves another orch directory.
func refuseOtherGlobalDaemon(ctx context.Context, getenv func(string) string, directory types.OrchDir) error {
	global := client.LiveDaemonRegistration(ctx, getenv, string(host.HostOsCurrent()), os.TempDir(), "", nil)
	if global == nil {
		return nil
	}
	left, _ := filepath.Abs(global.OrchDir)
	right, _ := filepath.Abs(string(directory))
	if left != right {
		return refusal.Die(client.DaemonStartRefusal(*global))
	}
	return nil
}

// probeStartingDaemon asks whether a daemon answers. A live lock pid might be a daemon still binding
// its socket, so it is given the bind grace before it is judged; with no live lock there is nothing
// to wait on.
func probeStartingDaemon(ctx context.Context, now func() time.Time, getenv func(string) string, source client.TimeoutsSource, directory types.OrchDir, livePid *int64, timeouts types.OrchSettingsTimeouts) (string, error) {
	if livePid != nil {
		verdict, err := client.AwaitDaemonProbe(ctx, now, source, getenv, directory, now().UnixMilli()+timeouts.DaemonBindGraceMS)
		return string(verdict), err
	}
	verdict, err := client.ProbeDaemon(ctx, source, getenv, directory, nil)
	return string(verdict), err
}

// reportDaemon prints the running daemon's pid.
func reportDaemon(ctx context.Context, out *output.Output, directory types.OrchDir, statusTimeoutMs int64, jsonOut, started bool) error {
	status, err := FetchDaemonStatus(ctx, directory, statusTimeoutMs)
	if err != nil {
		return err
	}
	printDaemonStart(out, status.Pid, jsonOut, started)
	return nil
}

// printDaemonStart says the daemon runs with pid, and whether this command started it.
func printDaemonStart(out *output.Output, pid int64, jsonOut, started bool) {
	switch {
	case jsonOut:
		out.Print(orchjson.Text(orchd.DaemonStartOutput{Running: true, Pid: pid, Started: started}, false) + "\n")
	case started:
		out.Print(fmt.Sprintf("started (pid %v)\n", pid))
	default:
		out.Print(fmt.Sprintf("already running (pid %v)\n", pid))
	}
}

// clearDeadDaemon clears what a daemon that does not answer left. A still-alive lock pid is wedged,
// so it is terminated and a fresh instance can take the lock instead of being refused it forever.
// With no live pid, a dial that timed out hit a departed daemon's endpoint files; they are reaped.
func clearDeadDaemon(ctx context.Context, out *output.Output, getenv func(string) string, directory types.OrchDir, logger types.Logger, livePid *int64, probe string, timeouts types.OrchSettingsTimeouts) error {
	if livePid != nil {
		return client.TerminateWedgedDaemon(ctx, getenv, directory, logger, *livePid, timeouts.DaemonWedgedExitMS, timeouts.ExitPollMS, out)
	}
	if probe == "unreachable" {
		_, err := client.ClearDaemonRuntime(directory)
		return err
	}
	return nil
}

// heldAgentCount is how many agents' PTYs orchd holds, or nil when it does not answer.
func heldAgentCount(ctx context.Context, orchDir types.OrchDir, statusTimeoutMs int64) *int64 {
	status, err := FetchDaemonStatus(ctx, orchDir, statusTimeoutMs)
	if err != nil {
		return nil
	}
	held := int64(status.Held)
	return &held
}

func plural(count int64, one, many string) string {
	if count == 1 {
		return one
	}
	return many
}

// confirmEndsHeld lets a stop or a reload go ahead only when orchd holds no agent or the caller said --yes. A daemon that does not answer cannot say.
func confirmEndsHeld(verb string, held *int64, confirmed bool) error {
	if confirmed || (held != nil && *held == 0) {
		return nil
	}
	rerun := fmt.Sprintf("Run 'orch daemon %s --yes' to %s it anyway.", verb, verb)
	one := "a " + verb
	if verb == "update" {
		rerun = "Run 'orch update --yes' to update anyway."
		one = "an update"
	}
	if held == nil {
		return refusal.Die(fmt.Sprintf("orchd did not answer, so how many agents it holds is unknown, and %s ends every one. %s", one, rerun))
	}
	return refusal.Die(fmt.Sprintf("orchd holds %d agent%s, and %s ends %s. %s", *held, plural(*held, "", "s"), one, plural(*held, "it", "every one"), rerun))
}

func endedText(held *int64) string {
	if held == nil {
		return ""
	}
	return fmt.Sprintf(", ended %d held agent%s", *held, plural(*held, "", "s"))
}

func stopDaemon(ctx context.Context, out *output.Output, getenv func(string) string, orchDir types.OrchDir, jsonOut bool, confirmed bool, timeouts types.OrchSettingsTimeouts, statusTimeoutMs int64) error {
	directory := orchDir
	lockPid := client.DaemonLockPid(ctx, getenv, directory)
	if lockPid == nil || *lockPid == 0 || !util.PIDAlive(int(*lockPid)) {
		if jsonOut {
			out.Print(orchjson.Text(orchd.DaemonStopOutput{Running: false, Stopped: false}, false) + "\n")
		} else {
			out.Print("not running\n")
		}
		return nil
	}
	pid := client.ProvenDaemonPid(ctx, directory, getenv, string(host.HostOsCurrent()), os.TempDir(), "")
	if pid == nil {
		return refusal.Die(client.UnprovenLockRefusal(directory, *lockPid))
	}
	held := heldAgentCount(ctx, directory, statusTimeoutMs)
	if err := confirmEndsHeld("stop", held, confirmed); err != nil {
		return err
	}
	if err := client.TerminateDaemon(ctx, int(*pid), timeouts.DaemonStopExitMS, timeouts.ExitPollMS); err != nil && !util.PIDAlive(int(*pid)) {
		return fmt.Errorf("stop orchd (pid %d): %w", *pid, err)
	}
	if util.PIDAlive(int(*pid)) {
		return fmt.Errorf("timed out stopping orchd (pid %d)", *pid)
	}
	if jsonOut {
		stopped := int64(*pid)
		heldOutput := orchd.PatchReset[int64]()
		if held != nil {
			heldOutput = orchd.PatchSet(int64(*held))
		}
		out.Print(orchjson.Text(orchd.DaemonStopOutput{Running: false, Stopped: true, Pid: orchd.Some(stopped), Held: heldOutput}, false) + "\n")
	} else {
		out.Print(fmt.Sprintf("stopped (pid %d%s)\n", *pid, endedText(held)))
	}
	return nil
}

// reportDaemonDown reports a daemon that did not answer, in the shape the caller asked for. A --json caller gets JSON on this path too: a parse error is not a diagnosis.
func reportDaemonDown(out *output.Output, jsonOut bool, reason string) error {
	if jsonOut {
		out.Print(orchjson.Text(orchd.DaemonDownOutput{Running: false, Reason: reason}, false) + "\n")
	} else {
		out.Print(reason + "\n")
	}
	return ExitStatus(orchd.ExitCodeFailure)
}

func statusDaemon(ctx context.Context, out *output.Output, getenv func(string) string, orchDir types.OrchDir, jsonOut bool, timeoutMs int64) error {
	status, err := FetchDaemonStatus(ctx, orchDir, timeoutMs)
	if err != nil {
		// A starved daemon and a departed one both go silent; only its pid tells them apart.
		var unreachable *client.DaemonUnreachableError
		if errors.As(err, &unreachable) {
			return reportDaemonDown(out, jsonOut, client.UnreachableRefusal(ctx, getenv, orchDir, unreachable.Silence))
		}
		var absent *client.DaemonAbsentError
		if !errors.As(err, &absent) {
			return err
		}
		return reportDaemonDown(out, jsonOut, "not running")
	}
	if jsonOut {
		out.Print(orchjson.Text(status, false) + "\n")
		return nil
	}
	tcp := ""
	if status.TcpEndpoint != "" {
		tcp = ", " + status.TcpEndpoint
	}
	out.Print(fmt.Sprintf("running (pid %v, uptime %vs, hash %v, %v%s, %v held)\n", status.Pid, status.UptimeSec, status.CodeHash, status.Socket, tcp, status.Held))
	return nil
}

func reloadDaemon(ctx context.Context, out *output.Output, now func() time.Time, source client.TimeoutsSource, orchDir types.OrchDir, jsonOut bool, confirmed bool, timeoutMs int64) error {
	before, err := FetchDaemonStatus(ctx, orchDir, timeoutMs)
	if err != nil {
		return err
	}
	held := int64(before.Held)
	if err := confirmEndsHeld("reload", &held, confirmed); err != nil {
		return err
	}
	if _, err := client.RpcCall(ctx, string(orchDir), wire.ReloadCall(), timeoutMs); err != nil {
		return err
	}
	startedAt := fmt.Sprint(before.StartedAt)
	after, err := waitForDaemon(ctx, now, source, orchDir, &startedAt)
	if err != nil {
		return err
	}
	if jsonOut {
		out.Print(orchjson.Text(orchd.DaemonReloadOutput{Reloaded: true, Pid: after.Pid, CodeHash: after.CodeHash, Held: int64(held)}, false) + "\n")
	} else {
		out.Print(fmt.Sprintf("reloaded (pid %v, hash %v%s)\n", after.Pid, after.CodeHash, endedText(&held)))
	}
	return nil
}

// CmdDaemon runs orch daemon start, stop, status and reload.
func CmdDaemon(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("daemon", args)
	if err != nil {
		return err
	}
	jsonOut := invocation.Flags.Has("--json")
	if len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	switch invocation.Command.Name {
	case "start":
		return startDaemon(ctx, out, services.Now, services.Getenv, services.Environ, services.Start, services.Settings, services.OrchDir, services.Logger, invocation.Flags.Has("--fg"), current.Timeouts, current.Daemon.RequestTimeoutMS, jsonOut)
	case "stop":
		return stopDaemon(ctx, out, services.Getenv, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"), current.Timeouts, current.Daemon.RequestTimeoutMS)
	case "status":
		return statusDaemon(ctx, out, services.Getenv, services.OrchDir, jsonOut, current.Daemon.RequestTimeoutMS)
	case "reload":
		return reloadDaemon(ctx, out, services.Now, services.Settings, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"), current.Daemon.RequestTimeoutMS)
	default:
		return usageError(invocation)
	}
}

// CmdWork tells the user orchd is processing the queue.
func CmdWork(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("work", args)
	if err != nil {
		return err
	}
	jsonOut := invocation.Flags.Has("--json")
	pass := invocation.Flags.Has("--pass")
	if len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	if err := client.EnsureDaemon(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, out); err != nil {
		return err
	}
	if jsonOut {
		out.Print(orchjson.Text(struct {
			Pass     bool   `json:"pass"`
			Accepted bool   `json:"accepted"`
			Daemon   string `json:"daemon"`
		}{pass, true, "orchd"}, false) + "\n")
	} else {
		out.Print("orchd is processing the queue.\n")
	}
	return nil
}
