package verbs_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPaneCommandsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/panes.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
				return clienttest.Reply{Refused: true}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() {
				switch call.Fn {
				case "cmdPane":
					err = verbs.CmdPane(t.Context(), services, args)
				case "cmdKeys":
					err = verbs.CmdKeys(t.Context(), services, args)
				case "cmdPeek":
					err = verbs.CmdPeek(t.Context(), services, args)
				case "cmdTab":
					err = verbs.CmdTab(t.Context(), services, args)
				case "cmdFocus":
					err = verbs.CmdFocus(t.Context(), services, args)
				case "cmdZoom":
					err = verbs.CmdZoom(t.Context(), services, args)
				case "cmdMove":
					err = verbs.CmdMove(t.Context(), services, args)
				default:
					t.Fatalf("unknown command %q", call.Fn)
				}
			})
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			result := struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()}
			parity.Same(t, call, result)
		})
	}
}
