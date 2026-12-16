package settings

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestViewParity(t *testing.T) {
	answers := viewAnswers()
	for _, call := range parity.Calls(t, "scripts/parity/settings/view.ts") {
		answer, known := answers[call.Fn]
		if !known {
			t.Fatalf("unhandled parity function %q", call.Fn)
		}
		parity.Same(t, call, answer(t, call))
	}
}

// viewAnswers maps each TypeScript function the parity script calls to the Go answer for one call.
func viewAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"stripAnsi": func(t *testing.T, call parity.Call) any { return StripAnsi(parity.Arg[string](t, call, 0)) },
		"visibleEntryIndices": func(t *testing.T, call parity.Call) any {
			return VisibleEntryIndices(parity.Arg[[]ViewEntry](t, call, 0), parity.Arg[string](t, call, 1))
		},
		"windowBounds": func(t *testing.T, call parity.Call) any {
			a, b := WindowBounds(parity.Arg[int](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2))
			return struct {
				Start int `json:"start"`
				End   int `json:"end"`
			}{Start: a, End: b}
		},
		"selectOverlay": func(t *testing.T, call parity.Call) any {
			return SelectOverlay(parity.Arg[[]string](t, call, 0), parity.Arg[int](t, call, 1), nil)
		},
		"multiOverlay": func(t *testing.T, call parity.Call) any {
			return MultiOverlay(parity.Arg[[]string](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[[]string](t, call, 2), nil)
		},
		"inputCursor": func(t *testing.T, call parity.Call) any {
			return InputCursor(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1))
		},
		"inputOverlay": func(t *testing.T, call parity.Call) any {
			// An undefined error is left out of the recorded arguments, so the example moves up one.
			var failure, example orchd.Optional[string]
			if len(call.Args) == 4 {
				failure = parity.Arg[orchd.Optional[string]](t, call, 2)
				example = parity.Arg[orchd.Optional[string]](t, call, 3)
			} else {
				example = parity.Arg[orchd.Optional[string]](t, call, 2)
			}
			return InputOverlay(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), failure, example)
		},
		"repairActionLabel": func(t *testing.T, call parity.Call) any {
			defect := parity.Arg[ViewDefect](t, call, 0)
			choice := parity.Arg[types.RepairChoice](t, call, 1)
			return RepairActionLabel(defect, choice)
		},
		"repairFrame": func(t *testing.T, call parity.Call) any {
			return RepairFrame(parity.Arg[RepairScreen](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2))
		},
		"settingsFrame": func(t *testing.T, call parity.Call) any {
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
			return SettingsFrame(screen, parity.Arg[int](t, call, 1), parity.Arg[int](t, call, 2), overlay, parity.Arg[string](t, call, hintIndex))
		},
	}
}
