package verbs_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type questionsParityResult struct {
	Error  *string  `json:"error,omitempty"`
	Output string   `json:"output"`
	Sent   []string `json:"sent"`
}

func TestCmdQuestionsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/questions-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if caseIndex == 2 || caseIndex == 3 {
					return clienttest.Reply{Refused: true}
				}
				switch method {
				case "self":
					return clienttest.Reply{Result: `{"id":null,"kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
				case "questions":
					return clienttest.Reply{Result: `{"questions":[]}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir), Now: func() time.Time { return time.UnixMilli(0) }}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			err := verbs.CmdQuestions(t.Context(), services, args)
			commands.Stdout = previous
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			parity.Same(t, call, questionsParityResult{Error: message, Output: output.String(), Sent: fake.Sent()})
		})
	}
}
