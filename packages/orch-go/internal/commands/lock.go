package commands

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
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
	variant, err := result.Variant()
	if err != nil {
		return lockVerdict{}, err
	}
	var verdict lockVerdict
	switch outcome := variant.(type) {
	case orchd.CommandLockResultRun:
		verdict = lockVerdict{Verdict: string(outcome.Verdict), Patterns: outcome.Patterns}
	case orchd.CommandLockResultWait:
		verdict = lockVerdict{Verdict: string(outcome.Verdict), Pattern: outcome.Pattern, Holder: outcome.Holder}
	case orchd.CommandLockResultGaveUp:
		verdict = lockVerdict{Verdict: string(outcome.Verdict), Pattern: outcome.Pattern, Holder: outcome.Holder, WaitedMs: outcome.WaitedMs}
	}
	return verdict, nil
}

// jsRound rounds half up, as JavaScript's Math.round does.
func jsRound(value float64) float64 { return math.Floor(value + 0.5) }

// settleLock ends the command when orchd's reply is final, else names what orchd answered; it returns the patterns this process now holds.
func settleLock(out *output.Output, verdict lockVerdict) ([]string, error) {
	if verdict.Verdict == "run" {
		if len(verdict.Patterns) > 0 {
			out.Print(fmt.Sprintf("orch lock: holding \"%s\".\n", strings.Join(verdict.Patterns, "\", \"")))
		}
		return verdict.Patterns, nil
	}
	if verdict.Verdict == "gave-up" {
		return nil, refusal.Die(fmt.Sprintf("orch lock: gave up on \"%s\" after %ds (timeouts.lock_wait_ms); %s still holds it. The command did not run.\nDo your other work first, then run the same command again. Stop and report only when no other work is left.", verdict.Pattern, int64(jsRound(verdict.WaitedMs/units.MSPerSecond)), verdict.Holder))
	}
	return nil, refusal.Die(fmt.Sprintf("orch lock: orchd still reports a wait on \"%s\" after a held request.", verdict.Pattern))
}

// awaitLock asks orchd once; on a wait, it holds one request until the command may run or the wait limit has passed. It returns the patterns this process now holds.
func awaitLock(ctx context.Context, out *output.Output, services types.DaemonClient, params wire.CommandLockParams) ([]string, error) {
	params.Hold = false
	answer, err := ReadRpc(ctx, out, services, wire.CommandLockCall(params), nil)
	if err != nil {
		return nil, err
	}
	verdict, err := decodeLockVerdict(answer)
	if err != nil {
		return nil, err
	}
	if verdict.Verdict != "wait" {
		return settleLock(out, verdict)
	}
	out.Print(fmt.Sprintf("orch lock: waiting for \"%s\", held by %s.\n", verdict.Pattern, verdict.Holder))
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	params.Hold = true
	heldTimeoutMs := settings.Timeouts.LockWaitMS + settings.Daemon.RequestTimeoutMS
	answer, err = ReadRpc(ctx, out, services, wire.CommandLockCall(params), &heldTimeoutMs)
	if err != nil {
		return nil, err
	}
	held, err := decodeLockVerdict(answer)
	if err != nil {
		return nil, err
	}
	return settleLock(out, held)
}

func shellPath(getenv func(string) string) string {
	if shell := getenv("SHELL"); shell != "" {
		return shell
	}
	if host.HostOsCurrent() == types.HostOsWindows {
		return "bash"
	}
	return "/bin/sh"
}

// shellRunner runs the command under the caller's shell and returns its exit code.
type shellRunner func(ctx context.Context, out *output.Output, command string, held []string) int

// shellStarter builds the process a shell runner runs under the shell: exec.CommandContext, or a test's
// stand-in that starts no real shell.
type shellStarter func(ctx context.Context, name string, args ...string) *exec.Cmd

// ShellOn is the shell runner that builds its process with start: it runs the command under the
// caller's shell, passing signals through, and returns its exit code.
func ShellOn(start shellStarter, getenv func(string) string, environ func() []string) shellRunner {
	return func(ctx context.Context, out *output.Output, command string, held []string) int {
		return runShell(ctx, out, start, getenv, environ, command, held)
	}
}

// runShell runs the command under the caller's shell, passing signals through; it returns its exit code.
func runShell(ctx context.Context, out *output.Output, start shellStarter, getenv func(string) string, environ func() []string, command string, held []string) int {
	child := start(ctx, shellPath(getenv), "-c", command)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	child.Env = append(environ(), policy.HeldLocksEnv+"="+strings.Join(held, "\n"))
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)
	if err := child.Start(); err != nil {
		out.Print(fmt.Sprintf("orch lock: %s\n", err.Error()))
		return exitCommandNotFound
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case received := <-signals:
				if err := child.Process.Signal(received); err != nil && !errors.Is(err, os.ErrProcessDone) {
					out.Print(fmt.Sprintf("orch lock: forward %s: %s\n", received, err.Error()))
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

func environMap(environ func() []string) map[string]string {
	env := map[string]string{}
	for _, entry := range environ() {
		if name, value, found := strings.Cut(entry, "="); found {
			env[name] = value
		}
	}
	return env
}

// CmdLock parses only what precedes `--`; everything after it is the command, verbatim. It returns a nonzero shell code as ExitStatus.
func CmdLock(ctx context.Context, out *output.Output, services types.Services, args []string, runShell shellRunner) (code int, retErr error) {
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
	self, err := WhoAmI(ctx, out, client, nil)
	if err != nil {
		return 0, err
	}
	held := policy.HeldPatterns(environMap(services.Environ))
	cwd, err := os.Getwd()
	if err != nil {
		return 0, err
	}
	pid := os.Getpid()
	taken, err := awaitLock(ctx, out, client, wire.CommandLockParams{Command: command, Cwd: cwd, Pid: int64(pid), Agent: self.Id, Held: held, WaitingSince: types.Millis(services.Now())})
	if err != nil {
		return 0, err
	}
	// An unlock orchd never heard is stale once this process exits; the next taker replaces it.
	defer func() {
		if len(taken) > 0 {
			if _, err := AskDaemon(ctx, out, client, wire.CommandUnlockCall(wire.CommandUnlockParams{Pid: int64(pid)}), nil); err != nil {
				retErr = errors.Join(retErr, fmt.Errorf("unlock acquired command lock: %w", err))
			}
		}
	}()
	return runShell(ctx, out, command, append(append([]string{}, held...), taken...)), nil
}
