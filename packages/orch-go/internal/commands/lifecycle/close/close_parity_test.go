package close_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCloseAgentQuietlyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lifecycle/close.ts") {
		t.Run(call.Fn+"/"+parity.Arg[string](t, call, 1), func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "daemon-status":
					return clienttest.Reply{Result: `{"pid":1,"startedAt":"2020-01-01T00:00:00.000Z","uptimeSec":0,"codeHash":"test","socket":"test.sock","subsystems":{"workLoop":"running","livenessTick":"running","settingsWatch":"running"},"held":0}`}
				case "close-targets":
					if scenario == "refuse" {
						return clienttest.Reply{Refused: true}
					}
					if scenario == "empty" {
						return clienttest.Reply{Result: `{"refusal":null,"targets":[]}`}
					}
					return clienttest.Reply{Result: `{"refusal":null,"targets":[{"key":"agent-a","name":"agent-a","handle":null,"backendId":null,"placeKnown":false,"host":{"id":"host-local","name":"local","os":"linux"},"recorded":null}]}`}
				case "agent-closed":
					return clienttest.Reply{Result: `{"outcome":"signalled"}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			target := parity.Arg[string](t, call, 0)
			var err error
			output := commandstest.Capture(commands.Stdout, func() {
				err = close.CloseAgentQuietly(t.Context(), services, target)
			})
			if output != "" {
				t.Errorf("output = %q, want empty", output)
			}
			parity.SameError(t, call, err)
			want := []string{"daemon-status", "close-targets"}
			if scenario == "rows" {
				want = append(want, "daemon-status", "agent-closed")
			}
			assertRequestMethods(t, fake.Sent(), want)
		})
	}
}

func assertRequestMethods(t *testing.T, sent []string, want []string) {
	t.Helper()
	if len(sent) != len(want) {
		t.Fatalf("requests = %d, want %v: %v", len(sent), want, sent)
	}
	for index, method := range want {
		if !strings.Contains(sent[index], `"method":"`+method+`"`) {
			t.Errorf("request %d = %s, want method %q", index, sent[index], method)
		}
	}
}
