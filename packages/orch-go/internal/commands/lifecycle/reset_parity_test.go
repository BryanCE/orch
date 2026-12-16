package lifecycle_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClearSessionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lifecycle/reset.ts") {
		t.Run(call.Fn+"/"+parity.Arg[string](t, call, 2), func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 2)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "daemon-status":
					return clienttest.Reply{Result: `{"pid":1,"startedAt":"2020-01-01T00:00:00.000Z","uptimeSec":0,"codeHash":"test","socket":"test.sock","subsystems":{"workLoop":"running","livenessTick":"running","settingsWatch":"running"},"held":0}`}
				case "self":
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","depth":0,"space":null,"stored":null,"view":null}`}
				case "resolve-lifecycle":
					if scenario == "resolve-refuse" {
						return clienttest.Reply{Refused: true}
					}
					return clienttest.Reply{Result: `{"callerOwns":true,"holder":null,"key":"agent-a","entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"place":{"kind":"here","handle":"%1","plexer":"tmux"},"view":null}`}
				case "clear-session":
					if scenario == "clear-refuse" {
						return clienttest.Reply{Refused: true}
					}
					return clienttest.Reply{Result: `{"ok":true}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			target := parity.Arg[string](t, call, 0)
			steal := parity.Arg[bool](t, call, 1)
			var result lifecycle.ClearedAgent
			var err error
			output := commandstest.Capture(commands.Stdout, func() {
				result, err = lifecycle.ClearSession(t.Context(), services, target, steal)
			})
			if output != "" {
				t.Errorf("output = %q, want empty", output)
			}
			parity.SameResult(t, call, result, err)
			want := []string{"daemon-status", "self", "daemon-status", "resolve-lifecycle"}
			if scenario == "success" || scenario == "clear-refuse" {
				want = append(want, "daemon-status", "clear-session")
			}
			assertLifecycleRequestMethods(t, fake.Sent(), want)
		})
	}
}

func assertLifecycleRequestMethods(t *testing.T, sent []string, want []string) {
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
