package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEditorParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/editor.ts") {
		switch call.Fn {
		case "createEditorState":
			parity.Same(t, call, settings.CreateEditorState(parity.Arg[[]types.EditorSetting](t, call, 0)))
		case "editorReducer":
			parity.Same(t, call, settings.EditorReducer(parity.Arg[types.EditorState](t, call, 0), parity.Arg[types.EditorAction](t, call, 1)))
		default:
			t.Fatalf("unhandled parity function %q", call.Fn)
		}
	}
}
