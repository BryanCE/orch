package commands

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// ExitCommandNotFound is the exit code for a command that could not be started.
const ExitCommandNotFound = 127

// ExitSignalBase is the base exit code used when a child process ends from a signal.
const ExitSignalBase = 128

// lockVerdict is what orchd answers a command-lock ask with.
type lockVerdict struct {
	Verdict  string   `json:"verdict"`
	Patterns []string `json:"patterns"`
	Pattern  string   `json:"pattern"`
	Holder   string   `json:"holder"`
	WaitedMs float64  `json:"waitedMs"`
}

func decodeLockVerdict(result wire.CommandLockResult) (lockVerdict, error) {
	return orchjson.Reshape[lockVerdict](result)
}

// jsRound rounds half up, as JavaScript's Math.round does.
func jsRound(value float64) float64 { return math.Floor(value + 0.5) }

// settleLock ends the command when orchd's reply is final, else names what orchd answered; it returns the patterns this process now holds.
func settleLock(verdict lockVerdict) ([]string, error) {
	if verdict.Verdict == "run" {
		if len(verdict.Patterns) > 0 {
			fmt.Fprintf(os.Stdout, "orch lock: holding \"%s\".\n", strings.Join(verdict.Patterns, "\", \""))
		}
		return verdict.Patterns, nil
	}
	if verdict.Verdict == "gave-up" {
		return nil, Die(fmt.Sprintf("orch lock: gave up on \"%s\" after %ds (timeouts.lock_wait_ms); %s still holds it. The command did not run.\nDo your other work first, then run the same command again. Stop and report only when no other work is left.", verdict.Pattern, int64(jsRound(verdict.WaitedMs/units.MSPerSecond)), verdict.Holder))
	}
	return nil, Die(fmt.Sprintf("orch lock: orchd still reports a wait on \"%s\" after a held request.", verdict.Pattern))
}

// awaitLock asks orchd once; on a wait, it holds one request until the command may run or the wait limit has passed. It returns the patterns this process now holds.
func awaitLock(ctx context.Context, services types.DaemonClient, params wire.CommandLockParams) ([]string, error) {
	params.Hold = false
	answer, err := ReadRpc[wire.CommandLockResult](ctx, services, "command-lock", params, nil)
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
	fmt.Fprintf(os.Stdout, "orch lock: waiting for \"%s\", held by %s.\n", verdict.Pattern, verdict.Holder)
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	params.Hold = true
	heldTimeoutMs := settings.Timeouts.LockWaitMS + settings.Daemon.RequestTimeoutMS
	answer, err = ReadRpc[wire.CommandLockResult](ctx, services, "command-lock", params, &heldTimeoutMs)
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
	if host.HostOsCurrent() == host.HostOsWindows {
		return "bash"
	}
	return "/bin/sh"
}

// ShellRunner runs the command under the caller's shell and returns its exit code.
type ShellRunner func(ctx context.Context, command string, held []string) int

// startShell builds the process RunShell runs under the shell. It is exec.CommandContext, and a test
// replaces it so that no test starts a real shell.
var startShell = exec.CommandContext

// RunShell runs the command under the caller's shell, passing signals through; it returns its exit code.
func RunShell(ctx context.Context, command string, held []string) int {
	child := startShell(ctx, shellPath(), "-c", command)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	child.Env = append(os.Environ(), policy.HeldLocksEnv+"="+strings.Join(held, "\n"))
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)
	if err := child.Start(); err != nil {
		fmt.Fprintf(os.Stdout, "orch lock: %s\n", err.Error())
		return ExitCommandNotFound
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case received := <-signals:
				_ = child.Process.Signal(received)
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
	if exit, ok := err.(*exec.ExitError); ok {
		if code := exit.ExitCode(); code >= 0 {
			return code
		}
		return ExitSignalBase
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
func CmdLock(ctx context.Context, services types.Services, args []string, runShell ShellRunner) (int, error) {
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
		return 0, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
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
	taken, err := awaitLock(ctx, client, wire.CommandLockParams{Command: command, Cwd: cwd, Pid: int64(pid), Agent: self.Id, Held: held, WaitingSince: float64(time.Now().UnixMilli())})
	if err != nil {
		return 0, err
	}
	// An unlock orchd never heard is stale once this process exits; the next taker replaces it.
	defer func() {
		if len(taken) > 0 {
			_, _ = AskDaemon[wire.CommandUnlockResult](ctx, client, "command-unlock", wire.CommandUnlockParams{Pid: int64(pid)}, nil)
		}
	}()
	return runShell(ctx, command, append(append([]string{}, held...), taken...)), nil
}
