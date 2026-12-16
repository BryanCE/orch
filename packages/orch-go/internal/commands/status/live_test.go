package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestClockTimeAndHeader(t *testing.T) {
	date := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	if got := status.ClockTime(date); got != "03:04:05" {
		t.Errorf("clockTime = %q", got)
	}
	want := " orch status - live  -  2 agents  -  updated 03:04:05  -  q to quit"
	if got := status.LiveHeader(2, date); got != want {
		t.Errorf("liveHeader = %q", got)
	}
}

func TestRenderLiveStatus(t *testing.T) {
	date := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	fleet := orchd.FleetStatus{Rows: []orchd.StatusRow{}}
	plain := status.RenderLiveStatus(fleet, status.StatusTableOptions{}, date, nil)
	if !strings.HasPrefix(plain, tui.ClearScreen+tui.Dim(status.LiveHeader(0, date))+"\n") {
		t.Errorf("frame = %q", plain)
	}
	message := "daemon unreachable - retrying on next event"
	failed := status.RenderLiveStatus(fleet, status.StatusTableOptions{}, date, &message)
	if !strings.Contains(failed, "\n"+message+"\n") {
		t.Errorf("frame lacks the error line: %q", failed)
	}
}

func waitForState(t *testing.T, controller *status.RefreshController, want status.RefreshState) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for controller.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("state = %q; want %q", controller.State(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRefreshControllerCollapsesABurst(t *testing.T) {
	var reads atomic.Int32
	release := make(chan struct{})
	var once sync.Once
	controller := status.CreateRefreshController(func() {
		reads.Add(1)
		if reads.Load() == 1 {
			<-release
		}
	})
	if controller.State() != status.RefreshStateIdle {
		t.Fatalf("start state = %q", controller.State())
	}
	controller.Trigger()
	waitForState(t, controller, status.RefreshStateRunning)
	controller.Trigger()
	controller.Trigger()
	if controller.State() != status.RefreshStateRunningWithPending {
		t.Fatalf("burst state = %q", controller.State())
	}
	once.Do(func() { close(release) })
	waitForState(t, controller, status.RefreshStateIdle)
	if reads.Load() != 2 {
		t.Errorf("reads = %d; want 2", reads.Load())
	}
}

func TestRefreshControllerStop(t *testing.T) {
	var reads atomic.Int32
	controller := status.CreateRefreshController(func() { reads.Add(1) })
	controller.Stop()
	controller.Trigger()
	time.Sleep(10 * time.Millisecond)
	if reads.Load() != 0 || controller.State() != status.RefreshStateIdle {
		t.Errorf("a stopped controller read %d times in state %q", reads.Load(), controller.State())
	}
}

func TestRefreshStateValid(t *testing.T) {
	if !status.RefreshStateIdle.Valid() || status.RefreshState("nope").Valid() {
		t.Error("Valid does not tell declared states from junk")
	}
}
