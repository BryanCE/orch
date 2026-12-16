package smoke_test

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/smoke"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type smokeParityResult struct {
	OK     bool     `json:"ok"`
	Output string   `json:"output"`
	Trace  []string `json:"trace"`
}

func TestRunSetupSmokeParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/setup/smoke.ts") {
		name := parity.Arg[string](t, call, 0)
		got := runSmokeParityCase(t, name)
		parity.Same(t, call, got)
	}
}

func runSmokeParityCase(t *testing.T, name string) smokeParityResult {
	t.Helper()
	var output bytes.Buffer
	previous := commands.Stdout
	commands.Stdout = outputpkg.New(&output)
	t.Cleanup(func() { commands.Stdout = previous })
	logger := &recordingLogger{}
	services := types.Services{Logger: logger, Settings: setupSmokeSettings(1_000)}
	trace := []string{}
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(1_000))}
	steps.SpawnHeadless = func(_ string, prompt string) (string, error) {
		trace = append(trace, "spawn:"+prompt)
		if name == "spawn-failed" {
			return "", errors.New("spawn refused")
		}
		return "agent-1", nil
	}
	steps.Prompt = "ready"
	nowReads := 0
	steps.Now = func() time.Time {
		nowReads++
		if nowReads == 1 {
			return time.UnixMilli(0)
		}
		if name == "expired" {
			return time.UnixMilli(1_000)
		}
		return time.UnixMilli(0)
	}
	steps.AwaitResult = func(key string, waitMs int64) (bool, error) {
		trace = append(trace, "wait:"+key+":"+strconv.FormatInt(waitMs, 10))
		return name != "timeout" && name != "expired", nil
	}
	steps.ReadResultText = func(key string) (*string, error) {
		trace = append(trace, "read:"+key)
		if name == "empty" {
			return nil, nil
		}
		text := "ready"
		return &text, nil
	}
	steps.Cleanup = func(key string) error {
		trace = append(trace, "cleanup:"+key)
		return nil
	}
	ok, err := smoke.RunSetupSmoke(context.Background(), func(string) string { return "" }, services, "/work", steps)
	if err != nil {
		t.Fatalf("RunSetupSmoke: %v", err)
	}
	return smokeParityResult{OK: ok, Output: output.String(), Trace: trace}
}
