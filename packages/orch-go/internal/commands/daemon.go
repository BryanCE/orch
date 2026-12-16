package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	logpkg "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Output is a command's standard output. It keeps the first write that failed, so the command line
// reports it once the command has ended: each write site prints, and the boundary checks once.
type Output struct {
	to  io.Writer
	mu  sync.Mutex
	err error
}

// NewOutput is an Output that writes to to.
func NewOutput(to io.Writer) *Output { return &Output{to: to} }

// Write writes p, and keeps the error when it is the first one.
func (o *Output) Write(p []byte) (int, error) {
	n, err := o.target().Write(p)
	o.keep(n, err)
	return n, err
}

// keep holds err when it is the first write error.
func (o *Output) keep(_ int, err error) {
	if err == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err == nil {
		o.err = fmt.Errorf("write to standard output: %w", err)
	}
}

// Redirect sends later writes to to and returns the writer it had.
func (o *Output) Redirect(to io.Writer) io.Writer {
	o.mu.Lock()
	defer o.mu.Unlock()
	previous := o.to
	o.to = to
	return previous
}

// Err is the first write error, or nil.
func (o *Output) Err() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.err
}

// Stdout is where every command writes what TypeScript writes to process.stdout.
var Stdout = NewOutput(os.Stdout)

// ExitCode is what TypeScript keeps in process.exitCode: zero until a command sets it.
var ExitCode int

// Print writes text to Stdout. A failed write is kept on Stdout, and the command line reports it.
func Print(text string) { Stdout.print(text) }

// print writes text and keeps its error.
func (o *Output) print(text string) { o.keep(io.WriteString(o.target(), text)) }

// target is the writer the output sends to now.
func (o *Output) target() io.Writer {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.to
}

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
func waitForDaemon(ctx context.Context, source client.TimeoutsSource, orchDir types.OrchDir, previousStartedAt *string) (types.DaemonStatus, error) {
	timeouts, err := source.Timeouts()
	if err != nil {
		return types.DaemonStatus{}, err
	}
	status, err := client.RequestUntilAnswered(ctx, orchDir, wire.DaemonStatusCall(), time.Now().UnixMilli()+timeouts.DaemonStartGraceMS, timeouts.DaemonStartAttemptMS, timeouts.DaemonConnectPollMS,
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
func governed[R any](call wire.Call[R], gov types.WriteGovernance) (wire.Call[R], error) {
	caller, err := json.Marshal(identity.CallerCredential(os.Getenv))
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
func CallDaemon[R any](ctx context.Context, services types.DaemonClient, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	var zero R
	request, err := governed(call, gov)
	if err != nil {
		return zero, err
	}
	return AskDaemon(ctx, services, request, timeoutMs)
}

// AskDaemon sends one call to this machine's orchd, starting it when it is not up, and words a
// failure to reach it for a human.
func AskDaemon[R any](ctx context.Context, services types.DaemonClient, call wire.Call[R], timeoutMs *int64) (R, error) {
	var zero R
	directory := services.OrchDir
	limit, err := requestTimeoutMs(services, timeoutMs)
	if err != nil {
		return zero, err
	}
	if err := client.EnsureDaemon(ctx, services.Settings, os.Getenv, directory, services.Logger, Stdout); err != nil {
		return zero, client.TranslateDaemonError(services.Settings, os.Getenv, directory, err)
	}
	result, err := client.RpcCall(ctx, string(directory), call, limit)
	if err != nil {
		return zero, client.TranslateDaemonError(services.Settings, os.Getenv, directory, err)
	}
	return result, nil
}

// WriteRpc is the daemon write whose failure ends the command.
func WriteRpc[R any](ctx context.Context, services types.DaemonClient, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	result, err := CallDaemon(ctx, services, call, gov, timeoutMs)
	if err != nil {
		var zero R
		return zero, refusal.Die(err.Error())
	}
	return result, nil
}

// ReadRpc is the daemon read whose failure ends the command.
func ReadRpc[R any](ctx context.Context, services types.DaemonClient, call wire.Call[R], timeoutMs *int64) (R, error) {
	result, err := AskDaemon(ctx, services, call, timeoutMs)
	if err != nil {
		var zero R
		return zero, refusal.Die(err.Error())
	}
	return result, nil
}

func startDaemon(ctx context.Context, source client.TimeoutsSource, orchDir types.OrchDir, logger types.Logger, foreground bool, timeouts types.OrchSettingsTimeouts, statusTimeoutMs int64, jsonOut bool) error {
	directory := orchDir
	hostOS := string(host.HostOsCurrent())
	global := client.LiveDaemonRegistration(os.Getenv, hostOS, os.TempDir(), "", nil)
	if global != nil {
		left, _ := filepath.Abs(global.OrchDir)
		right, _ := filepath.Abs(string(directory))
		if left != right {
			return refusal.Die(client.DaemonStartRefusal(*global))
		}
	}
	livePid := client.LiveDaemonPid(os.Getenv, directory)
	// A live lock pid might be a daemon still binding its socket; grace-poll it
	// before judging. No live lock = nothing to wait on.
	var probe string
	if livePid != nil {
		verdict, err := client.AwaitDaemonProbe(ctx, source, os.Getenv, directory, time.Now().UnixMilli()+timeouts.DaemonBindGraceMS)
		if err != nil {
			return err
		}
		probe = string(verdict)
	} else {
		verdict, err := client.ProbeDaemon(ctx, source, os.Getenv, directory, nil)
		if err != nil {
			return err
		}
		probe = string(verdict)
	}
	if probe == "answered" {
		status, err := FetchDaemonStatus(ctx, directory, statusTimeoutMs)
		if err != nil {
			return err
		}
		if jsonOut {
			Print(orchjson.Text(orchd.DaemonStartOutput{Running: true, Pid: status.Pid, Started: false}, false) + "\n")
		} else {
			Print(fmt.Sprintf("already running (pid %v)\n", status.Pid))
		}
		return nil
	}
	if probe == "unreachable" && livePid != nil {
		silence, err := client.ProbeSilence(source)
		if err != nil {
			return err
		}
		return refusal.Die(client.StarvedDaemonRefusal(directory, livePid, silence))
	}
	// Nothing is listening: a still-alive lock pid is wedged — terminate it so a fresh
	// instance can take the lock instead of being refused it forever. With no live pid,
	// a dial that timed out hit a departed daemon's endpoint files; reap them.
	if livePid != nil {
		if err := client.TerminateWedgedDaemon(ctx, os.Getenv, directory, logger, *livePid, timeouts.DaemonWedgedExitMS, timeouts.ExitPollMS, Stdout); err != nil {
			return err
		}
	} else if probe == "unreachable" {
		if _, err := client.ClearDaemonRuntime(directory); err != nil {
			return err
		}
	}
	entrypoint, err := client.DaemonEntrypoint(os.Getenv)
	if err != nil {
		return err
	}
	if foreground {
		ExitCode = client.RunForeground(entrypoint, []string{}, os.Environ())
		return nil
	}
	if _, err := client.Daemonize(directory, entrypoint, []string{}, os.Environ()); err != nil {
		return err
	}
	// Never announce a start the daemon did not make: it exits silently when it
	// cannot take the lock, and its reason is in the log.
	status, err := waitForDaemon(ctx, source, directory, nil)
	if err != nil {
		return refusal.Die("orchd did not answer after start; see " + logpkg.LogFile(directory))
	}
	if jsonOut {
		Print(orchjson.Text(orchd.DaemonStartOutput{Running: true, Pid: status.Pid, Started: true}, false) + "\n")
	} else {
		Print(fmt.Sprintf("started (pid %v)\n", status.Pid))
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

func stopDaemon(ctx context.Context, orchDir types.OrchDir, jsonOut bool, confirmed bool, timeouts types.OrchSettingsTimeouts, statusTimeoutMs int64) error {
	directory := orchDir
	lockPid := client.DaemonLockPid(os.Getenv, directory)
	if lockPid == nil || *lockPid == 0 || !util.PIDAlive(int(*lockPid)) {
		if jsonOut {
			Print(orchjson.Text(orchd.DaemonStopOutput{Running: false, Stopped: false}, false) + "\n")
		} else {
			Print("not running\n")
		}
		return nil
	}
	pid := client.ProvenDaemonPid(directory, os.Getenv, string(host.HostOsCurrent()), os.TempDir(), "")
	if pid == nil {
		return refusal.Die(client.UnprovenLockRefusal(directory, *lockPid))
	}
	held := heldAgentCount(ctx, directory, statusTimeoutMs)
	if err := confirmEndsHeld("stop", held, confirmed); err != nil {
		return err
	}
	if err := client.TerminateDaemon(int(*pid), timeouts.DaemonStopExitMS, timeouts.ExitPollMS); err != nil && !util.PIDAlive(int(*pid)) {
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
		Print(orchjson.Text(orchd.DaemonStopOutput{Running: false, Stopped: true, Pid: orchd.Some(stopped), Held: heldOutput}, false) + "\n")
	} else {
		Print(fmt.Sprintf("stopped (pid %d%s)\n", *pid, endedText(held)))
	}
	return nil
}

// reportDaemonDown reports a daemon that did not answer, in the shape the caller asked for. A --json caller gets JSON on this path too: a parse error is not a diagnosis.
func reportDaemonDown(jsonOut bool, reason string) {
	if jsonOut {
		Print(orchjson.Text(orchd.DaemonDownOutput{Running: false, Reason: reason}, false) + "\n")
	} else {
		Print(reason + "\n")
	}
	ExitCode = orchd.ExitCodeFailure
}

func statusDaemon(ctx context.Context, orchDir types.OrchDir, jsonOut bool, timeoutMs int64) error {
	status, err := FetchDaemonStatus(ctx, orchDir, timeoutMs)
	if err != nil {
		// A starved daemon and a departed one both go silent; only its pid tells them apart.
		var unreachable *client.DaemonUnreachableError
		if errors.As(err, &unreachable) {
			reportDaemonDown(jsonOut, client.UnreachableRefusal(os.Getenv, orchDir, unreachable.Silence))
			return nil
		}
		var absent *client.DaemonAbsentError
		if !errors.As(err, &absent) {
			return err
		}
		reportDaemonDown(jsonOut, "not running")
		return nil
	}
	if jsonOut {
		Print(orchjson.Text(status, false) + "\n")
		return nil
	}
	tcp := ""
	if status.TcpEndpoint != "" {
		tcp = ", " + status.TcpEndpoint
	}
	Print(fmt.Sprintf("running (pid %v, uptime %vs, hash %v, %v%s, %v held)\n", status.Pid, status.UptimeSec, status.CodeHash, status.Socket, tcp, status.Held))
	return nil
}

func reloadDaemon(ctx context.Context, source client.TimeoutsSource, orchDir types.OrchDir, jsonOut bool, confirmed bool, timeoutMs int64) error {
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
	after, err := waitForDaemon(ctx, source, orchDir, &startedAt)
	if err != nil {
		return err
	}
	if jsonOut {
		Print(orchjson.Text(orchd.DaemonReloadOutput{Reloaded: true, Pid: after.Pid, CodeHash: after.CodeHash, Held: int64(held)}, false) + "\n")
	} else {
		Print(fmt.Sprintf("reloaded (pid %v, hash %v%s)\n", after.Pid, after.CodeHash, endedText(&held)))
	}
	return nil
}

// CmdDaemon runs orch daemon start, stop, status and reload.
func CmdDaemon(ctx context.Context, services types.Services, args []string) error {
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
		return startDaemon(ctx, services.Settings, services.OrchDir, services.Logger, invocation.Flags.Has("--fg"), current.Timeouts, current.Daemon.RequestTimeoutMS, jsonOut)
	case "stop":
		return stopDaemon(ctx, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"), current.Timeouts, current.Daemon.RequestTimeoutMS)
	case "status":
		return statusDaemon(ctx, services.OrchDir, jsonOut, current.Daemon.RequestTimeoutMS)
	case "reload":
		return reloadDaemon(ctx, services.Settings, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"), current.Daemon.RequestTimeoutMS)
	default:
		return usageError(invocation)
	}
}

// CmdWork tells the user orchd is processing the queue.
func CmdWork(ctx context.Context, services types.Services, args []string) error {
	invocation, err := ParseCommand("work", args)
	if err != nil {
		return err
	}
	jsonOut := invocation.Flags.Has("--json")
	pass := invocation.Flags.Has("--pass")
	if len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	if err := client.EnsureDaemon(ctx, services.Settings, os.Getenv, services.OrchDir, services.Logger, Stdout); err != nil {
		return err
	}
	if jsonOut {
		Print(orchjson.Text(struct {
			Pass     bool   `json:"pass"`
			Accepted bool   `json:"accepted"`
			Daemon   string `json:"daemon"`
		}{pass, true, "orchd"}, false) + "\n")
	} else {
		Print("orchd is processing the queue.\n")
	}
	return nil
}
