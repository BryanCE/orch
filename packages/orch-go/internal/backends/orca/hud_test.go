package orca

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFrameFor(t *testing.T) {
	task := "look here"
	cases := []struct {
		name     string
		snapshot types.PaneStatusSnapshot
		want     string
	}{
		{name: "working task", snapshot: types.PaneStatusSnapshot{State: "working", Task: &task}, want: "\x1b]9999;{\"state\":\"working\",\"prompt\":\"look here\"}\x07"},
		{name: "asking maps to waiting", snapshot: types.PaneStatusSnapshot{State: "asking"}, want: "\x1b]9999;{\"state\":\"waiting\",\"prompt\":\"\"}\x07"},
		{name: "idle maps to done", snapshot: types.PaneStatusSnapshot{State: "idle"}, want: "\x1b]9999;{\"state\":\"done\",\"prompt\":\"\"}\x07"},
		{name: "unknown state", snapshot: types.PaneStatusSnapshot{State: "nope"}},
		{name: "agent unknown state", snapshot: types.PaneStatusSnapshot{State: string(orchd.AgentStateUnknown)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := frameFor(tc.snapshot)
			if tc.want == "" {
				if got != nil {
					t.Fatalf("frameFor() = %q, want nil", *got)
				}
				return
			}
			if got == nil || *got != tc.want {
				t.Fatalf("frameFor() = %v, want %q", got, tc.want)
			}
		})
	}
}

func TestOrcaHudReporterNoMatchingPane(t *testing.T) {
	writes := 0
	hud := CreateOrcaHud(OrcaHudDeps{
		ShellPIDOf: func(context.Context, string) (*int64, error) {
			t.Fatal("ShellPIDOf called for a missing agent identity")
			return nil, nil
		},
		TTYOf: func(int) *string {
			t.Fatal("TTYOf called for a missing agent identity")
			return nil
		},
		WriteTTY: func(string, string) error {
			writes++
			return nil
		},
	})
	pane := "pane-1"
	reporter := hud.CreatePaneStatusReporter(context.Background(), nil, nil, &pane)
	reporter(types.PaneStatusSnapshot{State: "working"})
	if writes != 0 {
		t.Fatalf("reporter wrote %d frames, want zero", writes)
	}
}

func TestOrcaHudNoNotificationAndNoLabels(t *testing.T) {
	hud := CreateOrcaHud(OrcaHudDeps{})
	hud.Notify(context.Background(), types.BridgeNotifyEvent{}, types.NotificationSettings{})
	called := false
	result := <-hud.ReadLabels(context.Background(), func(orchd.PaneLabels) { called = true })
	if result || called {
		t.Fatalf("ReadLabels() = (%t, callback called %t), want (false, false)", result, called)
	}
}

func TestFrameUsesJSONEscaping(t *testing.T) {
	task := "quote \" and \n line"
	frame := frameFor(types.PaneStatusSnapshot{State: "working", Task: &task})
	if frame == nil || !strings.Contains(*frame, `"prompt":"quote \" and \n line"`) {
		t.Fatalf("frameFor() did not JSON-escape prompt: %v", frame)
	}
}
