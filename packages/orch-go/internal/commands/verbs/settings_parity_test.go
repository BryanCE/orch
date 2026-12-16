package verbs_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsEditorModeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/settings.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsEditorMode":
				args := parity.Arg[[]string](t, call, 0)
				isTTY := parity.Arg[bool](t, call, 1)
				mode, ok := verbs.SettingsEditorMode(args, isTTY)
				if !ok {
					parity.Same(t, call, json.RawMessage("null"))
					return
				}
				parity.Same(t, call, string(mode))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
