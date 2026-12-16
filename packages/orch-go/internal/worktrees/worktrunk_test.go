package worktrees_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// worktrunkCase runs the method a parity case names and returns what it returned.

// writeFakeWt writes a `wt` into dir under each name the host looks up: `wt` on Unix, and `wt` with a
// PATHEXT suffix on Windows. The fake only has to be found, never run.
func writeFakeWt(t *testing.T, dir string) {
	t.Helper()
	for _, name := range []string{"wt", "wt.EXE"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// TestWorktrunkSkipsWindowsTerminal checks that a `wt` found in WindowsApps is not worktrunk, and that a
// `wt` found anywhere else is.
func TestWorktrunkSkipsWindowsTerminal(t *testing.T) {
	root := t.TempDir()
	windowsApps := filepath.Join(root, "WindowsApps")
	tools := filepath.Join(root, "tools")
	for _, dir := range []string{windowsApps, tools} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFakeWt(t, dir)
	}
	config := types.WorktreeConfig{Provider: orchd.Worktrunk, Directory: ".orch-worktrees", WorktrunkCommands: []string{"wt"}, TimeoutMs: 1000}
	onPath := func(dir string) func(string) string {
		return func(key string) string {
			if key == "PATH" {
				return dir
			}
			return ""
		}
	}
	ran := []ranCommand{}
	if got := worktrees.WorktrunkWorktrees(onPath(windowsApps), config, fakeExec("", &ran)).Unavailable(); got == nil {
		t.Fatal("wt in WindowsApps counted as worktrunk")
	}
	if got := worktrees.WorktrunkWorktrees(onPath(tools), config, fakeExec("", &ran)).Unavailable(); got != nil {
		t.Fatalf("wt in tools did not count as worktrunk: %s", *got)
	}
}
