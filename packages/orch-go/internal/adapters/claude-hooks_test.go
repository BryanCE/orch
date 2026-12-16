package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stubSibling makes the running executable an orch binary in a temp dir until the test ends, and returns
// that dir, so a test computes the expected sibling path from it.
func stubSibling(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	restore := util.RunAs(filepath.Join(dir, string(util.BinaryOrch)))
	t.Cleanup(restore)
	return dir
}

func TestClaudeHooksParity(t *testing.T) {
	for _, recorded := range parity.LiveCalls(t, "scripts/parity/adapters/claude-hooks.ts") {
		switch recorded.Fn {
		case "claudeHooksSettingsPath":
			parity.Same(t, recorded, adapters.ClaudeHooksSettingsPath(parity.Arg[types.OrchDir](t, recorded, 0)))
		case "claudeHookEvents":
			events := []string{}
			if err := adapters.XeachClaudeHookEvent(func(event string) error { events = append(events, event); return nil }); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, recorded, events)
		case "claudeHookMatchers":
			matchers := map[string]string{}
			if err := adapters.XeachClaudeHookEvent(func(event string) error {
				if matcher, ok := adapters.XclaudeHookMatcher(event); ok {
					matchers[event] = matcher
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, recorded, matchers)
		// The TypeScript install runs a script under a JavaScript runtime; the Go install runs its own binary. The Go command line has its own tests below.
		case "claudeHookShimPath", "claudeHookCommand":
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func TestClaudeHookCommandRunsTheGoBinaryWithTheEvent(t *testing.T) {
	dir := stubSibling(t)
	got, err := adapters.ClaudeHookCommand("Stop")
	if err != nil {
		t.Fatal(err)
	}
	want := util.ShellLine([]string{filepath.Join(dir, "orch-claude-hook"), "Stop"})
	if got != want {
		t.Fatalf("ClaudeHookCommand = %q, want %q", got, want)
	}
}

func TestClaudeHookCommandReturnsSiblingError(t *testing.T) {
	restore := util.RunAs(filepath.Join(t.TempDir(), "python3"))
	t.Cleanup(restore)
	if _, err := adapters.ClaudeHookCommand("Stop"); err == nil {
		t.Fatal("ClaudeHookCommand returned no error when the hook binary is not found")
	}
}
