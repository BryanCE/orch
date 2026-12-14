package shell

import (
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRepairSettingsFileParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/repair-screen.ts") {
		t.Run(fmt.Sprint(call.Args), func(t *testing.T) {
			layers, terminal := scriptedRun(t, call)
			repaired, err := RepairSettingsFile(t.Context(), layers, terminal)
			var returned *bool
			if err == nil {
				returned = &repaired
			}
			parity.Same(t, call, map[string]any{"returned": returned, "error": errorText(err), "text": layers.Global.Text(), "keysLeft": len(terminal.keys)})
		})
	}
}
