package settings

import (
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
			var a struct {
				Key     string
				Input   string
				Error   *string
				Example *string
			}
			a = struct {
				Key     string
				Input   string
				Error   *string
				Example *string
			}{Key: parity.Arg[string](t, call, 0), Input: parity.Arg[string](t, call, 1), Error: parity.Arg[*string](t, call, 2), Example: parity.Arg[*string](t, call, 3)}
			parity.Same(t, call, InputOverlay(a.Key, a.Input, a.Error, a.Example))
		case "repairActionLabel":
			defect := parity.Arg[ViewDefect](t, call, 0)
			choice := parity.Arg[types.RepairChoice](t, call, 1)
			parity.Same(t, call, RepairActionLabel(defect, choice))
		case "repairFrame":
			parity.Same(t, call, RepairFrame(parity.Arg[RepairScreen](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2)))
		case "settingsFrame":
			var screen SettingsScreen = parity.Arg[SettingsScreen](t, call, 0)
			overlay := parity.Arg[[]string](t, call, 3)
			parity.Same(t, call, SettingsFrame(screen, parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2), overlay, parity.Arg[string](t, call, 4)))
		default:
			t.Fatalf("unhandled parity function %q", call.Fn)
		}
	}
}
