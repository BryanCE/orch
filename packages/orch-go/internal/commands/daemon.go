package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	logpkg "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Stdout is where every command writes what TypeScript writes to process.stdout.
var Stdout io.Writer = os.Stdout

// ExitCode is what TypeScript keeps in process.exitCode: zero until a command sets it.
var ExitCode int

const (
	statusTimeoutMs     int64 = 5000
	waitDeadlineMs      int64 = 5000
	waitProbeCapMs      int64 = 300
	waitAttempts        int64 = 100
	waitDelayMs         int64 = 50
	wedgedGraceMs       int64 = 3000
	stopGraceMs         int64 = 5000
	waitDeadlineMessage       = "wait deadline reached"
)

// writeText writes text to Stdout.
func writeText(text string) { _, _ = io.WriteString(Stdout, text) }

// JSONText encodes a value the way JSON.stringify does: no HTML escaping, indented by two spaces when indent is set.
func JSONText(value any, indent bool) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if indent {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(value); err != nil {
		return "null"
	}
	text := buffer.String()
	return text[:len(text)-1]
}

// usageError is the one refusal for a malformed invocation.
func usageError(invocation cli.Invocation, reason ...string) error {
	if len(reason) > 0 {
		text := reason[0]
		return cli.UsageErrorFor(invocation.Command, invocation.Path, &text)
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
}

// FetchDaemonStatus asks orchd for its status. The timeout defaults to five seconds.
func FetchDaemonStatus(ctx context.Context, orchDir types.OrchDir, timeoutMs ...int64) (types.DaemonStatus, error) {
	limit := statusTimeoutMs
	if len(timeoutMs) > 0 {
		limit = timeoutMs[0]
	}
	return client.RpcCall[types.DaemonStatus](ctx, string(orchDir), "daemon-status", nil, limit)
}

// WaitForDaemon waits until orchd answers, and when previousStartedAt is given until it has restarted.
func WaitForDaemon(ctx context.Context, orchDir types.OrchDir, previousStartedAt *string) (types.DaemonStatus, error) {
	deadline := time.Now().UnixMilli() + waitDeadlineMs
	status, err := retry.RetryingAsync("wait for orchd", func() (types.DaemonStatus, error) {
		remaining := deadline - time.Now().UnixMilli()
		if remaining <= 0 {
			return types.DaemonStatus{}, errors.New(waitDeadlineMessage)
		}
		status, err := FetchDaemonStatus(ctx, orchDir, min(waitProbeCapMs, remaining))
		if err != nil {
			return types.DaemonStatus{}, err
		}
		if previousStartedAt != nil && *previousStartedAt != "" && fmt.Sprint(status.StartedAt) == *previousStartedAt {
			return types.DaemonStatus{}, errors.New("orchd is still restarting")
		}
		return status, nil
	}, types.RetryPolicy{
		Attempts: waitAttempts, DelayMs: waitDelayMs, Backoff: 1,
		Retryable: func(err error) bool { return err != nil && err.Error() != waitDeadlineMessage },
	}, retry.Options[types.DaemonStatus]{})
	if err != nil {
		return types.DaemonStatus{}, errors.New("timed out waiting for orchd")
	}
	return status, nil
}

// GovernanceFlags returns the governance a command's parsed flags carry.
func GovernanceFlags(flags cli.ParsedFlags) types.WriteGovernance {
	gov := types.WriteGovernance{}
	if flags.Has("--steal") {
		gov.Steal = true
	}
	if flags.Value("--space") != nil {
		gov.CrossSpace = true
	}
	return gov
}

// governed returns params with the caller's credential and the governance flags laid over them.
func governed(params any, gov types.WriteGovernance) (map[string]json.RawMessage, error) {
	merged := map[string]json.RawMessage{}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		if string(data) != "null" {
			if err := json.Unmarshal(data, &merged); err != nil {
				return nil, err
			}
		}
	}
	caller, err := json.Marshal(identity.CallerCredential(os.Getenv))
	if err != nil {
		return nil, err
	}
	merged["caller"] = caller
	if gov.Steal {
		merged["steal"] = json.RawMessage("true")
	}
	if gov.CrossSpace {
		merged["crossSpace"] = json.RawMessage("true")
	}
	return merged, nil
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

// CallDaemon makes one write to orchd, carrying the caller's credential; orchd stamps the actor from it. It returns the refusal text a human should read; the caller owns what an unreachable daemon costs. Use WriteRpc when that cost is the whole command.
func CallDaemon[R any](ctx context.Context, services types.DaemonClient, method string, params any, gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	var zero R
	directory := services.OrchDir
	limit, err := requestTimeoutMs(services, timeoutMs)
	if err != nil {
		return zero, err
	}
	enriched, err := governed(params, gov)
	if err != nil {
		return zero, err
	}
	if err := client.EnsureDaemon(ctx, os.Getenv, directory, services.Logger, Stdout); err != nil {
		return zero, client.TranslateDaemonError(os.Getenv, directory, err)
	}
	result, err := client.RpcCall[R](ctx, string(directory), method, enriched, limit)
	if err != nil {
		return zero, client.TranslateDaemonError(os.Getenv, directory, err)
	}
	return result, nil
}

// WriteRpc is the daemon write whose failure ends the command.
func WriteRpc[R any](ctx context.Context, services types.DaemonClient, method string, params any, gov types.WriteGovernance, timeoutMs *int64) (R, error) {
	result, err := CallDaemon[R](ctx, services, method, params, gov, timeoutMs)
	if err != nil {
		var zero R
		return zero, Die(util.ErrorMessage(err))
	}
	return result, nil
}

// AskDaemon makes one read from orchd. Nothing is stamped: a read carries no governance. It returns the refusal text; the caller owns what an unreachable daemon costs.
func AskDaemon[R any](ctx context.Context, services types.DaemonClient, method string, params any, timeoutMs *int64) (R, error) {
	var zero R
	directory := services.OrchDir
	limit, err := requestTimeoutMs(services, timeoutMs)
	if err != nil {
		return zero, err
	}
	if err := client.EnsureDaemon(ctx, os.Getenv, directory, services.Logger, Stdout); err != nil {
		return zero, client.TranslateDaemonError(os.Getenv, directory, err)
	}
	result, err := client.RpcCall[R](ctx, string(directory), method, params, limit)
	if err != nil {
		return zero, client.TranslateDaemonError(os.Getenv, directory, err)
	}
	return result, nil
}

// ReadRpc is the daemon read whose failure ends the command.
func ReadRpc[R any](ctx context.Context, services types.DaemonClient, method string, params any, timeoutMs *int64) (R, error) {
	result, err := AskDaemon[R](ctx, services, method, params, timeoutMs)
	if err != nil {
		var zero R
		return zero, Die(util.ErrorMessage(err))
	}
	return result, nil
}

func startDaemon(ctx context.Context, orchDir types.OrchDir, logger types.Logger, foreground bool, jsonOut bool) error {
	directory := orchDir
	hostOS := string(host.HostOsCurrent())
	global := client.LiveDaemonRegistration(os.Getenv, hostOS, os.TempDir(), "", nil)
	if global != nil {
		left, _ := filepath.Abs(global.OrchDir)
		right, _ := filepath.Abs(string(directory))
		if left != right {
			return Die(client.DaemonStartRefusal(*global))
		}
	}
	livePid := client.LiveDaemonPid(os.Getenv, directory)
	// A live lock pid might be a daemon still binding its socket; grace-poll it
	// before judging. No live lock = nothing to wait on.
	var probe string
	if livePid != nil {
		verdict, err := client.AwaitDaemonProbe(ctx, os.Getenv, directory, time.Now().UnixMilli()+client.BIND_GRACE_MS)
		if err != nil {
			return err
		}
		probe = string(verdict)
	} else {
		verdict, err := client.ProbeDaemon(ctx, os.Getenv, directory, nil)
		if err != nil {
			return err
		}
		probe = string(verdict)
	}
	if probe == "answered" {
		status, err := FetchDaemonStatus(ctx, directory)
		if err != nil {
			return err
		}
		if jsonOut {
			writeText(JSONText(struct {
				Running bool        `json:"running"`
				Pid     interface{} `json:"pid"`
				Started bool        `json:"started"`
			}{true, status.Pid, false}, false) + "\n")
		} else {
			writeText(fmt.Sprintf("already running (pid %v)\n", status.Pid))
		}
		return nil
	}
	if probe == "unreachable" && livePid != nil {
		silence, err := client.ProbeSilence(directory)
		if err != nil {
			return err
		}
		return Die(client.StarvedDaemonRefusal(directory, livePid, silence))
	}
	// Nothing is listening: a still-alive lock pid is wedged — terminate it so a fresh
	// instance can take the lock instead of being refused it forever. With no live pid,
	// a dial that timed out hit a departed daemon's endpoint files; reap them.
	if livePid != nil {
		if err := client.TerminateWedgedDaemon(ctx, os.Getenv, directory, logger, *livePid, wedgedGraceMs, Stdout); err != nil {
			return err
		}
	} else if probe == "unreachable" {
		if _, err := client.ClearDaemonRuntime(directory); err != nil {
			return err
		}
	}
	root, err := util.PackageRoot(executablePath())
	if err != nil {
		return err
	}
	entrypoint := client.DaemonEntrypoint(os.Getenv, root)
	if foreground {
		ExitCode = client.RunForeground(entrypoint, []string{}, os.Environ())
		return nil
	}
	if _, err := client.Daemonize(directory, entrypoint, []string{}, os.Environ()); err != nil {
		return err
	}
	// Never announce a start the daemon did not make: it exits silently when it
	// cannot take the lock, and its reason is in the log.
	status, err := WaitForDaemon(ctx, directory, nil)
	if err != nil {
		return Die("orchd did not answer after start; see " + logpkg.LogFile(directory))
	}
	if jsonOut {
		writeText(JSONText(struct {
			Running bool        `json:"running"`
			Pid     interface{} `json:"pid"`
			Started bool        `json:"started"`
		}{true, status.Pid, true}, false) + "\n")
	} else {
		writeText(fmt.Sprintf("started (pid %v)\n", status.Pid))
	}
	return nil
}

func executablePath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

// heldAgentCount is how many agents' PTYs orchd holds, or nil when it does not answer.
func heldAgentCount(ctx context.Context, orchDir types.OrchDir) *int64 {
	status, err := FetchDaemonStatus(ctx, orchDir)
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

// ConfirmEndsHeld lets a stop or a reload go ahead only when orchd holds no agent or the caller said --yes. A daemon that does not answer cannot say.
func ConfirmEndsHeld(verb string, held *int64, confirmed bool) error {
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
		return Die(fmt.Sprintf("orchd did not answer, so how many agents it holds is unknown, and %s ends every one. %s", one, rerun))
	}
	return Die(fmt.Sprintf("orchd holds %d agent%s, and %s ends %s. %s", *held, plural(*held, "", "s"), one, plural(*held, "it", "every one"), rerun))
}

func endedText(held *int64) string {
	if held == nil {
		return ""
	}
	return fmt.Sprintf(", ended %d held agent%s", *held, plural(*held, "", "s"))
}

func stopDaemon(ctx context.Context, orchDir types.OrchDir, jsonOut bool, confirmed bool) error {
	directory := orchDir
	lockPid := client.DaemonLockPid(os.Getenv, directory)
	if lockPid == nil || *lockPid == 0 || !util.PIDAlive(int(*lockPid)) {
		if jsonOut {
			writeText(JSONText(struct {
				Running bool `json:"running"`
				Stopped bool `json:"stopped"`
			}{false, false}, false) + "\n")
		} else {
			writeText("not running\n")
		}
		return nil
	}
	pid := client.ProvenDaemonPid(directory, os.Getenv, string(host.HostOsCurrent()), os.TempDir(), "")
	if pid == nil {
		return Die(client.UnprovenLockRefusal(directory, *lockPid))
	}
	held := heldAgentCount(ctx, directory)
	if err := ConfirmEndsHeld("stop", held, confirmed); err != nil {
		return err
	}
	client.TerminateDaemon(int(*pid), stopGraceMs)
	if util.PIDAlive(int(*pid)) {
		return fmt.Errorf("timed out stopping orchd (pid %d)", *pid)
	}
	if jsonOut {
		writeText(JSONText(struct {
			Running bool   `json:"running"`
			Stopped bool   `json:"stopped"`
			Pid     int64  `json:"pid"`
			Held    *int64 `json:"held"`
		}{false, true, *pid, held}, false) + "\n")
	} else {
		writeText(fmt.Sprintf("stopped (pid %d%s)\n", *pid, endedText(held)))
	}
	return nil
}

// reportDaemonDown reports a daemon that did not answer, in the shape the caller asked for. A --json caller gets JSON on this path too: a parse error is not a diagnosis.
func reportDaemonDown(jsonOut bool, reason string) {
	if jsonOut {
		writeText(JSONText(struct {
			Running bool   `json:"running"`
			Reason  string `json:"reason"`
		}{false, reason}, false) + "\n")
	} else {
		writeText(reason + "\n")
	}
	ExitCode = 1
}

func statusDaemon(ctx context.Context, orchDir types.OrchDir, jsonOut bool) error {
	status, err := FetchDaemonStatus(ctx, orchDir)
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
		writeText(JSONText(status, false) + "\n")
		return nil
	}
	tcp := ""
	if status.TcpEndpoint != nil && *status.TcpEndpoint != "" {
		tcp = ", " + *status.TcpEndpoint
	}
	writeText(fmt.Sprintf("running (pid %v, uptime %vs, hash %v, %v%s, %v held)\n", status.Pid, status.UptimeSec, status.CodeHash, status.Socket, tcp, status.Held))
	return nil
}

func reloadDaemon(ctx context.Context, orchDir types.OrchDir, jsonOut bool, confirmed bool, timeoutMs int64) error {
	before, err := FetchDaemonStatus(ctx, orchDir)
	if err != nil {
		return err
	}
	held := int64(before.Held)
	if err := ConfirmEndsHeld("reload", &held, confirmed); err != nil {
		return err
	}
	if _, err := client.RpcCall[json.RawMessage](ctx, string(orchDir), "reload", nil, timeoutMs); err != nil {
		return err
	}
	startedAt := fmt.Sprint(before.StartedAt)
	after, err := WaitForDaemon(ctx, orchDir, &startedAt)
	if err != nil {
		return err
	}
	if jsonOut {
		writeText(JSONText(struct {
			Reloaded bool        `json:"reloaded"`
			Pid      interface{} `json:"pid"`
			CodeHash interface{} `json:"codeHash"`
			Held     int64       `json:"held"`
		}{true, after.Pid, after.CodeHash, held}, false) + "\n")
	} else {
		writeText(fmt.Sprintf("reloaded (pid %v, hash %v%s)\n", after.Pid, after.CodeHash, endedText(&held)))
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
	switch invocation.Command.Name {
	case "start":
		return startDaemon(ctx, services.OrchDir, services.Logger, invocation.Flags.Has("--fg"), jsonOut)
	case "stop":
		return stopDaemon(ctx, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"))
	case "status":
		return statusDaemon(ctx, services.OrchDir, jsonOut)
	case "reload":
		settings, err := services.Settings.Current()
		if err != nil {
			return err
		}
		return reloadDaemon(ctx, services.OrchDir, jsonOut, invocation.Flags.Has("--yes"), settings.Daemon.RequestTimeoutMS)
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
	if err := client.EnsureDaemon(ctx, os.Getenv, services.OrchDir, services.Logger, Stdout); err != nil {
		return err
	}
	if jsonOut {
		writeText(JSONText(struct {
			Pass     bool   `json:"pass"`
			Accepted bool   `json:"accepted"`
			Daemon   string `json:"daemon"`
		}{pass, true, "orchd"}, false) + "\n")
	} else {
		writeText("orchd is processing the queue.\n")
	}
	return nil
}
