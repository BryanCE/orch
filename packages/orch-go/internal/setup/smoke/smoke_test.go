package smoke_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/smoke"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordingLogger keeps the events logged at error level.
type recordingLogger struct {
	types.Logger
	errors []string
}

func (l *recordingLogger) Error(event string, _ ...types.LogField) {
	l.errors = append(l.errors, event)
}

// fixedSettings is the settings the smoke reads: Current returns current, or err when it is set. The
// other methods are never called by the smoke.
type fixedSettings struct {
	types.SettingsManager
	current types.OrchSettings
	err     error
}

func (f fixedSettings) Current() (types.OrchSettings, error) { return f.current, f.err }

// setupSmokeSettings returns settings whose timeouts.setup_smoke_ms is timeoutMs.
func setupSmokeSettings(timeoutMs int64) fixedSettings {
	var current types.OrchSettings
	current.Timeouts.SetupSmokeMS = timeoutMs
	return fixedSettings{current: current}
}

// smokeRun runs the smoke on steps, with the setup smoke timeout set to 60 seconds and stdout
// captured, and returns its verdict and what it wrote.
func smokeRun(t *testing.T, steps types.SmokeSteps) (bool, string, *recordingLogger) {
	t.Helper()
	var buffer bytes.Buffer
	out := outputpkg.New(&buffer)
	logger := &recordingLogger{}
	services := types.Services{Logger: logger, Settings: setupSmokeSettings(60_000)}
	ok, err := smoke.RunSetupSmoke(context.Background(), out, func(string) string { return "" }, services, "/work", steps)
	if err != nil {
		t.Fatal(err)
	}
	return ok, buffer.String(), logger
}

func TestSmokePassesWhenTheResultIsStored(t *testing.T) {
	reads := 0
	cleaned := ""
	var waits []int64
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(60_000)), Now: func() time.Time { return time.UnixMilli(0) }}
	steps.SpawnHeadless = func(cwd, prompt string) (string, error) {
		if cwd != "/work" || prompt != "Reply with the single word: ready" {
			t.Fatalf("spawn got %q %q", cwd, prompt)
		}
		return "key-1", nil
	}
	steps.AwaitResult = func(key string, waitMs int64) (bool, error) {
		waits = append(waits, waitMs)
		return true, nil
	}
	steps.ReadResultText = func(key string) (*string, error) {
		reads++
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
	if len(waits) != 1 || waits[0] != 60_000 || reads != 1 {
		t.Fatalf("waits = %v, reads = %d", waits, reads)
	}
	if cleaned != "key-1" {
		t.Fatalf("cleaned = %q", cleaned)
	}
}

func TestSmokeFailsWhenTheSpawnIsRejected(t *testing.T) {
	var steps types.SmokeSteps
	steps.SpawnHeadless = func(string, string) (string, error) { return "", errors.New("no plexer") }
	steps.AwaitResult = func(string, int64) (bool, error) {
		t.Fatal("wait after a rejected spawn")
		return false, nil
	}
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
	var waits []int64
	reads := 0
	cleaned := ""
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(2_000)), Now: func() time.Time { return time.UnixMilli(0) }}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-2", nil }
	steps.AwaitResult = func(_ string, waitMs int64) (bool, error) {
		waits = append(waits, waitMs)
		return false, nil
	}
	steps.ReadResultText = func(string) (*string, error) {
		reads++
		return nil, nil
	}
	steps.Cleanup = func(key string) error {
		cleaned = key
		return nil
	}
	ok, out, logger := smokeRun(t, steps)
	if ok || !strings.Contains(out, "no result came back within 2s") || !strings.Contains(out, "'orch tail key-2'") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
	if len(waits) != 1 || waits[0] != 2_000 || reads != 0 {
		t.Fatalf("waits = %v, reads = %d", waits, reads)
	}
	if cleaned != "key-2" || len(logger.errors) != 1 || logger.errors[0] != "setup.smoke-timeout" {
		t.Fatalf("cleaned = %q, logged = %v", cleaned, logger.errors)
	}
}

func TestSmokeFailsWhenTheStoredResultReadsEmpty(t *testing.T) {
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(2_000)), Now: func() time.Time { return time.UnixMilli(0) }}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-3", nil }
	steps.AwaitResult = func(string, int64) (bool, error) { return true, nil }
	steps.ReadResultText = func(string) (*string, error) { return nil, nil }
	steps.Cleanup = func(string) error { return nil }
	ok, out, _ := smokeRun(t, steps)
	if ok || !strings.Contains(out, "no result came back") || !strings.Contains(out, "did not complete a work round-trip") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
}

func TestSmokeWaitsForTheTimeLeftOnce(t *testing.T) {
	calls := 0
	var waits []int64
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(1_000))}
	// The deadline is read at 0; the wait starts at 400, so 600 of the 1000 ms are left.
	steps.Now = func() time.Time {
		calls++
		if calls == 1 {
			return time.UnixMilli(0)
		}
		return time.UnixMilli(400)
	}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-4", nil }
	steps.AwaitResult = func(_ string, waitMs int64) (bool, error) {
		waits = append(waits, waitMs)
		return true, nil
	}
	steps.ReadResultText = func(string) (*string, error) {
		text := "ready"
		return &text, nil
	}
	steps.Cleanup = func(string) error { return nil }
	if ok, out, _ := smokeRun(t, steps); !ok || !strings.HasPrefix(out, "Smoke ok") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
	if len(waits) != 1 || waits[0] != 600 {
		t.Fatalf("waits = %v", waits)
	}
}

func TestSmokeDoesNotWaitOrReadPastTheDeadline(t *testing.T) {
	calls := 0
	waited := 0
	reads := 0
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(1_000))}
	// The deadline is read at 0; the wait would start at 1000, so no time is left.
	steps.Now = func() time.Time {
		calls++
		if calls == 1 {
			return time.UnixMilli(0)
		}
		return time.UnixMilli(1_000)
	}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-5", nil }
	steps.AwaitResult = func(string, int64) (bool, error) {
		waited++
		return true, nil
	}
	steps.ReadResultText = func(string) (*string, error) {
		reads++
		text := "ready"
		return &text, nil
	}
	steps.Cleanup = func(string) error { return nil }
	ok, out, _ := smokeRun(t, steps)
	if ok || !strings.Contains(out, "no result came back") {
		t.Fatalf("ok = %v, out = %q", ok, out)
	}
	if waited != 0 || reads != 0 {
		t.Fatalf("waited = %d, reads = %d", waited, reads)
	}
}

func TestSmokeReturnsAnErrorWhenTheSettingsCannotBeRead(t *testing.T) {
	services := types.Services{Logger: &recordingLogger{}, Settings: fixedSettings{err: errors.New("settings unreadable")}}
	spawned := false
	steps := types.SmokeSteps{SpawnHeadless: func(string, string) (string, error) {
		spawned = true
		return "key-6", nil
	}}
	if _, err := smoke.RunSetupSmoke(context.Background(), outputpkg.New(&bytes.Buffer{}), func(string) string { return "" }, services, "/work", steps); err == nil {
		t.Fatal("no error when the settings cannot be read")
	}
	if spawned {
		t.Fatal("spawned when the settings cannot be read")
	}
}

func TestDefaultSmokeStepsReadTheTimeoutFromSettings(t *testing.T) {
	services := types.Services{Settings: setupSmokeSettings(7_000), Now: time.Now}
	defaults, err := smoke.DefaultSmokeSteps(context.Background(), output.New(&strings.Builder{}), func(string) string { return "" }, services)
	if err != nil {
		t.Fatal(err)
	}
	if defaults.TimeoutMs.Value != 7_000 || defaults.Prompt != "Reply with the single word: ready" {
		t.Fatalf("defaults = %#v", defaults)
	}
	merged := smoke.WithOverrides(defaults, types.SmokeSteps{TimeoutMs: orchd.Some(int64(5))})
	if merged.TimeoutMs.Value != 5 || merged.SpawnHeadless == nil || merged.Now == nil || merged.AwaitResult == nil {
		t.Fatalf("merged = %#v", merged)
	}
}

func TestSmokeAppliesAnExplicitZeroTimeoutWithoutWaiting(t *testing.T) {
	waited := false
	cleaned := false
	steps := types.SmokeSteps{TimeoutMs: orchd.Some(int64(0)), Now: func() time.Time { return time.UnixMilli(0) }}
	steps.SpawnHeadless = func(string, string) (string, error) { return "key-5", nil }
	steps.AwaitResult = func(string, int64) (bool, error) {
		waited = true
		return true, nil
	}
	steps.ReadResultText = func(string) (*string, error) {
		text := "ready"
		return &text, nil
	}
	steps.Cleanup = func(string) error {
		cleaned = true
		return nil
	}
	ok, out, _ := smokeRun(t, steps)
	if ok || waited || !cleaned || !strings.Contains(out, "no result came back") {
		t.Fatalf("ok = %v, waited = %v, cleaned = %v, out = %q", ok, waited, cleaned, out)
	}
}
