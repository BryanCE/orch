package commands

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDecodeLockVerdict(t *testing.T) {
	var result wire.CommandLockResult
	if err := json.Unmarshal([]byte(`{"verdict":"run","patterns":["bun test"]}`), &result); err != nil {
		t.Fatal(err)
	}
	verdict, err := decodeLockVerdict(result)
	if err != nil || verdict.Verdict != "run" || len(verdict.Patterns) != 1 || verdict.Patterns[0] != "bun test" {
		t.Fatalf("verdict = %+v, %v", verdict, err)
	}
}

func TestJsRoundHalfUp(t *testing.T) {
	if jsRound(2.5) != 3 || jsRound(-2.5) != -2 || jsRound(1.4) != 1 {
		t.Fatal("rounds as JavaScript does")
	}
}

func TestShellPathFollowsShell(t *testing.T) {
	t.Setenv("SHELL", "/bin/custom")
	if shellPath() != "/bin/custom" {
		t.Fatalf("shell = %s", shellPath())
	}
}

func TestRunShellExitCodeAndHeldEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a posix shell")
	}
	t.Setenv("SHELL", "/bin/sh")
	if code := RunShell(context.Background(), "exit 3", nil); code != 3 {
		t.Fatalf("code = %d", code)
	}
	if code := RunShell(context.Background(), `test "$ORCH_HELD_LOCKS" = "a
b"`, []string{"a", "b"}); code != 0 {
		t.Fatalf("held env code = %d", code)
	}
	if code := RunShell(context.Background(), "kill -9 $$", nil); code != ExitSignalBase {
		t.Fatalf("signal code = %d", code)
	}
}

func TestRunShellStartFailure(t *testing.T) {
	t.Setenv("SHELL", "/no/such/shell")
	if code := RunShell(context.Background(), "true", nil); code != ExitCommandNotFound {
		t.Fatalf("code = %d", code)
	}
}

func TestCmdLockRefusesAnEmptyCommand(t *testing.T) {
	ran := false
	runner := func(context.Context, string, []string) int { ran = true; return 0 }
	for _, args := range [][]string{{}, {"--"}, {"--", "  "}, {"extra", "--", "ls"}} {
		_, err := CmdLock(context.Background(), types.Services{}, args, runner)
		if err == nil || !strings.HasPrefix(err.Error(), "usage: orch lock -- '<command>'") {
			t.Fatalf("%v: err = %v", args, err)
		}
	}
	if ran {
		t.Fatal("nothing should run")
	}
}
