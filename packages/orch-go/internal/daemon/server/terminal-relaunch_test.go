package server_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// timeoutSettings is an global settings manager that holds only the reset timeouts.
type timeoutSettings struct {
	types.GlobalSettingsManager
	settings types.GlobalSettings
}

func (m timeoutSettings) Current() (types.GlobalSettings, error) { return m.settings, nil }

func stateWithResetTimeouts(readyMs, pollMs int64) *server.DaemonState {
	settings := types.GlobalSettings{}
	settings.Timeouts.ResetReadyMS = readyMs
	settings.Timeouts.ResetPollMS = pollMs
	return &server.DaemonState{Services: types.DaemonServices{Settings: timeoutSettings{settings: settings}}}
}

func TestPollReadyStopsWhenTheProbeHolds(t *testing.T) {
	state := stateWithResetTimeouts(10, 1)
	calls := 0
	held, err := server.PollReady(context.Background(), state, "probe", func() (bool, error) {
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
	held, err := server.PollReady(context.Background(), state, "probe", func() (bool, error) {
		calls++
		return false, nil
	})
	if err != nil || held || calls != 5 {
		t.Fatalf("held %v, calls %d, err %v; want not held after 5 calls", held, calls, err)
	}
}

func TestShellForegroundKeepsEveryField(t *testing.T) {
	shell, foreground := int64(10), int64(12)
	got := server.ShellForeground(types.ForegroundProcesses{ShellPID: orchd.Some(shell), ForegroundPID: orchd.Some(foreground), Processes: []string{"bash", "vim"}})
	if !got.ShellPID.Set || got.ShellPID.Value != 10 || !got.ForegroundPID.Set || got.ForegroundPID.Value != 12 {
		t.Fatalf("pids = %v, %v", got.ShellPID, got.ForegroundPID)
	}
	if !reflect.DeepEqual(got.Processes, []string{"bash", "vim"}) {
		t.Fatalf("processes = %v", got.Processes)
	}
	empty := server.ShellForeground(types.ForegroundProcesses{})
	if empty.ShellPID.Set || empty.ForegroundPID.Set {
		t.Fatalf("empty pids = %v, %v; want nil", empty.ShellPID, empty.ForegroundPID)
	}
}

// bareBackend is a backend with no foreground role.
type bareBackend struct {
	types.Backend[types.PlacedHandle]
}

func (b bareBackend) Foreground() *types.ForegroundRole[types.PlacedHandle] { return nil }

func TestForegroundSourceWithoutARole(t *testing.T) {
	if role := server.NewForegroundSource(bareBackend{}).Foreground(); role != nil {
		t.Fatalf("role = %v, want nil", role)
	}
}

func TestClearPromptSendsEscape(t *testing.T) {
	state := stateWithResetTimeouts(1, 1)
	input := &recordingInput{}
	if err := server.ClearPrompt(context.Background(), state, server.InputPane{Input: input, Handle: types.PlacedHandle("h")}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(input.keys, [][]string{{"Escape"}}) {
		t.Fatalf("keys = %v", input.keys)
	}
}

// recordingInput is an agent input role that records the keys sent to it.
type recordingInput struct{ keys [][]string }

func (*recordingInput) Shell() types.ShellDialect { return types.ShellDialectPosix }
func (*recordingInput) Submit(context.Context, types.PlacedHandle, string) error {
	return nil
}
func (r *recordingInput) SendKeys(_ context.Context, _ types.PlacedHandle, keys []string) error {
	r.keys = append(r.keys, keys)
	return nil
}
func (*recordingInput) Focus(context.Context, types.PlacedHandle) error { return nil }

// Roles is each capability this backend has beyond spawning.
func (b bareBackend) Roles() types.BackendRoles[types.PlacedHandle] {
	return types.BackendRoles[types.PlacedHandle]{
		Foreground: b.Foreground(),
	}
}
