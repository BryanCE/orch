package commands_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDecodeLockVerdict(t *testing.T) {
	var result wire.CommandLockResult
	if err := json.Unmarshal([]byte(`{"verdict":"run","patterns":["bun test"]}`), &result); err != nil {
		t.Fatal(err)
	}
	verdict, err := commands.DecodeLockVerdict(result)
	if err != nil || verdict.Verdict != "run" || len(verdict.Patterns) != 1 || verdict.Patterns[0] != "bun test" {
		t.Fatalf("verdict = %+v, %v", verdict, err)
	}
}

func TestJsRoundHalfUp(t *testing.T) {
	if commands.JsRound(2.5) != 3 || commands.JsRound(-2.5) != -2 || commands.JsRound(1.4) != 1 {
		t.Fatal("rounds as JavaScript does")
	}
}

func TestShellPathFollowsShell(t *testing.T) {
	t.Setenv("SHELL", "/bin/custom")
	if commands.ShellPath(os.Getenv) != "/bin/custom" {
		t.Fatalf("shell = %s", commands.ShellPath(os.Getenv))
	}
}

// lockHelperEnv marks the test binary as the stand-in for the shell; TestLockHelperProcess does its work only then.
const lockHelperEnv = "ORCH_LOCK_TEST_HELPER"

// helperShell stands in for the shell: it starts the test binary, which runs TestLockHelperProcess
// with the command RunShell passed as its last argument.
func helperShell(ctx context.Context, _ string, args ...string) *exec.Cmd {
	command := args[len(args)-1]
	return exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLockHelperProcess$", "--", command)
}

// TestLockHelperProcess is not a test on its own. It is the program helperShell runs: the command after
// `--` names what it does, and it exits with the code that command asks for.
func TestLockHelperProcess(t *testing.T) {
	if os.Getenv(lockHelperEnv) != "1" {
		return
	}
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) < 2 {
		os.Exit(2)
	}
	switch args[1] {
	case "exit 3":
		os.Exit(3)
	case "held":
		if os.Getenv(policy.HeldLocksEnv) == "a\nb" {
			os.Exit(0)
		}
		os.Exit(1)
	case "kill":
		self, err := os.FindProcess(os.Getpid())
		if err != nil {
			os.Exit(2)
		}
		_ = self.Kill()
		os.Exit(1)
	}
	os.Exit(2)
}

func TestRunShellExitCodeAndHeldEnv(t *testing.T) {
	t.Setenv(lockHelperEnv, "1")
	run := commands.ShellOn(helperShell, os.Getenv, os.Environ)
	out := output.New(&strings.Builder{})
	if code := run(context.Background(), out, "exit 3", nil); code != 3 {
		t.Fatalf("code = %d", code)
	}
	if code := run(context.Background(), out, "held", []string{"a", "b"}); code != 0 {
		t.Fatalf("held env code = %d", code)
	}
	if runtime.GOOS != "windows" {
		if code := run(context.Background(), out, "kill", nil); code != commands.ExitSignalBase {
			t.Fatalf("signal code = %d", code)
		}
	}
}

func TestRunShellStartFailure(t *testing.T) {
	run := commands.ShellOn(func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "/no/such/command")
	}, os.Getenv, os.Environ)
	if code := run(context.Background(), output.New(&strings.Builder{}), "true", nil); code != commands.ExitCommandNotFound {
		t.Fatalf("code = %d", code)
	}
}

func TestCmdLockRefusesAnEmptyCommand(t *testing.T) {
	ran := false
	runner := func(context.Context, *output.Output, string, []string) int { ran = true; return 0 }
	for _, args := range [][]string{{}, {"--"}, {"--", "  "}, {"extra", "--", "ls"}} {
		_, err := commands.CmdLock(context.Background(), output.New(&strings.Builder{}), types.Services{Now: func() time.Time { return time.UnixMilli(0) }}, args, runner)
		if err == nil || !strings.HasPrefix(err.Error(), "usage: orch lock -- '<command>'") {
			t.Fatalf("%v: err = %v", args, err)
		}
	}
	if ran {
		t.Fatal("nothing should run")
	}
}

func TestSettleLockReturnsTheRunPatterns(t *testing.T) {
	patterns, err := commands.SettleLock(output.New(&strings.Builder{}), commands.LockVerdict{Verdict: "run", Patterns: []string{"bun test"}})
	if err != nil || len(patterns) != 1 || patterns[0] != "bun test" {
		t.Fatalf("patterns = %v, %v", patterns, err)
	}
}

func TestSettleLockRefusesAGiveUpAndAStillWaitingAnswer(t *testing.T) {
	_, err := commands.SettleLock(output.New(&strings.Builder{}), commands.LockVerdict{Verdict: "gave-up", Pattern: "bun test", Holder: "pid 7", WaitedMs: 200_000})
	if err == nil || !strings.HasPrefix(err.Error(), "orch lock: gave up on \"bun test\" after 200s") {
		t.Fatalf("gave-up err = %v", err)
	}
	_, err = commands.SettleLock(output.New(&strings.Builder{}), commands.LockVerdict{Verdict: "wait", Pattern: "bun test"})
	if err == nil || !strings.Contains(err.Error(), "still reports a wait") {
		t.Fatalf("wait err = %v", err)
	}
}
