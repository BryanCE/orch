package commands

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCurrentSigningParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/signer.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 0)
			signing := json.RawMessage(`null`)
			if scenario == "rows" {
				signing = json.RawMessage(`{"kind":"garm","keyName":"key-a"}`)
			}
			answer := `{"signing":` + string(signing) + `}`
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "daemon-status":
					return clienttest.Reply{Result: `{"codeHash":"hash","held":0,"pid":1,"socket":"socket","startedAt":"started","uptimeSec":0,"subsystems":{"livenessTick":"running","settingsWatch":"running","workLoop":"running"}}`}
				case "grant-signer":
					if scenario == "refuse" {
						return clienttest.Reply{Refused: true}
					}
					return clienttest.Reply{Result: answer}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var resultValue json.RawMessage
			var commandErr error
			output := commandstest.Capture(&Stdout, func() {
				result, err := CurrentSigning(t.Context(), services)
				commandErr = err
				if err == nil {
					encoded, marshalErr := json.Marshal(result)
					if marshalErr != nil {
						t.Fatal(marshalErr)
					}
					resultValue = encoded
				}
			})
			if sent := fake.Sent(); len(sent) != 2 || !strings.Contains(sent[0], `"method":"daemon-status"`) || !strings.Contains(sent[1], `"method":"grant-signer"`) {
				t.Fatalf("requests = %v, want daemon-status then grant-signer", sent)
			}
			if commandErr != nil {
				encodedError, marshalErr := json.Marshal(commandErr.Error())
				if marshalErr != nil {
					t.Fatal(marshalErr)
				}
				parity.Same(t, call, map[string]json.RawMessage{"error": encodedError, "sent": json.RawMessage(`["daemon-status","grant-signer"]`), "output": json.RawMessage(`"` + output + `"`)})
				return
			}
			parity.Same(t, call, map[string]json.RawMessage{"value": resultValue, "sent": json.RawMessage(`["daemon-status","grant-signer"]`), "output": json.RawMessage(`"` + output + `"`)})
		})
	}
}
