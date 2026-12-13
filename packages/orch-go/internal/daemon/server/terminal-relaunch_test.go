package server

import (
	"context"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// timeoutSettings is an install settings manager that holds only the reset timeouts.
type timeoutSettings struct {
	types.InstallSettingsManager
	settings types.InstallSettings
}

func (m timeoutSettings) Current() (types.InstallSettings, error) { return m.settings, nil }

func stateWithResetTimeouts(readyMs, pollMs int64) *DaemonState {
	settings := types.InstallSettings{}
	settings.Timeouts.ResetReadyMS = readyMs
	settings.Timeouts.ResetPollMS = pollMs
	return &DaemonState{Services: types.DaemonServices{Settings: timeoutSettings{settings: settings}}}
}

func TestPollReadyStopsWhenTheProbeHolds(t *testing.T) {
	state := stateWithResetTimeouts(10, 1)
	calls := 0
	held, err := PollReady(state, "probe", func() (bool, error) {
		calls++
		return calls == 3, nil
	})
	if err != nil || !held || calls != 3 {
		t.Fatalf("held %v, calls %d, err %v; want held after 3 calls", held, calls, err)
	}
}

func TestPollReadyGivesUpAfterTheReadyWait(t *testing.T) {
	state := stateWithResetTimeouts(5, 1)
	calls := 0
	held, err := PollReady(state, "probe", func() (bool, error) {
		calls++
		return false, nil
	})
	if err != nil || held || calls != 5 {
		t.Fatalf("held %v, calls %d, err %v; want not held after 5 calls", held, calls, err)
	}
}

func TestShellForegroundKeepsEveryField(t *testing.T) {
	shell, foreground := int64(10), int64(12)
	got := shellForeground(types.ForegroundProcesses{ShellPID: &shell, ForegroundPID: &foreground, Processes: []string{"bash", "vim"}})
	if got.ShellPID == nil || *got.ShellPID != 10 || got.ForegroundPID == nil || *got.ForegroundPID != 12 {
		t.Fatalf("pids = %v, %v", got.ShellPID, got.ForegroundPID)
	}
	if !reflect.DeepEqual(got.Processes, []string{"bash", "vim"}) {
		t.Fatalf("processes = %v", got.Processes)
	}
	empty := shellForeground(types.ForegroundProcesses{})
	if empty.ShellPID != nil || empty.ForegroundPID != nil {
		t.Fatalf("empty pids = %v, %v; want nil", empty.ShellPID, empty.ForegroundPID)
	}
}

// bareBackend is a backend with no foreground role.
type bareBackend struct {
	types.Backend[types.BackendHandle]
}

func (bareBackend) Foreground() *types.ForegroundRole[types.BackendHandle] { return nil }

func TestForegroundSourceWithoutARole(t *testing.T) {
	if role := (foregroundSource{backend: bareBackend{}}).Foreground(); role != nil {
		t.Fatalf("role = %v, want nil", role)
	}
}

func TestClearPromptSendsEscape(t *testing.T) {
	state := stateWithResetTimeouts(1, 1)
	input := &recordingInput{}
	if err := ClearPrompt(context.Background(), state, InputPane{Input: input, Handle: types.PlacedHandle("h")}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(input.keys, [][]string{{"Escape"}}) {
		t.Fatalf("keys = %v", input.keys)
	}
}

// recordingInput is an agent input role that records the keys sent to it.
type recordingInput struct{ keys [][]string }

func (*recordingInput) Shell() types.ShellDialect { return types.ShellDialectPosix }
func (*recordingInput) Submit(context.Context, types.BackendHandle, string) error {
	return nil
}
func (r *recordingInput) SendKeys(_ context.Context, _ types.BackendHandle, keys []string) error {
	r.keys = append(r.keys, keys)
	return nil
}
func (*recordingInput) Focus(context.Context, types.BackendHandle) error { return nil }
