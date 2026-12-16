package verbs_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type spaceParityRequest struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type spaceParityResult struct {
	Output string               `json:"output"`
	Error  *string              `json:"error"`
	Sent   []spaceParityRequest `json:"sent"`
}

func TestCmdSpaceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/space.ts") {
		t.Run(call.Fn+parity.Arg[string](t, call, 0), func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "spaces" {
					return clienttest.Reply{Refused: true}
				}
				switch scenario {
				case "rows":
					return clienttest.Reply{Result: `{"spaces":[{"id":"s1","name":"alpha","home":null},{"id":"s2","name":"beta","home":"home-b"}]}`}
				case "empty":
					return clienttest.Reply{Result: `{"spaces":[]}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			err := verbs.RunSpace(t.Context(), services, nil)
			commands.Stdout = previous
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			sent := make([]spaceParityRequest, 0, len(fake.Sent()))
			for _, line := range fake.Sent() {
				var request spaceParityRequest
				if decodeErr := json.Unmarshal([]byte(line), &request); decodeErr != nil {
					t.Fatal(decodeErr)
				}
				sent = append(sent, request)
			}
			parity.Same(t, call, spaceParityResult{Output: output.String(), Error: message, Sent: sent})
		})
	}
}
