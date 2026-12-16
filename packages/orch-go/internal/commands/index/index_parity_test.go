package index_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestCommandsIndexParity reads the help docs from the packages/orch tree, the same files the TypeScript case reads.
func TestCommandsIndexParity(t *testing.T) {
	files := os.DirFS("../../../../orch")
	for _, call := range parity.Calls(t, "scripts/parity/commands/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "helpTopic":
				word := parity.Arg[string](t, call, 0)
				parity.Same(t, call, topicOf(t, files, word))
			case "needsFirstRunSetup":
				cmd := parity.Arg[*string](t, call, 1)
				got, err := index.NeedsFirstRunSetup(nil, cmd, false)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
