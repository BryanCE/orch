package shell

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestAskParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/ask.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "SubmittedText":
				userInput := parity.Arg[string](t, call, 0)
				var answer string
				switch string(call.Args[1]) {
				case "null":
					parity.Same(t, call, tui.SubmittedText(userInput, nil))
					return
				case "3":
					parity.Same(t, call, tui.SubmittedText(userInput, 3))
					return
				default:
					if err := json.Unmarshal(call.Args[1], &answer); err != nil {
						t.Fatalf("answer: %v", err)
					}
				}
				parity.Same(t, call, tui.SubmittedText(userInput, answer))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
