package smoke

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordingLogger keeps the events logged at error level.
type recordingLogger struct {
	types.Logger
	errors []string
}

func (l *recordingLogger) Error(event string, _ map[string]types.LogValue, _ *types.LogContext) {
	l.errors = append(l.errors, event)
}

// smokeRun runs the smoke on steps with stdout captured, and returns its verdict and what it wrote.
func smokeRun(t *testing.T, steps types.SmokeSteps) (bool, string, *recordingLogger) {
	t.Helper()
	var out bytes.Buffer
	previous := commands.Stdout
	commands.Stdout = &out
	t.Cleanup(func() { commands.Stdout = previous })
	logger := &recordingLogger{}
	services := types.Services{Logger: logger}
	ok, err := RunSetupSmoke(context.Background(), func(string) string { return "" }, services, "/work", steps)
	if err != nil {
		t.Fatal(err)
	}
	return ok, out.String(), logger
}

// clock is a time that moves only when a step sleeps.
type clock struct{ now int64 }

func (c *clock) Now() int64 { return c.now }

func (c *clock) Sleep(ms int64) error {
	c.now += ms
	return nil
}

func TestSmokePassesWhenTheResultComesBack(t *testing.T) {
	clock := &clock{}
	reads := 0
	cleaned := ""
	steps := types.SmokeSteps{Now: clock.Now, Sleep: clock.Sleep, TimeoutMs: 60_000}
	steps.SpawnHeadless = func(cwd, prompt string) (string, error) {
		if cwd != "/work" || prompt != "Reply with the single word: ready" {
			t.Fatalf("spawn got %q %q", cwd, prompt)
		}
		return "key-1", nil
	}
	steps.ReadResultText = func(key string) (*string, error) {
		reads++
		if reads < 3 {
			return nil, nil
		}
		text := "ready"
		return &text, nil
	}
	steps.Cleanup = func(key string) error {
		cleaned = key
		return nil
	}
	ok, out, logger := smokeRun(t, steps)
	if !ok || !strings.HasPrefix(out, "Smoke ok - orch spawned a headless agent") || len(logger.errors) != 0 {
		t.Fatalf("ok = %v, out = %q, logged = %v", ok, out, logger.errors)
	}
	if cleaned != "key-1" || reads != 3 {
		t.Fatalf("cleaned = %q, reads = %d", cleaned, reads)
	}
}

func TestSmokeFailsWhenTheSpawnIsRejected(t *testing.T) {
	var steps types.SmokeSteps
	steps.SpawnHeadless = func(string, string) (string, error) { return "", errors.New("no plexer") }
	steps.ReadResultText = func(string) (*string, error) {
		t.Fatal("read after a rejected spawn")
		return nil, nil
	}
	steps.Cleanup = func(string) error {
		t.Fatal("cleanup after a rejected spawn")
		return nil
	}
	ok, out, logger := smokeRun(t, steps)
	if ok || !strings.Contains(out, "the headless spawn was rejected (no plexer).") || !strings.Contains(out, "check 'orch daemon status'.") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
	if len(logger.errors) != 1 || logger.errors[0] != "setup.smoke-spawn-failed" {
		t.Fatalf("logged = %v", logger.errors)
	}
}

func TestSmokeFailsOnTimeoutAndStillCleansUp(t *testing.T) {
	clock := &clock{}
	cleaned := ""
	steps := types.SmokeSteps{Now: clock.Now, Sleep: clock.Sleep, TimeoutMs: 2_000}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-2", nil }
	steps.ReadResultText = func(string) (*string, error) { return nil, nil }
	steps.Cleanup = func(key string) error {
		cleaned = key
		return nil
	}
	ok, out, logger := smokeRun(t, steps)
	if ok || !strings.Contains(out, "no result came back within 2s") || !strings.Contains(out, "'orch tail key-2'") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
	if cleaned != "key-2" || len(logger.errors) != 1 || logger.errors[0] != "setup.smoke-timeout" {
		t.Fatalf("cleaned = %q, logged = %v", cleaned, logger.errors)
	}
}

func TestWithOverridesKeepsDefaultsForUnsetSteps(t *testing.T) {
	defaults := defaultSmokeSteps(context.Background(), func(string) string { return "" }, types.Services{})
	if defaults.TimeoutMs != 60_000 || defaults.BuildPrompt() != "Reply with the single word: ready" {
		t.Fatalf("defaults = %#v", defaults)
	}
	merged := withOverrides(defaults, types.SmokeSteps{TimeoutMs: 5})
	if merged.TimeoutMs != 5 || merged.SpawnHeadless == nil || merged.Now == nil || merged.Sleep == nil {
		t.Fatalf("merged = %#v", merged)
	}
}
