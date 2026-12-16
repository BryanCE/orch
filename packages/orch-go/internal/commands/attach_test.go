package commands_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAttachPureFunctions(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/attach.ts") {
		switch call.Fn {
		case "screenOutput":
			chunk := parity.Arg[json.RawMessage](t, call, 0)
			var value orchd.ScreenChunk
			if err := json.Unmarshal(chunk, &value); err != nil {
				t.Fatalf("screenOutput argument: %v", err)
			}
			parity.Same(t, call, commands.ScreenOutput(value))
		case "attachTitle":
			parity.Same(t, call, commands.AttachTitle(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
