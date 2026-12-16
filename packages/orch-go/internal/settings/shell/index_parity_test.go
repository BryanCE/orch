package shell_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// scriptedRun is a scripted terminal typing keys, and layers over text: what one whole-screen case runs on.
func scriptedRun(t *testing.T, call parity.Call) (shell.SettingsLayers, *scriptedTerminal) {
	t.Helper()
	keys := parity.Arg[[]string](t, call, 1)
	typed := make([]shell.Key, len(keys))
	for i, key := range keys {
		typed[i] = scriptKey(key)
	}
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return layersOver(reg, parity.Arg[string](t, call, 0)), scripted(typed...)
}

// errorText is err's message, or nil for none: how a case records an error.
func errorText(err error) *string {
	if err == nil {
		return nil
	}
	text := err.Error()
	return &text
}

func TestRunSettingsEditorParity(t *testing.T) {
	offers := func(context.Context, []types.AdapterId) ([]composition.HarnessOffer, error) { return nil, nil }
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/index.ts") {
		t.Run(fmt.Sprint(call.Args), func(t *testing.T) {
			layers, terminal := scriptedRun(t, call)
			err := shell.RunSettingsEditor(t.Context(), layers, shell.GlobalSaveMode{}, offers, terminal)
			text, textErr := layers.Global.Text()
			if textErr != nil {
				t.Fatal(textErr)
			}
			parity.Same(t, call, map[string]any{"error": errorText(err), "text": text, "keysLeft": len(terminal.keys)})
		})
	}
}
