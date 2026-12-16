//go:build linux || darwin

package tui_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestTerminalCallsRefuseAPlainFile(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "plain"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Errorf("close plain file: %v", err)
		}
	}()
	if restore, err := tui.SetRawMode(file); err == nil || restore != nil {
		t.Fatalf("SetRawMode on a plain file = %v", err)
	}
	if _, _, err := tui.TerminalSize(file); err == nil {
		t.Fatal("TerminalSize on a plain file did not fail")
	}
}

func TestOnResizeRunsOnSIGWINCH(t *testing.T) {
	resized := make(chan struct{}, 1)
	stop := tui.OnResize(func() {
		select {
		case resized <- struct{}{}:
		default:
		}
	})
	defer stop()
	if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	select {
	case <-resized:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never ran on SIGWINCH")
	}
	stop()
	stop()
}
