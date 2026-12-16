package settings

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestViewParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/view.ts") {
		switch call.Fn {
		case "stripAnsi":
			parity.Same(t, call, StripAnsi(parity.Arg[string](t, call, 0)))
		case "visibleEntryIndices":
			parity.Same(t, call, VisibleEntryIndices(parity.Arg[[]ViewEntry](t, call, 0), parity.Arg[string](t, call, 1)))
		case "windowBounds":
			a, b := WindowBounds(parity.Arg[int](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2))
			parity.Same(t, call, struct {
				Start int `json:"start"`
				End   int `json:"end"`
			}{Start: a, End: b})
		case "selectOverlay":
			parity.Same(t, call, SelectOverlay(parity.Arg[[]string](t, call, 0), parity.Arg[int](t, call, 1), nil))
		case "multiOverlay":
			parity.Same(t, call, MultiOverlay(parity.Arg[[]string](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[[]string](t, call, 2), nil))
		case "inputCursor":
			parity.Same(t, call, InputCursor(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1)))
		case "inputOverlay":
			// An undefined error is left out of the recorded arguments, so the example moves up one.
			var failure, example orchd.Optional[string]
			if len(call.Args) == 4 {
				failure = parity.Arg[orchd.Optional[string]](t, call, 2)
				example = parity.Arg[orchd.Optional[string]](t, call, 3)
			} else {
				example = parity.Arg[orchd.Optional[string]](t, call, 2)
			}
			parity.Same(t, call, InputOverlay(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), failure, example))
		case "repairActionLabel":
			defect := parity.Arg[ViewDefect](t, call, 0)
			choice := parity.Arg[types.RepairChoice](t, call, 1)
			parity.Same(t, call, RepairActionLabel(defect, choice))
		case "repairFrame":
			parity.Same(t, call, RepairFrame(parity.Arg[RepairScreen](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2)))
		case "settingsFrame":
			screen := parity.Arg[SettingsScreen](t, call, 0)
			// A spec's write function does not survive JSON, so the recorded entries lose it. The
			// fixture's entries are writable, which is what the TypeScript frame drew.
			for i := range screen.Entries {
				screen.Entries[i].Spec.Write = true
			}
			// An undefined overlay is left out of the recorded arguments, so the hint moves up one.
			var overlay []string
			hintIndex := 3
			if len(call.Args) == 5 {
				overlay = parity.Arg[[]string](t, call, 3)
				hintIndex = 4
			}
			parity.Same(t, call, SettingsFrame(screen, parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2), overlay, parity.Arg[string](t, call, hintIndex)))
		default:
			t.Fatalf("unhandled parity function %q", call.Fn)
		}
	}
}
