package commands

import (
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// exitCommandNotFound is the exit code for a command that could not be started.
const exitCommandNotFound = 127

// exitSignalBase is the base exit code used when a child process ends from a signal.
const exitSignalBase = 128

// lockVerdict is what orchd answers a command-lock ask with.
type lockVerdict struct {
	Verdict  string
	Patterns []string
	Pattern  string
	Holder   string
	WaitedMs float64
}

// decodeLockVerdict reads orchd's answer to a command-lock ask, one field per variant it carries.
func decodeLockVerdict(result wire.CommandLockResult) (lockVerdict, error) {
	kind, err := result.Kind()
	if err != nil {
		return lockVerdict{}, err
	}
	switch kind {
	case orchd.CommandLockResultKindRun:
		run, err := result.AsRun()
		if err != nil {
			return lockVerdict{}, err
		}
		return lockVerdict{Verdict: string(run.Verdict), Patterns: run.Patterns}, nil
	case orchd.CommandLockResultKindWait:
		wait, err := result.AsWait()
		if err != nil {
			return lockVerdict{}, err
		}
		return lockVerdict{Verdict: string(wait.Verdict), Pattern: wait.Pattern, Holder: wait.Holder}, nil
	case orchd.CommandLockResultKindGaveUp:
		gaveUp, err := result.AsGaveUp()
		if err != nil {
			return lockVerdict{}, err
		}
		return lockVerdict{Verdict: string(gaveUp.Verdict), Pattern: gaveUp.Pattern, Holder: gaveUp.Holder, WaitedMs: gaveUp.WaitedMs}, nil
	default:
		return lockVerdict{}, fmt.Errorf("command-lock verdict %q is not run, wait or gave-up", kind)
	}
}

// jsRound rounds half up, as JavaScript's Math.round does.
func jsRound(value float64) float64 { return math.Floor(value + 0.5) }

// settleLock ends the command when orchd's reply is final, else names what orchd answered; it returns the patterns this process now holds.
func settleLock(verdict lockVerdict) ([]string, error) {
	if verdict.Verdict == "run" {
		if len(verdict.Patterns) > 0 {
			Stdout.Print(fmt.Sprintf("orch lock: holding \"%s\".\n", strings.Join(verdict.Patterns, "\", \"")))
		}
		return verdict.Patterns, nil
	}
	if verdict.Verdict == "gave-up" {
		return nil, refusal.Die(fmt.Sprintf("orch lock: gave up on \"%s\" after %ds (timeouts.lock_wait_ms); %s still holds it. The command did not run.\nDo your other work first, then run the same command again. Stop and report only when no other work is left.", verdict.Pattern, int64(jsRound(verdict.WaitedMs/units.MSPerSecond)), verdict.Holder))
	}
	return nil, refusal.Die(fmt.Sprintf("orch lock: orchd still reports a wait on \"%s\" after a held request.", verdict.Pattern))
}

// awaitLock asks orchd once; on a wait, it holds one request until the command may run or the wait limit has passed. It returns the patterns this process now holds.
func awaitLock(ctx context.Context, services types.DaemonClient, params wire.CommandLockParams) ([]string, error) {
	params.Hold = false
	answer, err := ReadRpc(ctx, services, wire.CommandLockCall(params), nil)
	if err != nil {
		return nil, err
	}
	verdict, err := decodeLockVerdict(answer)
	if err != nil {
		return nil, err
	}
	if verdict.Verdict != "wait" {
		return settleLock(verdict)
	}
	Stdout.Print(fmt.Sprintf("orch lock: waiting for \"%s\", held by %s.\n", verdict.Pattern, verdict.Holder))
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	params.Hold = true
	heldTimeoutMs := settings.Timeouts.LockWaitMS + settings.Daemon.RequestTimeoutMS
	answer, err = ReadRpc(ctx, services, wire.CommandLockCall(params), &heldTimeoutMs)
	if err != nil {
		return nil, err
	}
	held, err := decodeLockVerdict(answer)
	if err != nil {
		return nil, err
	}
	return settleLock(held)
}

func shellPath() string {
	if shell, set := os.LookupEnv("SHELL"); set {
		return shell
	}
	if host.HostOsCurrent() == types.HostOsWindows {
		return "bash"
	}
	return "/bin/sh"
}

// shellRunner runs the command under the caller's shell and returns its exit code.
type shellRunner func(ctx context.Context, command string, held []string) int

// shellStarter builds the process a shell runner runs under the shell: exec.CommandContext, or a test's
// stand-in that starts no real shell.
type shellStarter func(ctx context.Context, name string, args ...string) *exec.Cmd

// ShellOn is the shell runner that builds its process with start: it runs the command under the
// caller's shell, passing signals through, and returns its exit code.
func ShellOn(start shellStarter) func(ctx context.Context, command string, held []string) int {
	return func(ctx context.Context, command string, held []string) int {
		return runShell(ctx, start, command, held)
	}
}

// runShell runs the command under the caller's shell, passing signals through; it returns its exit code.
func runShell(ctx context.Context, start shellStarter, command string, held []string) int {
	child := start(ctx, shellPath(), "-c", command)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	child.Env = append(os.Environ(), policy.HeldLocksEnv+"="+strings.Join(held, "\n"))
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)
	if err := child.Start(); err != nil {
		Stdout.Print(fmt.Sprintf("orch lock: %s\n", err.Error()))
		return exitCommandNotFound
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case received := <-signals:
				if err := child.Process.Signal(received); err != nil && !errors.Is(err, os.ErrProcessDone) {
					Stdout.Print(fmt.Sprintf("orch lock: forward %s: %s\n", received, err.Error()))
				}
			case <-done:
				return
			}
		}
	}()
	err := child.Wait()
	close(done)
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if code := exit.ExitCode(); code >= 0 {
			return code
		}
		return exitSignalBase
	}
	return 1
}

func environMap() map[string]string {
	env := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, found := strings.Cut(entry, "="); found {
			env[name] = value
		}
	}
	return env
}

// CmdLock parses only what precedes `--`; everything after it is the command, verbatim. It returns the command's exit code.
func CmdLock(ctx context.Context, services types.Services, args []string, runShell shellRunner) (code int, retErr error) {
	separator := -1
	for i, arg := range args {
		if arg == "--" {
			separator = i
			break
		}
	}
	parsed := args
	command := ""
	if separator != -1 {
		parsed = args[:separator]
		command = strings.Join(args[separator+1:], " ")
	}
	invocation, err := ParseCommand("lock", parsed)
	if err != nil {
		return 0, err
	}
	if len(invocation.Positional) > 0 || js.Trim(command) == "" {
		return 0, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	client := DaemonClientOf(services)
	self, err := WhoAmI(ctx, client, nil)
	if err != nil {
		return 0, err
	}
	held := policy.HeldPatterns(environMap())
	cwd, err := os.Getwd()
	if err != nil {
		return 0, err
	}
	pid := os.Getpid()
	taken, err := awaitLock(ctx, client, wire.CommandLockParams{Command: command, Cwd: cwd, Pid: int64(pid), Agent: self.Id, Held: held, WaitingSince: types.Millis(services.Now())})
	if err != nil {
		return 0, err
	}
	// An unlock orchd never heard is stale once this process exits; the next taker replaces it.
	defer func() {
		if len(taken) > 0 {
			if _, err := AskDaemon(ctx, client, wire.CommandUnlockCall(wire.CommandUnlockParams{Pid: int64(pid)}), nil); err != nil {
				retErr = errors.Join(retErr, fmt.Errorf("unlock acquired command lock: %w", err))
			}
		}
	}()
	return runShell(ctx, command, append(append([]string{}, held...), taken...)), nil
}
