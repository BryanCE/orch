package policy_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestAvailableMemoryMbPositive(t *testing.T) {
	if policy.AvailableMemoryMb() <= 0 {
		t.Fatalf("AvailableMemoryMb() = %d, want positive", policy.AvailableMemoryMb())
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
	answers := w11Answers()
	for _, calls := range recorded {
		for _, call := range calls {
			answer, known := answers[call.Fn]
			if !known {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			if call.Fn == "lockedCommandLine" {
				call.Result = swapEntrypoint(t, call.Result, tsEntrypoint, goEntrypoint)
			}
			parity.Same(t, call, answer(t, call))
		}
	}
}

// w11Answers maps each TypeScript function the parity scripts call to the Go answer for one call.
func w11Answers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"heldLocksEnv":          func(t *testing.T, call parity.Call) any { return policy.HeldLocksEnv },
		"commandPatternMessage": func(t *testing.T, call parity.Call) any { return policy.CommandPatternMessage },
		"memoryRefusal": func(t *testing.T, call parity.Call) any {
			return policy.MemoryRefusal(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[int64](t, call, 1))
		},
		"formatMemoryLine": func(t *testing.T, call parity.Call) any {
			return policy.FormatMemoryLine(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[int64](t, call, 1))
		},
		"wholeCommandMatch": func(t *testing.T, call parity.Call) any {
			return policy.WholeCommandMatch(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1))
		},
		"isCommandPattern": func(t *testing.T, call parity.Call) any {
			return policy.CommandWords.MatchString(parity.Arg[string](t, call, 0))
		},
		"matchedPatterns": func(t *testing.T, call parity.Call) any {
			return policy.MatchedPatterns(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1))
		},
		"gatedPatterns": func(t *testing.T, call parity.Call) any {
			return policy.GatedPatterns(parity.Arg[types.OrchSettings](t, call, 0))
		},
		"OUT_DIR_ENV": func(t *testing.T, call parity.Call) any { return policy.OutDirEnv },
		"readOnlyEnv": func(t *testing.T, call parity.Call) any {
			return policy.ReadOnlyEnv(parity.Arg[policy.ReadOnly](t, call, 0))
		},
		"readOnlyTools": func(t *testing.T, call parity.Call) any {
			return policy.ReadOnlyTools(parity.Arg[types.ToolVocabulary](t, call, 0), parity.Arg[policy.ReadOnly](t, call, 1))
		},
		"readOnlyGate": func(t *testing.T, call parity.Call) any {
			return policy.ReadOnlyGate(parity.Arg[map[string]string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[types.ToolVocabulary](t, call, 2))
		},
		"readOnlyRefusal": func(t *testing.T, call parity.Call) any {
			return policy.ReadOnlyRefusal(parity.Arg[policy.ReadOnlyGateData](t, call, 0), parity.ArgText(t, call, 1), parity.Arg[json.RawMessage](t, call, 2))
		},
		"noRuling": func(t *testing.T, call parity.Call) any { return policy.NoRuling },
		"heldPatterns": func(t *testing.T, call parity.Call) any {
			return policy.HeldPatterns(parity.Arg[map[string]string](t, call, 0))
		},
		"lockedCommandLine": func(t *testing.T, call parity.Call) any {
			got, err := policy.LockedCommandLine(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1))
			if err != nil {
				t.Fatal(err)
			}
			return got
		},
	}
}
