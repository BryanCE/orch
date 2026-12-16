package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLeaseK2Parity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lease-k2.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply { return clienttest.Reply{Refused: true} })
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			output := captureStdout(t)
			var err error
			switch call.Fn {
			case "cmdDetach":
				err = commands.CmdDetach(t.Context(), services, args)
			case "cmdReap":
				err = commands.CmdReap(t.Context(), services, args, nil)
			default:
				t.Fatalf("unknown function %s", call.Fn)
			}
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			parity.Same(t, call, struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{message, output.String(), fake.Sent()})
		})
	}
}
