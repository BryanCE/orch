package commands_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"regexp"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var whoamiPid = regexp.MustCompile(`"pid":\s*\d+`)

func TestCmdWhoamiParity(t *testing.T) {
	for _, name := range session.ShimEnvVars {
		t.Setenv(name, "")
	}
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-1")
	for _, call := range parity.Calls(t, "scripts/parity/commands/whoami.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			var result string
			var self orchd.SelfResult
			if string(call.Args[0]) == "null" {
				result = "refuse"
			} else {
				self = parity.Arg[orchd.SelfResult](t, call, 0)
				encoded, err := json.Marshal(self)
				if err != nil {
					t.Fatal(err)
				}
				result = string(encoded)
			}
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "self" || result == "refuse" {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: result}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var output strings.Builder
			previous := commands.Stdout
			commands.Stdout = outputpkg.New(&output)
			commandErr := commands.CmdWhoami(t.Context(), services, []string{"--json"})
			commands.Stdout = previous
			if sent := fake.Sent(); len(sent) != 2 || !strings.Contains(sent[0], `"method":"daemon-status"`) || !strings.Contains(sent[1], `"method":"self"`) {
				t.Fatalf("requests = %v, want daemon-status then self", sent)
			}
			if commandErr != nil {
				parity.Same(t, call, map[string]string{"error": commandErr.Error()})
				return
			}
			var shown any
			if err := json.Unmarshal([]byte(whoamiPid.ReplaceAllString(output.String(), `"pid":0`)), &shown); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, shown)
		})
	}
}
