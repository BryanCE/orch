package commands_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdCleanParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/clean.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			malformed := parity.Arg[[]string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "self":
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","depth":0,"space":null,"stored":null,"view":null}`}
				case "clean":
					return clienttest.Reply{Result: fmt.Sprintf(`{"malformed":%q,"closed":0,"reaped":[],"removed":[],"liveHolders":[],"worktrees":null}`, malformed)}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			err := commands.CmdClean(t.Context(), services, nil)
			commands.Stdout = previous
			if err != nil {
				t.Fatal(err)
			}
			wantMethods := []string{"daemon-status", "self", "daemon-status", "clean"}
			sent := fake.Sent()
			if len(sent) != len(wantMethods) {
				t.Fatalf("requests = %d, want %v", len(sent), wantMethods)
			}
			for index, method := range wantMethods {
				if !strings.Contains(sent[index], `"method":"`+method+`"`) {
					t.Errorf("request %d = %s, want method %q", index, sent[index], method)
				}
			}
			parity.Same(t, call, output.String())
		})
	}
}
