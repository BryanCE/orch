package shell_test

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
				parity.Same(t, call, tui.SubmittedText(userInput, answerArg(t, call)))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

// answerArg reads the answer argument: a string is the answer, and anything else is no answer.
func answerArg(t *testing.T, call parity.Call) *string {
	if string(call.Args[1]) == "3" {
		return nil
	}
	var answer *string
	if err := json.Unmarshal(call.Args[1], &answer); err != nil {
		t.Fatalf("answer: %v", err)
	}
	return answer
}
