package herdr_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNewHerdrHud(t *testing.T) {
	t.Setenv("HERDR_ENV", "1")
	hud := herdr.NewHerdrHud(context.Background(), os.Environ, time.Now, func() float64 { return 0.5 }, func(types.ToolExecRecord) {}, logtest.Discard{})
	if hud == nil || !hud.HasExecutor() || !hud.HasState() {
		t.Fatalf("NewHerdrHud = %#v", hud)
	}
	if !herdr.HerdrEnvironmentPresent(hud.Environment()) {
		t.Fatal("the hud does not read this process's environment")
	}
}

func TestCurrentCustomStatus(t *testing.T) {
	task := "working on task"
	cases := []struct {
		name     string
		snapshot types.PaneStatusSnapshot
		want     string
	}{
		{name: "working task", snapshot: types.PaneStatusSnapshot{State: "working", Task: task}, want: task},
		{name: "working task truncates", snapshot: types.PaneStatusSnapshot{State: "working", Task: strings.Repeat("x", herdr.CustomStatusMax+5)}, want: strings.Repeat("x", herdr.CustomStatusMax-3) + "..."},
		{name: "done cost", snapshot: types.PaneStatusSnapshot{State: "done", Cost: 1.5}, want: "$1.50"},
		{name: "idle cost", snapshot: types.PaneStatusSnapshot{State: "idle", Cost: 2}, want: "$2.00"},
		{name: "no status", snapshot: types.PaneStatusSnapshot{State: "blocked", Cost: 3}, want: ""},
		{name: "no task", snapshot: types.PaneStatusSnapshot{State: "working"}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := herdr.CurrentCustomStatus(tc.snapshot); got != tc.want {
				t.Fatalf("currentCustomStatus() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindHerdrPane(t *testing.T) {
	panes := []herdr.HerdrPane{{PaneID: "pane-1"}, {PaneID: "pane-2"}}
	if got := herdr.FindHerdrPane(panes, "pane-2"); got == nil || got.PaneID != "pane-2" {
		t.Fatalf("findHerdrPane() = %v, want pane-2", got)
	}
	if got := herdr.FindHerdrPane(panes, "missing"); got != nil {
		t.Fatalf("findHerdrPane() = %v, want nil", got)
	}
}
