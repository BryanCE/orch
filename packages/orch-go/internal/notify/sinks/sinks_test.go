package sinks_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
)

func TestFirstDesktopTier(t *testing.T) {
	none := t.TempDir()
	getenv := func(dir string) func(string) string {
		return func(name string) string {
			if name == "PATH" {
				return dir
			}
			return ""
		}
	}
	exists := func(string) bool { return false }
	if tier := sinks.FirstDesktopTier(getenv(none), exists, nil); tier != nil {
		t.Fatalf("FirstDesktopTier with nothing on PATH = %q", tier.Name)
	}
	if runtime.GOOS == "windows" {
		return
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "notify-send"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tier := sinks.FirstDesktopTier(getenv(bin), exists, nil)
	if tier == nil || tier.Name != "notify-send" {
		t.Fatalf("FirstDesktopTier with notify-send on PATH = %#v", tier)
	}
}
