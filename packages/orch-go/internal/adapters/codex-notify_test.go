package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestCodexNotifyParity(t *testing.T) {
	for _, recorded := range parity.LiveCalls(t, "scripts/parity/adapters/codex-notify.ts") {
		switch recorded.Fn {
		case "editCodexNotifyConfig":
			parity.Same(t, recorded, adapters.EditCodexNotifyConfig(parity.Arg[string](t, recorded, 0), parity.Arg[[]string](t, recorded, 1)))
		// The TypeScript install runs a script under a JavaScript runtime; the Go install runs its own binary. The Go command line has its own tests below.
		case "codexNotifyShimPath", "codexNotifyArgv":
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func TestCodexNotifyArgvIsTheGoBinary(t *testing.T) {
	dir := stubSibling(t)
	got, err := adapters.CodexNotifyArgv()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "orch-codex-notify")}
	if !slices.Equal(got, want) {
		t.Fatalf("CodexNotifyArgv = %q, want %q", got, want)
	}
}

func TestCodexNotifyArgvReturnsSiblingError(t *testing.T) {
	restore := util.RunAs(filepath.Join(t.TempDir(), "python3"))
	t.Cleanup(restore)
	if _, err := adapters.CodexNotifyArgv(); err == nil {
		t.Fatal("CodexNotifyArgv returned no error when the notify binary is not found")
	}
}
