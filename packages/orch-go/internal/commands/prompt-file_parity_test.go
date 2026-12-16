package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPromptFileParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/prompt-file.ts") {
		source := parity.Arg[string](t, call, 0)
		switch call.Fn {
		case "contextReference":
			reference, err := commands.ContextReference(source)
			parity.SameResult(t, call, reference, err)
		case "readPromptFile":
			task, err := commands.ReadPromptFile(source)
			parity.SameResult(t, call, task, err)
		default:
			t.Fatalf("unknown function %s", call.Fn)
		}
	}
}
