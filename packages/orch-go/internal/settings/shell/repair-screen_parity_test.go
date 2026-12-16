package shell_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRepairSettingsFileParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/repair-screen.ts") {
		t.Run(fmt.Sprint(call.Args), func(t *testing.T) {
			layers, terminal := scriptedRun(t, call)
			repaired, err := shell.XRepairSettingsFile(t.Context(), layers, terminal)
			var returned *bool
			if err == nil {
				returned = &repaired
			}
			text, textErr := layers.Global.Text()
			if textErr != nil {
				t.Fatal(textErr)
			}
			parity.Same(t, call, map[string]any{"returned": returned, "error": errorText(err), "text": text, "keysLeft": len(terminal.keys)})
		})
	}
}
