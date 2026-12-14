package policy

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAvailableMemoryMbPositive(t *testing.T) {
	if AvailableMemoryMb() <= 0 {
		t.Fatalf("AvailableMemoryMb() = %d, want positive", AvailableMemoryMb())
	}
}

func TestW11PolicyParity(t *testing.T) {
	// The Go source tree holds no orch package, so name the TypeScript package the recorded calls ran in.
	_, here, _, _ := runtime.Caller(0)
	orchRoot := filepath.Join(filepath.Dir(here), "..", "..", "..", "orch")
	// The TypeScript side still runs its own orch.js, so the seam names that same path to keep the recorded output equal.
	previous := orchEntrypoint
	orchEntrypoint = func() (string, error) { return filepath.Join(orchRoot, "dist", "bin", "orch.js"), nil }
	defer func() { orchEntrypoint = previous }()
	for _, script := range []string{"scripts/parity/policy/memory.ts", "scripts/parity/policy/command-gate.ts", "scripts/parity/policy/read-only.ts", "scripts/parity/policy/tool-gate-text.ts"} {
		for _, call := range parity.Calls(t, script) {
			switch call.Fn {
			case "heldLocksEnv":
				parity.Same(t, call, HeldLocksEnv)
			case "commandPatternMessage":
				parity.Same(t, call, CommandPatternMessage)
			case "memoryRefusal":
				parity.Same(t, call, MemoryRefusal(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[int64](t, call, 1)))
			case "formatMemoryLine":
				parity.Same(t, call, FormatMemoryLine(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[int64](t, call, 1)))
			case "wholeCommandMatch":
				parity.Same(t, call, WholeCommandMatch(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1)))
			case "isCommandPattern":
				parity.Same(t, call, IsCommandPattern(parity.Arg[string](t, call, 0)))
			case "matchedPatterns":
				parity.Same(t, call, MatchedPatterns(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1)))
			case "gatedPatterns":
				parity.Same(t, call, GatedPatterns(parity.Arg[types.OrchSettings](t, call, 0)))
			case "heldPatterns":
				var env map[string]string
				if err := json.Unmarshal(call.Args[0], &env); err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, HeldPatterns(env))
			case "lockedCommandLine":
				got, err := LockedCommandLine(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1))
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			case "OUT_DIR_ENV":
				parity.Same(t, call, OutDirEnv)
			case "readOnlyEnv":
				parity.Same(t, call, ReadOnlyEnv(parity.Arg[ReadOnly](t, call, 0)))
			case "readOnlyTools":
				parity.Same(t, call, ReadOnlyTools(parity.Arg[types.ToolVocabulary](t, call, 0), parity.Arg[ReadOnly](t, call, 1)))
			case "readOnlyGate":
				parity.Same(t, call, ReadOnlyGate(parity.Arg[map[string]string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[types.ToolVocabulary](t, call, 2)))
			case "readOnlyRefusal":
				parity.Same(t, call, ReadOnlyRefusal(parity.Arg[ReadOnlyGateData](t, call, 0), parity.Arg[any](t, call, 1), parity.Arg[any](t, call, 2)))
			case "noRuling":
				parity.Same(t, call, NoRuling)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		}
	}
}
