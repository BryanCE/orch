package policy

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestAvailableMemoryMbPositive(t *testing.T) {
	if AvailableMemoryMb() <= 0 {
		t.Fatalf("AvailableMemoryMb() = %d, want positive", AvailableMemoryMb())
	}
}

// swapEntrypoint returns recorded with the TypeScript entrypoint path replaced by the Go one. Both paths
// are escaped as JSON string contents first, so a Windows path's backslashes match the recorded text.
func swapEntrypoint(t *testing.T, recorded json.RawMessage, from, to string) json.RawMessage {
	t.Helper()
	fromJSON, err := json.Marshal(from)
	if err != nil {
		t.Fatal(err)
	}
	toJSON, err := json.Marshal(to)
	if err != nil {
		t.Fatal(err)
	}
	escapedFrom := string(fromJSON[1 : len(fromJSON)-1])
	escapedTo := string(toJSON[1 : len(toJSON)-1])
	return json.RawMessage(strings.Replace(string(recorded), escapedFrom, escapedTo, 1))
}

func TestW11PolicyParity(t *testing.T) {
	// The Go source tree holds no orch package, so name the TypeScript package the recorded calls ran in.
	_, here, _, _ := runtime.Caller(0)
	orchRoot := filepath.Join(filepath.Dir(here), "..", "..", "..", "orch")
	// The TypeScript side runs its own dist/bin/orch.js, and the Go side runs a sibling named orch. The two
	// installs name different files for the CLI, so the recorded TypeScript path is replaced with the Go one.
	tsEntrypoint := filepath.Join(orchRoot, "dist", "bin", "orch.js")
	goEntrypoint := filepath.Join(t.TempDir(), string(util.BinaryOrch))
	restore := util.RunAs(goEntrypoint)
	t.Cleanup(restore)
	// The command gate's cases hold this machine's paths, so that script is run here; the rest are read.
	recorded := [][]parity.Call{parity.LiveCalls(t, "scripts/parity/policy/command-gate.ts")}
	for _, script := range []string{"scripts/parity/policy/memory.ts", "scripts/parity/policy/read-only.ts", "scripts/parity/policy/tool-gate-text.ts"} {
		recorded = append(recorded, parity.Calls(t, script))
	}
	for _, calls := range recorded {
		for _, call := range calls {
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
				parity.Same(t, call, CommandWords.MatchString(parity.Arg[string](t, call, 0)))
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
				call.Result = swapEntrypoint(t, call.Result, tsEntrypoint, goEntrypoint)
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
				parity.Same(t, call, ReadOnlyRefusal(parity.Arg[ReadOnlyGateData](t, call, 0), parity.ArgText(t, call, 1), parity.Arg[json.RawMessage](t, call, 2)))
			case "noRuling":
				parity.Same(t, call, NoRuling)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		}
	}
}
