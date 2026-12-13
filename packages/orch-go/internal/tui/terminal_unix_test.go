//go:build linux || darwin

package tui

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestTerminalCallsRefuseAPlainFile(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "plain"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if restore, err := SetRawMode(file); err == nil || restore != nil {
		t.Fatalf("SetRawMode on a plain file = %v", err)
	}
	if _, _, err := TerminalSize(file); err == nil {
		t.Fatal("TerminalSize on a plain file did not fail")
	}
}

func TestOnResizeRunsOnSIGWINCH(t *testing.T) {
	resized := make(chan struct{}, 1)
	stop := OnResize(func() {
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
