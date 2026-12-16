package worktrees_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorktrunkWorktreesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/worktrees/worktrunk.ts") {
		config := parity.Arg[types.WorktreeConfig](t, call, 0)
		override := parity.Arg[*string](t, call, 1)
		reply := parity.Arg[string](t, call, 2)
		ran := []ranCommand{}
		provider := worktrees.WorktrunkWorktrees(envWith(override), config, fakeExec(reply, &ran))
		value, err := worktrunkCase(t, call, provider)
		if err != nil {
			parity.SameError(t, call, err)
			continue
		}
		parity.Same(t, call, providerRun{Value: value, Commands: ran})
	}
}

// worktrunkCase runs the method a parity case names and returns what it returned.
func worktrunkCase(t *testing.T, call parity.Call, provider types.WorktreeProvider) (any, error) {
	t.Helper()
	switch call.Fn {
	case "worktrunkWorktrees.unavailable":
		return provider.Unavailable(), nil
	case "worktrunkWorktrees.create":
		return provider.Create(parity.Arg[types.WorktreeCreateRequest](t, call, 3))
	case "worktrunkWorktrees.provision":
		return nil, provider.Provision(parity.Arg[types.WorktreeProvisionRequest](t, call, 3))
	case "worktrunkWorktrees.land":
		return provider.Land(parity.Arg[types.WorktreeLandRequest](t, call, 3))
	case "worktrunkWorktrees.remove":
		return nil, provider.Remove(parity.Arg[types.WorktreeRemoveRequest](t, call, 3))
	}
	t.Fatalf("unknown function %q", call.Fn)
	return nil, nil
}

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
