package commands_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type leaseParityRequest struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type leaseParityResult struct {
	Output string               `json:"output"`
	Error  *string              `json:"error"`
	Sent   []leaseParityRequest `json:"sent"`
}

func TestCmdAdoptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lease.ts") {
		t.Run(call.Fn+parity.Arg[string](t, call, 0), func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "orphans" {
					return clienttest.Reply{Refused: true}
				}
				switch scenario {
				case "rows":
					return clienttest.Reply{Result: `{"agents":[{"id":"a1","name":"alpha"},{"id":"a2","name":"beta"}]}`}
				case "empty":
					return clienttest.Reply{Result: `{"agents":[]}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			output := captureStdout(t)
			err := commands.CmdAdopt(t.Context(), services, nil)
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			sent := make([]leaseParityRequest, 0, len(fake.Sent()))
			for _, line := range fake.Sent() {
				var request leaseParityRequest
				if decodeErr := json.Unmarshal([]byte(line), &request); decodeErr != nil {
					t.Fatal(decodeErr)
				}
				sent = append(sent, request)
			}
			parity.Same(t, call, leaseParityResult{Output: output.String(), Error: message, Sent: sent})
		})
	}
}
