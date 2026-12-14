package adapters

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stubSibling points siblingBinary at a fixed install directory until the test ends.
func stubSibling(t *testing.T) {
	t.Helper()
	previous := siblingBinary
	t.Cleanup(func() { siblingBinary = previous })
	siblingBinary = func(want util.Binary) (string, error) {
		return filepath.Join("/opt/orch/bin", string(want)), nil
	}
}

func TestClaudeHooksParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/claude-hooks.ts") {
		switch recorded.Fn {
		case "claudeHooksSettingsPath":
			parity.Same(t, recorded, ClaudeHooksSettingsPath(parity.Arg[types.OrchDir](t, recorded, 0)))
		case "claudeHookEvents":
			parity.Same(t, recorded, ClaudeHookEvents)
		case "claudeHookMatchers":
			parity.Same(t, recorded, ClaudeHookMatchers)
		// The TypeScript install runs a script under a JavaScript runtime; the Go install runs its own binary. The Go command line has its own tests below.
		case "claudeHookShimPath", "claudeHookCommand":
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func TestClaudeHookCommandRunsTheGoBinaryWithTheEvent(t *testing.T) {
	stubSibling(t)
	got, err := ClaudeHookCommand("Stop")
	if err != nil {
		t.Fatal(err)
	}
	want := util.ShellLine([]string{"/opt/orch/bin/orch-claude-hook", "Stop"})
	if got != want {
		t.Fatalf("ClaudeHookCommand = %q, want %q", got, want)
	}
}

func TestClaudeHookShimPathIsTheGoBinary(t *testing.T) {
	stubSibling(t)
	got, err := ClaudeHookShimPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/opt/orch/bin/orch-claude-hook" {
		t.Fatalf("ClaudeHookShimPath = %q", got)
	}
}

func TestClaudeHookCommandReturnsSiblingError(t *testing.T) {
	previous := siblingBinary
	t.Cleanup(func() { siblingBinary = previous })
	siblingBinary = func(util.Binary) (string, error) {
		return "", errors.New("not an orch binary")
	}
	if _, err := ClaudeHookCommand("Stop"); err == nil {
		t.Fatal("ClaudeHookCommand returned no error when the hook binary is not found")
	}
}
