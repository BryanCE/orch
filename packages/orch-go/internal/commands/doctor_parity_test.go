package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAskDoctorParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/doctor.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			params := parity.Arg[wire.DoctorParams](t, call, 0)
			scenario := parity.Arg[string](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "daemon-status":
					return clienttest.Reply{Result: `{"codeHash":"hash","held":0,"pid":1,"socket":"orchd.sock","startedAt":"started","subsystems":{"livenessTick":"running","settingsWatch":"running","workLoop":"running"},"uptimeSec":1}`}
				case "doctor":
					if scenario == "refuse" {
						return clienttest.Reply{Refused: true}
					}
					if scenario == "empty" {
						return clienttest.Reply{Result: `{"results":[],"changes":[]}`}
					}
					return clienttest.Reply{Result: `{"results":[{"id":"check-a","label":"Check A","status":"warn","detail":"needs attention"}],"changes":[]}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var got wire.DoctorResult
			var callErr error
			commandstest.Capture(commands.Stdout, func() {
				got, callErr = commands.AskDoctor(t.Context(), services, params)
			})
			if callErr != nil {
				parity.Same(t, call, map[string]string{"error": callErr.Error()})
			} else {
				parity.Same(t, call, got)
			}
			sent := fake.Sent()
			if len(sent) != 2 || !strings.Contains(sent[0], `"method":"daemon-status"`) || !strings.Contains(sent[1], `"method":"doctor"`) {
				t.Fatalf("requests = %v, want daemon-status then doctor", sent)
			}
		})
	}
}
